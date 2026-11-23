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
	Mensajes      []messages.Mensaje `json:"mensajes"`
}

// Persistencia guarda y carga el estado completo (implementada por storage.Cifrado).
type Persistencia interface {
	Guardar(v any) error
	Cargar(v any) error
}

type instantanea struct {
	Next  int
	Convs []*Conversacion
}

type Store struct {
	mu    sync.Mutex
	convs map[int]*Conversacion
	next  int
	pers  Persistencia
}

// NewStore crea el almacén. Si p no es nil, carga el estado previo y guarda tras cada cambio.
func NewStore(p Persistencia) (*Store, error) {
	s := &Store{convs: map[int]*Conversacion{}, next: 1, pers: p}
	if p != nil {
		var in instantanea
		if err := p.Cargar(&in); err != nil {
			return nil, err
		}
		for _, c := range in.Convs {
			s.convs[c.ID] = c
		}
		if in.Next > 0 {
			s.next = in.Next
		}
	}
	return s, nil
}

// guardar debe llamarse con s.mu tomado.
func (s *Store) guardar() error {
	if s.pers == nil {
		return nil
	}
	in := instantanea{Next: s.next}
	for _, c := range s.convs {
		in.Convs = append(in.Convs, c)
	}
	return s.pers.Guardar(in)
}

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
	if err := s.guardar(); err != nil {
		return nil, err
	}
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
	return s.guardar()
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
