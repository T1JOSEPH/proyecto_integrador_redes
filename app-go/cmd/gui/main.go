package main

import (
	"conectapyme/internal/config"
	"conectapyme/internal/gui"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := config.CargarArchivo(config.Opcional("ENV_FILE", "../.env")); err != nil {
		log.Fatal(err)
	}
	url, err := config.Obligatoria("SERVER_URL")
	if err != nil {
		log.Fatal(err)
	}
	h, err := gui.Nueva(url, config.Opcional("SERVER_CA_FILE", ""))
	if err != nil {
		log.Fatal(err)
	}
	addr := "127.0.0.1:" + config.Opcional("GUI_PORT", "8090")
	log.Print("ConectaPyme • http://" + addr)
	s := http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(s.ListenAndServe())
}
