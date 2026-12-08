// Punto de entrada del cliente de consola de ConectaPyme.
package main

import (
	"log"
	"os"

	"conectapyme/internal/client"
	"conectapyme/internal/config"
)

func main() {
	log.SetFlags(0)
	if err := config.CargarArchivo(config.Opcional("ENV_FILE", "../.env")); err != nil {
		log.Fatal("No se pudo leer el archivo de configuración: ", err)
	}
	url, err := config.Obligatoria("SERVER_URL")
	if err != nil {
		log.Fatal(err)
	}
	c, err := client.Nuevo(url, config.Opcional("SERVER_CA_FILE", ""), os.Stdin, os.Stdout)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.ConectarServidor(); err != nil {
		log.Fatal(err)
	}
	if err := c.Ejecutar(); err != nil {
		log.Fatal(err)
	}
}
