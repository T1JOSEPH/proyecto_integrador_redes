// Package apperr define los errores que el servidor puede mostrar al usuario.
package apperr

// Error lleva el mensaje para el usuario y el código HTTP que le corresponde.
type Error struct {
	Codigo  int
	Mensaje string
}

func (e *Error) Error() string { return e.Mensaje }

// Nuevo crea un error con código HTTP y mensaje.
func Nuevo(codigo int, mensaje string) *Error { return &Error{Codigo: codigo, Mensaje: mensaje} }
