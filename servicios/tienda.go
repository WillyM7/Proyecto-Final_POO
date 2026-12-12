package servicios

import "ecommerce/modelos"

// Tienda agrupa todos los servicios y los conecta entre sí (composición).
// Es el punto de entrada que usa el menú de consola.
type Tienda struct {
	Catalogo   *ServicioCatalogo
	Clientes   *ServicioClientes
	Inventario *ServicioInventario
	Carritos   *ServicioCarrito
	Pedidos    *ServicioPedidos
	Pagos      *ServicioPagos
}

// NuevaTienda crea los servicios en orden de dependencia.
func NuevaTienda() *Tienda {
	catalogo := NuevoServicioCatalogo()
	clientes := NuevoServicioClientes()
	inventario := NuevoServicioInventario(catalogo, 5)
	carritos := NuevoServicioCarrito(clientes, catalogo, modelos.IVA)
	pedidos := NuevoServicioPedidos(carritos, inventario)
	pagos := NuevoServicioPagos(pedidos)
	return &Tienda{
		Catalogo:   catalogo,
		Clientes:   clientes,
		Inventario: inventario,
		Carritos:   carritos,
		Pedidos:    pedidos,
		Pagos:      pagos,
	}
}

// CargarDatosDemo registra categorías, productos y clientes de ejemplo para
// poder probar el sistema sin ingresar todo a mano. Los datos son ficticios.
func (t *Tienda) CargarDatosDemo() error {
	categorias := []struct{ nombre, desc string }{
		{"Tecnología", "Computadoras, accesorios y dispositivos"},
		{"Hogar", "Artículos para la casa"},
		{"Libros", "Libros físicos y material de estudio"},
	}
	for _, c := range categorias {
		if _, err := t.Catalogo.CrearCategoria(c.nombre, c.desc); err != nil {
			return err
		}
	}

	productos := []struct {
		nombre, desc string
		precio       float64
		stock, cat   int
	}{
		{"Laptop 14 pulgadas", "8 GB RAM, 512 GB SSD", 650.00, 8, 1},
		{"Mouse inalámbrico", "Receptor USB, 1600 DPI", 15.50, 40, 1},
		{"Teclado mecánico", "Switches rojos, distribución en español", 48.90, 4, 1},
		{"Audífonos Bluetooth", "Cancelación de ruido", 35.00, 12, 1},
		{"Lámpara de escritorio", "LED regulable", 22.75, 15, 2},
		{"Juego de sábanas", "2 plazas, algodón", 29.99, 3, 2},
		{"Aprende Go desde cero", "Libro de programación", 18.00, 20, 3},
	}
	for _, p := range productos {
		if _, err := t.Catalogo.RegistrarProducto(p.nombre, p.desc, p.precio, p.stock, p.cat); err != nil {
			return err
		}
	}

	c1, err := t.Clientes.Registrar("1700000001", "Ana Pérez", "ana.perez@correo.com", "0991234567")
	if err != nil {
		return err
	}
	if err := t.Clientes.AgregarDireccion(c1.ID(), "Av. Amazonas N24-100", "Quito", "Pichincha", "Edificio azul"); err != nil {
		return err
	}
	c2, err := t.Clientes.Registrar("0102030400", "Luis Torres", "luis.torres@correo.com", "0987654321")
	if err != nil {
		return err
	}
	return t.Clientes.AgregarDireccion(c2.ID(), "Calle Larga 5-20", "Cuenca", "Azuay", "")
}
