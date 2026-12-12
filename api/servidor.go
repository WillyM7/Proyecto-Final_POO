// Package api expone el sistema de e-commerce como servicios web REST.
//
// Cada servicio web recibe y devuelve datos en formato JSON. Se usa solo la
// biblioteca estándar de Go: net/http para el servidor y encoding/json para
// la serialización. Desde Go 1.22 el enrutador http.ServeMux acepta el método
// y parámetros en la ruta ("GET /api/productos/{id}"), por lo que no se
// necesita ningún framework externo.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"ecommerce/modelos"
	"ecommerce/servicios"
)

// Servidor une la tienda (lógica de negocio) con HTTP.
//
// net/http atiende cada petición en su propia goroutine, es decir, varias
// peticiones pueden llegar al mismo tiempo. Los servicios de la tienda usan
// mapas y slices que NO son seguros para uso concurrente, por eso todas las
// operaciones pasan por un sync.Mutex: solo una petición a la vez modifica o
// lee la tienda.
type Servidor struct {
	mu        sync.Mutex
	tienda    *servicios.Tienda
	rutaDatos string // archivo JSON donde se guardan los cambios ("" = no guardar)
	mux       *http.ServeMux
	log       *log.Logger
}

// NuevoServidor registra todas las rutas. Si rutaDatos no está vacía, después
// de cada operación que modifica datos se guarda la tienda en ese archivo.
func NuevoServidor(tienda *servicios.Tienda, rutaDatos string, salidaLog io.Writer) *Servidor {
	if salidaLog == nil {
		salidaLog = io.Discard
	}
	s := &Servidor{
		tienda:    tienda,
		rutaDatos: rutaDatos,
		mux:       http.NewServeMux(),
		log:       log.New(salidaLog, "[API] ", log.Ltime),
	}
	s.registrarRutas()
	return s
}

// ServeHTTP hace que Servidor cumpla la interfaz http.Handler. Agrega el
// registro (log) de cada petición y la cabecera CORS para poder probar la API
// desde Swagger UI o desde cualquier página.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	inicio := time.Now()
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rw := &respuestaRegistrada{ResponseWriter: w, estado: http.StatusOK}
	s.mux.ServeHTTP(rw, r)
	s.log.Printf("%-6s %-38s %d (%v)", r.Method, r.URL.RequestURI(), rw.estado, time.Since(inicio).Round(time.Microsecond))
}

// respuestaRegistrada envuelve el ResponseWriter para recordar el código HTTP
// que se envió (composición: incrusta la interfaz original).
type respuestaRegistrada struct {
	http.ResponseWriter
	estado int
}

func (r *respuestaRegistrada) WriteHeader(codigo int) {
	r.estado = codigo
	r.ResponseWriter.WriteHeader(codigo)
}

// Iniciar levanta el servidor en la dirección indicada (por ejemplo ":8080").
func (s *Servidor) Iniciar(direccion string) *http.Server {
	srv := &http.Server{Addr: direccion, Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Printf("el servidor se detuvo: %v", err)
		}
	}()
	return srv
}

// ---------------------------------------------------------------------------
// Tipo de función "manejador": cada servicio web es una función que recibe
// la petición y devuelve (código HTTP, valor a serializar, error). Así cada
// servicio se concentra en su lógica y la conversión a JSON y el manejo de
// errores se escriben una sola vez en ejecutar.
// ---------------------------------------------------------------------------

type manejador func(r *http.Request) (int, any, error)

// lectura envuelve un servicio que solo consulta datos.
func (s *Servidor) lectura(h manejador) http.HandlerFunc {
	return s.ejecutar(h, false)
}

// escritura envuelve un servicio que modifica datos: si termina bien, se
// guarda la tienda en el archivo JSON.
func (s *Servidor) escritura(h manejador) http.HandlerFunc {
	return s.ejecutar(h, true)
}

func (s *Servidor) ejecutar(h manejador, modifica bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		codigo, valor, err := h(r)
		if err == nil && modifica {
			s.guardar()
		}
		// La respuesta se serializa todavía con el candado tomado, porque
		// MarshalJSON lee el estado de las entidades.
		var cuerpo []byte
		if err != nil {
			codigo, cuerpo = respuestaError(err)
		} else {
			cuerpo, err = json.MarshalIndent(valor, "", "  ")
			if err != nil {
				codigo, cuerpo = respuestaError(fmt.Errorf("no se pudo generar el JSON: %w", err))
			}
		}
		s.mu.Unlock()

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(codigo)
		_, _ = w.Write(append(cuerpo, '\n'))
	}
}

func (s *Servidor) guardar() {
	if s.rutaDatos == "" {
		return
	}
	if err := s.tienda.GuardarJSON(s.rutaDatos); err != nil {
		s.log.Printf("no se pudo guardar: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Manejo de errores: cada error del dominio se traduce al código HTTP que le
// corresponde usando errors.Is y errors.As (los errores vienen envueltos con
// %w desde los servicios).
// ---------------------------------------------------------------------------

// ErrorAPI es el JSON que se devuelve cuando algo falla.
type ErrorAPI struct {
	Error  string `json:"error"`
	Campo  string `json:"campo,omitempty"`
	Codigo int    `json:"codigo"`
}

// errPeticion indica que el cliente envió una petición mal formada.
var errPeticion = errors.New("petición inválida")

func codigoHTTP(err error) int {
	switch {
	case errors.Is(err, servicios.ErrNoEncontrado):
		return http.StatusNotFound // 404
	case errors.Is(err, servicios.ErrDuplicado),
		errors.Is(err, servicios.ErrYaPagado),
		errors.Is(err, modelos.ErrStockInsuficiente),
		errors.Is(err, modelos.ErrTransicionInvalida),
		errors.Is(err, modelos.ErrPedidoNoCancelable),
		errors.Is(err, modelos.ErrProductoInactivo):
		return http.StatusConflict // 409: choca con el estado actual
	case errors.Is(err, modelos.ErrPagoRechazado):
		return http.StatusPaymentRequired // 402
	default:
		return http.StatusBadRequest // 400: datos inválidos
	}
}

func respuestaError(err error) (int, []byte) {
	codigo := codigoHTTP(err)
	e := ErrorAPI{Error: err.Error(), Codigo: codigo}
	var ev *modelos.ErrorValidacion
	if errors.As(err, &ev) {
		e.Campo = ev.Campo
	}
	cuerpo, _ := json.MarshalIndent(e, "", "  ")
	return codigo, cuerpo
}

// ----------------------------- Utilidades ----------------------------------

// leerJSON deserializa el cuerpo de la petición en destino. Rechaza campos
// desconocidos para detectar errores de escritura en Postman.
func leerJSON(r *http.Request, destino any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: el cuerpo JSON está vacío", errPeticion)
		}
		return fmt.Errorf("%w: JSON mal formado: %v", errPeticion, err)
	}
	return nil
}

// idRuta lee un parámetro numérico de la ruta, por ejemplo {id}.
func idRuta(r *http.Request, nombre string) (int, error) {
	texto := r.PathValue(nombre)
	id, err := strconv.Atoi(texto)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: '%s' no es un %s válido", errPeticion, texto, nombre)
	}
	return id, nil
}

// Mensaje es una respuesta simple de confirmación.
type Mensaje struct {
	Mensaje string `json:"mensaje"`
}
