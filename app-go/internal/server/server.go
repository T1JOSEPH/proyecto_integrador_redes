// Package server registra las rutas HTTP y aplica la matriz de permisos 4.4 de la Fase 2.
package server

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"

	"conectapyme/internal/auth"
	"conectapyme/internal/conversations"
	"conectapyme/internal/messages"
)

var (
	ambos = []string{"empleado", "administrador"}
	emp   = []string{"empleado"}
	adm   = []string{"administrador"}
)

const maxBody = 4096 // límite de tamaño por solicitud

func New(a *auth.Cliente, store *conversations.Store) http.Handler {
	mux := http.NewServeMux()
	reenviar := func(w http.ResponseWriter, code int, b []byte) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		w.Write(b)
	}
	leer := func(w http.ResponseWriter, r *http.Request) []byte {
		b, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		return b
	}

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		code, b, err := a.Llamar(r.Context(), "POST", "/login", leer(w, r), "", false)
		if err != nil {
			auth.Error(w, 503, "Servicio de autenticación no disponible")
			return
		}
		log.Printf("EVENTO login status=%d origen=%s", code, r.RemoteAddr)
		reenviar(w, code, b)
	})
	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		a.Llamar(r.Context(), "POST", "/logout", nil, r.Header.Get("Authorization"), false)
		auth.JSON(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /usuarios", a.Requerir(ambos, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		code, b, _ := a.Llamar(r.Context(), "GET", "/usuarios", nil, "", true)
		reenviar(w, code, b)
	}))
	mux.HandleFunc("POST /usuarios", a.Requerir(adm, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		code, b, _ := a.Llamar(r.Context(), "POST", "/usuarios", leer(w, r), "", true)
		log.Printf("EVENTO registrar_usuario por=%s status=%d", s.Usuario, code)
		reenviar(w, code, b)
	}))
	mux.HandleFunc("POST /usuarios/{u}/desactivar", a.Requerir(adm, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		code, b, _ := a.Llamar(r.Context(), "POST", "/usuarios/"+r.PathValue("u")+"/desactivar", nil, "", true)
		log.Printf("EVENTO desactivar_usuario por=%s objetivo=%s status=%d", s.Usuario, r.PathValue("u"), code)
		reenviar(w, code, b)
	}))

	mux.HandleFunc("POST /conversaciones", a.Requerir(emp, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		var in struct{ Con string }
		json.Unmarshal(leer(w, r), &in)
		c, err := store.Crear(s.Usuario, in.Con)
		if err != nil {
			auth.Error(w, 422, "Destinatario inválido")
			return
		}
		auth.JSON(w, 201, map[string]any{"id": c.ID, "participantes": c.Participantes})
	}))
	mux.HandleFunc("POST /conversaciones/{id}/mensajes", a.Requerir(emp, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		var in struct{ Contenido string }
		json.Unmarshal(leer(w, r), &in)
		m, err := messages.Nuevo(s.Usuario, in.Contenido)
		if err != nil {
			auth.Error(w, 422, "El mensaje no puede estar vacío")
			return
		}
		id, _ := strconv.Atoi(r.PathValue("id"))
		if err := store.Enviar(id, s.Usuario, m); err != nil {
			log.Printf("EVENTO acceso_denegado_conversacion usuario=%s id=%d", s.Usuario, id)
			auth.Error(w, 403, "No tiene acceso a esta conversación")
			return
		}
		auth.JSON(w, 201, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("GET /conversaciones/{id}/mensajes", a.Requerir(emp, func(w http.ResponseWriter, r *http.Request, s auth.Sesion) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		ms, err := store.Mensajes(id, s.Usuario)
		if err != nil {
			log.Printf("EVENTO acceso_denegado_conversacion usuario=%s id=%d", s.Usuario, id)
			auth.Error(w, 403, "No tiene acceso a esta conversación")
			return
		}
		auth.JSON(w, 200, ms)
	}))
	return mux
}
