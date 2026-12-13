package api

import (
	"log"
	"net/http"
	"time"
)

// respuestaGrabada envuelve el ResponseWriter para recordar el código de estado
// que envió el manejador (http.ResponseWriter no lo expone).
type respuestaGrabada struct {
	http.ResponseWriter
	codigo int
}

func (r *respuestaGrabada) WriteHeader(codigo int) {
	r.codigo = codigo
	r.ResponseWriter.WriteHeader(codigo)
}

// registrar escribe en consola cada petición: método, ruta, código y duración.
// Es un "middleware": una función que envuelve a otro manejador.
func registrar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		rg := &respuestaGrabada{ResponseWriter: w, codigo: http.StatusOK}
		siguiente.ServeHTTP(rg, r)
		log.Printf("%-6s %-40s %d %v", r.Method, r.URL.RequestURI(), rg.codigo, time.Since(inicio).Round(time.Microsecond))
	})
}

// recuperar evita que un error inesperado (panic) en un manejador tumbe todo
// el servidor: lo registra y responde 500 solo a esa petición.
func recuperar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic en %s %s: %v", r.Method, r.URL.Path, v)
				escribirJSON(w, http.StatusInternalServerError, errorJSON{Error: "error interno del servidor"})
			}
		}()
		siguiente.ServeHTTP(w, r)
	})
}
