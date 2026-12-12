// Package modelos contiene las entidades del dominio del e-commerce
// (Categoria, Producto, Cliente, Carrito, Pedido, Pago, MovimientoInventario),
// la interfaz MetodoPago y los errores propios del negocio.
//
// Todas las entidades tienen sus campos en minúscula (privados del paquete),
// por lo que solo pueden modificarse a través de métodos que validan los datos.
package modelos

import (
	"errors"
	"fmt"
)

// Errores del dominio. Se declaran como variables para que el resto del
// sistema pueda compararlos con errors.Is(err, modelos.ErrStockInsuficiente).
var (
	ErrDatoObligatorio    = errors.New("el dato es obligatorio")
	ErrPrecioInvalido     = errors.New("el precio debe ser mayor que cero")
	ErrCantidadInvalida   = errors.New("la cantidad debe ser mayor que cero")
	ErrPorcentajeInvalido = errors.New("el porcentaje debe estar entre 0 y 100")
	ErrStockInsuficiente  = errors.New("stock insuficiente")
	ErrStockNegativo      = errors.New("el stock no puede ser negativo")
	ErrProductoInactivo   = errors.New("el producto no está disponible")
	ErrCategoriaInactiva  = errors.New("la categoría está inactiva")
	ErrCedulaInvalida     = errors.New("la cédula no es válida")
	ErrCorreoInvalido     = errors.New("el correo electrónico no tiene un formato válido")
	ErrTelefonoInvalido   = errors.New("el teléfono debe tener entre 7 y 10 dígitos")
	ErrSinDireccion       = errors.New("el cliente no tiene direcciones registradas")
	ErrIndiceInvalido     = errors.New("la posición indicada no existe")
	ErrCarritoVacio       = errors.New("el carrito está vacío")
	ErrItemNoEncontrado   = errors.New("el producto no está en el carrito")
	ErrTransicionInvalida = errors.New("transición de estado no permitida")
	ErrPedidoNoCancelable = errors.New("solo se pueden cancelar pedidos pendientes o pagados")
	ErrMontoInvalido      = errors.New("el monto a pagar debe ser mayor que cero")
	ErrPagoRechazado      = errors.New("el pago fue rechazado")
	ErrTarjetaInvalida    = errors.New("el número de tarjeta no es válido")
)

// ErrorValidacion es un tipo de error propio que indica qué campo falló.
// Implementa la interfaz error (método Error) y permite "desenvolver" el error
// original con Unwrap, de modo que errors.Is sigue funcionando.
type ErrorValidacion struct {
	Campo string
	Err   error
}

func (e *ErrorValidacion) Error() string {
	return fmt.Sprintf("%s: %v", e.Campo, e.Err)
}

func (e *ErrorValidacion) Unwrap() error {
	return e.Err
}

// errCampo es un atajo para crear un *ErrorValidacion.
func errCampo(campo string, err error) error {
	return &ErrorValidacion{Campo: campo, Err: err}
}
