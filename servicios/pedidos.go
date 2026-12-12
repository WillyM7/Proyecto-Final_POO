package servicios

import (
	"fmt"
	"sort"

	"ecommerce/modelos"
)

// ServicioPedidos implementa el módulo 4: Gestión de pedidos.
type ServicioPedidos struct {
	pedidos    *Repositorio[*modelos.Pedido]
	carritos   *ServicioCarrito
	inventario *ServicioInventario
}

func NuevoServicioPedidos(carritos *ServicioCarrito, inventario *ServicioInventario) *ServicioPedidos {
	return &ServicioPedidos{
		pedidos:    NuevoRepositorio[*modelos.Pedido]("pedido"),
		carritos:   carritos,
		inventario: inventario,
	}
}

// GenerarPedido convierte el carrito del cliente en un pedido.
//
// Pasos:
//  1. Obtiene el carrito y la dirección principal del cliente.
//  2. Verifica el stock de TODAS las líneas antes de tocar el inventario.
//  3. Crea el pedido (copia los precios vigentes).
//  4. Descuenta el stock de cada línea y registra el movimiento.
//  5. Guarda el pedido y vacía el carrito.
//
// Si algo falla en el paso 4 (no debería, porque ya se verificó), se revierten
// los descuentos hechos hasta ese momento.
func (s *ServicioPedidos) GenerarPedido(clienteID int) (*modelos.Pedido, error) {
	carrito, err := s.carritos.Obtener(clienteID)
	if err != nil {
		return nil, err
	}
	if carrito.EstaVacio() {
		return nil, modelos.ErrCarritoVacio
	}
	direccion, err := carrito.Cliente().DireccionPrincipal()
	if err != nil {
		return nil, err
	}
	if err := s.inventario.VerificarDisponibilidad(carrito.Items()); err != nil {
		return nil, err
	}

	pedido, err := modelos.NuevoPedido(s.pedidos.SiguienteID(), carrito, direccion, s.carritos.IVA())
	if err != nil {
		return nil, err
	}

	motivo := fmt.Sprintf("Venta - pedido #%d", pedido.ID())
	descontados := make([]modelos.DetallePedido, 0)
	for _, d := range pedido.Detalles() {
		if err := s.inventario.Descontar(d.ProductoID(), d.Cantidad(), motivo); err != nil {
			// Reversión: se devuelve lo que ya se había descontado.
			for _, r := range descontados {
				_ = s.inventario.Devolver(r.ProductoID(), r.Cantidad(), "Reversión de "+motivo)
			}
			return nil, err
		}
		descontados = append(descontados, d)
	}

	s.pedidos.Guardar(pedido)
	carrito.Vaciar()
	return pedido, nil
}

func (s *ServicioPedidos) Buscar(id int) (*modelos.Pedido, error) {
	return s.pedidos.Buscar(id)
}

// CambiarEstado delega la validación de la transición en la entidad Pedido.
// Para cancelar debe usarse Cancelar, que además repone el stock.
func (s *ServicioPedidos) CambiarEstado(pedidoID int, nuevo modelos.EstadoPedido) error {
	if nuevo == modelos.Cancelado {
		return s.Cancelar(pedidoID)
	}
	p, err := s.pedidos.Buscar(pedidoID)
	if err != nil {
		return err
	}
	return p.CambiarEstado(nuevo)
}

// Cancelar anula el pedido y devuelve al inventario cada producto.
func (s *ServicioPedidos) Cancelar(pedidoID int) error {
	p, err := s.pedidos.Buscar(pedidoID)
	if err != nil {
		return err
	}
	if err := p.Cancelar(); err != nil {
		return err
	}
	motivo := fmt.Sprintf("Cancelación - pedido #%d", p.ID())
	for _, d := range p.Detalles() {
		if err := s.inventario.Devolver(d.ProductoID(), d.Cantidad(), motivo); err != nil {
			return err
		}
	}
	return nil
}

// ListarPorCliente devuelve los pedidos del cliente, del más reciente al más antiguo.
func (s *ServicioPedidos) ListarPorCliente(clienteID int) []*modelos.Pedido {
	lista := s.pedidos.Filtrar(func(p *modelos.Pedido) bool { return p.Cliente().ID() == clienteID })
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID() > lista[j].ID() })
	return lista
}

func (s *ServicioPedidos) ListarPorEstado(estado modelos.EstadoPedido) []*modelos.Pedido {
	return s.pedidos.Filtrar(func(p *modelos.Pedido) bool { return p.Estado() == estado })
}

func (s *ServicioPedidos) ListarTodos() []*modelos.Pedido {
	return s.pedidos.Listar()
}
