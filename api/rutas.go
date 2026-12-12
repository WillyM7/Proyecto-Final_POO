package api

import (
	_ "embed"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"ecommerce/modelos"
)

// Documentación OpenAPI y página de Swagger UI incluidas dentro del ejecutable
// con la directiva go:embed (no hace falta copiar archivos aparte).
var (
	//go:embed openapi.json
	especificacionOpenAPI []byte
	//go:embed swagger.html
	paginaSwagger []byte
)

// registrarRutas asocia cada servicio web con su método HTTP y su ruta.
func (s *Servidor) registrarRutas() {
	m := s.mux

	// Inicio y documentación.
	m.HandleFunc("GET /{$}", s.lectura(s.inicio))
	m.HandleFunc("GET /api", s.lectura(s.inicio))
	m.HandleFunc("GET /api/openapi.json", servirArchivo(especificacionOpenAPI, "application/json; charset=utf-8"))
	m.HandleFunc("GET /api/docs", servirArchivo(paginaSwagger, "text/html; charset=utf-8"))

	// Módulo 1: productos y categorías.
	m.HandleFunc("GET /api/productos", s.lectura(s.listarProductos))
	m.HandleFunc("GET /api/productos/{id}", s.lectura(s.buscarProducto))
	m.HandleFunc("POST /api/productos", s.escritura(s.registrarProducto))
	m.HandleFunc("PUT /api/productos/{id}", s.escritura(s.actualizarProducto))
	m.HandleFunc("DELETE /api/productos/{id}", s.escritura(s.eliminarProducto))
	m.HandleFunc("GET /api/categorias", s.lectura(s.listarCategorias))
	m.HandleFunc("POST /api/categorias", s.escritura(s.crearCategoria))

	// Módulo 2: clientes.
	m.HandleFunc("GET /api/clientes", s.lectura(s.listarClientes))
	m.HandleFunc("GET /api/clientes/{id}", s.lectura(s.buscarCliente))
	m.HandleFunc("POST /api/clientes", s.escritura(s.registrarCliente))
	m.HandleFunc("POST /api/clientes/{id}/direcciones", s.escritura(s.agregarDireccion))

	// Módulo 3: carrito de compras.
	m.HandleFunc("GET /api/clientes/{id}/carrito", s.lectura(s.verCarrito))
	m.HandleFunc("POST /api/clientes/{id}/carrito", s.escritura(s.agregarAlCarrito))
	m.HandleFunc("DELETE /api/clientes/{id}/carrito/{productoId}", s.escritura(s.quitarDelCarrito))

	// Módulo 4: pedidos.
	m.HandleFunc("GET /api/pedidos", s.lectura(s.listarPedidos))
	m.HandleFunc("GET /api/pedidos/{id}", s.lectura(s.buscarPedido))
	m.HandleFunc("GET /api/clientes/{id}/pedidos", s.lectura(s.pedidosDeCliente))
	m.HandleFunc("POST /api/pedidos", s.escritura(s.registrarPedido))
	m.HandleFunc("PATCH /api/pedidos/{id}/estado", s.escritura(s.cambiarEstadoPedido))
	m.HandleFunc("POST /api/pedidos/{id}/cancelar", s.escritura(s.cancelarPedido))

	// Módulo 5: inventario.
	m.HandleFunc("GET /api/inventario/alertas", s.lectura(s.alertasStock))
	m.HandleFunc("POST /api/productos/{id}/reponer", s.escritura(s.reponerStock))
	m.HandleFunc("GET /api/productos/{id}/historial", s.lectura(s.historialProducto))

	// Módulo 6: pagos.
	m.HandleFunc("POST /api/pedidos/{id}/pago", s.escritura(s.pagarPedido))
	m.HandleFunc("GET /api/pedidos/{id}/pago", s.lectura(s.consultarPago))
	m.HandleFunc("GET /api/pagos", s.lectura(s.listarPagos))
}

func servirArchivo(contenido []byte, tipo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", tipo)
		_, _ = w.Write(contenido)
	}
}

// ---------------------- Cuerpos JSON de entrada ----------------------------
// Las etiquetas `json:"..."` indican el nombre de cada campo en el JSON.

type ProductoEntrada struct {
	Nombre      string  `json:"nombre"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
	Stock       int     `json:"stock"`
	CategoriaID int     `json:"categoria_id"`
}

type ActualizarProductoEntrada struct {
	Nombre      string  `json:"nombre"`
	Descripcion string  `json:"descripcion"`
	Precio      float64 `json:"precio"`
}

type CategoriaEntrada struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

type DireccionEntrada struct {
	Calle      string `json:"calle"`
	Ciudad     string `json:"ciudad"`
	Provincia  string `json:"provincia"`
	Referencia string `json:"referencia"`
}

type ClienteEntrada struct {
	Cedula    string            `json:"cedula"`
	Nombres   string            `json:"nombres"`
	Correo    string            `json:"correo"`
	Telefono  string            `json:"telefono"`
	Direccion *DireccionEntrada `json:"direccion,omitempty"` // opcional
}

type ItemEntrada struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

// PedidoEntrada: si se envían items, reemplazan el contenido del carrito del
// cliente; si no, el pedido se genera con lo que ya tiene en el carrito.
type PedidoEntrada struct {
	ClienteID int           `json:"cliente_id"`
	Items     []ItemEntrada `json:"items,omitempty"`
}

type EstadoEntrada struct {
	Estado string `json:"estado"`
}

type StockEntrada struct {
	Cantidad int    `json:"cantidad"`
	Motivo   string `json:"motivo"`
}

// PagoEntrada sirve para los tres métodos de pago; según "tipo" se usan
// unos campos u otros.
type PagoEntrada struct {
	Tipo       string  `json:"tipo"` // tarjeta | transferencia | contra_entrega
	Titular    string  `json:"titular,omitempty"`
	Numero     string  `json:"numero,omitempty"`
	Cupo       float64 `json:"cupo,omitempty"`
	Banco      string  `json:"banco,omitempty"`
	Referencia string  `json:"referencia,omitempty"`
}

// CupoTarjetaSimulado se usa cuando la petición no indica el cupo.
const CupoTarjetaSimulado = 1500.0

// metodoPago construye la implementación de la interfaz MetodoPago pedida.
func (p PagoEntrada) metodoPago() (modelos.MetodoPago, error) {
	switch strings.ToLower(strings.TrimSpace(p.Tipo)) {
	case "tarjeta":
		cupo := p.Cupo
		if cupo <= 0 {
			cupo = CupoTarjetaSimulado
		}
		return modelos.NuevoPagoTarjeta(p.Titular, p.Numero, cupo)
	case "transferencia":
		return modelos.NuevoPagoTransferencia(p.Banco, p.Referencia)
	case "contra_entrega", "contraentrega":
		return modelos.PagoContraEntrega{}, nil
	}
	return nil, fmt.Errorf("%w: tipo de pago '%s' (use tarjeta, transferencia o contra_entrega)", errPeticion, p.Tipo)
}

// ------------------------------ Inicio --------------------------------------

type ServicioInfo struct {
	Metodo      string `json:"metodo"`
	Ruta        string `json:"ruta"`
	Descripcion string `json:"descripcion"`
}

// Servicios lista todos los servicios web disponibles (se muestra en GET /).
var Servicios = []ServicioInfo{
	{"GET", "/api/productos", "Consultar productos (filtros ?nombre= y ?categoria=)"},
	{"GET", "/api/productos/{id}", "Buscar producto por ID"},
	{"POST", "/api/productos", "Registrar producto"},
	{"PUT", "/api/productos/{id}", "Actualizar producto"},
	{"DELETE", "/api/productos/{id}", "Eliminar (desactivar) producto"},
	{"GET", "/api/categorias", "Consultar categorías"},
	{"POST", "/api/categorias", "Registrar categoría"},
	{"GET", "/api/clientes", "Consultar clientes"},
	{"GET", "/api/clientes/{id}", "Buscar cliente por ID (o ?cedula= en /api/clientes)"},
	{"POST", "/api/clientes", "Registrar cliente"},
	{"POST", "/api/clientes/{id}/direcciones", "Agregar dirección de envío"},
	{"GET", "/api/clientes/{id}/carrito", "Ver carrito del cliente"},
	{"POST", "/api/clientes/{id}/carrito", "Agregar producto al carrito"},
	{"DELETE", "/api/clientes/{id}/carrito/{productoId}", "Quitar producto del carrito"},
	{"GET", "/api/clientes/{id}/pedidos", "Pedidos de un cliente"},
	{"GET", "/api/pedidos", "Consultar pedidos (filtro ?estado=)"},
	{"GET", "/api/pedidos/{id}", "Buscar pedido por ID"},
	{"POST", "/api/pedidos", "Registrar pedido (compra)"},
	{"PATCH", "/api/pedidos/{id}/estado", "Cambiar estado del pedido"},
	{"POST", "/api/pedidos/{id}/cancelar", "Cancelar pedido y reponer stock"},
	{"POST", "/api/pedidos/{id}/pago", "Pagar pedido"},
	{"GET", "/api/pedidos/{id}/pago", "Consultar pago de un pedido"},
	{"GET", "/api/pagos", "Consultar todos los pagos"},
	{"GET", "/api/inventario/alertas", "Productos con stock bajo"},
	{"POST", "/api/productos/{id}/reponer", "Reponer stock"},
	{"GET", "/api/productos/{id}/historial", "Historial de movimientos de inventario"},
}

type Inicio struct {
	Sistema       string         `json:"sistema"`
	Version       string         `json:"version"`
	Documentacion string         `json:"documentacion"`
	Servicios     []ServicioInfo `json:"servicios"`
}

func (s *Servidor) inicio(_ *http.Request) (int, any, error) {
	return http.StatusOK, Inicio{
		Sistema:       "Sistema de Gestión de E-commerce - Proyecto Final POO",
		Version:       "1.0",
		Documentacion: "/api/docs",
		Servicios:     Servicios,
	}, nil
}

// ---------------------- Módulo 1: productos y categorías --------------------

func (s *Servidor) listarProductos(r *http.Request) (int, any, error) {
	cat := s.tienda.Catalogo
	productos := cat.ListarProductos()
	if texto := r.URL.Query().Get("nombre"); texto != "" {
		productos = cat.BuscarPorNombre(texto)
	}
	if c := r.URL.Query().Get("categoria"); c != "" {
		id, err := strconv.Atoi(c)
		if err != nil {
			return 0, nil, fmt.Errorf("%w: categoria debe ser un número", errPeticion)
		}
		filtrados := productos[:0:0]
		for _, p := range productos {
			if p.Categoria().ID() == id {
				filtrados = append(filtrados, p)
			}
		}
		productos = filtrados
	}
	return http.StatusOK, productos, nil
}

func (s *Servidor) buscarProducto(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Catalogo.BuscarProducto(id)
	return http.StatusOK, p, err
}

func (s *Servidor) registrarProducto(r *http.Request) (int, any, error) {
	var e ProductoEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Catalogo.RegistrarProducto(e.Nombre, e.Descripcion, e.Precio, e.Stock, e.CategoriaID)
	return http.StatusCreated, p, err
}

func (s *Servidor) actualizarProducto(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var e ActualizarProductoEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Catalogo.ActualizarProducto(id, e.Nombre, e.Descripcion, e.Precio); err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Catalogo.BuscarProducto(id)
	return http.StatusOK, p, err
}

// eliminarProducto hace un borrado LÓGICO: el producto se desactiva y deja de
// aparecer en el catálogo, pero se conserva porque los pedidos anteriores lo
// referencian.
func (s *Servidor) eliminarProducto(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Catalogo.DesactivarProducto(id); err != nil {
		return 0, nil, err
	}
	return http.StatusOK, Mensaje{fmt.Sprintf("producto %d eliminado del catálogo", id)}, nil
}

func (s *Servidor) listarCategorias(_ *http.Request) (int, any, error) {
	return http.StatusOK, s.tienda.Catalogo.ListarCategorias(), nil
}

func (s *Servidor) crearCategoria(r *http.Request) (int, any, error) {
	var e CategoriaEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	c, err := s.tienda.Catalogo.CrearCategoria(e.Nombre, e.Descripcion)
	return http.StatusCreated, c, err
}

// ----------------------------- Módulo 2: clientes ---------------------------

func (s *Servidor) listarClientes(r *http.Request) (int, any, error) {
	if cedula := r.URL.Query().Get("cedula"); cedula != "" {
		c, err := s.tienda.Clientes.BuscarPorCedula(cedula)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, []*modelos.Cliente{c}, nil
	}
	return http.StatusOK, s.tienda.Clientes.Listar(), nil
}

func (s *Servidor) buscarCliente(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	c, err := s.tienda.Clientes.Buscar(id)
	return http.StatusOK, c, err
}

func (s *Servidor) registrarCliente(r *http.Request) (int, any, error) {
	var e ClienteEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	// Si viene una dirección, se valida ANTES de registrar al cliente para no
	// dejar un cliente creado a medias.
	if e.Direccion != nil {
		d := e.Direccion
		if _, err := modelos.NuevaDireccion(d.Calle, d.Ciudad, d.Provincia, d.Referencia); err != nil {
			return 0, nil, err
		}
	}
	c, err := s.tienda.Clientes.Registrar(e.Cedula, e.Nombres, e.Correo, e.Telefono)
	if err != nil {
		return 0, nil, err
	}
	if d := e.Direccion; d != nil {
		if err := s.tienda.Clientes.AgregarDireccion(c.ID(), d.Calle, d.Ciudad, d.Provincia, d.Referencia); err != nil {
			return 0, nil, err
		}
	}
	return http.StatusCreated, c, nil
}

func (s *Servidor) agregarDireccion(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var d DireccionEntrada
	if err := leerJSON(r, &d); err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Clientes.AgregarDireccion(id, d.Calle, d.Ciudad, d.Provincia, d.Referencia); err != nil {
		return 0, nil, err
	}
	c, err := s.tienda.Clientes.Buscar(id)
	return http.StatusCreated, c, err
}

// --------------------------- Módulo 3: carrito ------------------------------

func (s *Servidor) carritoDTO(clienteID int) (modelos.CarritoDTO, error) {
	c, err := s.tienda.Carritos.Obtener(clienteID)
	if err != nil {
		return modelos.CarritoDTO{}, err
	}
	return c.DTO(s.tienda.Carritos.IVA()), nil
}

func (s *Servidor) verCarrito(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	dto, err := s.carritoDTO(id)
	return http.StatusOK, dto, err
}

func (s *Servidor) agregarAlCarrito(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var e ItemEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Carritos.Agregar(id, e.ProductoID, e.Cantidad); err != nil {
		return 0, nil, err
	}
	dto, err := s.carritoDTO(id)
	return http.StatusOK, dto, err
}

func (s *Servidor) quitarDelCarrito(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	productoID, err := idRuta(r, "productoId")
	if err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Carritos.Quitar(id, productoID); err != nil {
		return 0, nil, err
	}
	dto, err := s.carritoDTO(id)
	return http.StatusOK, dto, err
}

// ---------------------------- Módulo 4: pedidos -----------------------------

func (s *Servidor) listarPedidos(r *http.Request) (int, any, error) {
	if texto := r.URL.Query().Get("estado"); texto != "" {
		estado, err := modelos.EstadoDesdeTexto(texto)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, s.tienda.Pedidos.ListarPorEstado(estado), nil
	}
	return http.StatusOK, s.tienda.Pedidos.ListarTodos(), nil
}

func (s *Servidor) buscarPedido(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Pedidos.Buscar(id)
	return http.StatusOK, p, err
}

func (s *Servidor) pedidosDeCliente(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	if _, err := s.tienda.Clientes.Buscar(id); err != nil {
		return 0, nil, err
	}
	return http.StatusOK, s.tienda.Pedidos.ListarPorCliente(id), nil
}

// registrarPedido registra una compra. Pasos:
//  1. Si la petición trae items, se vacía el carrito y se agregan esos items
//     (el carrito valida que cada producto exista, esté activo y tenga stock).
//  2. Se genera el pedido con ServicioPedidos.GenerarPedido, que descuenta el
//     stock y registra los movimientos de inventario.
//
// Si un item falla en el paso 1, el carrito se vacía para no dejarlo a medias.
func (s *Servidor) registrarPedido(r *http.Request) (int, any, error) {
	var e PedidoEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	if len(e.Items) > 0 {
		if err := s.tienda.Carritos.Vaciar(e.ClienteID); err != nil {
			return 0, nil, err
		}
		for _, it := range e.Items {
			if err := s.tienda.Carritos.Agregar(e.ClienteID, it.ProductoID, it.Cantidad); err != nil {
				_ = s.tienda.Carritos.Vaciar(e.ClienteID)
				return 0, nil, fmt.Errorf("producto %d: %w", it.ProductoID, err)
			}
		}
	}
	p, err := s.tienda.Pedidos.GenerarPedido(e.ClienteID)
	return http.StatusCreated, p, err
}

func (s *Servidor) cambiarEstadoPedido(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var e EstadoEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	estado, err := modelos.EstadoDesdeTexto(e.Estado)
	if err != nil {
		return 0, nil, err
	}
	// Para pasar a Pagado hay que registrar el pago (POST .../pago).
	if estado == modelos.Pagado {
		return 0, nil, fmt.Errorf("%w: para marcar el pedido como Pagado use POST /api/pedidos/%d/pago", errPeticion, id)
	}
	if err := s.tienda.Pedidos.CambiarEstado(id, estado); err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Pedidos.Buscar(id)
	return http.StatusOK, p, err
}

func (s *Servidor) cancelarPedido(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	if err := s.tienda.Pedidos.Cancelar(id); err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Pedidos.Buscar(id)
	return http.StatusOK, p, err
}

// --------------------------- Módulo 5: inventario ---------------------------

type AlertasRespuesta struct {
	StockMinimo int                 `json:"stock_minimo"`
	Productos   []*modelos.Producto `json:"productos"`
}

func (s *Servidor) alertasStock(_ *http.Request) (int, any, error) {
	return http.StatusOK, AlertasRespuesta{
		StockMinimo: s.tienda.Inventario.StockMinimo(),
		Productos:   s.tienda.Inventario.AlertasStockBajo(),
	}, nil
}

func (s *Servidor) reponerStock(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var e StockEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	motivo := strings.TrimSpace(e.Motivo)
	if motivo == "" {
		motivo = "Reposición (API)"
	}
	if err := s.tienda.Inventario.Reponer(id, e.Cantidad, motivo); err != nil {
		return 0, nil, err
	}
	p, err := s.tienda.Catalogo.BuscarProducto(id)
	return http.StatusOK, p, err
}

func (s *Servidor) historialProducto(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	if _, err := s.tienda.Catalogo.BuscarProducto(id); err != nil {
		return 0, nil, err
	}
	historial := s.tienda.Inventario.Historial(id)
	if historial == nil {
		historial = []modelos.MovimientoInventario{} // se devuelve [] y no null
	}
	return http.StatusOK, historial, nil
}

// ----------------------------- Módulo 6: pagos ------------------------------

func (s *Servidor) pagarPedido(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	var e PagoEntrada
	if err := leerJSON(r, &e); err != nil {
		return 0, nil, err
	}
	metodo, err := e.metodoPago()
	if err != nil {
		return 0, nil, err
	}
	pago, err := s.tienda.Pagos.PagarPedido(id, metodo)
	return http.StatusCreated, pago, err
}

func (s *Servidor) consultarPago(r *http.Request) (int, any, error) {
	id, err := idRuta(r, "id")
	if err != nil {
		return 0, nil, err
	}
	pago, err := s.tienda.Pagos.ConsultarPago(id)
	return http.StatusOK, pago, err
}

func (s *Servidor) listarPagos(_ *http.Request) (int, any, error) {
	return http.StatusOK, s.tienda.Pagos.Listar(), nil
}
