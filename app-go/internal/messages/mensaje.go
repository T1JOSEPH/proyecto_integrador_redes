// Package messages define la clase Mensaje, su validación y su repositorio.
package messages

import (
	"strings"
	"time"
	"unicode"

	"conectapyme/internal/apperr"
)

// MaxCaracteres es la longitud máxima de un mensaje.
const MaxCaracteres = 1000

// Mensaje es un texto enviado dentro de una conversación.
type Mensaje struct {
	ID             string    `json:"id"`
	ConversacionID string    `json:"conversacionID"`
	EmisorID       string    `json:"emisorID"`
	Contenido      string    `json:"contenido"`
	Fecha          time.Time `json:"fecha"`
}

// ValidarContenido rechaza mensajes vacíos, muy largos o con caracteres de control (RNF-05).
func (m Mensaje) ValidarContenido() error {
	if strings.TrimSpace(m.Contenido) == "" {
		return apperr.Nuevo(422, "El mensaje no puede estar vacío")
	}
	if len([]rune(m.Contenido)) > MaxCaracteres {
		return apperr.Nuevo(422, "El mensaje supera los 1000 caracteres")
	}
	if strings.ContainsFunc(m.Contenido, unicode.IsControl) {
		return apperr.Nuevo(422, "El mensaje contiene caracteres no permitidos")
	}
	return nil
}

// MensajeRepository guarda y consulta mensajes. Guardar asigna el ID.
type MensajeRepository interface {
	Guardar(m *Mensaje) error
	ListarPorConversacion(conversacionID string) ([]Mensaje, error)
}
