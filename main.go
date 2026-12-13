// Tienda: sistema de gestión de e-commerce expuesto como servicios web REST.
//
// Uso:
//
//	go run .              # levanta el servidor en http://localhost:8080
//	go run . -puerto 9000 # otro puerto
//	go run . -demo        # demo por consola de los módulos (sin servidor)
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tienda/api"
	"tienda/catalogo"
	"tienda/clientes"
	"tienda/pedidos"
)

func main() {
	puerto := flag.String("puerto", "8080", "puerto HTTP del servidor")
	demo := flag.Bool("demo", false, "ejecuta la demo por consola en lugar del servidor")
	sinDatos := flag.Bool("vacio", false, "inicia sin datos de ejemplo")
	flag.Parse()

	if *demo {
		ejecutarDemo()
		return
	}

	// Se arman las dependencias: repositorios en memoria y el servicio de
	// pedidos. Todo se conecta mediante interfaces.
	productos := catalogo.NuevoRepoMemoria()
	clientesRepo := clientes.NuevoRepoMemoria()
	ventas := pedidos.NuevoServicio(productos, clientesRepo, pedidos.NuevoRepoPedidosMemoria())
	if !*sinDatos {
		cargarDatosDeEjemplo(productos, clientesRepo)
	}

	srv := &http.Server{
		Addr:              ":" + *puerto,
		Handler:           api.NuevoServidor(productos, clientesRepo, ventas).Rutas(),
		ReadHeaderTimeout: 5 * time.Second, // protege contra conexiones lentas (Slowloris)
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// El servidor corre en su propia goroutine para que main pueda quedarse
	// esperando la señal de apagado (Ctrl+C).
	go func() {
		log.Printf("Tienda escuchando en http://localhost:%s", *puerto)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error del servidor: %v", err)
		}
	}()

	// Apagado ordenado: al recibir Ctrl+C se dejan de aceptar conexiones y se
	// espera hasta 5 s a que terminen las peticiones en curso.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("apagando el servidor…")
	apagado, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := srv.Shutdown(apagado); err != nil {
		log.Printf("apagado forzado: %v", err)
	}
}
