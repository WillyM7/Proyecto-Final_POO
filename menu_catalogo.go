package main

import (
	"fmt"

	"ecommerce/consola"
	"ecommerce/modelos"
)

// Módulo 1: Gestión de productos y categorías.
func (a *App) menuCatalogo() error {
	return a.ejecutarMenu("PRODUCTOS Y CATEGORÍAS", "Volver", []opcion{
		{"Listar productos", a.listarProductos},
		{"Registrar producto", a.registrarProducto},
		{"Buscar producto por nombre", a.buscarProductoNombre},
		{"Filtrar productos por categoría", a.filtrarPorCategoria},
		{"Actualizar producto", a.actualizarProducto},
		{"Desactivar producto", a.desactivarProducto},
		{"Listar categorías", a.listarCategorias},
		{"Crear categoría", a.crearCategoria},
		{"Editar categoría", a.editarCategoria},
	})
}

func (a *App) imprimirProductos(lista []*modelos.Producto) {
	if len(lista) == 0 {
		fmt.Fprintln(a.out, "  No se encontraron productos.")
		return
	}
	for _, p := range lista {
		fmt.Fprintln(a.out, " ", p)
	}
}

func (a *App) listarProductos() error {
	consola.Titulo(a.out, "Catálogo de productos activos")
	a.imprimirProductos(a.tienda.Catalogo.ListarProductos())
	return nil
}

func (a *App) registrarProducto() error {
	if err := a.listarCategorias(); err != nil {
		return err
	}
	nombre, err := a.in.TextoObligatorio("Nombre: ")
	if err != nil {
		return err
	}
	desc, err := a.in.Texto("Descripción: ")
	if err != nil {
		return err
	}
	precio, err := a.in.Decimal("Precio: ")
	if err != nil {
		return err
	}
	stock, err := a.in.Entero("Stock inicial: ")
	if err != nil {
		return err
	}
	catID, err := a.in.Entero("ID de la categoría: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Catalogo.RegistrarProducto(nombre, desc, precio, stock, catID)
	if err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Producto registrado con ID %d", p.ID()))
	return nil
}

func (a *App) buscarProductoNombre() error {
	texto, err := a.in.TextoObligatorio("Texto a buscar: ")
	if err != nil {
		return err
	}
	a.imprimirProductos(a.tienda.Catalogo.BuscarPorNombre(texto))
	return nil
}

func (a *App) filtrarPorCategoria() error {
	if err := a.listarCategorias(); err != nil {
		return err
	}
	id, err := a.in.Entero("ID de la categoría: ")
	if err != nil {
		return err
	}
	if _, err := a.tienda.Catalogo.BuscarCategoria(id); err != nil {
		return err
	}
	a.imprimirProductos(a.tienda.Catalogo.FiltrarPorCategoria(id))
	return nil
}

func (a *App) actualizarProducto() error {
	id, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Catalogo.BuscarProducto(id)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "  Actual:", p)
	fmt.Fprintln(a.out, "  (Deje vacío para conservar el valor actual)")
	nombre, err := a.in.Texto("Nuevo nombre: ")
	if err != nil {
		return err
	}
	if nombre == "" {
		nombre = p.Nombre()
	}
	desc, err := a.in.Texto("Nueva descripción: ")
	if err != nil {
		return err
	}
	if desc == "" {
		desc = p.Descripcion()
	}
	precio, err := a.in.Decimal(fmt.Sprintf("Nuevo precio (actual %.2f): ", p.Precio()))
	if err != nil {
		return err
	}
	if err := a.tienda.Catalogo.ActualizarProducto(id, nombre, desc, precio); err != nil {
		return err
	}
	consola.Exito(a.out, "Producto actualizado")
	return nil
}

func (a *App) desactivarProducto() error {
	id, err := a.in.Entero("ID del producto a desactivar: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Catalogo.DesactivarProducto(id); err != nil {
		return err
	}
	consola.Exito(a.out, "Producto desactivado (se conserva en los pedidos anteriores)")
	return nil
}

func (a *App) listarCategorias() error {
	consola.Titulo(a.out, "Categorías")
	for _, c := range a.tienda.Catalogo.ListarCategorias() {
		fmt.Fprintf(a.out, "  %s - %s\n", c, c.Descripcion())
	}
	return nil
}

func (a *App) crearCategoria() error {
	nombre, err := a.in.TextoObligatorio("Nombre de la categoría: ")
	if err != nil {
		return err
	}
	desc, err := a.in.Texto("Descripción: ")
	if err != nil {
		return err
	}
	c, err := a.tienda.Catalogo.CrearCategoria(nombre, desc)
	if err != nil {
		return err
	}
	consola.Exito(a.out, fmt.Sprintf("Categoría creada con ID %d", c.ID()))
	return nil
}

func (a *App) editarCategoria() error {
	if err := a.listarCategorias(); err != nil {
		return err
	}
	id, err := a.in.Entero("ID de la categoría: ")
	if err != nil {
		return err
	}
	nombre, err := a.in.TextoObligatorio("Nuevo nombre: ")
	if err != nil {
		return err
	}
	desc, err := a.in.Texto("Nueva descripción: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Catalogo.EditarCategoria(id, nombre, desc); err != nil {
		return err
	}
	consola.Exito(a.out, "Categoría actualizada")
	return nil
}
