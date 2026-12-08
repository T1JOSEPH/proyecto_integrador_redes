// Package conversations administra las conversaciones. Solo sus participantes
// pueden leerlas o escribir en ellas (RF-SEC-05).
package conversations

import (
	"slices"
	"time"

	"conectapyme/internal/apperr"
)

// Conversacion es el intercambio de mensajes entre dos empleados.
type Conversacion struct {
	ID            string    `json:"id"`
	Participantes []string  `json:"participantes"`
	FechaCreacion time.Time `json:"fechaCreacion"`
}

// AgregarParticipante añade un usuario; la primera versión admite dos por conversación.
func (c *Conversacion) AgregarParticipante(id string) error {
	if id == "" {
		return apperr.Nuevo(422, "Debe indicar el destinatario")
	}
	if c.Participa(id) {
		return apperr.Nuevo(422, "No puede crear una conversación consigo mismo")
	}
	if len(c.Participantes) >= 2 {
		return apperr.Nuevo(422, "La conversación ya tiene dos participantes")
	}
	c.Participantes = append(c.Participantes, id)
	return nil
}

// Participa indica si el usuario pertenece a la conversación.
func (c Conversacion) Participa(id string) bool { return slices.Contains(c.Participantes, id) }
