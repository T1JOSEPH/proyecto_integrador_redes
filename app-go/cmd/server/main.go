// Punto de entrada del servidor Go de ConectaPyme.
package main

import (
	"log"
	"strconv"

	"conectapyme/internal/auth"
	"conectapyme/internal/config"
	"conectapyme/internal/conversations"
	"conectapyme/internal/server"
	"conectapyme/internal/storage"
	"conectapyme/internal/users"
)

func obligatoria(nombre string) string {
	v, err := config.Obligatoria(nombre)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	if err := config.CargarArchivo(config.Opcional("ENV_FILE", "../.env")); err != nil {
		log.Fatal("No se pudo leer el archivo de configuración: ", err)
	}
	claveServicio := obligatoria("AUTH_SERVICE_KEY")
	servicio, err := auth.NuevoServicio(obligatoria("AUTH_URL"), claveServicio, config.Opcional("AUTH_CA_FILE", ""))
	if err != nil {
		log.Fatal("AUTH_CA_FILE: ", err)
	}
	clave, err := storage.ClaveDesdeHex(obligatoria("MESSAGES_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	cifrado, err := storage.NuevoCifrado(config.Opcional("DATA_FILE", "datos/conectapyme.enc"), clave)
	if err != nil {
		log.Fatal(err)
	}
	almacen, err := storage.Abrir(cifrado)
	if err != nil {
		log.Fatal("No se pudo cargar el almacén: ", err)
	}
	limite, err := strconv.Atoi(config.Opcional("RATE_LIMIT_PER_MIN", "0"))
	if err != nil {
		log.Fatal("RATE_LIMIT_PER_MIN debe ser un número")
	}

	gestorUsuarios := users.NuevoGestorUsuarios(almacen.Usuarios(), servicio)
	srv := server.Nuevo(server.Opciones{
		Direccion:      obligatoria("LISTEN_ADDR"),
		CertTLS:        config.Opcional("TLS_CERT", ""),
		ClaveTLS:       config.Opcional("TLS_KEY", ""),
		Auth:           servicio,
		Usuarios:       gestorUsuarios,
		Conversaciones: conversations.NuevoGestorConversaciones(almacen.Conversaciones(), almacen.Mensajes(), gestorUsuarios),
		Respaldos:      almacen,
		DirRespaldos:   config.Opcional("BACKUP_DIR", "respaldos"),
		LimitePorMin:   limite,
	})
	log.Fatal(srv.IniciarServidor())
}
