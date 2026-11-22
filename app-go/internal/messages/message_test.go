package messages

import "testing"

func TestMensajeVacioRechazado(t *testing.T) {
	if _, err := Nuevo("ana", "   "); err != ErrVacio {
		t.Fatal("un mensaje vacío debe rechazarse")
	}
	if m, err := Nuevo("ana", "hola"); err != nil || m.De != "ana" {
		t.Fatal("un mensaje válido debe aceptarse")
	}
}
