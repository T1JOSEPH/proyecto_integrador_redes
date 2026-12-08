// Package config lee la configuración desde variables de entorno y un archivo .env opcional.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

// CargarArchivo define las variables de un archivo CLAVE=valor. Las variables que ya
// existen en el entorno tienen prioridad. Si el archivo no existe no es un error.
func CargarArchivo(ruta string) error {
	f, err := os.Open(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		linea := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"`)
		if _, existe := os.LookupEnv(k); !existe && v != "" {
			if err := os.Setenv(k, v); err != nil {
				return err
			}
		}
	}
	return s.Err()
}

// Obligatoria devuelve el valor de una variable o un error si falta.
func Obligatoria(nombre string) (string, error) {
	if v := os.Getenv(nombre); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("falta la variable %s (revise .env.example)", nombre)
}

// Opcional devuelve el valor de una variable o el valor por defecto.
func Opcional(nombre, defecto string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	return defecto
}
