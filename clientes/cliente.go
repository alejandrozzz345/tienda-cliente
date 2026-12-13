// Paquete clientes administra la información de quienes compran en la tienda.
package clientes

import (
	"encoding/json"
	"errors"
	"net/mail"
	"strings"
)

// Errores del módulo, exportados para compararlos con errors.Is.
var (
	ErrNombreVacio     = errors.New("el nombre es obligatorio")
	ErrCorreoInvalido  = errors.New("el correo no es válido")
	ErrDireccionVacia  = errors.New("la dirección de envío es obligatoria")
	ErrNoEncontrado    = errors.New("cliente no encontrado")
	ErrCorreoDuplicado = errors.New("ya existe un cliente con ese correo")
)

// Cliente es una persona que compra en la tienda.
// Campos privados: solo se crea con NuevoCliente, así nunca existe un
// cliente con datos inválidos.
type Cliente struct {
	id        int
	nombre    string
	correo    string
	telefono  string
	direccion string // dirección de envío
}

// NuevoCliente crea un cliente validado. El ID lo asigna el repositorio.
func NuevoCliente(nombre, correo, telefono, direccion string) (Cliente, error) {
	c := Cliente{
		nombre: strings.TrimSpace(nombre),
		// El correo se guarda en minúsculas para que "Ana@x.com" y "ana@x.com"
		// se consideren el mismo y no haya duplicados disfrazados.
		correo:    strings.ToLower(strings.TrimSpace(correo)),
		telefono:  strings.TrimSpace(telefono),
		direccion: strings.TrimSpace(direccion),
	}
	if err := c.validar(); err != nil {
		return Cliente{}, err
	}
	return c, nil
}

// validar aplica las reglas del módulo (campos obligatorios y correo válido).
func (c Cliente) validar() error {
	if c.nombre == "" {
		return ErrNombreVacio
	}
	// mail.ParseAddress también acepta textos como "Ana <ana@x.com>".
	// Por eso se compara el resultado con el texto original: así solo pasa
	// un correo "limpio".
	dir, err := mail.ParseAddress(c.correo)
	if err != nil || dir.Address != c.correo {
		return ErrCorreoInvalido
	}
	if c.direccion == "" {
		return ErrDireccionVacia
	}
	return nil
}

// Getters de solo lectura.
func (c Cliente) ID() int           { return c.id }
func (c Cliente) Nombre() string    { return c.nombre }
func (c Cliente) Correo() string    { return c.correo }
func (c Cliente) Telefono() string  { return c.telefono }
func (c Cliente) Direccion() string { return c.direccion }

// MarshalJSON convierte el cliente a JSON sin exponer sus campos privados.
func (c Cliente) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID        int    `json:"id"`
		Nombre    string `json:"nombre"`
		Correo    string `json:"correo"`
		Telefono  string `json:"telefono"`
		Direccion string `json:"direccion"`
	}{c.id, c.nombre, c.correo, c.telefono, c.direccion})
}
