package servicios

// Persistencia de la tienda en un archivo JSON.
//
// EstadoTienda es una "fotografía" de todos los datos del sistema hecha con
// los DTO del paquete modelos. Guardar consiste en armar la fotografía y
// serializarla con json.MarshalIndent; cargar es el camino inverso: se lee el
// archivo con json.Unmarshal y se reconstruye cada entidad con las funciones
// Restaurar..., que vuelven a validar los datos.
//
// Los carritos no se guardan: son temporales, igual que en una tienda real
// donde el carrito se pierde al cerrar la sesión.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"ecommerce/modelos"
)

// VersionFormato permite detectar archivos de una versión anterior.
const VersionFormato = 1

type EstadoTienda struct {
	Version     int                     `json:"version"`
	GuardadoEn  time.Time               `json:"guardado_en"`
	StockMinimo int                     `json:"stock_minimo"`
	Categorias  []modelos.CategoriaDTO  `json:"categorias"`
	Productos   []modelos.ProductoDTO   `json:"productos"`
	Clientes    []modelos.ClienteDTO    `json:"clientes"`
	Pedidos     []modelos.PedidoDTO     `json:"pedidos"`
	Pagos       []modelos.PagoDTO       `json:"pagos"`
	Movimientos []modelos.MovimientoDTO `json:"movimientos"`
}

// Exportar arma la fotografía de la tienda con listas ordenadas por ID, para
// que el archivo sea fácil de leer y siempre se genere igual.
func (t *Tienda) Exportar() EstadoTienda {
	e := EstadoTienda{Version: VersionFormato, GuardadoEn: time.Now(), StockMinimo: t.Inventario.StockMinimo()}
	for _, c := range t.Catalogo.ListarCategorias() {
		e.Categorias = append(e.Categorias, c.DTO())
	}
	for _, p := range t.Catalogo.TodosLosProductos() {
		e.Productos = append(e.Productos, p.DTO())
	}
	for _, c := range t.Clientes.Listar() {
		e.Clientes = append(e.Clientes, c.DTO())
	}
	for _, p := range t.Pedidos.ListarTodos() {
		e.Pedidos = append(e.Pedidos, p.DTO())
	}
	for _, p := range t.Pagos.Listar() {
		e.Pagos = append(e.Pagos, p.DTO())
	}
	for _, m := range t.Inventario.movimientos {
		e.Movimientos = append(e.Movimientos, m.DTO())
	}
	return e
}

// GuardarJSON escribe la tienda en la ruta indicada. Primero escribe un
// archivo temporal y luego lo renombra: si el programa se cierra a mitad de
// la escritura, el archivo anterior no queda dañado.
func (t *Tienda) GuardarJSON(ruta string) error {
	datos, err := json.MarshalIndent(t.Exportar(), "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo serializar la tienda: %w", err)
	}
	if dir := filepath.Dir(ruta); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("no se pudo crear la carpeta %s: %w", dir, err)
		}
	}
	temporal := ruta + ".tmp"
	if err := os.WriteFile(temporal, datos, 0o644); err != nil {
		return fmt.Errorf("no se pudo escribir %s: %w", temporal, err)
	}
	if err := os.Rename(temporal, ruta); err != nil {
		return fmt.Errorf("no se pudo reemplazar %s: %w", ruta, err)
	}
	return nil
}

// CargarTiendaJSON lee el archivo y reconstruye una tienda completa.
// Devuelve un error que envuelve os.ErrNotExist si el archivo no existe, para
// que quien llama pueda decidir cargar los datos de ejemplo.
func CargarTiendaJSON(ruta string) (*Tienda, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	var e EstadoTienda
	if err := json.Unmarshal(datos, &e); err != nil {
		return nil, fmt.Errorf("el archivo %s no tiene un JSON válido: %w", ruta, err)
	}
	t, err := Importar(e)
	if err != nil {
		return nil, fmt.Errorf("datos inválidos en %s: %w", ruta, err)
	}
	return t, nil
}

// Importar reconstruye la tienda a partir de una fotografía. El orden importa:
// primero las categorías (los productos las referencian), luego productos y
// clientes, después pedidos (referencian clientes) y por último pagos.
func Importar(e EstadoTienda) (*Tienda, error) {
	if e.Version != VersionFormato {
		return nil, fmt.Errorf("versión de archivo %d no soportada (se esperaba %d)", e.Version, VersionFormato)
	}
	t := NuevaTienda()
	if err := t.Inventario.SetStockMinimo(e.StockMinimo); err != nil {
		return nil, err
	}

	for _, d := range e.Categorias {
		c, err := modelos.RestaurarCategoria(d)
		if err != nil {
			return nil, fmt.Errorf("categoría %d: %w", d.ID, err)
		}
		t.Catalogo.categorias.Guardar(c)
	}
	for _, d := range e.Productos {
		cat, err := t.Catalogo.BuscarCategoria(d.CategoriaID)
		if err != nil {
			return nil, fmt.Errorf("producto %d: %w", d.ID, err)
		}
		p, err := modelos.RestaurarProducto(d, cat)
		if err != nil {
			return nil, fmt.Errorf("producto %d: %w", d.ID, err)
		}
		t.Catalogo.productos.Guardar(p)
	}
	for _, d := range e.Clientes {
		c, err := modelos.RestaurarCliente(d)
		if err != nil {
			return nil, fmt.Errorf("cliente %d: %w", d.ID, err)
		}
		if _, dup := t.Clientes.porCedula[c.Cedula()]; dup {
			return nil, fmt.Errorf("cliente %d: %w: cédula %s", d.ID, ErrDuplicado, c.Cedula())
		}
		t.Clientes.clientes.Guardar(c)
		t.Clientes.porCedula[c.Cedula()] = c.ID()
		t.Clientes.porCorreo[c.Correo()] = c.ID()
	}
	for _, d := range e.Pedidos {
		cliente, err := t.Clientes.Buscar(d.ClienteID)
		if err != nil {
			return nil, fmt.Errorf("pedido %d: %w", d.ID, err)
		}
		p, err := modelos.RestaurarPedido(d, cliente)
		if err != nil {
			return nil, fmt.Errorf("pedido %d: %w", d.ID, err)
		}
		t.Pedidos.pedidos.Guardar(p)
	}
	for _, d := range e.Pagos {
		if _, err := t.Pedidos.Buscar(d.PedidoID); err != nil {
			return nil, fmt.Errorf("pago %d: %w", d.ID, err)
		}
		p, err := modelos.RestaurarPago(d)
		if err != nil {
			return nil, fmt.Errorf("pago %d: %w", d.ID, err)
		}
		t.Pagos.pagos[p.PedidoID()] = p
		if p.ID() > t.Pagos.ultimoID {
			t.Pagos.ultimoID = p.ID()
		}
	}
	for _, d := range e.Movimientos {
		m, err := modelos.RestaurarMovimiento(d)
		if err != nil {
			return nil, fmt.Errorf("movimiento %d: %w", d.ID, err)
		}
		t.Inventario.movimientos = append(t.Inventario.movimientos, m)
	}
	return t, nil
}

// CargarODemo intenta leer el archivo; si todavía no existe, crea una tienda
// con los datos de ejemplo. El booleano indica si los datos vinieron del archivo.
func CargarODemo(ruta string) (*Tienda, bool, error) {
	t, err := CargarTiendaJSON(ruta)
	if err == nil {
		return t, true, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}
	t = NuevaTienda()
	if err := t.CargarDatosDemo(); err != nil {
		return nil, false, err
	}
	return t, false, nil
}
