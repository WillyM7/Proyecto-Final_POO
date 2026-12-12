package servicios

import "ecommerce/modelos"

// ServicioCarrito implementa el módulo 3: Carrito de compras.
// Mantiene un carrito por cliente en un mapa clienteID -> *Carrito.
type ServicioCarrito struct {
	carritos map[int]*modelos.Carrito
	clientes *ServicioClientes
	catalogo *ServicioCatalogo
	iva      float64
}

func NuevoServicioCarrito(clientes *ServicioClientes, catalogo *ServicioCatalogo, iva float64) *ServicioCarrito {
	return &ServicioCarrito{
		carritos: make(map[int]*modelos.Carrito),
		clientes: clientes,
		catalogo: catalogo,
		iva:      iva,
	}
}

func (s *ServicioCarrito) IVA() float64 { return s.iva }

// Obtener devuelve el carrito del cliente; si aún no tiene uno, lo crea.
func (s *ServicioCarrito) Obtener(clienteID int) (*modelos.Carrito, error) {
	if c, ok := s.carritos[clienteID]; ok {
		return c, nil
	}
	cliente, err := s.clientes.Buscar(clienteID)
	if err != nil {
		return nil, err
	}
	c := modelos.NuevoCarrito(cliente)
	s.carritos[clienteID] = c
	return c, nil
}

func (s *ServicioCarrito) Agregar(clienteID, productoID, cantidad int) error {
	carrito, err := s.Obtener(clienteID)
	if err != nil {
		return err
	}
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return err
	}
	return carrito.Agregar(p, cantidad)
}

func (s *ServicioCarrito) ModificarCantidad(clienteID, productoID, cantidad int) error {
	carrito, err := s.Obtener(clienteID)
	if err != nil {
		return err
	}
	return carrito.ModificarCantidad(productoID, cantidad)
}

func (s *ServicioCarrito) Quitar(clienteID, productoID int) error {
	carrito, err := s.Obtener(clienteID)
	if err != nil {
		return err
	}
	return carrito.Quitar(productoID)
}

func (s *ServicioCarrito) Vaciar(clienteID int) error {
	carrito, err := s.Obtener(clienteID)
	if err != nil {
		return err
	}
	carrito.Vaciar()
	return nil
}
