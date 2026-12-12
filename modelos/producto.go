package modelos

import (
	"fmt"
	"strings"
)

// Producto representa un artículo a la venta. Su stock solo puede cambiar
// mediante DescontarStock, ReponerStock o AjustarStock, que validan la cantidad.
type Producto struct {
	id          int
	nombre      string
	descripcion string
	precio      float64
	stock       int
	categoria   *Categoria // composición: el producto "tiene" una categoría
	activo      bool
}

// NuevoProducto crea un producto validando todos sus datos.
func NuevoProducto(id int, nombre, descripcion string, precio float64, stock int, categoria *Categoria) (*Producto, error) {
	p := &Producto{id: id, activo: true}
	if err := p.SetNombre(nombre); err != nil {
		return nil, err
	}
	if err := p.SetPrecio(precio); err != nil {
		return nil, err
	}
	if stock < 0 {
		return nil, errCampo("stock inicial", ErrStockNegativo)
	}
	if err := p.SetCategoria(categoria); err != nil {
		return nil, err
	}
	p.descripcion = strings.TrimSpace(descripcion)
	p.stock = stock
	return p, nil
}

// Getters.
func (p *Producto) ID() int               { return p.id }
func (p *Producto) Nombre() string        { return p.nombre }
func (p *Producto) Descripcion() string   { return p.descripcion }
func (p *Producto) Precio() float64       { return p.precio }
func (p *Producto) Stock() int            { return p.stock }
func (p *Producto) Categoria() *Categoria { return p.categoria }
func (p *Producto) Activo() bool          { return p.activo }

// Setters con validación.
func (p *Producto) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return errCampo("nombre de producto", ErrDatoObligatorio)
	}
	p.nombre = nombre
	return nil
}

func (p *Producto) SetDescripcion(descripcion string) {
	p.descripcion = strings.TrimSpace(descripcion)
}

func (p *Producto) SetPrecio(precio float64) error {
	if precio <= 0 {
		return errCampo("precio", ErrPrecioInvalido)
	}
	p.precio = Redondear(precio)
	return nil
}

func (p *Producto) SetCategoria(c *Categoria) error {
	if c == nil {
		return errCampo("categoría", ErrDatoObligatorio)
	}
	if !c.Activa() {
		return errCampo("categoría", ErrCategoriaInactiva)
	}
	p.categoria = c
	return nil
}

// Disponible indica si el producto puede venderse (activo y con stock).
func (p *Producto) Disponible() bool {
	return p.activo && p.stock > 0
}

// TieneStock verifica si hay existencias suficientes para la cantidad pedida.
func (p *Producto) TieneStock(cantidad int) bool {
	return p.stock >= cantidad
}

// AplicarDescuento reduce el precio en el porcentaje indicado (0 < p < 100).
func (p *Producto) AplicarDescuento(porcentaje float64) error {
	if porcentaje <= 0 || porcentaje >= 100 {
		return errCampo("descuento", ErrPorcentajeInvalido)
	}
	p.precio = Redondear(p.precio * (1 - porcentaje/100))
	return nil
}

// DescontarStock disminuye las existencias; falla si no alcanzan.
func (p *Producto) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errCampo("cantidad", ErrCantidadInvalida)
	}
	if !p.TieneStock(cantidad) {
		// %w envuelve el error base para que errors.Is lo reconozca.
		return fmt.Errorf("%w: '%s' tiene %d y se solicitan %d", ErrStockInsuficiente, p.nombre, p.stock, cantidad)
	}
	p.stock -= cantidad
	return nil
}

// ReponerStock aumenta las existencias.
func (p *Producto) ReponerStock(cantidad int) error {
	if cantidad <= 0 {
		return errCampo("cantidad", ErrCantidadInvalida)
	}
	p.stock += cantidad
	return nil
}

// AjustarStock fija las existencias a un valor exacto (por ejemplo, tras un conteo físico).
func (p *Producto) AjustarStock(nuevoStock int) error {
	if nuevoStock < 0 {
		return errCampo("stock", ErrStockNegativo)
	}
	p.stock = nuevoStock
	return nil
}

// Desactivar oculta el producto del catálogo sin borrarlo, para que los
// pedidos anteriores lo sigan referenciando.
func (p *Producto) Desactivar() { p.activo = false }
func (p *Producto) Activar()    { p.activo = true }

func (p *Producto) String() string {
	return fmt.Sprintf("[%d] %-28s $%9.2f  stock: %4d  (%s)", p.id, p.nombre, p.precio, p.stock, p.categoria.Nombre())
}
