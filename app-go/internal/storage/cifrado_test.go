package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func clave(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestCifradoNoGuardaTextoPlanoYRecupera(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "datos.enc")
	c, _ := NuevoCifrado(ruta, clave(1))
	if err := c.Guardar(map[string]string{"mensaje": "contenido-secreto-123"}); err != nil {
		t.Fatal(err)
	}
	crudo, _ := os.ReadFile(ruta)
	if bytes.Contains(crudo, []byte("contenido-secreto-123")) {
		t.Fatal("el archivo contiene texto plano")
	}
	var out map[string]string
	if err := c.Cargar(&out); err != nil || out["mensaje"] != "contenido-secreto-123" {
		t.Fatalf("no recuperó los datos: %v %v", err, out)
	}
	if info, _ := os.Stat(ruta); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos inesperados: %v", info.Mode().Perm())
	}
}

func TestClaveIncorrectaFalla(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "datos.enc")
	c, _ := NuevoCifrado(ruta, clave(1))
	c.Guardar(map[string]string{"a": "b"})
	otra, _ := NuevoCifrado(ruta, clave(2))
	var out map[string]string
	if err := otra.Cargar(&out); err == nil || !strings.Contains(err.Error(), "descifrar") {
		t.Fatalf("debía fallar con otra clave, obtuvo %v", err)
	}
}

func TestRespaldoCifradoYRestringido(t *testing.T) {
	dir := t.TempDir()
	c, _ := NuevoCifrado(filepath.Join(dir, "datos.enc"), clave(3))
	c.Guardar(map[string]string{"x": "dato-privado-777"})
	nombre, err := c.Respaldar(filepath.Join(dir, "resp"))
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "resp", nombre)
	crudo, _ := os.ReadFile(ruta)
	if bytes.Contains(crudo, []byte("dato-privado-777")) {
		t.Fatal("el respaldo contiene texto plano")
	}
	if i, _ := os.Stat(ruta); runtime.GOOS != "windows" && i.Mode().Perm() != 0o600 {
		t.Fatal("el respaldo debe tener permisos 0600")
	}
	r, _ := NuevoCifrado(ruta, clave(3))
	var out map[string]string
	if err := r.Cargar(&out); err != nil || out["x"] != "dato-privado-777" {
		t.Fatal("el respaldo no se puede restaurar")
	}
}
