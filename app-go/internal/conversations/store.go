// Package conversations administra conversaciones y aplica el control C-05:
// solo los participantes pueden leer o escribir en una conversación.
// Nota: el almacenamiento es en memoria; la persistencia (paquete storage) queda para la Fase 4.
package conversations

import (
	"errors"
	"sync"

	"conectapyme/internal/messages"
)

var (
	ErrNoParticipante = errors.New("no tiene acceso a esta conversación")
	ErrDestinatario   = errors.New("destinatario inválido")
)

type Conversacion struct {
	ID            int                `json:"id"`
	Participantes [2]string          `json:"participantes"`
	Mensajes      []messages.Mensaje `json:"-"`
}

type Store struct {
	mu    sync.Mutex
	convs map[int]*Conversacion
	next  int
}

func NewStore() *Store { return &Store{convs: map[int]*Conversacion{}, next: 1} }

// Crear abre una conversación entre el usuario y otro distinto.
func (s *Store) Crear(usuario, con string) (*Conversacion, error) {
	if con == "" || con == usuario {
		return nil, ErrDestinatario
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := &Conversacion{ID: s.next, Participantes: [2]string{usuario, con}}
	s.convs[s.next] = c
	s.next++
	return c, nil
}

func (c *Conversacion) participa(u string) bool {
	return c.Participantes[0] == u || c.Participantes[1] == u
}

// Enviar agrega un mensaje si el usuario es participante.
func (s *Store) Enviar(id int, usuario string, m messages.Mensaje) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.convs[id]
	if !ok || !c.participa(usuario) {
		return ErrNoParticipante
	}
	c.Mensajes = append(c.Mensajes, m)
	return nil
}

// Mensajes devuelve el historial si el usuario es participante.
func (s *Store) Mensajes(id int, usuario string) ([]messages.Mensaje, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.convs[id]
	if !ok || !c.participa(usuario) {
		return nil, ErrNoParticipante
	}
	return append([]messages.Mensaje(nil), c.Mensajes...), nil
}
