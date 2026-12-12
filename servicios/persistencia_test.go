package servicios

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"ecommerce/modelos"
)

// TestGuardarYCargarJSON comprueba que, después de guardar y volver a cargar,
// la tienda conserva productos, clientes, pedidos, pagos e historial.
func TestGuardarYCargarJSON(t *testing.T) {
	original := tiendaPrueba(t)
	_ = original.Carritos.Agregar(1, 2, 2)
	pedido, err := original.Pedidos.GenerarPedido(1)
	if err != nil {
		t.Fatal(err)
	}
	tarjeta, _ := modelos.NuevoPagoTarjeta("Ana Pérez", "4111111111111111", 500)
	if _, err := original.Pagos.PagarPedido(pedido.ID(), tarjeta); err != nil {
		t.Fatal(err)
	}
	_ = original.Catalogo.DesactivarProducto(6)

	ruta := filepath.Join(t.TempDir(), "datos", "tienda.json")
	if err := original.GuardarJSON(ruta); err != nil {
		t.Fatal(err)
	}
	cargada, err := CargarTiendaJSON(ruta)
	if err != nil {
		t.Fatal(err)
	}

	if n := len(cargada.Catalogo.TodosLosProductos()); n != 7 {
		t.Errorf("se esperaban 7 productos, hay %d", n)
	}
	if p, _ := cargada.Catalogo.BuscarProducto(6); p.Activo() {
		t.Error("el producto 6 debería seguir desactivado")
	}
	if s, _ := cargada.Inventario.ConsultarStock(2); s != 38 {
		t.Errorf("el stock del mouse debería ser 38, es %d", s)
	}
	if _, err := cargada.Clientes.BuscarPorCorreo("luis.torres@correo.com"); err != nil {
		t.Errorf("los índices de clientes deben reconstruirse: %v", err)
	}
	p, err := cargada.Pedidos.Buscar(pedido.ID())
	if err != nil || p.Estado() != modelos.Pagado || p.Total() != pedido.Total() {
		t.Fatalf("pedido mal restaurado: %v %v", p, err)
	}
	pago, err := cargada.Pagos.ConsultarPago(pedido.ID())
	if err != nil || pago.Metodo().Nombre() != tarjeta.Nombre() {
		t.Errorf("pago mal restaurado: %v", err)
	}
	if h := cargada.Inventario.Historial(2); len(h) != 1 {
		t.Errorf("el historial del mouse debería tener 1 movimiento, tiene %d", len(h))
	}

	// Los IDs continúan después de los cargados.
	nuevo, err := cargada.Catalogo.RegistrarProducto("Webcam", "", 30, 5, 1)
	if err != nil || nuevo.ID() != 8 {
		t.Errorf("el siguiente producto debería tener ID 8: %v %v", nuevo, err)
	}
	if _, err := cargada.Pagos.PagarPedido(pedido.ID(), modelos.PagoContraEntrega{}); !errors.Is(err, ErrYaPagado) {
		t.Errorf("el pago restaurado debe impedir pagar dos veces: %v", err)
	}
}

func TestJSONDeEntidad(t *testing.T) {
	tienda := tiendaPrueba(t)
	p, _ := tienda.Catalogo.BuscarProducto(1)
	datos, err := json.Marshal(p) // usa Producto.MarshalJSON
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(datos, &m)
	if m["nombre"] != "Laptop 14 pulgadas" || m["precio"] != 650.0 || m["stock"] != 8.0 {
		t.Errorf("JSON del producto incorrecto: %s", datos)
	}
}

func TestCargarArchivoInvalido(t *testing.T) {
	dir := t.TempDir()
	if _, err := CargarTiendaJSON(filepath.Join(dir, "no_existe.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("se esperaba os.ErrNotExist: %v", err)
	}

	malo := filepath.Join(dir, "malo.json")
	_ = os.WriteFile(malo, []byte(`{"version": 1, "productos": [`), 0o644)
	if _, err := CargarTiendaJSON(malo); err == nil {
		t.Error("un JSON mal formado debe producir un error")
	}

	// Un precio negativo escrito a mano en el archivo se rechaza.
	invalido := filepath.Join(dir, "invalido.json")
	_ = os.WriteFile(invalido, []byte(`{"version":1,"categorias":[{"id":1,"nombre":"A","activa":true}],
		"productos":[{"id":1,"nombre":"X","precio":-3,"stock":1,"categoria_id":1,"activo":true}]}`), 0o644)
	if _, err := CargarTiendaJSON(invalido); !errors.Is(err, modelos.ErrPrecioInvalido) {
		t.Errorf("se esperaba ErrPrecioInvalido: %v", err)
	}

	// Si el archivo no existe, CargarODemo usa los datos de ejemplo.
	tienda, desdeArchivo, err := CargarODemo(filepath.Join(dir, "nuevo.json"))
	if err != nil || desdeArchivo || len(tienda.Clientes.Listar()) != 2 {
		t.Errorf("CargarODemo debería cargar los datos de ejemplo: %v", err)
	}
}
