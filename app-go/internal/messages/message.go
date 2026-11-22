// Package messages define la estructura Mensaje y su validación (RNF-05).
package messages

import (
	"errors"
	"strings"
	"time"
)

// Mensaje representa un mensaje enviado entre dos trabajadores.
type Mensaje struct {
	De        string    `json:"de"`
	Contenido string    `json:"contenido"`
	Fecha     time.Time `json:"fecha"`
}

// ErrVacio se devuelve cuando el contenido no tiene texto.
var ErrVacio = errors.New("el mensaje no puede estar vacío")

// Nuevo valida el contenido y crea el mensaje.
func Nuevo(de, contenido string) (Mensaje, error) {
	if strings.TrimSpace(contenido) == "" {
		return Mensaje{}, ErrVacio
	}
	return Mensaje{De: de, Contenido: contenido, Fecha: time.Now()}, nil
}
