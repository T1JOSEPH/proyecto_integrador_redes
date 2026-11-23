// Punto de entrada del servidor Go de ConectaPyme.
package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"os"
	"strconv"

	"conectapyme/internal/auth"
	"conectapyme/internal/conversations"
	"conectapyme/internal/server"
	"conectapyme/internal/storage"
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

	// C-06: cliente hacia FastAPI (HTTPS si AUTH_CA_FILE está definido)
	var cli *auth.Cliente
	if ca := os.Getenv("AUTH_CA_FILE"); ca != "" {
		var err error
		if cli, err = auth.NewClienteTLS(env("AUTH_URL", "https://127.0.0.1:9000"), key, ca); err != nil {
			log.Fatal("AUTH_CA_FILE: ", err)
		}
	} else {
		cli = auth.NewCliente(env("AUTH_URL", "http://127.0.0.1:9000"), key)
	}

	// C-08: almacén cifrado (si MESSAGES_KEY está definido, los mensajes persisten cifrados con AES-256-GCM)
	op := server.Opciones{DirRespaldos: env("BACKUP_DIR", "respaldos")}
	var pers conversations.Persistencia
	if hex := os.Getenv("MESSAGES_KEY"); hex != "" {
		clave, err := storage.ClaveDesdeHex(hex)
		if err != nil {
			log.Fatal(err)
		}
		c, err := storage.NuevoCifrado(env("DATA_FILE", "datos/conversaciones.enc"), clave)
		if err != nil {
			log.Fatal(err)
		}
		op.Cifrado, pers = c, c
	} else {
		log.Println("AVISO: MESSAGES_KEY no definido; los mensajes solo viven en memoria")
	}
	if n, err := strconv.Atoi(env("RATE_LIMIT_PER_MIN", "0")); err == nil {
		op.LimitePorMin = n
	}

	store, err := conversations.NewStore(pers)
	if err != nil {
		log.Fatal("No se pudo cargar el almacén: ", err)
	}
	srv := &http.Server{
		Addr:      env("LISTEN_ADDR", ":8080"),
		Handler:   server.New(cli, store, op),
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	if cert, k := os.Getenv("TLS_CERT"), os.Getenv("TLS_KEY"); cert != "" && k != "" {
		log.Println("Servidor ConectaPyme (HTTPS) en", srv.Addr)
		log.Fatal(srv.ListenAndServeTLS(cert, k))
	}
	log.Println("AVISO: sin TLS_CERT/TLS_KEY el servidor usa HTTP (solo desarrollo)")
	log.Println("Servidor ConectaPyme (HTTP) en", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
