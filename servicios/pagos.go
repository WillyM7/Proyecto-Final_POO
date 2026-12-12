package servicios

import (
	"fmt"
	"sort"

	"ecommerce/modelos"
)

// ServicioPagos implementa el módulo 6: Gestión de pagos.
// Guarda los pagos en un mapa pedidoID -> *Pago (un pedido tiene un solo pago).
type ServicioPagos struct {
	pagos    map[int]*modelos.Pago
	pedidos  *ServicioPedidos
	ultimoID int
}

func NuevoServicioPagos(pedidos *ServicioPedidos) *ServicioPagos {
	return &ServicioPagos{pagos: make(map[int]*modelos.Pago), pedidos: pedidos}
}

// PagarPedido recibe CUALQUIER tipo que cumpla la interfaz MetodoPago.
// El servicio no sabe ni le importa si es tarjeta, transferencia o contra
// entrega: solo llama a Procesar (polimorfismo mediante interfaces).
func (s *ServicioPagos) PagarPedido(pedidoID int, metodo modelos.MetodoPago) (*modelos.Pago, error) {
	pedido, err := s.pedidos.Buscar(pedidoID)
	if err != nil {
		return nil, err
	}
	if _, yaPagado := s.pagos[pedidoID]; yaPagado {
		return nil, fmt.Errorf("%w: pedido #%d", ErrYaPagado, pedidoID)
	}
	// Se valida la transición ANTES de cobrar, para no cobrar un pedido que
	// luego no podría pasar a Pagado (por ejemplo, uno cancelado).
	if !pedido.Estado().PuedeCambiarA(modelos.Pagado) {
		return nil, fmt.Errorf("%w: el pedido está %s", modelos.ErrTransicionInvalida, pedido.Estado())
	}

	pago, err := modelos.NuevoPago(s.ultimoID+1, pedidoID, pedido.Total(), metodo)
	if err != nil {
		return nil, err
	}
	if err := pedido.CambiarEstado(modelos.Pagado); err != nil {
		return nil, err
	}
	s.ultimoID++
	s.pagos[pedidoID] = pago
	return pago, nil
}

// ConsultarPago devuelve el pago registrado para un pedido.
func (s *ServicioPagos) ConsultarPago(pedidoID int) (*modelos.Pago, error) {
	pago, ok := s.pagos[pedidoID]
	if !ok {
		return nil, fmt.Errorf("%w: no hay pago para el pedido #%d", ErrNoEncontrado, pedidoID)
	}
	return pago, nil
}

// Listar devuelve todos los pagos ordenados por ID.
func (s *ServicioPagos) Listar() []*modelos.Pago {
	lista := make([]*modelos.Pago, 0, len(s.pagos))
	for _, p := range s.pagos {
		lista = append(lista, p)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID() < lista[j].ID() })
	return lista
}
