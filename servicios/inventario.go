package servicios

import (
	"fmt"
	"sort"

	"ecommerce/modelos"
)

// ServicioInventario implementa el módulo 5: Gestión de inventario.
// Es el único servicio que modifica el stock, y cada cambio queda registrado
// como un MovimientoInventario en un slice (historial).
type ServicioInventario struct {
	catalogo    *ServicioCatalogo
	movimientos []modelos.MovimientoInventario
	stockMinimo int
}

func NuevoServicioInventario(catalogo *ServicioCatalogo, stockMinimo int) *ServicioInventario {
	return &ServicioInventario{catalogo: catalogo, stockMinimo: stockMinimo}
}

func (s *ServicioInventario) StockMinimo() int { return s.stockMinimo }

func (s *ServicioInventario) SetStockMinimo(minimo int) error {
	if minimo < 0 {
		return modelos.ErrStockNegativo
	}
	s.stockMinimo = minimo
	return nil
}

func (s *ServicioInventario) ConsultarStock(productoID int) (int, error) {
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return 0, err
	}
	return p.Stock(), nil
}

// registrar agrega un movimiento al historial (método privado del servicio).
func (s *ServicioInventario) registrar(p *modelos.Producto, tipo modelos.TipoMovimiento, cantidad int, motivo string) {
	mov := modelos.NuevoMovimiento(len(s.movimientos)+1, p.ID(), tipo, cantidad, p.Stock(), motivo)
	s.movimientos = append(s.movimientos, mov)
}

func (s *ServicioInventario) Descontar(productoID, cantidad int, motivo string) error {
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return err
	}
	if err := p.DescontarStock(cantidad); err != nil {
		return err
	}
	s.registrar(p, modelos.Salida, cantidad, motivo)
	return nil
}

func (s *ServicioInventario) Reponer(productoID, cantidad int, motivo string) error {
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return err
	}
	if err := p.ReponerStock(cantidad); err != nil {
		return err
	}
	s.registrar(p, modelos.Entrada, cantidad, motivo)
	return nil
}

// Devolver repone stock por una cancelación o devolución de cliente.
func (s *ServicioInventario) Devolver(productoID, cantidad int, motivo string) error {
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return err
	}
	if err := p.ReponerStock(cantidad); err != nil {
		return err
	}
	s.registrar(p, modelos.Devolucion, cantidad, motivo)
	return nil
}

// Ajustar fija el stock a un valor exacto; la cantidad registrada es la diferencia.
func (s *ServicioInventario) Ajustar(productoID, nuevoStock int, motivo string) error {
	p, err := s.catalogo.BuscarProducto(productoID)
	if err != nil {
		return err
	}
	diferencia := nuevoStock - p.Stock()
	if err := p.AjustarStock(nuevoStock); err != nil {
		return err
	}
	s.registrar(p, modelos.Ajuste, diferencia, motivo)
	return nil
}

// VerificarDisponibilidad comprueba TODAS las líneas antes de descontar nada.
// Así un pedido nunca queda con stock descontado a medias.
func (s *ServicioInventario) VerificarDisponibilidad(items []modelos.ItemCarrito) error {
	for _, item := range items {
		p := item.Producto()
		if !p.Activo() {
			return fmt.Errorf("%w: %s", modelos.ErrProductoInactivo, p.Nombre())
		}
		if !p.TieneStock(item.Cantidad()) {
			return fmt.Errorf("%w: '%s' tiene %d y se solicitan %d",
				modelos.ErrStockInsuficiente, p.Nombre(), p.Stock(), item.Cantidad())
		}
	}
	return nil
}

// AlertasStockBajo lista los productos activos con stock <= mínimo,
// ordenados del más crítico al menos crítico.
func (s *ServicioInventario) AlertasStockBajo() []*modelos.Producto {
	bajos := s.catalogo.productos.Filtrar(func(p *modelos.Producto) bool {
		return p.Activo() && p.Stock() <= s.stockMinimo
	})
	sort.Slice(bajos, func(i, j int) bool { return bajos[i].Stock() < bajos[j].Stock() })
	return bajos
}

// Historial devuelve los movimientos de un producto en orden cronológico.
func (s *ServicioInventario) Historial(productoID int) []modelos.MovimientoInventario {
	var lista []modelos.MovimientoInventario
	for _, m := range s.movimientos {
		if m.ProductoID() == productoID {
			lista = append(lista, m)
		}
	}
	// SliceStable conserva el orden de inserción cuando dos fechas son iguales.
	sort.SliceStable(lista, func(i, j int) bool { return lista[i].Fecha().Before(lista[j].Fecha()) })
	return lista
}
