package client

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"

	"conectapyme/internal/conversations"
	"conectapyme/internal/messages"
	"conectapyme/internal/users"
)

type opcion struct {
	texto  string
	accion func() error
}

// Ejecutar muestra el inicio de sesión y los menús hasta que el usuario salga.
func (c *Cliente) Ejecutar() error {
	for {
		var err error
		if c.token == "" {
			err = c.iniciarSesion()
		} else {
			err = c.menu()
		}
		switch {
		case err == nil:
		case errors.Is(err, errSalir), errors.Is(err, io.EOF):
			if err := c.CerrarCliente(); err != nil {
				return err
			}
			return c.MostrarRespuesta("Hasta pronto.")
		default:
			// Ningún error cierra el cliente: se informa y se continúa.
			var es *ErrorServidor
			if errors.As(err, &es) && es.Codigo == 401 && c.token != "" {
				c.olvidarSesion()
			}
			if werr := c.MostrarRespuesta("Error: " + err.Error()); werr != nil {
				return werr
			}
		}
	}
}

var errSalir = errors.New("salir")

func (c *Cliente) iniciarSesion() error {
	if err := c.MostrarRespuesta("\n=== ConectaPyme · Inicio de sesión ===\n(deje el usuario en \"salir\" para terminar)"); err != nil {
		return err
	}
	usuario, err := c.preguntar("Usuario: ")
	if err != nil {
		return err
	}
	if strings.EqualFold(usuario, "salir") {
		return errSalir
	}
	password, err := c.preguntarClave("Contraseña: ")
	if err != nil {
		return err
	}
	if usuario == "" || password == "" {
		return c.MostrarRespuesta("Debe completar todos los campos obligatorios.")
	}
	var s struct{ Token, UsuarioID, Rol string }
	if err := c.EnviarSolicitud("POST", "/login", map[string]string{"usuario": usuario, "password": password}, &s); err != nil {
		return err
	}
	c.token, c.usuario, c.rol = s.Token, s.UsuarioID, s.Rol
	return nil
}

func (c *Cliente) menu() error {
	opciones := []opcion{
		{"Consultar usuarios", c.consultarUsuarios},
		{"Crear conversación", c.crearConversacion},
		{"Enviar mensaje", c.enviarMensaje},
		{"Recibir mensajes", c.recibirMensajes},
		{"Consultar conversaciones", c.consultarConversaciones},
	}
	if c.rol == users.RolAdministrador {
		opciones = []opcion{
			{"Consultar usuarios", c.consultarUsuarios},
			{"Registrar usuario", c.registrarUsuario},
			{"Modificar usuario", c.modificarUsuario},
			{"Desactivar usuario", c.desactivarUsuario},
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== ConectaPyme · %s (%s) ===", c.usuario, c.rol)
	for i, o := range opciones {
		fmt.Fprintf(&b, "\n[%d] %s", i+1, o.texto)
	}
	fmt.Fprintf(&b, "\n[%d] Cerrar sesión", len(opciones)+1)
	if err := c.MostrarRespuesta(b.String()); err != nil {
		return err
	}
	elegida, err := c.preguntar("Seleccione una opción: ")
	if err != nil {
		return err
	}
	for i, o := range opciones {
		if elegida == fmt.Sprint(i+1) {
			return o.accion()
		}
	}
	if elegida == fmt.Sprint(len(opciones)+1) {
		if err := c.CerrarCliente(); err != nil {
			return err
		}
		return c.MostrarRespuesta("Sesión cerrada.")
	}
	return c.MostrarRespuesta("Opción no válida.")
}

func (c *Cliente) consultarUsuarios() error {
	var lista []users.Usuario
	if err := c.EnviarSolicitud("GET", "/usuarios", nil, &lista); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d usuario(s):", len(lista))
	for _, u := range lista {
		estado := "activo"
		if !u.Activo {
			estado = "desactivado"
		}
		fmt.Fprintf(&b, "\n  %-14s %-24s %-14s %s  %s", u.ID, u.Nombre, u.Rol, estado, u.Correo)
	}
	return c.MostrarRespuesta(b.String())
}

func (c *Cliente) crearConversacion() error {
	if err := c.consultarUsuarios(); err != nil {
		return err
	}
	con, err := c.preguntar("Usuario con quien desea conversar: ")
	if err != nil {
		return err
	}
	var conv conversations.Conversacion
	if err := c.EnviarSolicitud("POST", "/conversaciones", map[string]string{"con": con}, &conv); err != nil {
		return err
	}
	return c.MostrarRespuesta("Conversación lista. Número: " + conv.ID)
}

func (c *Cliente) consultarConversaciones() error {
	var lista []conversations.Conversacion
	if err := c.EnviarSolicitud("GET", "/conversaciones", nil, &lista); err != nil {
		return err
	}
	if len(lista) == 0 {
		return c.MostrarRespuesta("No tiene conversaciones todavía.")
	}
	var b strings.Builder
	b.WriteString("Sus conversaciones:")
	for _, conv := range lista {
		for _, p := range conv.Participantes {
			if p != c.usuario {
				fmt.Fprintf(&b, "\n  [%s] con %s (desde %s)", conv.ID, p, conv.FechaCreacion.Local().Format("02/01/2006"))
			}
		}
	}
	return c.MostrarRespuesta(b.String())
}

func (c *Cliente) elegirConversacion() (string, error) {
	if err := c.consultarConversaciones(); err != nil {
		return "", err
	}
	id, err := c.preguntar("Número de conversación: ")
	if err != nil {
		return "", err
	}
	return url.PathEscape(id), nil
}

func (c *Cliente) enviarMensaje() error {
	id, err := c.elegirConversacion()
	if err != nil {
		return err
	}
	if id == "" {
		return c.MostrarRespuesta("Debe indicar el número de conversación.")
	}
	texto, err := c.preguntar("Escriba su mensaje: ")
	if err != nil {
		return err
	}
	if err := c.EnviarSolicitud("POST", "/conversaciones/"+id+"/mensajes", map[string]string{"contenido": texto}, nil); err != nil {
		return err
	}
	return c.MostrarRespuesta("Mensaje enviado.")
}

func (c *Cliente) recibirMensajes() error {
	id, err := c.elegirConversacion()
	if err != nil {
		return err
	}
	if id == "" {
		return c.MostrarRespuesta("Debe indicar el número de conversación.")
	}
	var lista []messages.Mensaje
	if err := c.EnviarSolicitud("GET", "/conversaciones/"+id+"/mensajes", nil, &lista); err != nil {
		return err
	}
	if len(lista) == 0 {
		return c.MostrarRespuesta("La conversación no tiene mensajes.")
	}
	for _, m := range lista {
		linea := fmt.Sprintf("[%s] %s: %s", m.Fecha.Local().Format("02/01 15:04"), m.EmisorID, m.Contenido)
		if err := c.MostrarRespuesta(linea); err != nil {
			return err
		}
	}
	return nil
}

// pedir lee varios campos en orden.
func (c *Cliente) pedir(campos map[string]string, orden []string, etiquetas map[string]string) error {
	for _, k := range orden {
		var v string
		var err error
		if k == "password" {
			v, err = c.preguntarClave(etiquetas[k])
		} else {
			v, err = c.preguntar(etiquetas[k])
		}
		if err != nil {
			return err
		}
		campos[k] = v
	}
	return nil
}

func (c *Cliente) registrarUsuario() error {
	campos := map[string]string{}
	err := c.pedir(campos, []string{"usuario", "nombre", "correo", "rol", "password"}, map[string]string{
		"usuario": "Nombre de usuario: ", "nombre": "Nombre completo: ", "correo": "Correo: ",
		"rol": "Rol (empleado/administrador): ", "password": "Contraseña inicial: ",
	})
	if err != nil {
		return err
	}
	if err := c.EnviarSolicitud("POST", "/usuarios", campos, nil); err != nil {
		return err
	}
	return c.MostrarRespuesta("Usuario registrado.")
}

func (c *Cliente) modificarUsuario() error {
	if err := c.consultarUsuarios(); err != nil {
		return err
	}
	id, err := c.preguntar("Usuario a modificar: ")
	if err != nil {
		return err
	}
	if id == "" {
		return c.MostrarRespuesta("Debe indicar el usuario.")
	}
	campos := map[string]string{}
	err = c.pedir(campos, []string{"nombre", "correo", "rol", "password"}, map[string]string{
		"nombre": "Nuevo nombre (Enter para no cambiar): ", "correo": "Nuevo correo (Enter para no cambiar): ",
		"rol": "Nuevo rol (Enter para no cambiar): ", "password": "Nueva contraseña (Enter para no cambiar): ",
	})
	if err != nil {
		return err
	}
	for k, v := range campos {
		if v == "" {
			delete(campos, k)
		}
	}
	if err := c.EnviarSolicitud("PATCH", "/usuarios/"+url.PathEscape(id), campos, nil); err != nil {
		return err
	}
	return c.MostrarRespuesta("Datos actualizados.")
}

func (c *Cliente) desactivarUsuario() error {
	if err := c.consultarUsuarios(); err != nil {
		return err
	}
	id, err := c.preguntar("Usuario a desactivar: ")
	if err != nil {
		return err
	}
	if id == "" {
		return c.MostrarRespuesta("Debe indicar el usuario.")
	}
	ok, err := c.preguntar("¿Confirma la desactivación de " + id + "? (s/n): ")
	if err != nil {
		return err
	}
	if !strings.EqualFold(ok, "s") {
		return c.MostrarRespuesta("Operación cancelada.")
	}
	if err := c.EnviarSolicitud("POST", "/usuarios/"+url.PathEscape(id)+"/desactivar", nil, nil); err != nil {
		return err
	}
	return c.MostrarRespuesta("Cuenta desactivada.")
}
