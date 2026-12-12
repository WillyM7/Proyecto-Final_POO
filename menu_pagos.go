package main

import (
	"fmt"

	"ecommerce/consola"
	"ecommerce/modelos"
)

// Módulo 6: Gestión de pagos.
func (a *App) menuPagos() error {
	return a.ejecutarMenu("PAGOS", "Volver", []opcion{
		{"Pagar un pedido", a.pagarPedido},
		{"Consultar pago de un pedido", a.consultarPago},
	})
}

// elegirMetodoPago construye el método elegido. Devuelve el tipo INTERFAZ
// modelos.MetodoPago, sin importar cuál de las tres implementaciones sea.
func (a *App) elegirMetodoPago() (modelos.MetodoPago, error) {
	fmt.Fprintln(a.out, "  1. Tarjeta de crédito/débito")
	fmt.Fprintln(a.out, "  2. Transferencia bancaria")
	fmt.Fprintf(a.out, "  3. Pago contra entrega (máx. $%.2f)\n", modelos.MontoMaximoContraEntrega)
	n, err := a.in.Entero("Método de pago: ")
	if err != nil {
		return nil, err
	}
	switch n {
	case 1:
		titular, err := a.in.TextoObligatorio("Titular de la tarjeta: ")
		if err != nil {
			return nil, err
		}
		numero, err := a.in.TextoObligatorio("Número de tarjeta (simulado): ")
		if err != nil {
			return nil, err
		}
		// El cupo es simulado; en un sistema real lo informaría el banco.
		return modelos.NuevoPagoTarjeta(titular, numero, 1500)
	case 2:
		banco, err := a.in.TextoObligatorio("Banco: ")
		if err != nil {
			return nil, err
		}
		ref, err := a.in.TextoObligatorio("Número de referencia: ")
		if err != nil {
			return nil, err
		}
		return modelos.NuevoPagoTransferencia(banco, ref)
	case 3:
		return modelos.PagoContraEntrega{}, nil
	}
	return nil, fmt.Errorf("el método %d no existe", n)
}

func (a *App) pagarPedido() error {
	a.imprimirPedidos(a.tienda.Pedidos.ListarPorEstado(modelos.Pendiente))
	id, err := a.in.Entero("Número de pedido a pagar: ")
	if err != nil {
		return err
	}
	pedido, err := a.tienda.Pedidos.Buscar(id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "  Total a pagar: $%.2f\n", pedido.Total())
	metodo, err := a.elegirMetodoPago()
	if err != nil {
		return err
	}
	pago, err := a.tienda.Pagos.PagarPedido(id, metodo)
	if err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Pago registrado. El pedido #%d ahora está %s", id, pedido.Estado()))
	fmt.Fprintln(a.out, pago.Comprobante())
	return nil
}

func (a *App) consultarPago() error {
	id, err := a.in.Entero("Número de pedido: ")
	if err != nil {
		return err
	}
	pago, err := a.tienda.Pagos.ConsultarPago(id)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, pago.Comprobante())
	return nil
}
