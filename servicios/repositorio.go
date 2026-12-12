// Package servicios contiene la lógica de cada módulo del sistema
// (catálogo, clientes, carrito, pedidos, inventario y pagos). Los servicios
// coordinan las entidades del paquete modelos y devuelven errores descriptivos.
package servicios

import (
	"errors"
	"fmt"
	"sort"

	"ecommerce/modelos"
)

// Errores propios de la capa de servicios.
var (
	ErrNoEncontrado = errors.New("registro no encontrado")
	ErrDuplicado    = errors.New("el registro ya existe")
	ErrYaPagado     = errors.New("el pedido ya tiene un pago registrado")
)

// Repositorio es una colección genérica en memoria.
//
// T puede ser cualquier tipo que cumpla la interfaz modelos.Identificable
// (Producto, Categoria, Cliente, Pedido...). Internamente usa un MAPA
// id -> entidad, que permite buscar, guardar y eliminar en tiempo constante.
type Repositorio[T modelos.Identificable] struct {
	nombre   string
	datos    map[int]T
	ultimoID int
}

func NuevoRepositorio[T modelos.Identificable](nombre string) *Repositorio[T] {
	return &Repositorio[T]{nombre: nombre, datos: make(map[int]T)}
}

// SiguienteID devuelve el próximo identificador autoincremental. No lo
// reserva: el contador solo avanza en Guardar, así un registro que falla
// en la validación no deja huecos en la numeración.
func (r *Repositorio[T]) SiguienteID() int {
	return r.ultimoID + 1
}

func (r *Repositorio[T]) Guardar(entidad T) {
	r.datos[entidad.ID()] = entidad
	if entidad.ID() > r.ultimoID {
		r.ultimoID = entidad.ID()
	}
}

// Buscar devuelve la entidad o un error que indica qué no se encontró.
func (r *Repositorio[T]) Buscar(id int) (T, error) {
	entidad, ok := r.datos[id]
	if !ok {
		var cero T // valor "vacío" del tipo genérico
		return cero, fmt.Errorf("%w: %s con ID %d", ErrNoEncontrado, r.nombre, id)
	}
	return entidad, nil
}

// Listar devuelve todas las entidades ordenadas por ID. Se ordena porque el
// recorrido de un mapa en Go es aleatorio.
func (r *Repositorio[T]) Listar() []T {
	lista := make([]T, 0, len(r.datos))
	for _, e := range r.datos {
		lista = append(lista, e)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID() < lista[j].ID() })
	return lista
}

// Filtrar recibe una FUNCIÓN COMO VALOR (criterio) y devuelve solo las
// entidades para las que el criterio retorna true.
func (r *Repositorio[T]) Filtrar(criterio func(T) bool) []T {
	resultado := make([]T, 0)
	for _, e := range r.Listar() {
		if criterio(e) {
			resultado = append(resultado, e)
		}
	}
	return resultado
}

func (r *Repositorio[T]) Cantidad() int { return len(r.datos) }
