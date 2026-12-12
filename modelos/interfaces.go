package modelos

import "math"

// IVA vigente en Ecuador (15 %). Se usa por defecto en carritos y pedidos.
const IVA = 0.15

// Identificable lo cumple cualquier entidad que tenga un identificador numérico.
// La usa el repositorio genérico del paquete servicios para guardar cualquier
// entidad en un mapa indexado por su ID.
type Identificable interface {
	ID() int
}

// MetodoPago define cómo se procesa un pago, sin importar el medio utilizado.
// En Go las interfaces se cumplen de forma implícita: PagoTarjeta,
// PagoTransferencia y PagoContraEntrega la implementan solo por tener estos
// dos métodos, sin declarar "implements".
type MetodoPago interface {
	// Procesar simula el cobro y devuelve el código del comprobante.
	Procesar(monto float64) (string, error)
	// Nombre devuelve el nombre legible del método de pago.
	Nombre() string
}

// Redondear deja un valor monetario con dos decimales.
func Redondear(valor float64) float64 {
	return math.Round(valor*100) / 100
}
