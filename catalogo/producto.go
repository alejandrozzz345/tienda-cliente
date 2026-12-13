// Paquete catalogo administra los productos de la tienda.
package catalogo

import (
	"encoding/json"
	"errors"
	"strings"
)

// Errores del módulo. Son variables exportadas para que quien use el paquete
// pueda compararlos con errors.Is sin depender del texto del mensaje.
var (
	ErrNombreVacio       = errors.New("el nombre es obligatorio")
	ErrPrecioInvalido    = errors.New("el precio debe ser mayor que 0")
	ErrStockInvalido     = errors.New("el stock no puede ser negativo")
	ErrCantidadInvalida  = errors.New("la cantidad debe ser mayor que 0")
	ErrStockInsuficiente = errors.New("stock insuficiente")
	ErrProductoInactivo  = errors.New("el producto está desactivado")
	ErrNoEncontrado      = errors.New("producto no encontrado")
)

// Producto es un artículo del catálogo.
// Sus campos son privados (minúscula): desde fuera del paquete solo se puede
// crear con NuevoProducto y leer con los getters. Así es imposible tener un
// producto inválido o cambiarle el ID o el stock por accidente.
type Producto struct {
	id        int
	nombre    string
	categoria string
	precio    float64
	stock     int
	activo    bool
}

// NuevoProducto crea un producto validado. El ID lo asigna el repositorio.
func NuevoProducto(nombre, categoria string, precio float64, stock int) (Producto, error) {
	p := Producto{
		nombre:    strings.TrimSpace(nombre),
		categoria: strings.TrimSpace(categoria),
		precio:    precio,
		stock:     stock,
		activo:    true,
	}
	if err := p.validar(); err != nil {
		return Producto{}, err
	}
	return p, nil
}

// validar aplica las reglas de negocio. Es privada: solo el paquete decide
// qué es un producto válido.
func (p Producto) validar() error {
	if p.nombre == "" {
		return ErrNombreVacio
	}
	if p.precio <= 0 {
		return ErrPrecioInvalido
	}
	// Stock 0 es válido (producto agotado); negativo no tiene sentido.
	if p.stock < 0 {
		return ErrStockInvalido
	}
	return nil
}

// Getters: acceso de solo lectura a los datos.
func (p Producto) ID() int           { return p.id }
func (p Producto) Nombre() string    { return p.nombre }
func (p Producto) Categoria() string { return p.categoria }
func (p Producto) Precio() float64   { return p.precio }
func (p Producto) Stock() int        { return p.stock }
func (p Producto) Activo() bool      { return p.activo }

// MarshalJSON convierte el producto a JSON. encoding/json no puede leer
// campos privados, así que se arma una estructura anónima con etiquetas
// json. La encapsulación se mantiene: desde fuera nadie puede modificar
// los campos, solo leerlos.
func (p Producto) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID        int     `json:"id"`
		Nombre    string  `json:"nombre"`
		Categoria string  `json:"categoria"`
		Precio    float64 `json:"precio"`
		Stock     int     `json:"stock"`
		Activo    bool    `json:"activo"`
	}{p.id, p.nombre, p.categoria, p.precio, p.stock, p.activo})
}
