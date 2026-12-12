package main

import (
	"encoding/json"
	"fmt"
)

// verJSON (opción 9) muestra en consola cómo se serializan los datos en JSON.
// json.MarshalIndent llama al método MarshalJSON de cada entidad, que
// convierte los campos privados en su DTO público.
func (a *App) verJSON() error {
	return a.ejecutarMenu("DATOS EN FORMATO JSON", "Volver", []opcion{
		{"Productos", func() error { return a.imprimirJSON(a.tienda.Catalogo.TodosLosProductos()) }},
		{"Clientes", func() error { return a.imprimirJSON(a.tienda.Clientes.Listar()) }},
		{"Pedidos", func() error { return a.imprimirJSON(a.tienda.Pedidos.ListarTodos()) }},
		{"Pagos", func() error { return a.imprimirJSON(a.tienda.Pagos.Listar()) }},
		{"Guardar ahora en el archivo JSON", a.guardarAhora},
	})
}

func (a *App) imprimirJSON(valor any) error {
	datos, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return fmt.Errorf("no se pudo generar el JSON: %w", err)
	}
	fmt.Fprintln(a.out, string(datos))
	a.in.Pausa()
	return nil
}

func (a *App) guardarAhora() error {
	if err := a.tienda.GuardarJSON(a.rutaDatos); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "  [OK] Datos guardados en %s\n", a.rutaDatos)
	return nil
}
