package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"ecommerce/modelos"
	"ecommerce/servicios"
)

// nuevoServidorPrueba crea un servidor con los datos de ejemplo que guarda en
// una carpeta temporal (t.TempDir se borra al terminar la prueba).
func nuevoServidorPrueba(t *testing.T) (*Servidor, string) {
	t.Helper()
	tienda := servicios.NuevaTienda()
	if err := tienda.CargarDatosDemo(); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "tienda.json")
	return NuevoServidor(tienda, ruta, nil), ruta
}

// peticion ejecuta una petición contra el servidor sin abrir un puerto real
// (httptest.NewRecorder) y deserializa la respuesta en destino.
func peticion(t *testing.T, s *Servidor, metodo, ruta string, cuerpo any, esperado int, destino any) {
	t.Helper()
	var buf bytes.Buffer
	if cuerpo != nil {
		if err := json.NewEncoder(&buf).Encode(cuerpo); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, &buf)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != esperado {
		t.Fatalf("%s %s: código %d, se esperaba %d. Respuesta: %s", metodo, ruta, rec.Code, esperado, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); destino != nil && ct != "application/json; charset=utf-8" {
		t.Fatalf("%s %s: Content-Type %q", metodo, ruta, ct)
	}
	if destino != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			t.Fatalf("%s %s: la respuesta no es JSON válido: %v\n%s", metodo, ruta, err, rec.Body.String())
		}
	}
}

func TestServiciosDeProductos(t *testing.T) {
	s, _ := nuevoServidorPrueba(t)

	// 1. Consultar productos.
	var lista []modelos.ProductoDTO
	peticion(t, s, "GET", "/api/productos", nil, http.StatusOK, &lista)
	if len(lista) != 7 {
		t.Fatalf("se esperaban 7 productos, llegaron %d", len(lista))
	}

	// 2. Registrar producto.
	var nuevo modelos.ProductoDTO
	peticion(t, s, "POST", "/api/productos", ProductoEntrada{Nombre: "Monitor", Precio: 189.9, Stock: 10, CategoriaID: 1}, http.StatusCreated, &nuevo)
	if nuevo.ID != 8 || nuevo.CategoriaNombre != "Tecnología" {
		t.Errorf("producto creado incorrecto: %+v", nuevo)
	}

	// 3. Buscar producto por ID.
	var uno modelos.ProductoDTO
	peticion(t, s, "GET", "/api/productos/8", nil, http.StatusOK, &uno)
	if uno.Nombre != "Monitor" || uno.Precio != 189.9 {
		t.Errorf("búsqueda por ID incorrecta: %+v", uno)
	}

	// 4. Actualizar producto.
	peticion(t, s, "PUT", "/api/productos/8", ActualizarProductoEntrada{Nombre: "Monitor 24\"", Precio: 175}, http.StatusOK, &uno)
	if uno.Precio != 175 {
		t.Errorf("el precio debió cambiar a 175: %+v", uno)
	}

	// 5. Eliminar producto (borrado lógico).
	peticion(t, s, "DELETE", "/api/productos/8", nil, http.StatusOK, &Mensaje{})
	peticion(t, s, "GET", "/api/productos?nombre=monitor", nil, http.StatusOK, &lista)
	if len(lista) != 0 {
		t.Errorf("un producto eliminado no debe aparecer en el catálogo")
	}

	// Filtro por categoría.
	peticion(t, s, "GET", "/api/productos?categoria=2", nil, http.StatusOK, &lista)
	if len(lista) != 2 {
		t.Errorf("la categoría Hogar tiene 2 productos, llegaron %d", len(lista))
	}
}

func TestErroresSeTraducenACodigosHTTP(t *testing.T) {
	s, _ := nuevoServidorPrueba(t)
	var e ErrorAPI

	peticion(t, s, "GET", "/api/productos/99", nil, http.StatusNotFound, &e)
	peticion(t, s, "GET", "/api/productos/abc", nil, http.StatusBadRequest, &e)

	peticion(t, s, "POST", "/api/productos", ProductoEntrada{Nombre: "X", Precio: -5, Stock: 1, CategoriaID: 1}, http.StatusBadRequest, &e)
	if e.Campo != "precio" {
		t.Errorf("el error debería indicar el campo 'precio': %+v", e)
	}

	peticion(t, s, "POST", "/api/clientes", ClienteEntrada{Cedula: "1234567890", Nombres: "A", Correo: "a@b.com", Telefono: "0999999999"}, http.StatusBadRequest, &e)
	if e.Campo != "cédula" {
		t.Errorf("se esperaba error en la cédula: %+v", e)
	}

	// Cédula repetida -> 409 Conflict.
	peticion(t, s, "POST", "/api/clientes", ClienteEntrada{Cedula: "1700000001", Nombres: "A", Correo: "otro@b.com", Telefono: "0999999999"}, http.StatusConflict, &e)

	// JSON con un campo desconocido -> 400.
	peticion(t, s, "POST", "/api/categorias", map[string]string{"nombre": "X", "color": "rojo"}, http.StatusBadRequest, &e)

	// Stock insuficiente -> 409.
	peticion(t, s, "POST", "/api/clientes/1/carrito", ItemEntrada{ProductoID: 3, Cantidad: 50}, http.StatusConflict, &e)
}

func TestFlujoDeCompraPorAPI(t *testing.T) {
	s, ruta := nuevoServidorPrueba(t)

	// 6. Registrar cliente (con dirección).
	var c modelos.ClienteDTO
	peticion(t, s, "POST", "/api/clientes", ClienteEntrada{
		Cedula: "1309876546", Nombres: "María López", Correo: "maria@correo.com", Telefono: "0998887766",
		Direccion: &DireccionEntrada{Calle: "Av. Manabí 210", Ciudad: "Portoviejo"},
	}, http.StatusCreated, &c)
	if c.ID != 3 || len(c.Direcciones) != 1 || !c.Direcciones[0].Principal {
		t.Fatalf("cliente creado incorrecto: %+v", c)
	}

	// 7. Consultar clientes.
	var clientes []modelos.ClienteDTO
	peticion(t, s, "GET", "/api/clientes", nil, http.StatusOK, &clientes)
	if len(clientes) != 3 {
		t.Errorf("se esperaban 3 clientes, llegaron %d", len(clientes))
	}

	// 8. Registrar pedido con items.
	var p modelos.PedidoDTO
	peticion(t, s, "POST", "/api/pedidos", PedidoEntrada{ClienteID: 3, Items: []ItemEntrada{{2, 2}, {7, 1}}}, http.StatusCreated, &p)
	// (15.50*2 + 18) = 49.00 ; IVA 15 % = 7.35 ; total 56.35
	if p.Estado != "Pendiente" || p.Subtotal != 49 || p.IVA != 7.35 || p.Total != 56.35 {
		t.Fatalf("pedido incorrecto: %+v", p)
	}

	var prod modelos.ProductoDTO
	peticion(t, s, "GET", "/api/productos/2", nil, http.StatusOK, &prod)
	if prod.Stock != 38 {
		t.Errorf("el stock del mouse debió bajar a 38, está en %d", prod.Stock)
	}

	// Pago con tarjeta (polimorfismo: el servicio recibe la interfaz).
	var pago modelos.PagoDTO
	peticion(t, s, "POST", "/api/pedidos/1/pago", PagoEntrada{Tipo: "tarjeta", Titular: "María López", Numero: "4111 1111 1111 1111"}, http.StatusCreated, &pago)
	if pago.Metodo.Tipo != "tarjeta" || pago.Metodo.UltimosDigitos != "1111" || pago.Monto != 56.35 {
		t.Errorf("pago incorrecto: %+v", pago)
	}
	var e ErrorAPI
	peticion(t, s, "POST", "/api/pedidos/1/pago", PagoEntrada{Tipo: "contra_entrega"}, http.StatusConflict, &e)

	// Cambio de estado válido e inválido.
	peticion(t, s, "PATCH", "/api/pedidos/1/estado", EstadoEntrada{"enviado"}, http.StatusOK, &p)
	if p.Estado != "Enviado" {
		t.Errorf("el pedido debería estar Enviado: %s", p.Estado)
	}
	peticion(t, s, "POST", "/api/pedidos/1/cancelar", nil, http.StatusConflict, &e)

	// Historial de inventario y pedidos del cliente.
	var hist []modelos.MovimientoDTO
	peticion(t, s, "GET", "/api/productos/2/historial", nil, http.StatusOK, &hist)
	if len(hist) != 1 || hist[0].Tipo != "Salida" {
		t.Errorf("historial incorrecto: %+v", hist)
	}
	var pedidos []modelos.PedidoDTO
	peticion(t, s, "GET", "/api/clientes/3/pedidos", nil, http.StatusOK, &pedidos)
	if len(pedidos) != 1 {
		t.Errorf("el cliente debería tener 1 pedido")
	}

	// Los cambios hechos por la API quedaron guardados en el archivo JSON.
	guardada, err := servicios.CargarTiendaJSON(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if pg, err := guardada.Pagos.ConsultarPago(1); err != nil || pg.Monto() != 56.35 {
		t.Errorf("el pago no se guardó en el JSON: %v", err)
	}
}

func TestCarritoYCancelacion(t *testing.T) {
	s, _ := nuevoServidorPrueba(t)
	var car modelos.CarritoDTO
	peticion(t, s, "POST", "/api/clientes/2/carrito", ItemEntrada{1, 1}, http.StatusOK, &car)
	peticion(t, s, "POST", "/api/clientes/2/carrito", ItemEntrada{5, 2}, http.StatusOK, &car)
	peticion(t, s, "DELETE", "/api/clientes/2/carrito/5", nil, http.StatusOK, &car)
	if len(car.Items) != 1 || car.Total != 747.5 { // 650 + 15 % = 747.50
		t.Fatalf("carrito incorrecto: %+v", car)
	}

	var p modelos.PedidoDTO
	peticion(t, s, "POST", "/api/pedidos", PedidoEntrada{ClienteID: 2}, http.StatusCreated, &p)
	peticion(t, s, "POST", "/api/pedidos/1/cancelar", nil, http.StatusOK, &p)
	if p.Estado != "Cancelado" {
		t.Errorf("el pedido debería estar Cancelado")
	}
	var prod modelos.ProductoDTO
	peticion(t, s, "GET", "/api/productos/1", nil, http.StatusOK, &prod)
	if prod.Stock != 8 {
		t.Errorf("al cancelar el stock debió volver a 8, está en %d", prod.Stock)
	}

	var cancelados []modelos.PedidoDTO
	peticion(t, s, "GET", "/api/pedidos?estado=Cancelado", nil, http.StatusOK, &cancelados)
	if len(cancelados) != 1 {
		t.Errorf("debería haber 1 pedido cancelado")
	}
}

func TestDocumentacionEInicio(t *testing.T) {
	s, _ := nuevoServidorPrueba(t)
	var ini Inicio
	peticion(t, s, "GET", "/", nil, http.StatusOK, &ini)
	if len(ini.Servicios) < 8 {
		t.Errorf("se requieren al menos 8 servicios web, hay %d", len(ini.Servicios))
	}
	var spec map[string]any
	peticion(t, s, "GET", "/api/openapi.json", nil, http.StatusOK, &spec)
	if spec["openapi"] != "3.0.3" {
		t.Errorf("especificación OpenAPI inválida")
	}
}
