// Package users contiene la clase Usuario y la administración de cuentas.
package users

import (
	"net/mail"
	"regexp"
	"strings"

	"conectapyme/internal/apperr"
)

const (
	RolEmpleado      = "empleado"
	RolAdministrador = "administrador"
)

var formatoID = regexp.MustCompile(`^[A-Za-z0-9._-]{3,32}$`)

// Usuario es una persona registrada. No guarda contraseñas: las administra FastAPI.
type Usuario struct {
	ID     string `json:"id"` // nombre de usuario para iniciar sesión
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

// IDValido comprueba el formato del nombre de usuario.
func IDValido(id string) bool { return formatoID.MatchString(id) }

// ValidarDatos comprueba los campos obligatorios antes de guardar (RNF-05).
func (u Usuario) ValidarDatos() error {
	if !IDValido(u.ID) {
		return apperr.Nuevo(422, "El usuario debe tener de 3 a 32 letras, números, punto, guion o guion bajo")
	}
	if n := strings.TrimSpace(u.Nombre); n == "" || len([]rune(n)) > 80 {
		return apperr.Nuevo(422, "El nombre es obligatorio (máximo 80 caracteres)")
	}
	if d, err := mail.ParseAddress(u.Correo); err != nil || d.Address != u.Correo {
		return apperr.Nuevo(422, "El correo no es válido")
	}
	if u.Rol != RolEmpleado && u.Rol != RolAdministrador {
		return apperr.Nuevo(422, "El rol debe ser empleado o administrador")
	}
	return nil
}
