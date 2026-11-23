// Package auth se comunica con el servicio FastAPI y aplica C-04 (validación de
// sesión) y C-02 (control de permisos por rol) antes de cada operación privada.
package auth

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Sesion struct {
	Usuario string `json:"usuario"`
	Rol     string `json:"rol"`
}

type Cliente struct {
	URL        string
	ServiceKey string // secreto: solo desde variables de entorno
	http       *http.Client
}

func NewCliente(url, serviceKey string) *Cliente {
	return &Cliente{URL: url, ServiceKey: serviceKey, http: &http.Client{Timeout: 3 * time.Second}}
}

// NewClienteTLS comunica con FastAPI por HTTPS confiando únicamente en la CA indicada (C-06).
// La verificación del certificado nunca se desactiva.
func NewClienteTLS(url, serviceKey, caFile string) (*Cliente, error) {
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, errors.New("AUTH_CA_FILE no contiene un certificado válido")
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	return &Cliente{URL: url, ServiceKey: serviceKey, http: &http.Client{Timeout: 3 * time.Second, Transport: tr}}, nil
}

// Llamar reenvía una petición a FastAPI. svc=true añade la clave de servicio.
func (c *Cliente) Llamar(ctx context.Context, metodo, ruta string, cuerpo []byte, bearer string, svc bool) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, metodo, c.URL+ruta, bytes.NewReader(cuerpo))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", bearer)
	}
	if svc {
		req.Header.Set("X-Service-Key", c.ServiceKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, nil
}

// Requerir valida la sesión y el rol. Si el servicio no responde, falla cerrado (503).
func (c *Cliente) Requerir(roles []string, h func(http.ResponseWriter, *http.Request, Sesion)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code, b, err := c.Llamar(r.Context(), "GET", "/validate", nil, r.Header.Get("Authorization"), false)
		if err != nil {
			log.Printf("EVENTO sin_servicio_auth %s %s", r.Method, r.URL.Path)
			Error(w, 503, "Servicio de autenticación no disponible")
			return
		}
		if code != http.StatusOK {
			log.Printf("EVENTO acceso_denegado_sin_sesion %s %s", r.Method, r.URL.Path)
			Error(w, 401, "Debe iniciar sesión")
			return
		}
		var s Sesion
		json.Unmarshal(b, &s)
		for _, ro := range roles {
			if ro == s.Rol {
				h(w, r, s)
				return
			}
		}
		log.Printf("EVENTO acceso_denegado_rol usuario=%s rol=%s %s %s", s.Usuario, s.Rol, r.Method, r.URL.Path)
		Error(w, 403, "No tiene permisos para realizar esta operación")
	}
}

func JSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, code int, msg string) {
	JSON(w, code, map[string]string{"error": msg})
}
