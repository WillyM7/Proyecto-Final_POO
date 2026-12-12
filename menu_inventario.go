package main

import (
	"fmt"

	"ecommerce/consola"
)

// Módulo 5: Gestión de inventario.
func (a *App) menuInventario() error {
	return a.ejecutarMenu("INVENTARIO", "Volver", []opcion{
		{"Consultar stock de todo el catálogo", a.stockCatalogo},
		{"Consultar stock de un producto", a.stockProducto},
		{"Reponer stock (ingreso de mercadería)", a.reponerStock},
		{"Ajustar stock (conteo físico)", a.ajustarStock},
		{"Productos con stock bajo", a.alertasStock},
		{"Configurar stock mínimo", a.configurarMinimo},
		{"Historial de movimientos de un producto", a.historialProducto},
	})
}

func (a *App) stockCatalogo() error {
	consola.Titulo(a.out, "Stock del catálogo (incluye inactivos)")
	for _, p := range a.tienda.Catalogo.TodosLosProductos() {
		estado := ""
		if !p.Activo() {
			estado = " [inactivo]"
		}
		fmt.Fprintf(a.out, "  [%d] %-28s stock: %4d%s\n", p.ID(), p.Nombre(), p.Stock(), estado)
	}
	return nil
}

func (a *App) stockProducto() error {
	id, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	stock, err := a.tienda.Inventario.ConsultarStock(id)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "  Stock actual: %d unidades\n", stock)
	return nil
}

func (a *App) reponerStock() error {
	id, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	cant, err := a.in.Entero("Cantidad que ingresa: ")
	if err != nil {
		return err
	}
	motivo, err := a.in.Texto("Motivo (ej. compra a proveedor): ")
	if err != nil {
		return err
	}
	if motivo == "" {
		motivo = "Reposición de mercadería"
	}
	if err := a.tienda.Inventario.Reponer(id, cant, motivo); err != nil {
		return err
	}
	consola.Exito(a.out, "Stock repuesto")
	return nil
}

func (a *App) ajustarStock() error {
	id, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	nuevo, err := a.in.Entero("Stock real contado: ")
	if err != nil {
		return err
	}
	motivo, err := a.in.TextoObligatorio("Motivo del ajuste: ")
	if err != nil {
		return err
	}
	if err := a.tienda.Inventario.Ajustar(id, nuevo, motivo); err != nil {
		return err
	}
	consola.Exito(a.out, "Stock ajustado")
	return nil
}

func (a *App) alertasStock() error {
	consola.Titulo(a.out, fmt.Sprintf("Productos con stock <= %d", a.tienda.Inventario.StockMinimo()))
	bajos := a.tienda.Inventario.AlertasStockBajo()
	if len(bajos) == 0 {
		fmt.Fprintln(a.out, "  Ningún producto tiene stock bajo.")
	}
	for _, p := range bajos {
		fmt.Fprintf(a.out, "  ¡ALERTA! [%d] %-28s stock: %d\n", p.ID(), p.Nombre(), p.Stock())
	}
	return nil
}

func (a *App) configurarMinimo() error {
	n, err := a.in.Entero(fmt.Sprintf("Nuevo stock mínimo (actual %d): ", a.tienda.Inventario.StockMinimo()))
	if err != nil {
		return err
	}
	if err := a.tienda.Inventario.SetStockMinimo(n); err != nil {
		return err
	}
	consola.Exito(a.out, "Stock mínimo actualizado")
	return nil
}

func (a *App) historialProducto() error {
	id, err := a.in.Entero("ID del producto: ")
	if err != nil {
		return err
	}
	p, err := a.tienda.Catalogo.BuscarProducto(id)
	if err != nil {
		return err
	}
	consola.Titulo(a.out, "Movimientos de "+p.Nombre())
	movs := a.tienda.Inventario.Historial(id)
	if len(movs) == 0 {
		fmt.Fprintln(a.out, "  Sin movimientos registrados.")
	}
	for _, m := range movs {
		fmt.Fprintln(a.out, " ", m)
	}
	return nil
}
