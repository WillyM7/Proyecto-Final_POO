// Package consola agrupa las utilidades para leer datos del teclado y
// mostrar mensajes. Cada función de lectura repite la pregunta hasta que el
// usuario escribe un valor válido, así el programa nunca se detiene por un
// dato mal escrito.
package consola

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ErrEntradaCerrada se devuelve cuando ya no hay más datos que leer
// (por ejemplo, si se cierra la entrada estándar).
var ErrEntradaCerrada = errors.New("entrada cerrada")

// Lector encapsula un bufio.Scanner. Puede leer del teclado o de cualquier
// io.Reader (útil para pruebas).
type Lector struct {
	scanner *bufio.Scanner
	salida  io.Writer
}

func NuevoLector(entrada io.Reader, salida io.Writer) *Lector {
	return &Lector{scanner: bufio.NewScanner(entrada), salida: salida}
}

func NuevoLectorTeclado() *Lector {
	return NuevoLector(os.Stdin, os.Stdout)
}

// Texto muestra el mensaje y devuelve la línea escrita (sin espacios extremos).
func (l *Lector) Texto(mensaje string) (string, error) {
	fmt.Fprint(l.salida, mensaje)
	if !l.scanner.Scan() {
		return "", ErrEntradaCerrada
	}
	return strings.TrimSpace(l.scanner.Text()), nil
}

// TextoObligatorio repite la pregunta hasta recibir un texto no vacío.
func (l *Lector) TextoObligatorio(mensaje string) (string, error) {
	for {
		t, err := l.Texto(mensaje)
		if err != nil {
			return "", err
		}
		if t != "" {
			return t, nil
		}
		Error(l.salida, errors.New("este dato es obligatorio"))
	}
}

// Entero convierte la respuesta con strconv.Atoi y vuelve a preguntar si falla.
func (l *Lector) Entero(mensaje string) (int, error) {
	for {
		t, err := l.Texto(mensaje)
		if err != nil {
			return 0, err
		}
		n, convErr := strconv.Atoi(t)
		if convErr == nil {
			return n, nil
		}
		Error(l.salida, fmt.Errorf("'%s' no es un número entero", t))
	}
}

// Decimal acepta punto o coma como separador decimal.
func (l *Lector) Decimal(mensaje string) (float64, error) {
	for {
		t, err := l.Texto(mensaje)
		if err != nil {
			return 0, err
		}
		n, convErr := strconv.ParseFloat(strings.ReplaceAll(t, ",", "."), 64)
		if convErr == nil {
			return n, nil
		}
		Error(l.salida, fmt.Errorf("'%s' no es un número válido", t))
	}
}

// Confirmar devuelve true si la respuesta empieza con "s".
func (l *Lector) Confirmar(mensaje string) (bool, error) {
	t, err := l.Texto(mensaje + " (s/n): ")
	if err != nil {
		return false, err
	}
	return strings.HasPrefix(strings.ToLower(t), "s"), nil
}

// Pausa espera a que el usuario presione Enter.
func (l *Lector) Pausa() {
	_, _ = l.Texto("\nPresione Enter para continuar...")
}

// ---------------------------- Mensajes ------------------------------------

func Titulo(w io.Writer, texto string) {
	linea := strings.Repeat("=", 60)
	fmt.Fprintf(w, "\n%s\n  %s\n%s\n", linea, texto, linea)
}

func Exito(w io.Writer, texto string) {
	fmt.Fprintf(w, "  [OK] %s\n", texto)
}

func Error(w io.Writer, err error) {
	fmt.Fprintf(w, "  [ERROR] %v\n", err)
}
