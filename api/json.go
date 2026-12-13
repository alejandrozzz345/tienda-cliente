package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"tienda/catalogo"
	"tienda/clientes"
	"tienda/pedidos"
)

// tamanoMaximo limita el cuerpo de las peticiones a 1 MB para que nadie
// pueda saturar la memoria del servidor enviando un JSON gigante.
const tamanoMaximo = 1 << 20

// errorJSON es el formato común de todas las respuestas de error.
type errorJSON struct {
	Error string `json:"error"`
}

// escribirJSON serializa el valor como JSON y lo envía con el código indicado.
func escribirJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(valor)
}

// escribirError traduce un error del dominio al código HTTP adecuado.
// Gracias a que los errores se envuelven con %w, errors.Is los reconoce
// aunque el mensaje tenga más contexto.
func escribirError(w http.ResponseWriter, err error) {
	escribirJSON(w, codigoHTTP(err), errorJSON{Error: err.Error()})
}

// codigoHTTP decide el código de estado según el tipo de error.
func codigoHTTP(err error) int {
	switch {
	case errors.Is(err, catalogo.ErrNoEncontrado),
		errors.Is(err, clientes.ErrNoEncontrado),
		errors.Is(err, pedidos.ErrPedidoNoEncontrado),
		errors.Is(err, pedidos.ErrItemNoEncontrado):
		return http.StatusNotFound // 404
	case errors.Is(err, clientes.ErrCorreoDuplicado),
		errors.Is(err, catalogo.ErrStockInsuficiente),
		errors.Is(err, catalogo.ErrProductoInactivo),
		errors.Is(err, pedidos.ErrTransicionInvalida),
		errors.Is(err, pedidos.ErrCarritoVacio):
		return http.StatusConflict // 409: la petición choca con el estado actual
	case errors.Is(err, errPeticion),
		errors.Is(err, catalogo.ErrNombreVacio),
		errors.Is(err, catalogo.ErrPrecioInvalido),
		errors.Is(err, catalogo.ErrStockInvalido),
		errors.Is(err, catalogo.ErrCantidadInvalida),
		errors.Is(err, clientes.ErrNombreVacio),
		errors.Is(err, clientes.ErrCorreoInvalido),
		errors.Is(err, clientes.ErrDireccionVacia),
		errors.Is(err, pedidos.ErrEstadoDesconocido):
		return http.StatusBadRequest // 400: datos inválidos
	default:
		return http.StatusInternalServerError // 500
	}
}

// errPeticion marca errores de formato de la petición (JSON roto, ID no numérico…).
var errPeticion = errors.New("petición inválida")

// leerJSON decodifica el cuerpo de la petición en destino.
// Rechaza campos desconocidos para detectar errores de escritura del cliente
// (por ejemplo "precioo" en lugar de "precio").
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximo)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: el cuerpo está vacío", errPeticion)
		}
		return fmt.Errorf("%w: JSON mal formado: %v", errPeticion, err)
	}
	if dec.More() {
		return fmt.Errorf("%w: el cuerpo debe contener un solo objeto JSON", errPeticion)
	}
	return nil
}

// idDeRuta lee un parámetro numérico de la ruta, como {id} en /api/productos/{id}.
func idDeRuta(r *http.Request, nombre string) (int, error) {
	texto := r.PathValue(nombre)
	id, err := strconv.Atoi(texto)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: %q no es un %s válido", errPeticion, texto, nombre)
	}
	return id, nil
}
