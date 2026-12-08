// Package storage guarda los datos de ConectaPyme cifrados en reposo con AES-256-GCM
// (control C-08 y requisito RNF-07 de persistencia). El cifrado es reversible a propósito:
// el sistema debe poder leer los mensajes para mostrarlos a sus participantes.
package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Cifrado struct {
	Ruta string
	aead cipher.AEAD
}

// ClaveDesdeHex convierte una clave hexadecimal de 64 caracteres (32 bytes).
func ClaveDesdeHex(s string) ([]byte, error) {
	k, err := hex.DecodeString(s)
	if err != nil || len(k) != 32 {
		return nil, errors.New("MESSAGES_KEY debe ser una clave hexadecimal de 64 caracteres (32 bytes)")
	}
	return k, nil
}

func NuevoCifrado(ruta string, clave []byte) (*Cifrado, error) {
	b, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &Cifrado{Ruta: ruta, aead: g}, nil
}

// Guardar serializa v, lo cifra con un nonce aleatorio y lo escribe de forma atómica con permisos 0600.
func (c *Cifrado) Guardar(v any) error {
	plano, err := json.Marshal(v)
	if err != nil {
		return err
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	datos := c.aead.Seal(nonce, nonce, plano, nil) // nonce || texto cifrado || etiqueta
	if err := os.MkdirAll(filepath.Dir(c.Ruta), 0o700); err != nil {
		return err
	}
	tmp := c.Ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.Ruta)
}

// Cargar descifra el archivo en v. Si no existe todavía, no hace nada.
// Con una clave incorrecta o un archivo alterado devuelve error (GCM autentica el contenido).
func (c *Cifrado) Cargar(v any) error {
	datos, err := os.ReadFile(c.Ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	n := c.aead.NonceSize()
	if len(datos) < n {
		return errors.New("archivo de datos dañado")
	}
	plano, err := c.aead.Open(nil, datos[:n], datos[n:], nil)
	if err != nil {
		return errors.New("no se pudo descifrar: clave incorrecta o archivo alterado")
	}
	return json.Unmarshal(plano, v)
}

// Respaldar copia el archivo cifrado a dir (permisos 0700) como respaldo-<fecha>.enc con permisos 0600.
// La copia sigue cifrada: nunca se escribe texto plano en los respaldos.
func (c *Cifrado) Respaldar(dir string) (string, error) {
	datos, err := os.ReadFile(c.Ruta)
	if err != nil {
		return "", fmt.Errorf("no hay datos para respaldar: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	nombre := "respaldo-" + time.Now().Format("20060102-150405.000") + ".enc"
	if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o600); err != nil {
		return "", err
	}
	return nombre, nil
}
