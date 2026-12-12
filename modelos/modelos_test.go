package modelos

import (
	"errors"
	"testing"
)

func categoriaPrueba(t *testing.T) *Categoria {
	t.Helper()
	c, err := NuevaCategoria(1, "Tecnología", "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestValidarCedula(t *testing.T) {
	// Prueba en tabla: cada caso tiene la cédula y si debe ser válida.
	casos := []struct {
		cedula string
		valida bool
	}{
		{"1700000001", true},
		{"0102030400", true},
		{"0912345675", true},
		{"0912345674", false}, // dígito verificador incorrecto
		{"2512345678", false}, // provincia 25 no existe
		{"1762345678", false}, // tercer dígito >= 6
		{"17000000", false},   // menos de 10 dígitos
		{"17000000A1", false}, // contiene letras
	}
	for _, c := range casos {
		err := ValidarCedula(c.cedula)
		if (err == nil) != c.valida {
			t.Errorf("ValidarCedula(%q) = %v, se esperaba válida=%v", c.cedula, err, c.valida)
		}
		if err != nil && !errors.Is(err, ErrCedulaInvalida) {
			t.Errorf("el error debería envolver ErrCedulaInvalida: %v", err)
		}
	}
}

func TestNuevoClienteValidaCorreoYTelefono(t *testing.T) {
	if _, err := NuevoCliente(1, "1700000001", "Ana", "ana@", "0991234567"); !errors.Is(err, ErrCorreoInvalido) {
		t.Errorf("se esperaba ErrCorreoInvalido, se obtuvo %v", err)
	}
	if _, err := NuevoCliente(1, "1700000001", "Ana", "ana@correo.com", "09-91"); !errors.Is(err, ErrTelefonoInvalido) {
		t.Errorf("se esperaba ErrTelefonoInvalido, se obtuvo %v", err)
	}
	var ev *ErrorValidacion
	_, err := NuevoCliente(1, "1700000001", "", "ana@correo.com", "0991234567")
	if !errors.As(err, &ev) || ev.Campo != "nombres" {
		t.Errorf("se esperaba un ErrorValidacion del campo nombres, se obtuvo %v", err)
	}
}

func TestDireccionesEncapsuladas(t *testing.T) {
	c, _ := NuevoCliente(1, "1700000001", "Ana", "ana@correo.com", "0991234567")
	d1, _ := NuevaDireccion("Calle 1", "Quito", "", "")
	d2, _ := NuevaDireccion("Calle 2", "Quito", "", "")
	c.AgregarDireccion(d1)
	c.AgregarDireccion(d2)

	copia := c.Direcciones()
	copia[0] = Direccion{} // modificar la copia no debe afectar al cliente
	if p, _ := c.DireccionPrincipal(); p.Calle() != "Calle 1" {
		t.Errorf("la dirección principal debería seguir siendo 'Calle 1', es %q", p.Calle())
	}
	if err := c.MarcarPrincipal(1); err != nil {
		t.Fatal(err)
	}
	if p, _ := c.DireccionPrincipal(); p.Calle() != "Calle 2" {
		t.Errorf("la principal debería ser 'Calle 2', es %q", p.Calle())
	}
	if err := c.MarcarPrincipal(5); !errors.Is(err, ErrIndiceInvalido) {
		t.Errorf("se esperaba ErrIndiceInvalido, se obtuvo %v", err)
	}
}

func TestProductoValidaciones(t *testing.T) {
	cat := categoriaPrueba(t)
	if _, err := NuevoProducto(1, "Mouse", "", 0, 5, cat); !errors.Is(err, ErrPrecioInvalido) {
		t.Errorf("se esperaba ErrPrecioInvalido, se obtuvo %v", err)
	}
	p, err := NuevoProducto(1, "Mouse", "", 10, 5, cat)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.DescontarStock(6); !errors.Is(err, ErrStockInsuficiente) {
		t.Errorf("se esperaba ErrStockInsuficiente, se obtuvo %v", err)
	}
	if p.Stock() != 5 {
		t.Errorf("un descuento fallido no debe cambiar el stock; stock = %d", p.Stock())
	}
	if err := p.AplicarDescuento(20); err != nil || p.Precio() != 8 {
		t.Errorf("descuento del 20%% sobre 10 debería dar 8, dio %.2f (err %v)", p.Precio(), err)
	}
}

func TestCarritoTotales(t *testing.T) {
	cat := categoriaPrueba(t)
	cli, _ := NuevoCliente(1, "1700000001", "Ana", "ana@correo.com", "0991234567")
	p1, _ := NuevoProducto(1, "Mouse", "", 15.50, 10, cat)
	p2, _ := NuevoProducto(2, "Teclado", "", 48.90, 2, cat)

	c := NuevoCarrito(cli)
	if err := c.Agregar(p1, 2); err != nil {
		t.Fatal(err)
	}
	if err := c.Agregar(p2, 1); err != nil {
		t.Fatal(err)
	}
	if err := c.Agregar(p2, 2); !errors.Is(err, ErrStockInsuficiente) {
		t.Errorf("agregar 1+2 teclados con stock 2 debería fallar, se obtuvo %v", err)
	}
	// subtotal = 2*15.50 + 48.90 = 79.90 ; IVA 15% = 11.99 ; total = 91.89
	if c.Subtotal() != 79.90 || c.Impuesto(IVA) != 11.99 || c.Total(IVA) != 91.89 {
		t.Errorf("totales incorrectos: %.2f / %.2f / %.2f", c.Subtotal(), c.Impuesto(IVA), c.Total(IVA))
	}
	if err := c.Quitar(1); err != nil {
		t.Fatal(err)
	}
	if items := c.Items(); len(items) != 1 || items[0].Producto().ID() != 2 {
		t.Errorf("después de quitar el mouse solo debería quedar el teclado: %+v", items)
	}
}

func TestTransicionesDePedido(t *testing.T) {
	cat := categoriaPrueba(t)
	cli, _ := NuevoCliente(1, "1700000001", "Ana", "ana@correo.com", "0991234567")
	prod, _ := NuevoProducto(1, "Mouse", "", 10, 10, cat)
	carrito := NuevoCarrito(cli)
	_ = carrito.Agregar(prod, 1)
	dir, _ := NuevaDireccion("Calle 1", "Quito", "", "")

	p, err := NuevoPedido(1, carrito, dir, IVA)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.CambiarEstado(Enviado); !errors.Is(err, ErrTransicionInvalida) {
		t.Errorf("Pendiente -> Enviado no debería permitirse: %v", err)
	}
	for _, e := range []EstadoPedido{Pagado, Enviado, Entregado} {
		if err := p.CambiarEstado(e); err != nil {
			t.Fatalf("transición a %s debería ser válida: %v", e, err)
		}
	}
	if err := p.Cancelar(); !errors.Is(err, ErrPedidoNoCancelable) {
		t.Errorf("un pedido entregado no debería poder cancelarse: %v", err)
	}
}

func TestMetodosDePago(t *testing.T) {
	// Las tres implementaciones se usan a través de la misma interfaz.
	tarjeta, err := NuevoPagoTarjeta("Ana Pérez", "4111 1111 1111 1111", 100)
	if err != nil {
		t.Fatal(err)
	}
	transf, err := NuevoPagoTransferencia("Banco Demo", "REF123456")
	if err != nil {
		t.Fatal(err)
	}
	metodos := []MetodoPago{tarjeta, transf, PagoContraEntrega{}}
	for _, m := range metodos {
		codigo, err := m.Procesar(50)
		if err != nil || codigo == "" {
			t.Errorf("%s debería procesar $50: código=%q err=%v", m.Nombre(), codigo, err)
		}
	}
	if _, err := tarjeta.Procesar(60); !errors.Is(err, ErrPagoRechazado) {
		t.Errorf("la tarjeta ya no tiene cupo para $60: %v", err)
	}
	if _, err := (PagoContraEntrega{}).Procesar(500); !errors.Is(err, ErrPagoRechazado) {
		t.Errorf("contra entrega no admite $500: %v", err)
	}
	if _, err := NuevoPagoTarjeta("Ana", "4111111111111112", 100); !errors.Is(err, ErrTarjetaInvalida) {
		t.Errorf("número que no cumple Luhn debería rechazarse: %v", err)
	}
	if tarjeta.Nombre() != "Tarjeta ****1111 (Ana Pérez)" {
		t.Errorf("solo deben mostrarse los últimos 4 dígitos: %s", tarjeta.Nombre())
	}
}
