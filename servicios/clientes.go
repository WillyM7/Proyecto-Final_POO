package servicios

import (
	"fmt"
	"strings"

	"ecommerce/modelos"
)

// ServicioClientes implementa el módulo 2: Gestión de clientes.
//
// Además del repositorio principal (id -> cliente) mantiene dos MAPAS ÍNDICE
// (cédula -> id y correo -> id) para buscar en tiempo constante y para
// impedir registros duplicados.
type ServicioClientes struct {
	clientes  *Repositorio[*modelos.Cliente]
	porCedula map[string]int
	porCorreo map[string]int
}

func NuevoServicioClientes() *ServicioClientes {
	return &ServicioClientes{
		clientes:  NuevoRepositorio[*modelos.Cliente]("cliente"),
		porCedula: make(map[string]int),
		porCorreo: make(map[string]int),
	}
}

func (s *ServicioClientes) Registrar(cedula, nombres, correo, telefono string) (*modelos.Cliente, error) {
	cedula = strings.TrimSpace(cedula)
	correo = strings.ToLower(strings.TrimSpace(correo))
	if _, existe := s.porCedula[cedula]; existe {
		return nil, fmt.Errorf("%w: cédula %s", ErrDuplicado, cedula)
	}
	if _, existe := s.porCorreo[correo]; existe {
		return nil, fmt.Errorf("%w: correo %s", ErrDuplicado, correo)
	}
	c, err := modelos.NuevoCliente(s.clientes.SiguienteID(), cedula, nombres, correo, telefono)
	if err != nil {
		return nil, err
	}
	s.clientes.Guardar(c)
	s.porCedula[c.Cedula()] = c.ID()
	s.porCorreo[c.Correo()] = c.ID()
	return c, nil
}

func (s *ServicioClientes) Buscar(id int) (*modelos.Cliente, error) {
	return s.clientes.Buscar(id)
}

func (s *ServicioClientes) BuscarPorCedula(cedula string) (*modelos.Cliente, error) {
	id, ok := s.porCedula[strings.TrimSpace(cedula)]
	if !ok {
		return nil, fmt.Errorf("%w: cliente con cédula %s", ErrNoEncontrado, cedula)
	}
	return s.clientes.Buscar(id)
}

func (s *ServicioClientes) BuscarPorCorreo(correo string) (*modelos.Cliente, error) {
	id, ok := s.porCorreo[strings.ToLower(strings.TrimSpace(correo))]
	if !ok {
		return nil, fmt.Errorf("%w: cliente con correo %s", ErrNoEncontrado, correo)
	}
	return s.clientes.Buscar(id)
}

func (s *ServicioClientes) Listar() []*modelos.Cliente {
	return s.clientes.Listar()
}

// Actualizar cambia los datos de contacto y mantiene sincronizado el índice
// de correos.
func (s *ServicioClientes) Actualizar(id int, correo, telefono string) error {
	c, err := s.clientes.Buscar(id)
	if err != nil {
		return err
	}
	correo = strings.ToLower(strings.TrimSpace(correo))
	if otroID, existe := s.porCorreo[correo]; existe && otroID != id {
		return fmt.Errorf("%w: correo %s", ErrDuplicado, correo)
	}
	anterior := c.Correo()
	if err := c.ActualizarContacto(correo, telefono); err != nil {
		return err
	}
	delete(s.porCorreo, anterior)
	s.porCorreo[c.Correo()] = id
	return nil
}

func (s *ServicioClientes) AgregarDireccion(clienteID int, calle, ciudad, provincia, referencia string) error {
	c, err := s.clientes.Buscar(clienteID)
	if err != nil {
		return err
	}
	d, err := modelos.NuevaDireccion(calle, ciudad, provincia, referencia)
	if err != nil {
		return err
	}
	c.AgregarDireccion(d)
	return nil
}

func (s *ServicioClientes) MarcarDireccionPrincipal(clienteID, indice int) error {
	c, err := s.clientes.Buscar(clienteID)
	if err != nil {
		return err
	}
	return c.MarcarPrincipal(indice)
}
