// Sistema de Gestión de E-commerce - Proyecto Final (POO, UIDE).
//
// Punto de entrada del programa. Tiene dos modos de ejecución:
//
//	go run .            -> menú de consola (incluye la opción de iniciar la API)
//	go run . -api       -> solo los servicios web REST (http://localhost:8080)
//
// En ambos modos los datos se leen y se guardan en el archivo JSON indicado
// con -datos (por defecto datos/tienda.json). Si el archivo todavía no existe
// se cargan datos de ejemplo.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"ecommerce/api"
	"ecommerce/consola"
	"ecommerce/servicios"
)

// App reúne la tienda (lógica de negocio) con la entrada/salida de consola.
type App struct {
	tienda    *servicios.Tienda
	in        *consola.Lector
	out       io.Writer
	rutaDatos string
	puerto    string
}

// opcion asocia un texto del menú con la FUNCIÓN que se ejecuta al elegirlo.
// Las funciones se guardan como valores dentro de un slice.
type opcion struct {
	texto  string
	accion func() error
}

func main() {
	soloAPI := flag.Bool("api", false, "inicia solo los servicios web REST, sin menú de consola")
	puerto := flag.String("puerto", "8080", "puerto HTTP de los servicios web")
	rutaDatos := flag.String("datos", "datos/tienda.json", "archivo JSON donde se guardan los datos")
	flag.Parse()

	tienda, desdeArchivo, err := servicios.CargarODemo(*rutaDatos)
	if err != nil {
		fmt.Fprintln(os.Stderr, "No se pudieron cargar los datos:", err)
		os.Exit(1)
	}
	if desdeArchivo {
		fmt.Printf("Datos cargados desde %s\n", *rutaDatos)
	} else {
		fmt.Printf("No existe %s: se cargaron los datos de ejemplo\n", *rutaDatos)
	}

	app := &App{
		tienda:    tienda,
		in:        consola.NuevoLectorTeclado(),
		out:       os.Stdout,
		rutaDatos: *rutaDatos,
		puerto:    *puerto,
	}

	if *soloAPI {
		app.ejecutarSoloAPI()
		return
	}

	err = app.ejecutarMenu("SISTEMA DE GESTIÓN DE E-COMMERCE", "Salir", []opcion{
		{"Productos y categorías", app.menuCatalogo},
		{"Clientes", app.menuClientes},
		{"Carrito de compras", app.menuCarrito},
		{"Pedidos", app.menuPedidos},
		{"Inventario", app.menuInventario},
		{"Pagos", app.menuPagos},
		{"Simulación de compra completa (demo)", app.simulacionCompra},
		{"Servicios web (API REST con JSON)", app.servidorWeb},
		{"Ver datos en formato JSON", app.verJSON},
	})
	if err != nil && !errors.Is(err, consola.ErrEntradaCerrada) {
		consola.Error(app.out, err)
	}
	app.guardar()
	fmt.Fprintln(app.out, "\nGracias por usar el sistema. ¡Hasta pronto!")
}

// ejecutarMenu muestra las opciones, lee la elegida y ejecuta su acción.
// Los errores de negocio se muestran y el menú continúa; solo se sale si el
// usuario elige 0 o si la entrada se cierra. Después de cada acción que
// termina bien los datos se guardan en el archivo JSON (guardado automático).
func (a *App) ejecutarMenu(titulo, textoSalir string, opciones []opcion) error {
	for {
		consola.Titulo(a.out, titulo)
		for i, o := range opciones {
			fmt.Fprintf(a.out, "  %d. %s\n", i+1, o.texto)
		}
		fmt.Fprintf(a.out, "  0. %s\n", textoSalir)

		n, err := a.in.Entero("Seleccione una opción: ")
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		if n < 1 || n > len(opciones) {
			consola.Error(a.out, fmt.Errorf("la opción %d no existe", n))
			continue
		}
		if err := opciones[n-1].accion(); err != nil {
			if errors.Is(err, consola.ErrEntradaCerrada) {
				return err
			}
			consola.Error(a.out, err)
			continue
		}
		a.guardar()
	}
}

// guardar escribe la tienda en el archivo JSON; un fallo se informa pero no
// detiene el programa.
func (a *App) guardar() {
	if err := a.tienda.GuardarJSON(a.rutaDatos); err != nil {
		consola.Error(a.out, fmt.Errorf("no se pudieron guardar los datos: %w", err))
	}
}

// servidorWeb (opción 8) levanta los servicios web mientras el usuario no
// presione Enter. Mientras tanto la consola queda esperando, así el menú y la
// API nunca modifican la tienda al mismo tiempo.
func (a *App) servidorWeb() error {
	srv := api.NuevoServidor(a.tienda, a.rutaDatos, a.out).Iniciar(":" + a.puerto)
	consola.Titulo(a.out, "SERVICIOS WEB ACTIVOS")
	a.imprimirInfoAPI()
	_, err := a.in.Texto("\nPresione Enter para detener el servidor y volver al menú...\n")
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if errApagado := srv.Shutdown(ctx); errApagado != nil {
		consola.Error(a.out, errApagado)
	}
	consola.Exito(a.out, "Servidor detenido")
	return err
}

// ejecutarSoloAPI (modo -api) atiende peticiones hasta que se presione Ctrl+C.
func (a *App) ejecutarSoloAPI() {
	srv := api.NuevoServidor(a.tienda, a.rutaDatos, a.out).Iniciar(":" + a.puerto)
	consola.Titulo(a.out, "SERVICIOS WEB - E-COMMERCE")
	a.imprimirInfoAPI()
	fmt.Fprintln(a.out, "\nPresione Ctrl+C para detener el servidor.")

	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt)
	defer detener()
	<-ctx.Done()

	apagado, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	_ = srv.Shutdown(apagado)
	a.guardar()
	fmt.Fprintln(a.out, "\nServidor detenido. Datos guardados en", a.rutaDatos)
}

func (a *App) imprimirInfoAPI() {
	base := "http://localhost:" + a.puerto
	fmt.Fprintf(a.out, "  Dirección base : %s\n", base)
	fmt.Fprintf(a.out, "  Swagger UI     : %s/api/docs\n", base)
	fmt.Fprintf(a.out, "  Datos (JSON)   : %s\n\n", a.rutaDatos)
	fmt.Fprintf(a.out, "  %d servicios web disponibles:\n", len(api.Servicios))
	for _, s := range api.Servicios {
		fmt.Fprintf(a.out, "    %-7s %s\n", s.Metodo, s.Ruta)
	}
}
