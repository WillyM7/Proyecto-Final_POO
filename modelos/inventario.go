package modelos

import (
	"fmt"
	"time"
)

// TipoMovimiento clasifica cada movimiento de inventario.
type TipoMovimiento int

const (
	Entrada TipoMovimiento = iota
	Salida
	Ajuste
	Devolucion
)

func (t TipoMovimiento) String() string {
	return [...]string{"Entrada", "Salida", "Ajuste", "Devolución"}[t]
}

// MovimientoInventario deja constancia de cada cambio de stock.
// Es inmutable: una vez creado no tiene métodos para modificarlo.
type MovimientoInventario struct {
	id              int
	productoID      int
	tipo            TipoMovimiento
	cantidad        int
	stockResultante int
	motivo          string
	fecha           time.Time
}

func NuevoMovimiento(id, productoID int, tipo TipoMovimiento, cantidad, stockResultante int, motivo string) MovimientoInventario {
	return MovimientoInventario{
		id:              id,
		productoID:      productoID,
		tipo:            tipo,
		cantidad:        cantidad,
		stockResultante: stockResultante,
		motivo:          motivo,
		fecha:           time.Now(),
	}
}

func (m MovimientoInventario) ID() int              { return m.id }
func (m MovimientoInventario) ProductoID() int      { return m.productoID }
func (m MovimientoInventario) Tipo() TipoMovimiento { return m.tipo }
func (m MovimientoInventario) Cantidad() int        { return m.cantidad }
func (m MovimientoInventario) StockResultante() int { return m.stockResultante }
func (m MovimientoInventario) Motivo() string       { return m.motivo }
func (m MovimientoInventario) Fecha() time.Time     { return m.fecha }

func (m MovimientoInventario) String() string {
	return fmt.Sprintf("%s | %-10s | cant: %4d | stock: %4d | %s",
		m.fecha.Format("02/01/2006 15:04:05"), m.tipo, m.cantidad, m.stockResultante, m.motivo)
}
