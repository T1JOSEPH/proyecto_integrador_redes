// Package auth es la única parte de Go que habla con el servicio FastAPI:
// inicio, validación y cierre de sesión, y administración de cuentas.
package auth

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"conectapyme/internal/apperr"
	"conectapyme/internal/users"
)

// Sesion representa un ingreso vigente.
type Sesion struct {
	Token      string    `json:"token"`
	UsuarioID  string    `json:"usuarioID"`
	Rol        string    `json:"rol"`
	Expiracion time.Time `json:"expiracion"`
}

// EstaVigente indica si la sesión todavía no venció.
func (s Sesion) EstaVigente() bool { return s.Token != "" && time.Now().Before(s.Expiracion) }

// AuthProvider es el contrato de autenticación que usa el servidor.
type AuthProvider interface {
	IniciarSesion(ctx context.Context, usuario, password string) (Sesion, error)
	ValidarSesion(ctx context.Context, token string) (Sesion, error)
	CerrarSesion(ctx context.Context, token string) error
}

var (
	ErrCredenciales = apperr.Nuevo(401, "Usuario o contraseña incorrectos")
	ErrSesion       = apperr.Nuevo(401, "Su sesión no es válida o ha vencido. Inicie sesión nuevamente")
	ErrInactiva     = apperr.Nuevo(403, "No fue posible iniciar sesión")
	ErrBloqueado    = apperr.Nuevo(429, "Demasiados intentos fallidos. Intente de nuevo más tarde")
	ErrServicio     = apperr.Nuevo(503, "El servicio de autenticación no está disponible")
)

// ServicioAutenticacion implementa AuthProvider y users.ServicioCuentas sobre FastAPI.
type ServicioAutenticacion struct {
	apiURL        string
	claveServicio string // secreto compartido: solo desde la configuración
	clienteHTTP   *http.Client
}

var (
	_ AuthProvider          = (*ServicioAutenticacion)(nil)
	_ users.ServicioCuentas = (*ServicioAutenticacion)(nil)
)

// NuevoServicio crea el cliente de FastAPI. Si caFile no está vacío, solo confía en ese certificado.
func NuevoServicio(apiURL, claveServicio, caFile string) (*ServicioAutenticacion, error) {
	s := &ServicioAutenticacion{
		apiURL:        strings.TrimRight(apiURL, "/"),
		claveServicio: claveServicio,
		clienteHTTP:   &http.Client{Timeout: 3 * time.Second},
	}
	if caFile != "" {
		pem, err := os.ReadFile(caFile)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("AUTH_CA_FILE no contiene un certificado válido")
		}
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
		s.clienteHTTP.Transport = t
	}
	return s, nil
}

func (s *ServicioAutenticacion) llamar(ctx context.Context, metodo, ruta string, cuerpo any, token string, comoServicio bool) (int, []byte, error) {
	var lector io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, nil, err
		}
		lector = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, s.apiURL+ruta, lector)
	if err != nil {
		return 0, nil, ErrServicio
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if comoServicio {
		req.Header.Set("X-Service-Key", s.claveServicio)
	}
	resp, err := s.clienteHTTP.Do(req)
	if err != nil {
		return 0, nil, ErrServicio
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil || resp.StatusCode >= 500 {
		return 0, nil, ErrServicio
	}
	return resp.StatusCode, b, nil
}

// IniciarSesion comprueba las credenciales en FastAPI. La contraseña no se guarda ni se registra.
func (s *ServicioAutenticacion) IniciarSesion(ctx context.Context, usuario, password string) (Sesion, error) {
	if strings.TrimSpace(usuario) == "" || password == "" {
		return Sesion{}, apperr.Nuevo(422, "Debe completar todos los campos obligatorios")
	}
	code, b, err := s.llamar(ctx, "POST", "/login", map[string]string{"usuario": usuario, "password": password}, "", false)
	if err != nil {
		return Sesion{}, err
	}
	switch code {
	case 200:
	case 403:
		return Sesion{}, ErrInactiva
	case 429:
		return Sesion{}, ErrBloqueado
	default:
		return Sesion{}, ErrCredenciales
	}
	var r struct {
		Token    string `json:"token"`
		Rol      string `json:"rol"`
		ExpiraEn int    `json:"expira_en"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Token == "" {
		return Sesion{}, ErrServicio
	}
	return Sesion{Token: r.Token, UsuarioID: usuario, Rol: r.Rol,
		Expiracion: time.Now().Add(time.Duration(r.ExpiraEn) * time.Second)}, nil
}

// ValidarSesion pregunta a FastAPI si el token sigue vigente (RF-SW-03).
func (s *ServicioAutenticacion) ValidarSesion(ctx context.Context, token string) (Sesion, error) {
	if token == "" {
		return Sesion{}, ErrSesion
	}
	code, b, err := s.llamar(ctx, "GET", "/validate", nil, token, false)
	if err != nil {
		return Sesion{}, err
	}
	if code != 200 {
		return Sesion{}, ErrSesion
	}
	var r struct {
		Usuario string `json:"usuario"`
		Rol     string `json:"rol"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Usuario == "" {
		return Sesion{}, ErrServicio
	}
	return Sesion{Token: token, UsuarioID: r.Usuario, Rol: r.Rol}, nil
}

// CerrarSesion invalida el token en FastAPI (RF-SW-02.10).
func (s *ServicioAutenticacion) CerrarSesion(ctx context.Context, token string) error {
	code, _, err := s.llamar(ctx, "POST", "/logout", nil, token, false)
	if err == nil && code != 200 {
		err = ErrServicio
	}
	return err
}

// errorCuenta traduce la respuesta de FastAPI a un mensaje para el usuario.
func errorCuenta(code int, cuerpo []byte) error {
	if code == 200 || code == 201 {
		return nil
	}
	if code == 403 { // clave de servicio distinta entre Go y FastAPI
		return ErrServicio
	}
	var r struct {
		Detail any `json:"detail"`
	}
	json.Unmarshal(cuerpo, &r) // si no es JSON se usa el mensaje genérico
	if texto, ok := r.Detail.(string); ok {
		return apperr.Nuevo(code, texto)
	}
	return apperr.Nuevo(code, "El servicio de autenticación rechazó los datos")
}

func (s *ServicioAutenticacion) cuenta(ctx context.Context, metodo, ruta string, cuerpo any) error {
	code, b, err := s.llamar(ctx, metodo, ruta, cuerpo, "", true)
	if err != nil {
		return err
	}
	return errorCuenta(code, b)
}

// ListarCuentas obtiene usuario, rol y estado de cada cuenta (nunca contraseñas).
func (s *ServicioAutenticacion) ListarCuentas(ctx context.Context) ([]users.Cuenta, error) {
	code, b, err := s.llamar(ctx, "GET", "/usuarios", nil, "", true)
	if err != nil {
		return nil, err
	}
	var filas []struct {
		Usuario string `json:"usuario"`
		Rol     string `json:"rol"`
		Activo  int    `json:"activo"`
	}
	if code != 200 || json.Unmarshal(b, &filas) != nil {
		return nil, ErrServicio
	}
	lista := make([]users.Cuenta, len(filas))
	for i, f := range filas {
		lista[i] = users.Cuenta{Usuario: f.Usuario, Rol: f.Rol, Activo: f.Activo != 0}
	}
	return lista, nil
}

func (s *ServicioAutenticacion) CrearCuenta(ctx context.Context, id, password, rol string) error {
	return s.cuenta(ctx, "POST", "/usuarios", map[string]string{"usuario": id, "password": password, "rol": rol})
}

func (s *ServicioAutenticacion) ModificarCuenta(ctx context.Context, id, rol, password string) error {
	cuerpo := map[string]string{}
	if rol != "" {
		cuerpo["rol"] = rol
	}
	if password != "" {
		cuerpo["password"] = password
	}
	return s.cuenta(ctx, "PATCH", "/usuarios/"+url.PathEscape(id), cuerpo)
}

func (s *ServicioAutenticacion) DesactivarCuenta(ctx context.Context, id string) error {
	return s.cuenta(ctx, "POST", "/usuarios/"+url.PathEscape(id)+"/desactivar", nil)
}
