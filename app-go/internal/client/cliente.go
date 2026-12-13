// Package client es la aplicación de consola que usan empleados y administradores.
package client

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

// Cliente se comunica con el servidor y muestra los menús. El token solo vive en memoria.
type Cliente struct {
	servidorURL string
	token       string
	usuario     string
	rol         string
	http        *http.Client
	entrada     *bufio.Reader
	salida      io.Writer
}

// ErrorServidor es una respuesta de rechazo del servidor.
type ErrorServidor struct {
	Codigo  int
	Mensaje string
}

func (e *ErrorServidor) Error() string { return e.Mensaje }

// Nuevo prepara el cliente. caFile permite confiar en el certificado del servidor.
func Nuevo(servidorURL, caFile string, entrada io.Reader, salida io.Writer) (*Cliente, error) {
	c := &Cliente{
		servidorURL: strings.TrimRight(servidorURL, "/"),
		http:        &http.Client{Timeout: 10 * time.Second},
		entrada:     bufio.NewReader(entrada),
		salida:      salida,
	}
	if caFile != "" {
		pem, err := os.ReadFile(caFile)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("SERVER_CA_FILE no contiene un certificado válido")
		}
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
		c.http.Transport = t
	}
	return c, nil
}

// ConectarServidor comprueba que el servidor responda (RF-SW-01).
func (c *Cliente) ConectarServidor() error {
	return c.EnviarSolicitud("GET", "/salud", nil, nil)
}

// EnviarSolicitud envía una petición y decodifica la respuesta en destino.
func (c *Cliente) EnviarSolicitud(metodo, ruta string, cuerpo, destino any) error {
	var lector io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return err
		}
		lector = bytes.NewReader(b)
	}
	req, err := http.NewRequest(metodo, c.servidorURL+ruta, lector)
	if err != nil {
		return fmt.Errorf("dirección del servidor no válida: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("no se pudo conectar con el servidor (%w)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var r struct{ Error string }
		if json.NewDecoder(resp.Body).Decode(&r) != nil || r.Error == "" {
			r.Error = "el servidor respondió " + resp.Status
		}
		return &ErrorServidor{Codigo: resp.StatusCode, Mensaje: r.Error}
	}
	if destino == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(destino); err != nil {
		return fmt.Errorf("respuesta no válida del servidor: %w", err)
	}
	return nil
}

// MostrarRespuesta escribe un texto en pantalla sin caracteres de control.
func (c *Cliente) MostrarRespuesta(texto string) error {
	limpio := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, texto)
	_, err := fmt.Fprintln(c.salida, limpio)
	return err
}

// CerrarCliente cierra la sesión. El token local se borra aunque el servidor no responda.
func (c *Cliente) CerrarCliente() error {
	if c.token == "" {
		return nil
	}
	err := c.EnviarSolicitud("POST", "/logout", nil, nil)
	c.olvidarSesion()
	if err != nil {
		return fmt.Errorf("no se pudo confirmar el cierre en el servidor: %w", err)
	}
	return nil
}

func (c *Cliente) olvidarSesion() { c.token, c.usuario, c.rol = "", "", "" }

func (c *Cliente) preguntar(etiqueta string) (string, error) {
	fmt.Fprint(c.salida, etiqueta)
	linea, err := c.entrada.ReadString('\n')
	if err != nil && (linea == "" || !errors.Is(err, io.EOF)) {
		return "", err
	}
	return strings.TrimSpace(linea), nil
}

// preguntarClave oculta la contraseña mientras se escribe, si la entrada es una terminal.
func (c *Cliente) preguntarClave(etiqueta string) (string, error) {
	restaurar := ocultarEco()
	if restaurar == nil {
		return c.preguntar(etiqueta)
	}
	defer func() {
		restaurar()
		fmt.Fprintln(c.salida)
	}()
	return c.preguntar(etiqueta)
}

// ConSesion comparte el transporte, pero aísla las credenciales de cada petición.
func (c Cliente) ConSesion(token string) *Cliente {
	c.token = token
	return &c
}
