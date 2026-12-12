package modelos

import (
	"fmt"
	"strings"
)

// Categoria agrupa productos con características similares.
type Categoria struct {
	id          int
	nombre      string
	descripcion string
	activa      bool
}

// NuevaCategoria es el "constructor": valida los datos antes de crear la entidad.
func NuevaCategoria(id int, nombre, descripcion string) (*Categoria, error) {
	c := &Categoria{id: id, activa: true}
	if err := c.SetNombre(nombre); err != nil {
		return nil, err
	}
	c.descripcion = strings.TrimSpace(descripcion)
	return c, nil
}

// Métodos de acceso (getters).
func (c *Categoria) ID() int             { return c.id }
func (c *Categoria) Nombre() string      { return c.nombre }
func (c *Categoria) Descripcion() string { return c.descripcion }
func (c *Categoria) Activa() bool        { return c.activa }

// SetNombre cambia el nombre solo si no está vacío.
func (c *Categoria) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return errCampo("nombre de categoría", ErrDatoObligatorio)
	}
	c.nombre = nombre
	return nil
}

func (c *Categoria) SetDescripcion(descripcion string) {
	c.descripcion = strings.TrimSpace(descripcion)
}

func (c *Categoria) Activar()    { c.activa = true }
func (c *Categoria) Desactivar() { c.activa = false }

// String hace que Categoria cumpla la interfaz fmt.Stringer.
func (c *Categoria) String() string {
	estado := "activa"
	if !c.activa {
		estado = "inactiva"
	}
	return fmt.Sprintf("[%d] %s (%s)", c.id, c.nombre, estado)
}
