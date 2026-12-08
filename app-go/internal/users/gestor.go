package users

import (
	"context"
	"sort"
	"strings"

	"conectapyme/internal/apperr"
)

// UsuarioRepository guarda los datos de perfil de los usuarios.
type UsuarioRepository interface {
	Crear(u Usuario) error
	Obtener(id string) (Usuario, error)
	Listar() ([]Usuario, error)
	Actualizar(u Usuario) error
	Desactivar(id string) error
}

// Cuenta es lo que el servicio de autenticación informa de cada usuario.
type Cuenta struct {
	Usuario string
	Rol     string
	Activo  bool
}

// ServicioCuentas administra las credenciales en FastAPI.
type ServicioCuentas interface {
	ListarCuentas(ctx context.Context) ([]Cuenta, error)
	CrearCuenta(ctx context.Context, id, password, rol string) error
	ModificarCuenta(ctx context.Context, id, rol, password string) error
	DesactivarCuenta(ctx context.Context, id string) error
}

// Cambios son los datos que se pueden modificar. Un campo nil no cambia.
type Cambios struct {
	Nombre   *string `json:"nombre"`
	Correo   *string `json:"correo"`
	Rol      *string `json:"rol"`
	Password *string `json:"password"`
}

// GestorUsuarios registra, consulta, modifica y desactiva usuarios.
type GestorUsuarios struct {
	repo    UsuarioRepository
	cuentas ServicioCuentas
}

func NuevoGestorUsuarios(repo UsuarioRepository, cuentas ServicioCuentas) *GestorUsuarios {
	return &GestorUsuarios{repo: repo, cuentas: cuentas}
}

// sincronizar combina las cuentas de FastAPI (rol y estado) con el perfil guardado.
func (g *GestorUsuarios) sincronizar(ctx context.Context) ([]Usuario, error) {
	cuentas, err := g.cuentas.ListarCuentas(ctx)
	if err != nil {
		return nil, err
	}
	lista := make([]Usuario, 0, len(cuentas))
	for _, c := range cuentas {
		u, err := g.repo.Obtener(c.Usuario)
		if err != nil { // cuenta creada directamente en FastAPI: aún no tiene perfil
			u = Usuario{ID: c.Usuario, Nombre: c.Usuario}
		}
		u.Rol, u.Activo = c.Rol, c.Activo
		lista = append(lista, u)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista, nil
}

// ConsultarUsuarios devuelve las cuentas registradas (RF-SW-02.2).
func (g *GestorUsuarios) ConsultarUsuarios(ctx context.Context) ([]Usuario, error) {
	return g.sincronizar(ctx)
}

// Obtener busca un usuario por su nombre de usuario.
func (g *GestorUsuarios) Obtener(ctx context.Context, id string) (Usuario, error) {
	lista, err := g.sincronizar(ctx)
	if err != nil {
		return Usuario{}, err
	}
	for _, u := range lista {
		if u.ID == id {
			return u, nil
		}
	}
	return Usuario{}, apperr.Nuevo(404, "El usuario no existe")
}

// RegistrarUsuario crea la cuenta en FastAPI y guarda el perfil (RF-SW-02.7).
// La contraseña solo se reenvía a FastAPI; la aplicación no la guarda.
func (g *GestorUsuarios) RegistrarUsuario(ctx context.Context, u Usuario, password string) error {
	u.Nombre, u.Correo, u.Activo = strings.TrimSpace(u.Nombre), strings.TrimSpace(u.Correo), true
	if err := u.ValidarDatos(); err != nil {
		return err
	}
	if password == "" {
		return apperr.Nuevo(422, "La contraseña es obligatoria")
	}
	if err := g.cuentas.CrearCuenta(ctx, u.ID, password, u.Rol); err != nil {
		return err
	}
	if _, err := g.repo.Obtener(u.ID); err == nil {
		return g.repo.Actualizar(u)
	}
	return g.repo.Crear(u)
}

// ModificarUsuario cambia nombre, correo, rol o contraseña (RF-SW-02.8).
func (g *GestorUsuarios) ModificarUsuario(ctx context.Context, id string, c Cambios) error {
	if c.Nombre == nil && c.Correo == nil && c.Rol == nil && c.Password == nil {
		return apperr.Nuevo(422, "No indicó ningún dato para modificar")
	}
	u, err := g.Obtener(ctx, id)
	if err != nil {
		return err
	}
	prueba := u
	if prueba.Correo == "" { // perfil sin correo todavía: no impide cambiar otros datos
		prueba.Correo = "pendiente@ejemplo.test"
	}
	if c.Nombre != nil {
		u.Nombre = strings.TrimSpace(*c.Nombre)
		prueba.Nombre = u.Nombre
	}
	if c.Correo != nil {
		u.Correo = strings.TrimSpace(*c.Correo)
		prueba.Correo = u.Correo
	}
	if c.Rol != nil {
		u.Rol = *c.Rol
		prueba.Rol = u.Rol
	}
	if err := prueba.ValidarDatos(); err != nil {
		return err
	}
	if c.Password != nil && *c.Password == "" {
		return apperr.Nuevo(422, "La contraseña no puede estar vacía")
	}
	if c.Rol != nil || c.Password != nil {
		var rol, password string
		if c.Rol != nil {
			rol = *c.Rol
		}
		if c.Password != nil {
			password = *c.Password
		}
		if err := g.cuentas.ModificarCuenta(ctx, id, rol, password); err != nil {
			return err
		}
	}
	if _, err := g.repo.Obtener(id); err != nil {
		return g.repo.Crear(u)
	}
	return g.repo.Actualizar(u)
}

// DesactivarUsuario impide que la cuenta vuelva a ingresar; sus mensajes se conservan (RF-SW-02.9).
func (g *GestorUsuarios) DesactivarUsuario(ctx context.Context, adminID, id string) error {
	if adminID == id {
		return apperr.Nuevo(422, "No puede desactivar su propia cuenta")
	}
	u, err := g.Obtener(ctx, id)
	if err != nil {
		return err
	}
	if err := g.cuentas.DesactivarCuenta(ctx, id); err != nil {
		return err
	}
	if _, err := g.repo.Obtener(id); err != nil {
		u.Activo = false
		return g.repo.Crear(u)
	}
	return g.repo.Desactivar(id)
}
