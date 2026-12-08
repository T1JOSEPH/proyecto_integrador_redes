package storage

import (
	"slices"
	"strconv"
	"sync"

	"conectapyme/internal/apperr"
	"conectapyme/internal/conversations"
	"conectapyme/internal/messages"
	"conectapyme/internal/users"
)

type datos struct {
	Usuarios       map[string]users.Usuario     `json:"usuarios"`
	Conversaciones []conversations.Conversacion `json:"conversaciones"`
	Mensajes       []messages.Mensaje           `json:"mensajes"`
}

// Almacen mantiene los datos en memoria y los escribe cifrados tras cada cambio.
type Almacen struct {
	mu      sync.RWMutex
	cifrado *Cifrado
	d       datos
}

// Abrir carga el archivo cifrado, si existe.
func Abrir(c *Cifrado) (*Almacen, error) {
	a := &Almacen{cifrado: c}
	if err := c.Cargar(&a.d); err != nil {
		return nil, err
	}
	if a.d.Usuarios == nil {
		a.d.Usuarios = map[string]users.Usuario{}
	}
	return a, nil
}

// cambiar aplica una modificación sobre una copia y la adopta solo si se pudo guardar.
func (a *Almacen) cambiar(f func(*datos) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	copia := datos{
		Usuarios:       make(map[string]users.Usuario, len(a.d.Usuarios)),
		Conversaciones: slices.Clone(a.d.Conversaciones),
		Mensajes:       slices.Clone(a.d.Mensajes),
	}
	for k, v := range a.d.Usuarios {
		copia.Usuarios[k] = v
	}
	if err := f(&copia); err != nil {
		return err
	}
	if err := a.cifrado.Guardar(copia); err != nil {
		return err
	}
	a.d = copia
	return nil
}

// Respaldar crea una copia cifrada de los datos.
func (a *Almacen) Respaldar(dir string) (string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cifrado.Respaldar(dir)
}

// Usuarios devuelve la implementación de users.UsuarioRepository.
func (a *Almacen) Usuarios() users.UsuarioRepository { return repoUsuarios{a} }

// Conversaciones devuelve la implementación de conversations.ConversacionRepository.
func (a *Almacen) Conversaciones() conversations.ConversacionRepository {
	return repoConversaciones{a}
}

// Mensajes devuelve la implementación de messages.MensajeRepository.
func (a *Almacen) Mensajes() messages.MensajeRepository { return repoMensajes{a} }

var errNoUsuario = apperr.Nuevo(404, "El usuario no existe")

type repoUsuarios struct{ a *Almacen }

func (r repoUsuarios) Crear(u users.Usuario) error {
	return r.a.cambiar(func(d *datos) error {
		if _, ok := d.Usuarios[u.ID]; ok {
			return apperr.Nuevo(409, "El usuario ya existe")
		}
		d.Usuarios[u.ID] = u
		return nil
	})
}

func (r repoUsuarios) Obtener(id string) (users.Usuario, error) {
	r.a.mu.RLock()
	defer r.a.mu.RUnlock()
	u, ok := r.a.d.Usuarios[id]
	if !ok {
		return users.Usuario{}, errNoUsuario
	}
	return u, nil
}

func (r repoUsuarios) Listar() ([]users.Usuario, error) {
	r.a.mu.RLock()
	defer r.a.mu.RUnlock()
	lista := make([]users.Usuario, 0, len(r.a.d.Usuarios))
	for _, u := range r.a.d.Usuarios {
		lista = append(lista, u)
	}
	return lista, nil
}

func (r repoUsuarios) Actualizar(u users.Usuario) error {
	return r.a.cambiar(func(d *datos) error {
		if _, ok := d.Usuarios[u.ID]; !ok {
			return errNoUsuario
		}
		d.Usuarios[u.ID] = u
		return nil
	})
}

func (r repoUsuarios) Desactivar(id string) error {
	return r.a.cambiar(func(d *datos) error {
		u, ok := d.Usuarios[id]
		if !ok {
			return errNoUsuario
		}
		u.Activo = false
		d.Usuarios[id] = u
		return nil
	})
}

type repoConversaciones struct{ a *Almacen }

func (r repoConversaciones) Crear(c *conversations.Conversacion) error {
	return r.a.cambiar(func(d *datos) error {
		c.ID = strconv.Itoa(len(d.Conversaciones) + 1) // las conversaciones no se borran
		d.Conversaciones = append(d.Conversaciones, *c)
		return nil
	})
}

func (r repoConversaciones) Obtener(id string) (conversations.Conversacion, error) {
	r.a.mu.RLock()
	defer r.a.mu.RUnlock()
	for _, c := range r.a.d.Conversaciones {
		if c.ID == id {
			return c, nil
		}
	}
	return conversations.Conversacion{}, apperr.Nuevo(404, "La conversación no existe")
}

func (r repoConversaciones) ListarPorUsuario(usuarioID string) ([]conversations.Conversacion, error) {
	r.a.mu.RLock()
	defer r.a.mu.RUnlock()
	lista := []conversations.Conversacion{}
	for _, c := range r.a.d.Conversaciones {
		if c.Participa(usuarioID) {
			lista = append(lista, c)
		}
	}
	return lista, nil
}

type repoMensajes struct{ a *Almacen }

func (r repoMensajes) Guardar(m *messages.Mensaje) error {
	return r.a.cambiar(func(d *datos) error {
		m.ID = strconv.Itoa(len(d.Mensajes) + 1)
		d.Mensajes = append(d.Mensajes, *m)
		return nil
	})
}

func (r repoMensajes) ListarPorConversacion(id string) ([]messages.Mensaje, error) {
	r.a.mu.RLock()
	defer r.a.mu.RUnlock()
	lista := []messages.Mensaje{}
	for _, m := range r.a.d.Mensajes {
		if m.ConversacionID == id {
			lista = append(lista, m)
		}
	}
	return lista, nil
}
