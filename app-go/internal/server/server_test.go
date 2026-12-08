package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"conectapyme/internal/auth"
	"conectapyme/internal/conversations"
	"conectapyme/internal/storage"
	"conectapyme/internal/users"
)

// fastapiFalso imita las respuestas de FastAPI para probar Go sin Python.
func fastapiFalso() *httptest.Server {
	roles := map[string]string{"admin": "administrador", "ana": "empleado", "luis": "empleado", "eva": "empleado"}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch r.Method + " " + r.URL.Path {
		case "POST /login":
			var in struct{ Usuario, Password string }
			json.NewDecoder(r.Body).Decode(&in)
			if roles[in.Usuario] == "" || in.Password != "correcta1" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"token": "t-" + in.Usuario, "rol": roles[in.Usuario], "expira_en": 60})
		case "GET /validate":
			u := strings.TrimPrefix(t, "t-")
			if roles[u] == "" {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"usuario": u, "rol": roles[u]})
		case "GET /usuarios":
			var l []map[string]any
			for u, rol := range roles {
				l = append(l, map[string]any{"usuario": u, "rol": rol, "activo": 1})
			}
			json.NewEncoder(w).Encode(l)
		default:
			w.WriteHeader(200)
		}
	}))
}

// TestCasosDeAutenticacion recorre los cinco casos del diagrama de secuencia y el acceso ajeno.
func TestCasosDeAutenticacion(t *testing.T) {
	falso := fastapiFalso()
	defer falso.Close()
	servicio, err := auth.NuevoServicio(falso.URL, "clave", "")
	if err != nil {
		t.Fatal(err)
	}
	cif, _ := storage.NuevoCifrado(filepath.Join(t.TempDir(), "d.enc"), make([]byte, 32))
	alm, err := storage.Abrir(cif)
	if err != nil {
		t.Fatal(err)
	}
	g := users.NuevoGestorUsuarios(alm.Usuarios(), servicio)
	s := httptest.NewServer(Nuevo(Opciones{Auth: servicio, Usuarios: g, Respaldos: alm,
		Conversaciones: conversations.NuevoGestorConversaciones(alm.Conversaciones(), alm.Mensajes(), g)}))
	defer s.Close()

	pedir := func(nombre, metodo, ruta, tok, cuerpo string, esperado int) {
		t.Helper()
		req, _ := http.NewRequest(metodo, s.URL+ruta, strings.NewReader(cuerpo))
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != esperado {
			t.Errorf("%s: esperado %d, obtenido %d %s", nombre, esperado, resp.StatusCode, b)
		}
	}
	pedir("1 login correcto", "POST", "/login", "", `{"usuario":"ana","password":"correcta1"}`, 200)
	pedir("2 contraseña incorrecta", "POST", "/login", "", `{"usuario":"ana","password":"mala"}`, 401)
	pedir("campos vacíos", "POST", "/login", "", `{}`, 422)
	pedir("JSON inválido", "POST", "/login", "", `{`, 400)
	pedir("4 sesión válida", "GET", "/conversaciones", "t-ana", "", 200)
	pedir("5 sesión vencida", "GET", "/conversaciones", "t-vencido", "", 401)
	pedir("sin sesión", "GET", "/usuarios", "", "", 401)
	pedir("rol sin permiso", "POST", "/usuarios", "t-ana", `{}`, 403)
	pedir("destinatario inexistente", "POST", "/conversaciones", "t-ana", `{"con":"nadie"}`, 404)
	pedir("consigo mismo", "POST", "/conversaciones", "t-ana", `{"con":"ana"}`, 422)
	pedir("crear", "POST", "/conversaciones", "t-ana", `{"con":"luis"}`, 201)
	pedir("abrir la existente", "POST", "/conversaciones", "t-luis", `{"con":"ana"}`, 200)
	pedir("enviar", "POST", "/conversaciones/1/mensajes", "t-ana", `{"contenido":"hola"}`, 201)
	pedir("mensaje vacío", "POST", "/conversaciones/1/mensajes", "t-ana", `{"contenido":" "}`, 422)
	pedir("recibir", "GET", "/conversaciones/1/mensajes", "t-luis", "", 200)
	pedir("conversación ajena", "GET", "/conversaciones/1/mensajes", "t-eva", "", 403)
	pedir("registro incompleto", "POST", "/usuarios", "t-admin", `{"usuario":"nuevo"}`, 422)

	falso.Close()
	pedir("3 FastAPI no responde", "POST", "/login", "", `{"usuario":"ana","password":"correcta1"}`, 503)
	pedir("operación sin FastAPI", "GET", "/conversaciones", "t-ana", "", 503)
}
