package main

import (
	"fmt"

	"ecommerce/consola"
	"ecommerce/modelos"
)

// Módulo 4: Gestión de pedidos.
func (a *App) menuPedidos() error {
	return a.ejecutarMenu("PEDIDOS", "Volver", []opcion{
		{"Generar pedido desde el carrito", a.generarPedido},
		{"Ver detalle de un pedido", a.verDetallePedido},
		{"Cambiar estado de un pedido", a.cambiarEstadoPedido},
		{"Cancelar pedido", a.cancelarPedido},
		{"Consultar pedidos por cliente", a.pedidosPorCliente},
		{"Consultar pedidos por estado", a.pedidosPorEstado},
	})
}

func (a *App) imprimirPedidos(lista []*modelos.Pedido) {
	if len(lista) == 0 {
		fmt.Fprintln(a.out, "  No hay pedidos.")
		return
	}
	for _, p := range lista {
		fmt.Fprintln(a.out, " ", p)
	}
}

func (a *App) generarPedido() error {
	clienteID, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Pedidos.GenerarPedido(clienteID)
	if err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Pedido #%d generado en estado %s", p.ID(), p.Estado()))
	a.imprimirDetallePedido(p)
	return nil
}

func (a *App) verDetallePedido() error {
	id, err := a.in.Entero("Número de pedido: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Pedidos.Buscar(id)
	if err != nil {
		return err
	}
	a.imprimirDetallePedido(p)
	return nil
}

func (a *App) imprimirDetallePedido(p *modelos.Pedido) {
	consola.Titulo(a.out, fmt.Sprintf("Pedido #%d", p.ID()))
	fmt.Fprintf(a.out, "  Cliente  : %s (CI %s)\n", p.Cliente().Nombres(), p.Cliente().Cedula())
	fmt.Fprintf(a.out, "  Fecha    : %s\n", p.Fecha().Format("02/01/2006 15:04"))
	fmt.Fprintf(a.out, "  Envío a  : %s\n", p.Direccion())
	fmt.Fprintf(a.out, "  Estado   : %s\n\n", p.Estado())
	for _, d := range p.Detalles() {
		fmt.Fprintf(a.out, "  %-28s %4d x %9.2f = %10.2f\n", d.NombreProducto(), d.Cantidad(), d.PrecioUnitario(), d.Subtotal())
	}
	fmt.Fprintf(a.out, "\n  %44s %10.2f\n", "Subtotal:", p.Subtotal())
	fmt.Fprintf(a.out, "  %44s %10.2f\n", "IVA:", p.Impuesto())
	fmt.Fprintf(a.out, "  %44s %10.2f\n", "TOTAL:", p.Total())
}

// elegirEstado muestra los estados disponibles y devuelve el elegido.
func (a *App) elegirEstado() (modelos.EstadoPedido, error) {
	estados := modelos.EstadosPedido()
	for i, e := range estados {
		fmt.Fprintf(a.out, "  %d. %s\n", i+1, e)
	}
	n, err := a.in.Entero("Estado: ")
	if err != nil {
		return 0, err
	}
	if n < 1 || n > len(estados) {
		return 0, fmt.Errorf("el estado %d no existe", n)
	}
	return estados[n-1], nil
}

func (a *App) cambiarEstadoPedido() error {
	id, err := a.in.Entero("Número de pedido: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Pedidos.Buscar(id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "  Estado actual: %s. Elija el nuevo estado:\n", p.Estado())
	nuevo, err := a.elegirEstado()
	if err != nil {
		return err
	}
	if err := a.tienda.Pedidos.CambiarEstado(id, nuevo); err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Pedido #%d ahora está %s", id, p.Estado()))
	return nil
}

func (a *App) cancelarPedido() error {
	id, err := a.in.Entero("Número de pedido a cancelar: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Pedidos.Cancelar(id); err != nil {
		return err
	}
	consola.Exito(a.out, "Pedido cancelado y stock repuesto")
	return nil
}

func (a *App) pedidosPorCliente() error {
	id, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	if _, err := a.tienda.Clientes.Buscar(id); err != nil {
		return err
	}
	a.imprimirPedidos(a.tienda.Pedidos.ListarPorCliente(id))
	return nil
}

func (a *App) pedidosPorEstado() error {
	estado, err := a.elegirEstado()
	if err != nil {
		return err
	}
	a.imprimirPedidos(a.tienda.Pedidos.ListarPorEstado(estado))
	return nil
}
