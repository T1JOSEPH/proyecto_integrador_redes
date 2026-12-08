// Package server recibe las solicitudes, comprueba la sesión y el rol, y coordina las operaciones.
package server

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"conectapyme/internal/apperr"
	"conectapyme/internal/auth"
	"conectapyme/internal/conversations"
	"conectapyme/internal/users"
)

const maxCuerpo = 4096 // bytes por solicitud

var (
	ambos         = []string{users.RolEmpleado, users.RolAdministrador}
	empleado      = []string{users.RolEmpleado}
	administrador = []string{users.RolAdministrador}
)

// Respaldador crea copias de los datos.
type Respaldador interface {
	Respaldar(dir string) (string, error)
}

// Opciones reúne las dependencias y la configuración del servidor.
type Opciones struct {
	Direccion      string // host:puerto donde escuchar
	CertTLS        string
	ClaveTLS       string
	Auth           auth.AuthProvider
	Usuarios       *users.GestorUsuarios
	Conversaciones *conversations.GestorConversaciones
	Respaldos      Respaldador
	DirRespaldos   string
	LimitePorMin   int // solicitudes por IP y minuto (0 = sin límite)
}

// Servidor atiende a los clientes de ConectaPyme.
type Servidor struct {
	op     Opciones
	router *http.ServeMux
	mu     sync.Mutex
	ips    map[string]*ventana
}

type ventana struct {
	inicio time.Time
	n      int
}

type manejador func(w http.ResponseWriter, r *http.Request, s auth.Sesion)

// Nuevo registra las rutas.
func Nuevo(op Opciones) *Servidor {
	s := &Servidor{op: op, router: http.NewServeMux(), ips: map[string]*ventana{}}
	r := s.router
	r.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		responder(w, 200, map[string]string{"estado": "ok"})
	})
	r.HandleFunc("POST /login", s.login)
	r.HandleFunc("POST /logout", s.logout)
	r.HandleFunc("GET /usuarios", s.VerificarAcceso(ambos, s.consultarUsuarios))
	r.HandleFunc("POST /usuarios", s.VerificarAcceso(administrador, s.registrarUsuario))
	r.HandleFunc("PATCH /usuarios/{id}", s.VerificarAcceso(administrador, s.modificarUsuario))
	r.HandleFunc("POST /usuarios/{id}/desactivar", s.VerificarAcceso(administrador, s.desactivarUsuario))
	r.HandleFunc("POST /conversaciones", s.VerificarAcceso(empleado, s.crearConversacion))
	r.HandleFunc("GET /conversaciones", s.VerificarAcceso(empleado, s.consultarConversaciones))
	r.HandleFunc("POST /conversaciones/{id}/mensajes", s.VerificarAcceso(empleado, s.enviarMensaje))
	r.HandleFunc("GET /conversaciones/{id}/mensajes", s.VerificarAcceso(empleado, s.recibirMensajes))
	r.HandleFunc("POST /respaldos", s.VerificarAcceso(administrador, s.respaldar))
	return s
}

// IniciarServidor abre el puerto configurado y atiende hasta que ocurra un error.
func (s *Servidor) IniciarServidor() error {
	ln, err := net.Listen("tcp", s.op.Direccion)
	if err != nil {
		return err
	}
	return s.AceptarConexion(ln)
}

// AceptarConexion atiende cada conexión del puerto en su propia goroutine.
func (s *Servidor) AceptarConexion(ln net.Listener) error {
	h := &http.Server{
		Handler:           s,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	if s.op.CertTLS != "" && s.op.ClaveTLS != "" {
		log.Println("Servidor ConectaPyme (HTTPS) escuchando en", ln.Addr())
		return h.ServeTLS(ln, s.op.CertTLS, s.op.ClaveTLS)
	}
	log.Println("AVISO: sin TLS_CERT y TLS_KEY se usa HTTP (solo desarrollo)")
	log.Println("Servidor ConectaPyme (HTTP) escuchando en", ln.Addr())
	return h.Serve(ln)
}

// ServeHTTP permite usar el Servidor como http.Handler.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.ProcesarSolicitud(w, r) }

// ProcesarSolicitud aplica el límite por IP y dirige la solicitud a su operación.
func (s *Servidor) ProcesarSolicitud(w http.ResponseWriter, r *http.Request) {
	if s.excedeLimite(r) {
		log.Printf("EVENTO limite_peticiones origen=%s ruta=%q", r.RemoteAddr, r.URL.Path)
		w.Header().Set("Retry-After", "60")
		fallo(w, apperr.Nuevo(429, "Demasiadas solicitudes"))
		return
	}
	s.router.ServeHTTP(w, r)
}

func (s *Servidor) excedeLimite(r *http.Request) bool {
	if s.op.LimitePorMin <= 0 {
		return false
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.ips[ip]
	if v == nil || time.Since(v.inicio) >= time.Minute {
		v = &ventana{inicio: time.Now()}
		s.ips[ip] = v
	}
	v.n++
	return v.n > s.op.LimitePorMin
}

func token(r *http.Request) string {
	t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return ""
	}
	return t
}

// VerificarAcceso exige una sesión válida y un rol permitido. Si FastAPI no responde, rechaza.
func (s *Servidor) VerificarAcceso(roles []string, h manejador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sesion, err := s.op.Auth.ValidarSesion(r.Context(), token(r))
		if err != nil {
			log.Printf("EVENTO acceso_denegado ruta=%q motivo=%q", r.URL.Path, err.Error())
			fallo(w, err)
			return
		}
		for _, rol := range roles {
			if rol == sesion.Rol {
				h(w, r, sesion)
				return
			}
		}
		log.Printf("EVENTO acceso_denegado_rol usuario=%q ruta=%q", sesion.UsuarioID, r.URL.Path)
		fallo(w, apperr.Nuevo(403, "No tiene permisos para realizar esta operación"))
	}
}

func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("no se pudo enviar la respuesta:", err)
	}
}

func fallo(w http.ResponseWriter, err error) {
	var e *apperr.Error
	if !errors.As(err, &e) {
		log.Println("error interno:", err)
		e = apperr.Nuevo(500, "No se pudo completar la operación")
	}
	responder(w, e.Codigo, map[string]string{"error": e.Mensaje})
}

// leer decodifica el cuerpo JSON y responde con un error claro si no es válido.
func leer(w http.ResponseWriter, r *http.Request, destino any) bool {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCuerpo))
	if err != nil {
		fallo(w, apperr.Nuevo(413, "La solicitud es demasiado grande"))
		return false
	}
	if json.Unmarshal(b, destino) != nil {
		fallo(w, apperr.Nuevo(400, "Los datos enviados no tienen un formato válido"))
		return false
	}
	return true
}

func (s *Servidor) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Usuario, Password string }
	if !leer(w, r, &in) {
		return
	}
	sesion, err := s.op.Auth.IniciarSesion(r.Context(), in.Usuario, in.Password)
	if err != nil {
		log.Printf("EVENTO login_rechazado origen=%s motivo=%q", r.RemoteAddr, err.Error())
		fallo(w, err)
		return
	}
	log.Printf("EVENTO login usuario=%q origen=%s", sesion.UsuarioID, r.RemoteAddr)
	responder(w, 200, sesion)
}

func (s *Servidor) logout(w http.ResponseWriter, r *http.Request) {
	t := token(r)
	if t == "" {
		fallo(w, auth.ErrSesion)
		return
	}
	if err := s.op.Auth.CerrarSesion(r.Context(), t); err != nil {
		fallo(w, err)
		return
	}
	responder(w, 200, map[string]bool{"ok": true})
}

func (s *Servidor) consultarUsuarios(w http.ResponseWriter, r *http.Request, _ auth.Sesion) {
	lista, err := s.op.Usuarios.ConsultarUsuarios(r.Context())
	if err != nil {
		fallo(w, err)
		return
	}
	responder(w, 200, lista)
}

func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	var in struct{ Usuario, Password, Nombre, Correo, Rol string }
	if !leer(w, r, &in) {
		return
	}
	u := users.Usuario{ID: in.Usuario, Nombre: in.Nombre, Correo: in.Correo, Rol: in.Rol}
	if err := s.op.Usuarios.RegistrarUsuario(r.Context(), u, in.Password); err != nil {
		fallo(w, err)
		return
	}
	log.Printf("EVENTO registrar_usuario por=%q objetivo=%q", sesion.UsuarioID, u.ID)
	responder(w, 201, map[string]string{"usuario": u.ID})
}

func (s *Servidor) modificarUsuario(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	var c users.Cambios
	if !leer(w, r, &c) {
		return
	}
	id := r.PathValue("id")
	if !users.IDValido(id) {
		fallo(w, apperr.Nuevo(404, "El usuario no existe"))
		return
	}
	if err := s.op.Usuarios.ModificarUsuario(r.Context(), id, c); err != nil {
		fallo(w, err)
		return
	}
	log.Printf("EVENTO modificar_usuario por=%q objetivo=%q", sesion.UsuarioID, id)
	responder(w, 200, map[string]bool{"ok": true})
}

func (s *Servidor) desactivarUsuario(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	id := r.PathValue("id")
	if !users.IDValido(id) {
		fallo(w, apperr.Nuevo(404, "El usuario no existe"))
		return
	}
	if err := s.op.Usuarios.DesactivarUsuario(r.Context(), sesion.UsuarioID, id); err != nil {
		fallo(w, err)
		return
	}
	log.Printf("EVENTO desactivar_usuario por=%q objetivo=%q", sesion.UsuarioID, id)
	responder(w, 200, map[string]bool{"ok": true})
}

func (s *Servidor) crearConversacion(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	var in struct{ Con string }
	if !leer(w, r, &in) {
		return
	}
	c, nueva, err := s.op.Conversaciones.CrearConversacion(r.Context(), sesion.UsuarioID, strings.TrimSpace(in.Con))
	if err != nil {
		fallo(w, err)
		return
	}
	codigo := 200
	if nueva {
		codigo = 201
	}
	responder(w, codigo, c)
}

func (s *Servidor) consultarConversaciones(w http.ResponseWriter, _ *http.Request, sesion auth.Sesion) {
	lista, err := s.op.Conversaciones.ConsultarConversaciones(sesion.UsuarioID)
	if err != nil {
		fallo(w, err)
		return
	}
	responder(w, 200, lista)
}

func (s *Servidor) enviarMensaje(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	var in struct{ Contenido string }
	if !leer(w, r, &in) {
		return
	}
	m, err := s.op.Conversaciones.EnviarMensaje(r.Context(), sesion.UsuarioID, r.PathValue("id"), in.Contenido)
	if err != nil {
		fallo(w, err)
		return
	}
	responder(w, 201, m)
}

func (s *Servidor) recibirMensajes(w http.ResponseWriter, r *http.Request, sesion auth.Sesion) {
	lista, err := s.op.Conversaciones.RecibirMensajes(sesion.UsuarioID, r.PathValue("id"))
	if err != nil {
		fallo(w, err)
		return
	}
	responder(w, 200, lista)
}

func (s *Servidor) respaldar(w http.ResponseWriter, _ *http.Request, sesion auth.Sesion) {
	nombre, err := s.op.Respaldos.Respaldar(s.op.DirRespaldos)
	if err != nil {
		fallo(w, err)
		return
	}
	log.Printf("EVENTO respaldo_creado por=%q archivo=%s", sesion.UsuarioID, nombre)
	responder(w, 201, map[string]string{"archivo": nombre})
}
