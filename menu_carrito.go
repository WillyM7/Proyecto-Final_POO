package main

import (
	"fmt"

	"ecommerce/consola"
)

// Módulo 3: Carrito de compras. Primero se elige el cliente dueño del carrito.
func (a *App) menuCarrito() error {
	if err := a.listarClientes(); err != nil {
		return err
	}
	clienteID, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	cliente, err := a.tienda.Clientes.Buscar(clienteID)
	if err != nil {
		return err
	}
	return a.ejecutarMenu("CARRITO DE "+cliente.Nombres(), "Volver", []opcion{
		{"Ver carrito", func() error { return a.verCarrito(clienteID) }},
		{"Agregar producto", func() error { return a.agregarAlCarrito(clienteID) }},
		{"Modificar cantidad", func() error { return a.modificarCantidad(clienteID) }},
		{"Quitar producto", func() error { return a.quitarDelCarrito(clienteID) }},
		{"Vaciar carrito", func() error { return a.vaciarCarrito(clienteID) }},
	})
}

// verCarrito muestra el detalle y los totales con IVA.
func (a *App) verCarrito(clienteID int) error {
	carrito, err := a.tienda.Carritos.Obtener(clienteID)
	if err != nil {
		return err
	}
	consola.Titulo(a.out, "Detalle del carrito")
	if carrito.EstaVacio() {
		fmt.Fprintln(a.out, "  El carrito está vacío.")
		return nil
	}
	fmt.Fprintf(a.out, "  %-4s %-28s %6s %10s %10s\n", "ID", "Producto", "Cant.", "P. unit.", "Subtotal")
	for _, item := range carrito.Items() {
		p := item.Producto()
		fmt.Fprintf(a.out, "  %-4d %-28s %6d %10.2f %10.2f\n", p.ID(), p.Nombre(), item.Cantidad(), p.Precio(), item.Subtotal())
	}
	iva := a.tienda.Carritos.IVA()
	fmt.Fprintf(a.out, "\n  %50s %10.2f\n", "Subtotal:", carrito.Subtotal())
	fmt.Fprintf(a.out, "  %50s %10.2f\n", fmt.Sprintf("IVA %.0f%%:", iva*100), carrito.Impuesto(iva))
	fmt.Fprintf(a.out, "  %50s %10.2f\n", "TOTAL:", carrito.Total(iva))
	return nil
}

func (a *App) agregarAlCarrito(clienteID int) error {
	if err := a.listarProductos(); err != nil {
		return err
	}
	prodID, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	cant, err := a.in.Entero("Cantidad: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Carritos.Agregar(clienteID, prodID, cant); err != nil {
		return err
	}
	consola.Exito(a.out, "Producto agregado al carrito")
	return a.verCarrito(clienteID)
}

func (a *App) modificarCantidad(clienteID int) error {
	prodID, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	cant, err := a.in.Entero("Nueva cantidad: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Carritos.ModificarCantidad(clienteID, prodID, cant); err != nil {
		return err
	}
	consola.Exito(a.out, "Cantidad actualizada")
	return a.verCarrito(clienteID)
}

func (a *App) quitarDelCarrito(clienteID int) error {
	prodID, err := a.in.Entero("ID del producto a quitar: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Carritos.Quitar(clienteID, prodID); err != nil {
		return err
	}
	consola.Exito(a.out, "Producto quitado")
	return a.verCarrito(clienteID)
}

func (a *App) vaciarCarrito(clienteID int) error {
	if err := a.tienda.Carritos.Vaciar(clienteID); err != nil {
		return err
	}
	consola.Exito(a.out, "Carrito vaciado")
	return nil
}
