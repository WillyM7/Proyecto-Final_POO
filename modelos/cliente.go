package modelos

import (
	"fmt"
	"regexp"
	"strings"
)

// Expresión regular para validar el formato del correo electrónico.
// Se compila una sola vez al iniciar el programa.
var regexCorreo = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Direccion es una dirección de envío del cliente.
type Direccion struct {
	calle      string
	ciudad     string
	provincia  string
	referencia string
	principal  bool
}

// NuevaDireccion valida que calle y ciudad no estén vacías.
func NuevaDireccion(calle, ciudad, provincia, referencia string) (Direccion, error) {
	calle, ciudad = strings.TrimSpace(calle), strings.TrimSpace(ciudad)
	if calle == "" {
		return Direccion{}, errCampo("calle", ErrDatoObligatorio)
	}
	if ciudad == "" {
		return Direccion{}, errCampo("ciudad", ErrDatoObligatorio)
	}
	return Direccion{
		calle:      calle,
		ciudad:     ciudad,
		provincia:  strings.TrimSpace(provincia),
		referencia: strings.TrimSpace(referencia),
	}, nil
}

func (d Direccion) Calle() string      { return d.calle }
func (d Direccion) Ciudad() string     { return d.ciudad }
func (d Direccion) Provincia() string  { return d.provincia }
func (d Direccion) Referencia() string { return d.referencia }
func (d Direccion) Principal() bool    { return d.principal }

func (d Direccion) String() string {
	s := fmt.Sprintf("%s, %s", d.calle, d.ciudad)
	if d.provincia != "" {
		s += ", " + d.provincia
	}
	if d.referencia != "" {
		s += " (ref: " + d.referencia + ")"
	}
	return s
}

// Cliente guarda los datos del comprador y sus direcciones de envío.
type Cliente struct {
	id          int
	cedula      string
	nombres     string
	correo      string
	telefono    string
	direcciones []Direccion // composición: el cliente contiene sus direcciones
}

// NuevoCliente crea un cliente validando cédula, nombres, correo y teléfono.
func NuevoCliente(id int, cedula, nombres, correo, telefono string) (*Cliente, error) {
	cedula = strings.TrimSpace(cedula)
	if err := ValidarCedula(cedula); err != nil {
		return nil, err
	}
	nombres = strings.TrimSpace(nombres)
	if nombres == "" {
		return nil, errCampo("nombres", ErrDatoObligatorio)
	}
	c := &Cliente{id: id, cedula: cedula, nombres: nombres}
	if err := c.ActualizarContacto(correo, telefono); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Cliente) ID() int          { return c.id }
func (c *Cliente) Cedula() string   { return c.cedula }
func (c *Cliente) Nombres() string  { return c.nombres }
func (c *Cliente) Correo() string   { return c.correo }
func (c *Cliente) Telefono() string { return c.telefono }

// ActualizarContacto modifica correo y teléfono. Si alguno es inválido no se
// cambia ninguno, para no dejar al cliente con datos a medias.
func (c *Cliente) ActualizarContacto(correo, telefono string) error {
	correo = strings.ToLower(strings.TrimSpace(correo))
	telefono = strings.TrimSpace(telefono)
	if err := ValidarCorreo(correo); err != nil {
		return err
	}
	if err := ValidarTelefono(telefono); err != nil {
		return err
	}
	c.correo, c.telefono = correo, telefono
	return nil
}

// AgregarDireccion añade una dirección; la primera queda como principal.
func (c *Cliente) AgregarDireccion(d Direccion) {
	d.principal = len(c.direcciones) == 0
	c.direcciones = append(c.direcciones, d)
}

// MarcarPrincipal deja como principal la dirección en la posición indicada
// y desmarca las demás.
func (c *Cliente) MarcarPrincipal(indice int) error {
	if indice < 0 || indice >= len(c.direcciones) {
		return errCampo("dirección", ErrIndiceInvalido)
	}
	for i := range c.direcciones {
		c.direcciones[i].principal = i == indice
	}
	return nil
}

// Direcciones devuelve una COPIA del slice: quien la reciba no puede alterar
// las direcciones internas del cliente (encapsulación).
func (c *Cliente) Direcciones() []Direccion {
	copia := make([]Direccion, len(c.direcciones))
	copy(copia, c.direcciones)
	return copia
}

// DireccionPrincipal devuelve la dirección marcada como principal.
func (c *Cliente) DireccionPrincipal() (Direccion, error) {
	for _, d := range c.direcciones {
		if d.principal {
			return d, nil
		}
	}
	return Direccion{}, ErrSinDireccion
}

func (c *Cliente) String() string {
	return fmt.Sprintf("[%d] %s - CI %s - %s - %s", c.id, c.nombres, c.cedula, c.correo, c.telefono)
}

// ValidarCedula aplica el algoritmo de verificación de la cédula ecuatoriana
// (módulo 10):
//  1. Debe tener exactamente 10 dígitos.
//  2. Los dos primeros dígitos son la provincia (01 a 24, o 30 para
//     ecuatorianos registrados en el exterior).
//  3. El tercer dígito debe ser menor que 6 (persona natural).
//  4. Los nueve primeros dígitos se multiplican alternadamente por 2 y por 1;
//     si un producto es mayor que 9 se le resta 9. Se suman los resultados y el
//     dígito verificador es lo que falta para llegar a la decena superior.
func ValidarCedula(cedula string) error {
	if len(cedula) != 10 {
		return errCampo("cédula", ErrCedulaInvalida)
	}
	digitos := make([]int, 10)
	for i, r := range cedula {
		if r < '0' || r > '9' {
			return errCampo("cédula", ErrCedulaInvalida)
		}
		digitos[i] = int(r - '0')
	}
	provincia := digitos[0]*10 + digitos[1]
	if (provincia < 1 || provincia > 24) && provincia != 30 {
		return errCampo("cédula", ErrCedulaInvalida)
	}
	if digitos[2] >= 6 {
		return errCampo("cédula", ErrCedulaInvalida)
	}
	suma := 0
	for i := 0; i < 9; i++ {
		valor := digitos[i]
		if i%2 == 0 { // posiciones impares (1, 3, 5...) se multiplican por 2
			valor *= 2
			if valor > 9 {
				valor -= 9
			}
		}
		suma += valor
	}
	verificador := (10 - suma%10) % 10
	if verificador != digitos[9] {
		return errCampo("cédula", ErrCedulaInvalida)
	}
	return nil
}

// ValidarCorreo comprueba el formato con la expresión regular.
func ValidarCorreo(correo string) error {
	if !regexCorreo.MatchString(correo) {
		return errCampo("correo", ErrCorreoInvalido)
	}
	return nil
}

// ValidarTelefono acepta solo dígitos, entre 7 (fijo) y 10 (celular).
func ValidarTelefono(telefono string) error {
	if len(telefono) < 7 || len(telefono) > 10 {
		return errCampo("teléfono", ErrTelefonoInvalido)
	}
	for _, r := range telefono {
		if r < '0' || r > '9' {
			return errCampo("teléfono", ErrTelefonoInvalido)
		}
	}
	return nil
}
