// Paquete api expone el sistema de e-commerce como servicios web REST.
// Todas las peticiones y respuestas usan JSON.
package api

import (
	"embed"
	"io/fs"
	"net/http"
	"time"

	"tienda/catalogo"
	"tienda/clientes"
	"tienda/pedidos"
)

//go:embed static
var archivosWeb embed.FS

// Servidor agrupa las dependencias que necesitan los manejadores HTTP.
// Recibe interfaces, no implementaciones concretas (inyección de dependencias).
type Servidor struct {
	productos catalogo.Repositorio
	clientes  clientes.Repositorio
	ventas    *pedidos.Servicio
	inicio    time.Time
}

// NuevoServidor crea el servidor con sus repositorios y el servicio de pedidos.
func NuevoServidor(p catalogo.Repositorio, c clientes.Repositorio, v *pedidos.Servicio) *Servidor {
	return &Servidor{productos: p, clientes: c, ventas: v, inicio: time.Now()}
}

// Rutas registra todos los servicios web y devuelve el manejador final.
//
// Desde Go 1.22, http.ServeMux acepta el método y parámetros en la ruta
// ("GET /api/productos/{id}"), por eso no hace falta ningún framework externo.
//
// Concurrencia: net/http atiende CADA petición en su propia goroutine, así
// que muchas peticiones se procesan en paralelo. Por eso los repositorios
// están protegidos con sync.RWMutex.
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()

	// Estado del servicio
	mux.HandleFunc("GET /api/salud", s.salud)

	// Catálogo de productos
	mux.HandleFunc("GET /api/productos", s.listarProductos)
	mux.HandleFunc("GET /api/productos/{id}", s.obtenerProducto)
	mux.HandleFunc("POST /api/productos", s.crearProducto)
	mux.HandleFunc("PUT /api/productos/{id}", s.actualizarProducto)
	mux.HandleFunc("DELETE /api/productos/{id}", s.desactivarProducto)
	mux.HandleFunc("POST /api/productos/{id}/stock", s.reponerStock)

	// Clientes
	mux.HandleFunc("GET /api/clientes", s.listarClientes)
	mux.HandleFunc("GET /api/clientes/{id}", s.obtenerCliente)
	mux.HandleFunc("POST /api/clientes", s.crearCliente)
	mux.HandleFunc("PUT /api/clientes/{id}", s.actualizarCliente)

	// Carrito de cada cliente
	mux.HandleFunc("GET /api/clientes/{id}/carrito", s.verCarrito)
	mux.HandleFunc("POST /api/clientes/{id}/carrito", s.agregarAlCarrito)
	mux.HandleFunc("DELETE /api/clientes/{id}/carrito/{productoID}", s.quitarDelCarrito)

	// Pedidos
	mux.HandleFunc("POST /api/clientes/{id}/pedidos", s.confirmarPedido)
	mux.HandleFunc("GET /api/pedidos", s.listarPedidos)
	mux.HandleFunc("GET /api/pedidos/{id}", s.obtenerPedido)
	mux.HandleFunc("PATCH /api/pedidos/{id}/estado", s.cambiarEstado)

	// Reportes y demostración de concurrencia
	mux.HandleFunc("GET /api/estadisticas", s.estadisticas)
	mux.HandleFunc("POST /api/simulaciones/compras", s.simularCompras)

	// Interfaz web (archivos estáticos incrustados en el binario con embed)
	estaticos, _ := fs.Sub(archivosWeb, "static")
	mux.Handle("GET /", http.FileServerFS(estaticos))

	// Middlewares: se ejecutan antes de cada servicio, de afuera hacia adentro.
	return recuperar(registrar(mux))
}

// salud indica que el servicio está activo (útil para monitoreo).
func (s *Servidor) salud(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]any{
		"estado":          "ok",
		"activo_desde":    s.inicio.Format(time.RFC3339),
		"segundos_activo": int(time.Since(s.inicio).Seconds()),
	})
}
