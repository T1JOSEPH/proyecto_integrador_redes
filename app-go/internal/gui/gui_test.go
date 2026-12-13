package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInterfaz(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/usuarios" || r.Header.Get("Authorization") != "Bearer prueba" {
			t.Error("ruta o sesión incorrecta")
		}
		w.WriteHeader(401)
		w.Write([]byte(`{"error":"Sesión vencida"}`))
	}))
	defer srv.Close()
	h, err := Nueva(srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		metodo, ruta string
		codigo       int
	}{{"GET", "/", 200}, {"GET", "/api/usuarios", 401}, {"POST", "/api/logout", 403}, {"GET", "/app.js", 200}} {
		req := httptest.NewRequest(tc.metodo, "http://127.0.0.1:8090"+tc.ruta, nil)
		req.Header.Set("Authorization", "Bearer prueba")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.codigo || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d", tc.ruta, w.Code)
		}
		if tc.codigo == 401 && !strings.Contains(w.Body.String(), "vencida") {
			t.Error("error no transmitido")
		}
	}
}
