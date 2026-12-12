package modelos

import (
	"fmt"
	"time"
)

// EstadoPedido es un tipo enumerado construido con constantes e iota.
type EstadoPedido int

const (
	Pendiente EstadoPedido = iota
	Pagado
	Enviado
	Entregado
	Cancelado
)

func (e EstadoPedido) String() string {
	switch e {
	case Pendiente:
		return "Pendiente"
	case Pagado:
		return "Pagado"
	case Enviado:
		return "Enviado"
	case Entregado:
		return "Entregado"
	case Cancelado:
		return "Cancelado"
	}
	return "Desconocido"
}

// EstadosPedido lista todos los estados (útil para menús y filtros).
func EstadosPedido() []EstadoPedido {
	return []EstadoPedido{Pendiente, Pagado, Enviado, Entregado, Cancelado}
}

// transiciones es la "máquina de estados" del pedido: para cada estado indica
// a qué estados se puede pasar. Se usa un mapa de slices para que agregar una
// regla nueva sea solo agregar una entrada, sin tocar la lógica.
//
//	Pendiente -> Pagado -> Enviado -> Entregado
//	Pendiente / Pagado -> Cancelado
var transiciones = map[EstadoPedido][]EstadoPedido{
	Pendiente: {Pagado, Cancelado},
	Pagado:    {Enviado, Cancelado},
	Enviado:   {Entregado},
	Entregado: {},
	Cancelado: {},
}

// PuedeCambiarA indica si la transición desde e hacia destino es válida.
func (e EstadoPedido) PuedeCambiarA(destino EstadoPedido) bool {
	for _, permitido := range transiciones[e] {
		if permitido == destino {
			return true
		}
	}
	return false
}

// DetallePedido es una línea del pedido. Guarda una "foto" del producto
// (nombre y precio vigentes al momento de comprar), así los cambios futuros
// de precio o la desactivación del producto no alteran pedidos anteriores.
type DetallePedido struct {
	productoID     int
	nombreProducto string
	precioUnitario float64
	cantidad       int
}

func (d DetallePedido) ProductoID() int         { return d.productoID }
func (d DetallePedido) NombreProducto() string  { return d.nombreProducto }
func (d DetallePedido) PrecioUnitario() float64 { return d.precioUnitario }
func (d DetallePedido) Cantidad() int           { return d.cantidad }
func (d DetallePedido) Subtotal() float64 {
	return Redondear(d.precioUnitario * float64(d.cantidad))
}

// Pedido registra una compra confirmada.
type Pedido struct {
	id        int
	cliente   *Cliente
	detalles  []DetallePedido // composición: el pedido contiene sus detalles
	direccion Direccion
	estado    EstadoPedido
	iva       float64
	fecha     time.Time
}

// NuevoPedido crea un pedido a partir del carrito, copiando cada línea con el
// precio vigente. No descuenta stock: eso lo coordina el servicio de pedidos
// junto con el inventario.
func NuevoPedido(id int, carrito *Carrito, direccion Direccion, iva float64) (*Pedido, error) {
	if carrito == nil || carrito.EstaVacio() {
		return nil, ErrCarritoVacio
	}
	p := &Pedido{
		id:        id,
		cliente:   carrito.Cliente(),
		direccion: direccion,
		estado:    Pendiente,
		iva:       iva,
		fecha:     time.Now(),
	}
	for _, item := range carrito.Items() {
		p.detalles = append(p.detalles, DetallePedido{
			productoID:     item.Producto().ID(),
			nombreProducto: item.Producto().Nombre(),
			precioUnitario: item.Producto().Precio(),
			cantidad:       item.Cantidad(),
		})
	}
	return p, nil
}

func (p *Pedido) ID() int              { return p.id }
func (p *Pedido) Cliente() *Cliente    { return p.cliente }
func (p *Pedido) Direccion() Direccion { return p.direccion }
func (p *Pedido) Estado() EstadoPedido { return p.estado }
func (p *Pedido) Fecha() time.Time     { return p.fecha }

// Detalles devuelve una copia de las líneas del pedido.
func (p *Pedido) Detalles() []DetallePedido {
	copia := make([]DetallePedido, len(p.detalles))
	copy(copia, p.detalles)
	return copia
}

// CambiarEstado avanza el pedido solo si la transición está permitida.
func (p *Pedido) CambiarEstado(nuevo EstadoPedido) error {
	if !p.estado.PuedeCambiarA(nuevo) {
		return fmt.Errorf("%w: de %s a %s", ErrTransicionInvalida, p.estado, nuevo)
	}
	p.estado = nuevo
	return nil
}

// PuedeCancelarse: solo los pedidos Pendiente o Pagado.
func (p *Pedido) PuedeCancelarse() bool {
	return p.estado.PuedeCambiarA(Cancelado)
}

// Cancelar marca el pedido como cancelado. La reposición del stock la hace el
// servicio de pedidos, que es quien conoce el inventario.
func (p *Pedido) Cancelar() error {
	if !p.PuedeCancelarse() {
		return fmt.Errorf("%w (estado actual: %s)", ErrPedidoNoCancelable, p.estado)
	}
	p.estado = Cancelado
	return nil
}

func (p *Pedido) Subtotal() float64 {
	total := 0.0
	for _, d := range p.detalles {
		total += d.Subtotal()
	}
	return Redondear(total)
}

func (p *Pedido) Impuesto() float64 { return Redondear(p.Subtotal() * p.iva) }

func (p *Pedido) Total() float64 { return Redondear(p.Subtotal() + p.Impuesto()) }

func (p *Pedido) String() string {
	return fmt.Sprintf("Pedido #%d | %s | %s | %-9s | total $%.2f",
		p.id, p.fecha.Format("02/01/2006 15:04"), p.cliente.Nombres(), p.estado, p.Total())
}
