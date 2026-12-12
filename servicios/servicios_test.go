package servicios

import (
	"errors"
	"testing"

	"ecommerce/modelos"
)

func tiendaPrueba(t *testing.T) *Tienda {
	t.Helper()
	tienda := NuevaTienda()
	if err := tienda.CargarDatosDemo(); err != nil {
		t.Fatal(err)
	}
	return tienda
}

func TestClientesDuplicados(t *testing.T) {
	tienda := tiendaPrueba(t)
	if _, err := tienda.Clientes.Registrar("1700000001", "Otra", "otra@correo.com", "0990000000"); !errors.Is(err, ErrDuplicado) {
		t.Errorf("cédula repetida debería fallar con ErrDuplicado: %v", err)
	}
	if _, err := tienda.Clientes.BuscarPorCorreo("ANA.PEREZ@correo.com"); err != nil {
		t.Errorf("la búsqueda por correo no debería distinguir mayúsculas: %v", err)
	}
}

func TestFlujoCompletoDeCompra(t *testing.T) {
	tienda := tiendaPrueba(t)
	const clienteID, mouseID = 1, 2

	stockInicial, _ := tienda.Inventario.ConsultarStock(mouseID)
	if err := tienda.Carritos.Agregar(clienteID, mouseID, 3); err != nil {
		t.Fatal(err)
	}
	pedido, err := tienda.Pedidos.GenerarPedido(clienteID)
	if err != nil {
		t.Fatal(err)
	}
	if stock, _ := tienda.Inventario.ConsultarStock(mouseID); stock != stockInicial-3 {
		t.Errorf("el stock debió bajar de %d a %d, quedó en %d", stockInicial, stockInicial-3, stock)
	}
	if carrito, _ := tienda.Carritos.Obtener(clienteID); !carrito.EstaVacio() {
		t.Error("el carrito debería vaciarse al generar el pedido")
	}

	transf, _ := modelos.NuevoPagoTransferencia("Banco Demo", "ABC123456")
	if _, err := tienda.Pagos.PagarPedido(pedido.ID(), transf); err != nil {
		t.Fatal(err)
	}
	if pedido.Estado() != modelos.Pagado {
		t.Errorf("el pedido debería estar Pagado, está %s", pedido.Estado())
	}
	if _, err := tienda.Pagos.PagarPedido(pedido.ID(), modelos.PagoContraEntrega{}); !errors.Is(err, ErrYaPagado) {
		t.Errorf("no se debe poder pagar dos veces: %v", err)
	}
	if hist := tienda.Inventario.Historial(mouseID); len(hist) != 1 || hist[0].Tipo() != modelos.Salida {
		t.Errorf("debería existir un movimiento de salida: %v", hist)
	}
}

func TestCancelarReponeStock(t *testing.T) {
	tienda := tiendaPrueba(t)
	const clienteID, laptopID = 2, 1
	stockInicial, _ := tienda.Inventario.ConsultarStock(laptopID)

	_ = tienda.Carritos.Agregar(clienteID, laptopID, 2)
	pedido, err := tienda.Pedidos.GenerarPedido(clienteID)
	if err != nil {
		t.Fatal(err)
	}
	if err := tienda.Pedidos.Cancelar(pedido.ID()); err != nil {
		t.Fatal(err)
	}
	if stock, _ := tienda.Inventario.ConsultarStock(laptopID); stock != stockInicial {
		t.Errorf("al cancelar el stock debería volver a %d, está en %d", stockInicial, stock)
	}
	if _, err := tienda.Pagos.PagarPedido(pedido.ID(), modelos.PagoContraEntrega{}); !errors.Is(err, modelos.ErrTransicionInvalida) {
		t.Errorf("un pedido cancelado no debería poder pagarse: %v", err)
	}
}

func TestPedidoNoDescuentaStockSiUnaLineaFalla(t *testing.T) {
	tienda := tiendaPrueba(t)
	const clienteID, mouseID, sabanasID = 1, 2, 6
	_ = tienda.Carritos.Agregar(clienteID, mouseID, 1)
	_ = tienda.Carritos.Agregar(clienteID, sabanasID, 3)
	// Otro proceso deja las sábanas sin stock antes de confirmar el pedido.
	_ = tienda.Inventario.Ajustar(sabanasID, 1, "conteo físico")

	stockMouse, _ := tienda.Inventario.ConsultarStock(mouseID)
	if _, err := tienda.Pedidos.GenerarPedido(clienteID); !errors.Is(err, modelos.ErrStockInsuficiente) {
		t.Fatalf("se esperaba ErrStockInsuficiente, se obtuvo %v", err)
	}
	if s, _ := tienda.Inventario.ConsultarStock(mouseID); s != stockMouse {
		t.Errorf("el stock del mouse no debió cambiar: antes %d, después %d", stockMouse, s)
	}
}

func TestAlertasYFiltros(t *testing.T) {
	tienda := tiendaPrueba(t)
	bajos := tienda.Inventario.AlertasStockBajo() // mínimo 5: teclado (4) y sábanas (3)
	if len(bajos) != 2 || bajos[0].Stock() > bajos[1].Stock() {
		t.Errorf("se esperaban 2 alertas ordenadas por stock, se obtuvo %v", bajos)
	}
	if n := len(tienda.Catalogo.FiltrarPorCategoria(1)); n != 4 {
		t.Errorf("la categoría Tecnología debería tener 4 productos, tiene %d", n)
	}
	_ = tienda.Catalogo.DesactivarProducto(2)
	if n := len(tienda.Catalogo.BuscarPorNombre("mouse")); n != 0 {
		t.Errorf("un producto desactivado no debe aparecer en búsquedas (%d)", n)
	}
	if _, err := tienda.Catalogo.BuscarProducto(99); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("se esperaba ErrNoEncontrado: %v", err)
	}
}
