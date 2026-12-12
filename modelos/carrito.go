package modelos

import "fmt"

// ItemCarrito es una línea del carrito: un producto y la cantidad elegida.
type ItemCarrito struct {
	producto *Producto
	cantidad int
}

func (i ItemCarrito) Producto() *Producto { return i.producto }
func (i ItemCarrito) Cantidad() int       { return i.cantidad }

// Subtotal usa el precio vigente del producto.
func (i ItemCarrito) Subtotal() float64 {
	return Redondear(i.producto.Precio() * float64(i.cantidad))
}

// Carrito almacena temporalmente los productos elegidos por un cliente.
//
// Estructura de datos: se combina un MAPA (items) para encontrar un producto
// en tiempo constante por su ID, y un SLICE (orden) para recordar el orden en
// que se agregaron y poder mostrarlos siempre igual (los mapas en Go no
// garantizan orden al recorrerlos).
type Carrito struct {
	cliente *Cliente
	items   map[int]*ItemCarrito
	orden   []int
}

// NuevoCarrito crea un carrito vacío para el cliente.
func NuevoCarrito(cliente *Cliente) *Carrito {
	return &Carrito{cliente: cliente, items: make(map[int]*ItemCarrito)}
}

func (c *Carrito) Cliente() *Cliente { return c.cliente }

// Agregar añade un producto. Si ya estaba en el carrito, suma la cantidad.
// Verifica que el producto esté activo y que el stock alcance para el total.
func (c *Carrito) Agregar(p *Producto, cantidad int) error {
	if p == nil {
		return errCampo("producto", ErrDatoObligatorio)
	}
	if cantidad <= 0 {
		return errCampo("cantidad", ErrCantidadInvalida)
	}
	if !p.Activo() {
		return fmt.Errorf("%w: %s", ErrProductoInactivo, p.Nombre())
	}
	total := cantidad
	if item, existe := c.items[p.ID()]; existe {
		total += item.cantidad
	}
	if !p.TieneStock(total) {
		return fmt.Errorf("%w: '%s' tiene %d unidades", ErrStockInsuficiente, p.Nombre(), p.Stock())
	}
	if item, existe := c.items[p.ID()]; existe {
		item.cantidad = total
		return nil
	}
	c.items[p.ID()] = &ItemCarrito{producto: p, cantidad: cantidad}
	c.orden = append(c.orden, p.ID())
	return nil
}

// ModificarCantidad reemplaza la cantidad de un producto que ya está en el carrito.
func (c *Carrito) ModificarCantidad(productoID, cantidad int) error {
	item, existe := c.items[productoID]
	if !existe {
		return ErrItemNoEncontrado
	}
	if cantidad <= 0 {
		return errCampo("cantidad", ErrCantidadInvalida)
	}
	if !item.producto.TieneStock(cantidad) {
		return fmt.Errorf("%w: '%s' tiene %d unidades", ErrStockInsuficiente, item.producto.Nombre(), item.producto.Stock())
	}
	item.cantidad = cantidad
	return nil
}

// Quitar elimina un producto del mapa y del slice de orden.
func (c *Carrito) Quitar(productoID int) error {
	if _, existe := c.items[productoID]; !existe {
		return ErrItemNoEncontrado
	}
	delete(c.items, productoID)
	for i, id := range c.orden {
		if id == productoID {
			// Se "corta" el slice uniendo lo que está antes y después de i.
			c.orden = append(c.orden[:i], c.orden[i+1:]...)
			break
		}
	}
	return nil
}

// Vaciar elimina todos los productos.
func (c *Carrito) Vaciar() {
	c.items = make(map[int]*ItemCarrito)
	c.orden = nil
}

func (c *Carrito) EstaVacio() bool { return len(c.items) == 0 }

func (c *Carrito) CantidadItems() int { return len(c.items) }

// Items devuelve una copia de las líneas en el orden en que se agregaron.
func (c *Carrito) Items() []ItemCarrito {
	lista := make([]ItemCarrito, 0, len(c.orden))
	for _, id := range c.orden {
		lista = append(lista, *c.items[id])
	}
	return lista
}

// Subtotal suma los subtotales de cada línea (sin impuestos).
func (c *Carrito) Subtotal() float64 {
	total := 0.0
	for _, item := range c.items {
		total += item.Subtotal()
	}
	return Redondear(total)
}

// Impuesto calcula el valor del IVA con la tarifa recibida (ej. 0.15).
func (c *Carrito) Impuesto(iva float64) float64 {
	return Redondear(c.Subtotal() * iva)
}

// Total = subtotal + IVA.
func (c *Carrito) Total(iva float64) float64 {
	return Redondear(c.Subtotal() + c.Impuesto(iva))
}
