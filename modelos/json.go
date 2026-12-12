package modelos

// Este archivo implementa la SERIALIZACIÓN JSON de las entidades.
//
// Problema: encoding/json solo puede leer y escribir campos exportados
// (con mayúscula), pero todas las entidades tienen sus campos privados para
// proteger sus reglas (encapsulación).
//
// Solución: cada entidad tiene un DTO (Data Transfer Object), un struct con
// campos públicos y etiquetas `json:"..."` que define cómo se ve la entidad
// en JSON. Las entidades implementan la interfaz json.Marshaler (método
// MarshalJSON), así json.Marshal(producto) produce directamente el JSON del
// DTO sin romper la encapsulación. Para el camino inverso (leer el archivo
// de datos) existen las funciones Restaurar..., que reconstruyen la entidad
// validando los datos igual que los constructores.

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ------------------------------- DTOs --------------------------------------

type CategoriaDTO struct {
	ID          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Activa      bool   `json:"activa"`
}

type ProductoDTO struct {
	ID              int     `json:"id"`
	Nombre          string  `json:"nombre"`
	Descripcion     string  `json:"descripcion"`
	Precio          float64 `json:"precio"`
	Stock           int     `json:"stock"`
	CategoriaID     int     `json:"categoria_id"`
	CategoriaNombre string  `json:"categoria,omitempty"`
	Activo          bool    `json:"activo"`
}

type DireccionDTO struct {
	Calle      string `json:"calle"`
	Ciudad     string `json:"ciudad"`
	Provincia  string `json:"provincia,omitempty"`
	Referencia string `json:"referencia,omitempty"`
	Principal  bool   `json:"principal"`
}

type ClienteDTO struct {
	ID          int            `json:"id"`
	Cedula      string         `json:"cedula"`
	Nombres     string         `json:"nombres"`
	Correo      string         `json:"correo"`
	Telefono    string         `json:"telefono"`
	Direcciones []DireccionDTO `json:"direcciones"`
}

type ItemCarritoDTO struct {
	ProductoID int     `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	Precio     float64 `json:"precio"`
	Cantidad   int     `json:"cantidad"`
	Subtotal   float64 `json:"subtotal"`
}

type CarritoDTO struct {
	ClienteID int              `json:"cliente_id"`
	Items     []ItemCarritoDTO `json:"items"`
	Subtotal  float64          `json:"subtotal"`
	IVA       float64          `json:"iva"`
	Total     float64          `json:"total"`
}

type DetallePedidoDTO struct {
	ProductoID     int     `json:"producto_id"`
	NombreProducto string  `json:"nombre_producto"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Cantidad       int     `json:"cantidad"`
	Subtotal       float64 `json:"subtotal"`
}

type PedidoDTO struct {
	ID        int                `json:"id"`
	ClienteID int                `json:"cliente_id"`
	Cliente   string             `json:"cliente,omitempty"`
	Estado    string             `json:"estado"`
	Fecha     time.Time          `json:"fecha"`
	Direccion DireccionDTO       `json:"direccion"`
	Detalles  []DetallePedidoDTO `json:"detalles"`
	TasaIVA   float64            `json:"tasa_iva"`
	Subtotal  float64            `json:"subtotal"`
	IVA       float64            `json:"iva"`
	Total     float64            `json:"total"`
}

// MetodoPagoDTO guarda cualquiera de los tres métodos de pago. El campo Tipo
// indica cuál es ("tarjeta", "transferencia" o "contra_entrega"); los demás
// campos se omiten cuando no aplican.
type MetodoPagoDTO struct {
	Tipo           string  `json:"tipo"`
	Descripcion    string  `json:"descripcion"`
	Titular        string  `json:"titular,omitempty"`
	UltimosDigitos string  `json:"ultimos_digitos,omitempty"`
	CupoRestante   float64 `json:"cupo_restante,omitempty"`
	Banco          string  `json:"banco,omitempty"`
	Referencia     string  `json:"referencia,omitempty"`
}

type PagoDTO struct {
	ID          int           `json:"id"`
	PedidoID    int           `json:"pedido_id"`
	Monto       float64       `json:"monto"`
	Metodo      MetodoPagoDTO `json:"metodo"`
	Comprobante string        `json:"comprobante"`
	Fecha       time.Time     `json:"fecha"`
}

type MovimientoDTO struct {
	ID              int       `json:"id"`
	ProductoID      int       `json:"producto_id"`
	Tipo            string    `json:"tipo"`
	Cantidad        int       `json:"cantidad"`
	StockResultante int       `json:"stock_resultante"`
	Motivo          string    `json:"motivo"`
	Fecha           time.Time `json:"fecha"`
}

// ------------------------ Entidad -> DTO -----------------------------------

func (c *Categoria) DTO() CategoriaDTO {
	return CategoriaDTO{ID: c.id, Nombre: c.nombre, Descripcion: c.descripcion, Activa: c.activa}
}

func (p *Producto) DTO() ProductoDTO {
	return ProductoDTO{
		ID: p.id, Nombre: p.nombre, Descripcion: p.descripcion, Precio: p.precio,
		Stock: p.stock, CategoriaID: p.categoria.ID(), CategoriaNombre: p.categoria.Nombre(), Activo: p.activo,
	}
}

func (d Direccion) DTO() DireccionDTO {
	return DireccionDTO{Calle: d.calle, Ciudad: d.ciudad, Provincia: d.provincia, Referencia: d.referencia, Principal: d.principal}
}

func (c *Cliente) DTO() ClienteDTO {
	dirs := make([]DireccionDTO, 0, len(c.direcciones))
	for _, d := range c.direcciones {
		dirs = append(dirs, d.DTO())
	}
	return ClienteDTO{ID: c.id, Cedula: c.cedula, Nombres: c.nombres, Correo: c.correo, Telefono: c.telefono, Direcciones: dirs}
}

// DTO del carrito: recibe la tarifa de IVA porque el carrito no la guarda.
func (c *Carrito) DTO(iva float64) CarritoDTO {
	items := make([]ItemCarritoDTO, 0, len(c.orden))
	for _, it := range c.Items() {
		items = append(items, ItemCarritoDTO{
			ProductoID: it.producto.ID(), Nombre: it.producto.Nombre(), Precio: it.producto.Precio(),
			Cantidad: it.cantidad, Subtotal: it.Subtotal(),
		})
	}
	return CarritoDTO{ClienteID: c.cliente.ID(), Items: items, Subtotal: c.Subtotal(), IVA: c.Impuesto(iva), Total: c.Total(iva)}
}

func (p *Pedido) DTO() PedidoDTO {
	detalles := make([]DetallePedidoDTO, 0, len(p.detalles))
	for _, d := range p.detalles {
		detalles = append(detalles, DetallePedidoDTO{
			ProductoID: d.productoID, NombreProducto: d.nombreProducto,
			PrecioUnitario: d.precioUnitario, Cantidad: d.cantidad, Subtotal: d.Subtotal(),
		})
	}
	return PedidoDTO{
		ID: p.id, ClienteID: p.cliente.ID(), Cliente: p.cliente.Nombres(), Estado: p.estado.String(),
		Fecha: p.fecha, Direccion: p.direccion.DTO(), Detalles: detalles, TasaIVA: p.iva,
		Subtotal: p.Subtotal(), IVA: p.Impuesto(), Total: p.Total(),
	}
}

// MetodoPagoADTO usa un TYPE SWITCH para saber qué implementación concreta
// de la interfaz MetodoPago se recibió y guardar sus datos propios.
func MetodoPagoADTO(m MetodoPago) MetodoPagoDTO {
	dto := MetodoPagoDTO{Descripcion: m.Nombre()}
	switch v := m.(type) {
	case *PagoTarjeta:
		dto.Tipo, dto.Titular, dto.UltimosDigitos, dto.CupoRestante = "tarjeta", v.titular, v.ultimosDigitos, v.cupo
	case *PagoTransferencia:
		dto.Tipo, dto.Banco, dto.Referencia = "transferencia", v.banco, v.referencia
	case PagoContraEntrega, *PagoContraEntrega:
		dto.Tipo = "contra_entrega"
	default:
		dto.Tipo = "otro"
	}
	return dto
}

func (p *Pago) DTO() PagoDTO {
	return PagoDTO{ID: p.id, PedidoID: p.pedidoID, Monto: p.monto, Metodo: MetodoPagoADTO(p.metodo), Comprobante: p.comprobante, Fecha: p.fecha}
}

func (m MovimientoInventario) DTO() MovimientoDTO {
	return MovimientoDTO{ID: m.id, ProductoID: m.productoID, Tipo: m.tipo.String(), Cantidad: m.cantidad,
		StockResultante: m.stockResultante, Motivo: m.motivo, Fecha: m.fecha}
}

// ---------------- Interfaz json.Marshaler (Entidad -> JSON) ----------------
// Con estos métodos json.Marshal(entidad) funciona directamente.

func (c *Categoria) MarshalJSON() ([]byte, error)           { return json.Marshal(c.DTO()) }
func (p *Producto) MarshalJSON() ([]byte, error)            { return json.Marshal(p.DTO()) }
func (c *Cliente) MarshalJSON() ([]byte, error)             { return json.Marshal(c.DTO()) }
func (p *Pedido) MarshalJSON() ([]byte, error)              { return json.Marshal(p.DTO()) }
func (p *Pago) MarshalJSON() ([]byte, error)                { return json.Marshal(p.DTO()) }
func (m MovimientoInventario) MarshalJSON() ([]byte, error) { return json.Marshal(m.DTO()) }

// --------------------- DTO -> Entidad (restaurar) --------------------------
// Se usan al cargar el archivo JSON. Reutilizan los constructores para que un
// archivo modificado a mano con datos inválidos sea rechazado.

func RestaurarCategoria(d CategoriaDTO) (*Categoria, error) {
	c, err := NuevaCategoria(d.ID, d.Nombre, d.Descripcion)
	if err != nil {
		return nil, err
	}
	c.activa = d.Activa
	return c, nil
}

// RestaurarProducto recibe la categoría ya restaurada. La categoría se asigna
// directamente porque un producto antiguo puede pertenecer a una categoría
// que hoy está inactiva.
func RestaurarProducto(d ProductoDTO, cat *Categoria) (*Producto, error) {
	if cat == nil {
		return nil, errCampo("categoría", ErrDatoObligatorio)
	}
	p := &Producto{id: d.ID, activo: d.Activo, categoria: cat}
	if err := p.SetNombre(d.Nombre); err != nil {
		return nil, err
	}
	if err := p.SetPrecio(d.Precio); err != nil {
		return nil, err
	}
	if err := p.AjustarStock(d.Stock); err != nil {
		return nil, err
	}
	p.SetDescripcion(d.Descripcion)
	return p, nil
}

func RestaurarCliente(d ClienteDTO) (*Cliente, error) {
	c, err := NuevoCliente(d.ID, d.Cedula, d.Nombres, d.Correo, d.Telefono)
	if err != nil {
		return nil, err
	}
	for i, dd := range d.Direcciones {
		dir, err := NuevaDireccion(dd.Calle, dd.Ciudad, dd.Provincia, dd.Referencia)
		if err != nil {
			return nil, err
		}
		c.AgregarDireccion(dir)
		if dd.Principal {
			_ = c.MarcarPrincipal(i)
		}
	}
	return c, nil
}

// EstadoDesdeTexto convierte "Pagado" (o "pagado") en la constante Pagado.
func EstadoDesdeTexto(texto string) (EstadoPedido, error) {
	for _, e := range EstadosPedido() {
		if strings.EqualFold(e.String(), strings.TrimSpace(texto)) {
			return e, nil
		}
	}
	return 0, errCampo("estado", fmt.Errorf("'%s' no es un estado válido", texto))
}

func RestaurarPedido(d PedidoDTO, cliente *Cliente) (*Pedido, error) {
	if cliente == nil {
		return nil, errCampo("cliente", ErrDatoObligatorio)
	}
	if len(d.Detalles) == 0 {
		return nil, ErrCarritoVacio
	}
	estado, err := EstadoDesdeTexto(d.Estado)
	if err != nil {
		return nil, err
	}
	dir, err := NuevaDireccion(d.Direccion.Calle, d.Direccion.Ciudad, d.Direccion.Provincia, d.Direccion.Referencia)
	if err != nil {
		return nil, err
	}
	dir.principal = d.Direccion.Principal
	p := &Pedido{id: d.ID, cliente: cliente, direccion: dir, estado: estado, iva: d.TasaIVA, fecha: d.Fecha}
	for _, det := range d.Detalles {
		if det.Cantidad <= 0 {
			return nil, errCampo("cantidad", ErrCantidadInvalida)
		}
		p.detalles = append(p.detalles, DetallePedido{
			productoID: det.ProductoID, nombreProducto: det.NombreProducto,
			precioUnitario: det.PrecioUnitario, cantidad: det.Cantidad,
		})
	}
	return p, nil
}

// RestaurarMetodoPago crea la implementación concreta de MetodoPago según el
// campo Tipo. Para la tarjeta solo existen los 4 últimos dígitos (el número
// completo nunca se guardó), por eso no se vuelve a aplicar Luhn.
func RestaurarMetodoPago(d MetodoPagoDTO) (MetodoPago, error) {
	switch d.Tipo {
	case "tarjeta":
		return &PagoTarjeta{titular: d.Titular, ultimosDigitos: d.UltimosDigitos, cupo: d.CupoRestante}, nil
	case "transferencia":
		return NuevoPagoTransferencia(d.Banco, d.Referencia)
	case "contra_entrega":
		return PagoContraEntrega{}, nil
	}
	return nil, errCampo("método de pago", fmt.Errorf("tipo '%s' desconocido", d.Tipo))
}

func RestaurarPago(d PagoDTO) (*Pago, error) {
	metodo, err := RestaurarMetodoPago(d.Metodo)
	if err != nil {
		return nil, err
	}
	if d.Monto <= 0 {
		return nil, ErrMontoInvalido
	}
	// El contador de comprobantes continúa después del último pago guardado.
	for {
		actual := contadorComprobantes.Load()
		if int64(d.ID) <= actual || contadorComprobantes.CompareAndSwap(actual, int64(d.ID)) {
			break
		}
	}
	return &Pago{id: d.ID, pedidoID: d.PedidoID, monto: d.Monto, metodo: metodo, comprobante: d.Comprobante, fecha: d.Fecha}, nil
}

// TipoMovimientoDesdeTexto convierte "Entrada" en la constante Entrada.
func TipoMovimientoDesdeTexto(texto string) (TipoMovimiento, error) {
	for _, t := range []TipoMovimiento{Entrada, Salida, Ajuste, Devolucion} {
		if t.String() == texto {
			return t, nil
		}
	}
	return 0, errCampo("tipo de movimiento", fmt.Errorf("'%s' no es válido", texto))
}

func RestaurarMovimiento(d MovimientoDTO) (MovimientoInventario, error) {
	tipo, err := TipoMovimientoDesdeTexto(d.Tipo)
	if err != nil {
		return MovimientoInventario{}, err
	}
	m := NuevoMovimiento(d.ID, d.ProductoID, tipo, d.Cantidad, d.StockResultante, d.Motivo)
	m.fecha = d.Fecha
	return m, nil
}
