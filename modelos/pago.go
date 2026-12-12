package modelos

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// contadorComprobantes genera códigos de comprobante únicos y consecutivos.
// Se usa atomic para que sea seguro aunque se llame desde varias goroutines.
var contadorComprobantes atomic.Int64

func generarCodigo(prefijo string) string {
	n := contadorComprobantes.Add(1)
	return fmt.Sprintf("%s-%s-%05d", prefijo, time.Now().Format("20060102"), n)
}

// validarMonto es una regla común a todos los métodos de pago.
func validarMonto(monto float64) error {
	if monto <= 0 {
		return ErrMontoInvalido
	}
	return nil
}

// ---------------------------------------------------------------------------
// Implementación 1 de MetodoPago: tarjeta de crédito/débito (simulada)
// ---------------------------------------------------------------------------

// PagoTarjeta guarda solo los 4 últimos dígitos de la tarjeta: el número
// completo nunca se almacena (encapsulación aplicada a datos sensibles).
type PagoTarjeta struct {
	titular        string
	ultimosDigitos string
	cupo           float64
}

// NuevoPagoTarjeta valida el número con el algoritmo de Luhn (el que usan las
// tarjetas reales para detectar errores de digitación) y guarda solo el final.
func NuevoPagoTarjeta(titular, numero string, cupo float64) (*PagoTarjeta, error) {
	titular = strings.TrimSpace(titular)
	if titular == "" {
		return nil, errCampo("titular", ErrDatoObligatorio)
	}
	numero = strings.ReplaceAll(strings.TrimSpace(numero), " ", "")
	if !numeroLuhnValido(numero) {
		return nil, errCampo("tarjeta", ErrTarjetaInvalida)
	}
	return &PagoTarjeta{titular: titular, ultimosDigitos: numero[len(numero)-4:], cupo: cupo}, nil
}

func (t *PagoTarjeta) Nombre() string {
	return fmt.Sprintf("Tarjeta ****%s (%s)", t.ultimosDigitos, t.titular)
}

// Procesar simula el cobro: se rechaza si el monto supera el cupo disponible.
func (t *PagoTarjeta) Procesar(monto float64) (string, error) {
	if err := validarMonto(monto); err != nil {
		return "", err
	}
	if monto > t.cupo {
		return "", fmt.Errorf("%w: cupo disponible $%.2f", ErrPagoRechazado, t.cupo)
	}
	t.cupo = Redondear(t.cupo - monto)
	return generarCodigo("TAR"), nil
}

// numeroLuhnValido: desde el último dígito hacia la izquierda, se duplica uno
// de cada dos dígitos (restando 9 si pasa de 9); la suma total debe ser
// múltiplo de 10.
func numeroLuhnValido(numero string) bool {
	if len(numero) < 13 || len(numero) > 19 {
		return false
	}
	suma := 0
	duplicar := false
	for i := len(numero) - 1; i >= 0; i-- {
		c := numero[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if duplicar {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		suma += d
		duplicar = !duplicar
	}
	return suma%10 == 0
}

// ---------------------------------------------------------------------------
// Implementación 2 de MetodoPago: transferencia bancaria (simulada)
// ---------------------------------------------------------------------------

type PagoTransferencia struct {
	banco      string
	referencia string
}

func NuevoPagoTransferencia(banco, referencia string) (*PagoTransferencia, error) {
	banco, referencia = strings.TrimSpace(banco), strings.TrimSpace(referencia)
	if banco == "" {
		return nil, errCampo("banco", ErrDatoObligatorio)
	}
	if len(referencia) < 6 {
		return nil, errCampo("referencia de transferencia", fmt.Errorf("debe tener al menos 6 caracteres"))
	}
	return &PagoTransferencia{banco: banco, referencia: referencia}, nil
}

func (t *PagoTransferencia) Nombre() string {
	return fmt.Sprintf("Transferencia %s (ref. %s)", t.banco, t.referencia)
}

func (t *PagoTransferencia) Procesar(monto float64) (string, error) {
	if err := validarMonto(monto); err != nil {
		return "", err
	}
	return generarCodigo("TRF"), nil
}

// ---------------------------------------------------------------------------
// Implementación 3 de MetodoPago: pago contra entrega
// ---------------------------------------------------------------------------

// MontoMaximoContraEntrega limita el efectivo que maneja el repartidor.
const MontoMaximoContraEntrega = 300.0

type PagoContraEntrega struct{}

func (PagoContraEntrega) Nombre() string { return "Pago contra entrega" }

func (PagoContraEntrega) Procesar(monto float64) (string, error) {
	if err := validarMonto(monto); err != nil {
		return "", err
	}
	if monto > MontoMaximoContraEntrega {
		return "", fmt.Errorf("%w: contra entrega admite hasta $%.2f", ErrPagoRechazado, MontoMaximoContraEntrega)
	}
	return generarCodigo("CE"), nil
}

// ---------------------------------------------------------------------------
// Pago: registro del cobro de un pedido
// ---------------------------------------------------------------------------

// Pago se asocia a un pedido y USA un MetodoPago. Como el campo es del tipo
// interfaz, Pago funciona igual con cualquiera de las tres implementaciones
// (polimorfismo).
type Pago struct {
	id          int
	pedidoID    int
	monto       float64
	metodo      MetodoPago
	comprobante string
	fecha       time.Time
}

// NuevoPago procesa el cobro con el método recibido; si el método lo rechaza,
// el error se propaga y no se crea el pago.
func NuevoPago(id, pedidoID int, monto float64, metodo MetodoPago) (*Pago, error) {
	if metodo == nil {
		return nil, errCampo("método de pago", ErrDatoObligatorio)
	}
	codigo, err := metodo.Procesar(monto)
	if err != nil {
		return nil, fmt.Errorf("no se pudo procesar el pago con %s: %w", metodo.Nombre(), err)
	}
	return &Pago{id: id, pedidoID: pedidoID, monto: Redondear(monto), metodo: metodo, comprobante: codigo, fecha: time.Now()}, nil
}

func (p *Pago) ID() int                   { return p.id }
func (p *Pago) PedidoID() int             { return p.pedidoID }
func (p *Pago) Monto() float64            { return p.monto }
func (p *Pago) Metodo() MetodoPago        { return p.metodo }
func (p *Pago) CodigoComprobante() string { return p.comprobante }
func (p *Pago) Fecha() time.Time          { return p.fecha }

// Comprobante arma el texto que se muestra en consola.
func (p *Pago) Comprobante() string {
	var b strings.Builder
	linea := strings.Repeat("-", 44)
	b.WriteString(linea + "\n")
	b.WriteString("          COMPROBANTE DE PAGO\n")
	b.WriteString(linea + "\n")
	fmt.Fprintf(&b, "Comprobante : %s\n", p.comprobante)
	fmt.Fprintf(&b, "Pedido      : #%d\n", p.pedidoID)
	fmt.Fprintf(&b, "Método      : %s\n", p.metodo.Nombre())
	fmt.Fprintf(&b, "Fecha       : %s\n", p.fecha.Format("02/01/2006 15:04:05"))
	fmt.Fprintf(&b, "Monto       : $%.2f\n", p.monto)
	b.WriteString(linea)
	return b.String()
}
