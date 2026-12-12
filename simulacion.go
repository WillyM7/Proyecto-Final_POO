package main

import (
	"errors"
	"fmt"

	"ecommerce/consola"
	"ecommerce/modelos"
)

// simulacionCompra ejecuta automáticamente el flujo de compra planificado en
// el Trabajo Autónomo 1 (sección "Simulación de compra"), mostrando cada paso
// y también algunos errores controlados.
func (a *App) simulacionCompra() error {
	t := a.tienda
	paso := func(n int, texto string) { fmt.Fprintf(a.out, "\n>> Paso %d: %s\n", n, texto) }

	consola.Titulo(a.out, "SIMULACIÓN DE COMPRA COMPLETA")

	// 1. Registro del cliente (con un intento fallido para mostrar la validación).
	paso(1, "El cliente se registra con su cédula, correo y dirección")
	if _, err := t.Clientes.Registrar("1234567890", "Cliente Demo", "demo@correo", "099"); err != nil {
		consola.Error(a.out, fmt.Errorf("registro rechazado (esperado): %w", err))
	}
	cliente, err := t.Clientes.BuscarPorCedula("0912345675")
	if err != nil { // si la simulación ya se ejecutó antes, se reutiliza el cliente
		cliente, err = t.Clientes.Registrar("0912345675", "María Demo", "maria.demo@correo.com", "0991112233")
		if err != nil {
			return err
		}
		if err := t.Clientes.AgregarDireccion(cliente.ID(), "Av. 9 de Octubre 100", "Guayaquil", "Guayas", "Frente al parque"); err != nil {
			return err
		}
	}
	a.imprimirCliente(cliente)

	// 2. Búsqueda en el catálogo.
	paso(2, "Consulta productos del catálogo (búsqueda: 'mouse')")
	encontrados := t.Catalogo.BuscarPorNombre("mouse")
	a.imprimirProductos(encontrados)
	if len(encontrados) == 0 {
		return errors.New("no hay productos para la simulación")
	}

	// 3. Carrito.
	paso(3, "Agrega productos al carrito y revisa el total con IVA")
	_ = t.Carritos.Vaciar(cliente.ID())
	if err := t.Carritos.Agregar(cliente.ID(), encontrados[0].ID(), 2); err != nil {
		return err
	}
	if err := t.Carritos.Agregar(cliente.ID(), 7, 1); err != nil {
		return err
	}
	if err := t.Carritos.Agregar(cliente.ID(), 6, 50); err != nil {
		consola.Error(a.out, fmt.Errorf("no se agregó (esperado): %w", err))
	}
	if err := a.verCarrito(cliente.ID()); err != nil {
		return err
	}

	// 4. Pedido.
	paso(4, "Genera el pedido; el sistema valida y descuenta el stock")
	pedido, err := t.Pedidos.GenerarPedido(cliente.ID())
	if err != nil {
		return err
	}
	a.imprimirDetallePedido(pedido)

	// 5. Pago usando la interfaz MetodoPago.
	paso(5, "Elige el método de pago; se registra el comprobante y el pedido pasa a Pagado")
	if _, err := t.Pagos.PagarPedido(pedido.ID(), modelos.PagoContraEntrega{}); err != nil {
		return err
	}
	pago, err := t.Pagos.ConsultarPago(pedido.ID())
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, pago.Comprobante())
	fmt.Fprintln(a.out, "  Estado del pedido:", pedido.Estado())

	// 6. Envío y entrega.
	paso(6, "El administrador marca el pedido como Enviado y luego Entregado")
	if err := t.Pedidos.CambiarEstado(pedido.ID(), modelos.Entregado); err != nil {
		consola.Error(a.out, fmt.Errorf("salto de estado rechazado (esperado): %w", err))
	}
	for _, e := range []modelos.EstadoPedido{modelos.Enviado, modelos.Entregado} {
		if err := t.Pedidos.CambiarEstado(pedido.ID(), e); err != nil {
			return err
		}
		fmt.Fprintln(a.out, "  Estado del pedido:", pedido.Estado())
	}
	if err := t.Pedidos.Cancelar(pedido.ID()); err != nil {
		consola.Error(a.out, fmt.Errorf("cancelación rechazada (esperado): %w", err))
	}

	consola.Exito(a.out, "Simulación terminada correctamente")
	return nil
}
