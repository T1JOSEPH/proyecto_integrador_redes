// Package gui sirve el cliente web local y adapta sus solicitudes al cliente Go.
package gui

import (
	"conectapyme/internal/client"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed static/*
var archivos embed.FS

func Nueva(servidor, ca string) (http.Handler, error) {
	u, err := url.Parse(servidor)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("Revise SERVER_URL")
	}
	c, err := client.Nuevo(servidor, ca, strings.NewReader(""), io.Discard)
	if err != nil {
		return nil, err
	}
	web, _ := fs.Sub(archivos, "static")
	m := http.NewServeMux()
	m.Handle("GET /", http.FileServerFS(web))
	m.HandleFunc("GET /equipo", func(w http.ResponseWriter, r *http.Request) {
		ip := "sin ruta"
		conn, err := net.DialTimeout("udp", net.JoinHostPort(u.Hostname(), "80"), time.Second)
		if err == nil {
			ip = conn.LocalAddr().(*net.UDPAddr).IP.String()
			conn.Close()
		}
		json.NewEncoder(w).Encode(map[string]string{"cliente": ip, "servidor": u.Host})
	})
	atender := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var cuerpo any
		if r.Method != "GET" {
			var campos map[string]string
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&campos) != nil {
				http.Error(w, "Datos inválidos", 400)
				return
			}
			cuerpo = campos
		}
		var respuesta json.RawMessage
		sesion := c.ConSesion(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		err := sesion.EnviarSolicitud(r.Method, strings.TrimPrefix(r.URL.EscapedPath(), "/api"), cuerpo, &respuesta)
		if err != nil {
			var e *client.ErrorServidor
			if !errors.As(err, &e) {
				e = &client.ErrorServidor{Codigo: 502, Mensaje: "El servidor Go no responde. Comprueba la red y vuelve a intentar."}
			}
			w.WriteHeader(e.Codigo)
			json.NewEncoder(w).Encode(map[string]string{"error": e.Mensaje})
			return
		}
		w.Write(respuesta)
	}
	for _, ruta := range []string{"POST /login", "POST /logout", "GET /usuarios", "POST /usuarios", "PATCH /usuarios/{id}", "POST /usuarios/{id}/desactivar", "GET /conversaciones", "POST /conversaciones", "GET /conversaciones/{id}/mensajes", "POST /conversaciones/{id}/mensajes"} {
		metodo, path, _ := strings.Cut(ruta, " ")
		m.HandleFunc(metodo+" /api"+path, atender)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if !strings.HasPrefix(r.Host, "127.0.0.1:") && !strings.HasPrefix(r.Host, "localhost:") {
			http.Error(w, "Acceso local", 403)
			return
		}
		if r.Method != "GET" && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Origen inválido", 403)
			return
		}
		m.ServeHTTP(w, r)
	}), nil
}
