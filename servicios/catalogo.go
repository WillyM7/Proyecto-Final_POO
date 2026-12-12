package servicios

import (
	"fmt"
	"sort"
	"strings"

	"ecommerce/modelos"
)

// ServicioCatalogo implementa el módulo 1: Gestión de productos y categorías.
type ServicioCatalogo struct {
	categorias *Repositorio[*modelos.Categoria]
	productos  *Repositorio[*modelos.Producto]
}

func NuevoServicioCatalogo() *ServicioCatalogo {
	return &ServicioCatalogo{
		categorias: NuevoRepositorio[*modelos.Categoria]("categoría"),
		productos:  NuevoRepositorio[*modelos.Producto]("producto"),
	}
}

// ---------------------------- Categorías ----------------------------------

func (s *ServicioCatalogo) CrearCategoria(nombre, descripcion string) (*modelos.Categoria, error) {
	// Se evita repetir nombres (sin distinguir mayúsculas).
	for _, c := range s.categorias.Listar() {
		if strings.EqualFold(c.Nombre(), strings.TrimSpace(nombre)) {
			return nil, fmt.Errorf("%w: categoría '%s'", ErrDuplicado, nombre)
		}
	}
	c, err := modelos.NuevaCategoria(s.categorias.SiguienteID(), nombre, descripcion)
	if err != nil {
		return nil, err
	}
	s.categorias.Guardar(c)
	return c, nil
}

func (s *ServicioCatalogo) ListarCategorias() []*modelos.Categoria {
	return s.categorias.Listar()
}

func (s *ServicioCatalogo) BuscarCategoria(id int) (*modelos.Categoria, error) {
	return s.categorias.Buscar(id)
}

func (s *ServicioCatalogo) EditarCategoria(id int, nombre, descripcion string) error {
	c, err := s.categorias.Buscar(id)
	if err != nil {
		return err
	}
	if err := c.SetNombre(nombre); err != nil {
		return err
	}
	c.SetDescripcion(descripcion)
	return nil
}

// ----------------------------- Productos -----------------------------------

func (s *ServicioCatalogo) RegistrarProducto(nombre, descripcion string, precio float64, stock, categoriaID int) (*modelos.Producto, error) {
	cat, err := s.categorias.Buscar(categoriaID)
	if err != nil {
		return nil, err
	}
	p, err := modelos.NuevoProducto(s.productos.SiguienteID(), nombre, descripcion, precio, stock, cat)
	if err != nil {
		return nil, err
	}
	s.productos.Guardar(p)
	return p, nil
}

func (s *ServicioCatalogo) BuscarProducto(id int) (*modelos.Producto, error) {
	return s.productos.Buscar(id)
}

// ListarProductos muestra solo los productos activos, ordenados por nombre.
func (s *ServicioCatalogo) ListarProductos() []*modelos.Producto {
	activos := s.productos.Filtrar(func(p *modelos.Producto) bool { return p.Activo() })
	sort.Slice(activos, func(i, j int) bool { return activos[i].Nombre() < activos[j].Nombre() })
	return activos
}

// TodosLosProductos incluye también los desactivados (uso del inventario).
func (s *ServicioCatalogo) TodosLosProductos() []*modelos.Producto {
	return s.productos.Listar()
}

// BuscarPorNombre hace una búsqueda parcial sin distinguir mayúsculas.
func (s *ServicioCatalogo) BuscarPorNombre(texto string) []*modelos.Producto {
	texto = strings.ToLower(strings.TrimSpace(texto))
	return s.productos.Filtrar(func(p *modelos.Producto) bool {
		return p.Activo() && strings.Contains(strings.ToLower(p.Nombre()), texto)
	})
}

func (s *ServicioCatalogo) FiltrarPorCategoria(categoriaID int) []*modelos.Producto {
	return s.productos.Filtrar(func(p *modelos.Producto) bool {
		return p.Activo() && p.Categoria().ID() == categoriaID
	})
}

// ActualizarProducto modifica nombre, descripción y precio. Primero valida
// todo sobre valores temporales y luego aplica, para no dejar el producto a
// medio actualizar si un dato es incorrecto.
func (s *ServicioCatalogo) ActualizarProducto(id int, nombre, descripcion string, precio float64) error {
	p, err := s.productos.Buscar(id)
	if err != nil {
		return err
	}
	nombreAnterior, precioAnterior := p.Nombre(), p.Precio()
	if err := p.SetNombre(nombre); err != nil {
		return err
	}
	if err := p.SetPrecio(precio); err != nil {
		_ = p.SetNombre(nombreAnterior) // se revierte el cambio anterior
		_ = p.SetPrecio(precioAnterior)
		return err
	}
	p.SetDescripcion(descripcion)
	return nil
}

func (s *ServicioCatalogo) DesactivarProducto(id int) error {
	p, err := s.productos.Buscar(id)
	if err != nil {
		return err
	}
	p.Desactivar()
	return nil
}
