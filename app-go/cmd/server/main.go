// Punto de entrada del servidor Go de ConectaPyme.
package main

import (
	"log"
	"net/http"
	"os"

	"conectapyme/internal/auth"
	"conectapyme/internal/conversations"
	"conectapyme/internal/server"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	key := os.Getenv("AUTH_SERVICE_KEY")
	if key == "" {
		log.Fatal("Falta AUTH_SERVICE_KEY: el servidor no inicia sin secretos")
	}
	cli := auth.NewCliente(env("AUTH_URL", "http://127.0.0.1:9000"), key)
	addr := env("LISTEN_ADDR", ":8080")
	log.Println("Servidor ConectaPyme en", addr)
	log.Fatal(http.ListenAndServe(addr, server.New(cli, conversations.NewStore())))
}
