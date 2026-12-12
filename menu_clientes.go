package main

import (
	"fmt"

	"ecommerce/consola"
	"ecommerce/modelos"
)

// Módulo 2: Gestión de clientes.
func (a *App) menuClientes() error {
	return a.ejecutarMenu("CLIENTES", "Volver", []opcion{
		{"Listar clientes", a.listarClientes},
		{"Registrar cliente", a.registrarCliente},
		{"Consultar cliente por cédula", a.consultarPorCedula},
		{"Consultar cliente por correo", a.consultarPorCorreo},
		{"Actualizar datos de contacto", a.actualizarCliente},
		{"Agregar dirección de envío", a.agregarDireccion},
		{"Marcar dirección principal", a.marcarPrincipal},
	})
}

func (a *App) listarClientes() error {
	consola.Titulo(a.out, "Clientes registrados")
	for _, c := range a.tienda.Clientes.Listar() {
		fmt.Fprintln(a.out, " ", c)
	}
	return nil
}

func (a *App) imprimirCliente(c *modelos.Cliente) {
	fmt.Fprintln(a.out, " ", c)
	for i, d := range c.Direcciones() {
		marca := " "
		if d.Principal() {
			marca = "*"
		}
		fmt.Fprintf(a.out, "    %s %d) %s\n", marca, i+1, d)
	}
}

func (a *App) registrarCliente() error {
	cedula, err := a.in.TextoObligatorio("Cédula (10 dígitos): ")
	if err != nil {
		return err
	}
	nombres, err := a.in.TextoObligatorio("Nombres completos: ")
	if err != nil {
		return err
	}
	correo, err := a.in.TextoObligatorio("Correo electrónico: ")
	if err != nil {
		return err
	}
	telefono, err := a.in.TextoObligatorio("Teléfono: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Clientes.Registrar(cedula, nombres, correo, telefono)
	if err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Cliente registrado con ID %d", c.ID()))
	if ok, err := a.in.Confirmar("¿Desea agregar una dirección de envío ahora?"); err != nil {
		return err
	} else if ok {
		return a.pedirDireccion(c.ID())
	}
	return nil
}

func (a *App) consultarPorCedula() error {
	cedula, err := a.in.TextoObligatorio("Cédula: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Clientes.BuscarPorCedula(cedula)
	if err != nil {
		return err
	}
	a.imprimirCliente(c)
	return nil
}

func (a *App) consultarPorCorreo() error {
	correo, err := a.in.TextoObligatorio("Correo: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Clientes.BuscarPorCorreo(correo)
	if err != nil {
		return err
	}
	a.imprimirCliente(c)
	return nil
}

func (a *App) actualizarCliente() error {
	id, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Clientes.Buscar(id)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "  Actual:", c)
	correo, err := a.in.TextoObligatorio("Nuevo correo: ")
	if err != nil {
		return err
	}
	telefono, err := a.in.TextoObligatorio("Nuevo teléfono: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Clientes.Actualizar(id, correo, telefono); err != nil {
		return err
	}
	consola.Exito(a.out, "Datos de contacto actualizados")
	return nil
}

func (a *App) agregarDireccion() error {
	id, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	if _, err := a.tienda.Clientes.Buscar(id); err != nil {
		return err
	}
	return a.pedirDireccion(id)
}

func (a *App) pedirDireccion(clienteID int) error {
	calle, err := a.in.TextoObligatorio("Calle y número: ")
	if err != nil {
		return err
	}
	ciudad, err := a.in.TextoObligatorio("Ciudad: ")
	if err != nil {
		return err
	}
	provincia, err := a.in.Texto("Provincia: ")
	if err != nil {
		return err
	}
	ref, err := a.in.Texto("Referencia: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Clientes.AgregarDireccion(clienteID, calle, ciudad, provincia, ref); err != nil {
		return err
	}
	consola.Exito(a.out, "Dirección agregada")
	return nil
}

func (a *App) marcarPrincipal() error {
	id, err := a.in.Entero("ID del cliente: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Clientes.Buscar(id)
	if err != nil {
		return err
	}
	a.imprimirCliente(c)
	n, err := a.in.Entero("Número de la dirección principal: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Clientes.MarcarDireccionPrincipal(id, n-1); err != nil {
		return err
	}
	consola.Exito(a.out, "Dirección principal actualizada")
	return nil
}
