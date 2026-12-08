package conversations

import (
	"context"
	"sync"
	"time"

	"conectapyme/internal/apperr"
	"conectapyme/internal/messages"
	"conectapyme/internal/users"
)

// ConversacionRepository guarda y consulta conversaciones. Crear asigna el ID.
type ConversacionRepository interface {
	Crear(c *Conversacion) error
	Obtener(id string) (Conversacion, error)
	ListarPorUsuario(usuarioID string) ([]Conversacion, error)
}

// Directorio permite comprobar que un destinatario existe.
type Directorio interface {
	Obtener(ctx context.Context, id string) (users.Usuario, error)
}

// GestorConversaciones crea conversaciones, envía mensajes y consulta el historial.
type GestorConversaciones struct {
	conversaciones ConversacionRepository
	mensajes       messages.MensajeRepository
	usuarios       Directorio
	mu             sync.Mutex // evita crear dos veces la misma conversación
}

func NuevoGestorConversaciones(c ConversacionRepository, m messages.MensajeRepository, d Directorio) *GestorConversaciones {
	return &GestorConversaciones{conversaciones: c, mensajes: m, usuarios: d}
}

func (g *GestorConversaciones) destinatarioValido(ctx context.Context, id string) error {
	u, err := g.usuarios.Obtener(ctx, id)
	if err != nil {
		return err
	}
	if !u.Activo || u.Rol != users.RolEmpleado {
		return apperr.Nuevo(422, "El destinatario debe ser un empleado activo")
	}
	return nil
}

// CrearConversacion abre la conversación existente o crea una nueva (RF-SW-02.3).
// El segundo valor es true cuando se creó.
func (g *GestorConversaciones) CrearConversacion(ctx context.Context, usuarioID, destinatario string) (Conversacion, bool, error) {
	c := Conversacion{FechaCreacion: time.Now()}
	if err := c.AgregarParticipante(usuarioID); err != nil {
		return Conversacion{}, false, err
	}
	if err := c.AgregarParticipante(destinatario); err != nil {
		return Conversacion{}, false, err
	}
	if err := g.destinatarioValido(ctx, destinatario); err != nil {
		return Conversacion{}, false, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	previas, err := g.conversaciones.ListarPorUsuario(usuarioID)
	if err != nil {
		return Conversacion{}, false, err
	}
	for _, p := range previas {
		if p.Participa(destinatario) {
			return p, false, nil
		}
	}
	if err := g.conversaciones.Crear(&c); err != nil {
		return Conversacion{}, false, err
	}
	return c, true, nil
}

// propia devuelve la conversación solo si el usuario participa. El error es el mismo
// si no existe o es ajena, para no revelar qué conversaciones hay.
func (g *GestorConversaciones) propia(usuarioID, id string) (Conversacion, error) {
	c, err := g.conversaciones.Obtener(id)
	if err != nil || !c.Participa(usuarioID) {
		return Conversacion{}, apperr.Nuevo(403, "La conversación no existe o no tiene acceso a ella")
	}
	return c, nil
}

// EnviarMensaje valida el contenido y el destinatario y guarda el mensaje (RF-SW-02.4).
func (g *GestorConversaciones) EnviarMensaje(ctx context.Context, usuarioID, conversacionID, contenido string) (messages.Mensaje, error) {
	c, err := g.propia(usuarioID, conversacionID)
	if err != nil {
		return messages.Mensaje{}, err
	}
	m := messages.Mensaje{ConversacionID: c.ID, EmisorID: usuarioID, Contenido: contenido, Fecha: time.Now()}
	if err := m.ValidarContenido(); err != nil {
		return messages.Mensaje{}, err
	}
	for _, p := range c.Participantes {
		if p != usuarioID {
			if err := g.destinatarioValido(ctx, p); err != nil {
				return messages.Mensaje{}, err
			}
		}
	}
	if err := g.GuardarMensaje(&m); err != nil {
		return messages.Mensaje{}, err
	}
	return m, nil
}

// GuardarMensaje conserva el mensaje en el almacenamiento persistente (RNF-07).
func (g *GestorConversaciones) GuardarMensaje(m *messages.Mensaje) error {
	return g.mensajes.Guardar(m)
}

// RecibirMensajes devuelve los mensajes de una conversación propia (RF-SW-02.5).
func (g *GestorConversaciones) RecibirMensajes(usuarioID, conversacionID string) ([]messages.Mensaje, error) {
	if _, err := g.propia(usuarioID, conversacionID); err != nil {
		return nil, err
	}
	return g.mensajes.ListarPorConversacion(conversacionID)
}

// ConsultarConversaciones lista las conversaciones del usuario (RF-SW-02.6).
func (g *GestorConversaciones) ConsultarConversaciones(usuarioID string) ([]Conversacion, error) {
	return g.conversaciones.ListarPorUsuario(usuarioID)
}
