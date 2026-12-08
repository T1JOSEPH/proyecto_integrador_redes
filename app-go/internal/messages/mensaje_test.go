package messages

import (
	"strings"
	"testing"
)

func TestValidarContenido(t *testing.T) {
	for _, malo := range []string{"", "   ", strings.Repeat("a", MaxCaracteres+1), "hola\x1b[2J"} {
		if (Mensaje{Contenido: malo}).ValidarContenido() == nil {
			t.Errorf("debía rechazar %q", malo)
		}
	}
	if err := (Mensaje{Contenido: "¿Reunión mañana?"}).ValidarContenido(); err != nil {
		t.Error(err)
	}
}
