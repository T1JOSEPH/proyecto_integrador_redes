package conversations

import (
	"testing"

	"conectapyme/internal/messages"
)

func TestSoloParticipantesAccedenC05(t *testing.T) {
	s, _ := NewStore(nil)
	c, err := s.Crear("ana", "luis")
	if err != nil {
		t.Fatal(err)
	}
	m, _ := messages.Nuevo("ana", "hola")
	if err := s.Enviar(c.ID, "ana", m); err != nil {
		t.Fatalf("participante debe poder enviar: %v", err)
	}
	if _, err := s.Mensajes(c.ID, "luis"); err != nil {
		t.Fatalf("participante debe poder leer: %v", err)
	}
	if _, err := s.Mensajes(c.ID, "intruso"); err != ErrNoParticipante {
		t.Fatalf("un ajeno debe ser rechazado, obtuvo %v", err)
	}
	if err := s.Enviar(c.ID, "intruso", m); err != ErrNoParticipante {
		t.Fatalf("un ajeno no debe escribir, obtuvo %v", err)
	}
}

func TestDestinatarioInvalido(t *testing.T) {
	s, _ := NewStore(nil)
	if _, err := s.Crear("ana", "ana"); err != ErrDestinatario {
		t.Fatal("no debe permitir conversación consigo mismo")
	}
	if _, err := s.Crear("ana", ""); err != ErrDestinatario {
		t.Fatal("no debe permitir destinatario vacío")
	}
}
