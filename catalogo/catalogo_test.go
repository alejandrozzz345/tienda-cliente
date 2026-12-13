package catalogo

import (
	"errors"
	"sync"
	"testing"
)

// Prueba unitaria basada en tabla: cada fila es un caso con su resultado esperado.
func TestNuevoProducto_Validaciones(t *testing.T) {
	casos := []struct {
		nombre    string
		prodNom   string
		precio    float64
		stock     int
		errEspera error
	}{
		{"válido", "Teclado", 10, 5, nil},
		{"stock cero es válido (agotado)", "Teclado", 10, 0, nil},
		{"nombre vacío", "   ", 10, 5, ErrNombreVacio},
		{"precio cero", "Teclado", 0, 5, ErrPrecioInvalido},
		{"precio negativo", "Teclado", -1, 5, ErrPrecioInvalido},
		{"stock negativo", "Teclado", 10, -1, ErrStockInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := NuevoProducto(c.prodNom, "General", c.precio, c.stock)
			if !errors.Is(err, c.errEspera) {
				t.Fatalf("error = %v, se esperaba %v", err, c.errEspera)
			}
		})
	}
}

func nuevoRepoCon(t *testing.T, stock int) (*RepoMemoria, int) {
	t.Helper()
	r := NuevoRepoMemoria()
	p, _ := NuevoProducto("Mouse", "Periféricos", 20, stock)
	p, err := r.Guardar(p)
	if err != nil {
		t.Fatal(err)
	}
	return r, p.ID()
}

func TestDescontarStock(t *testing.T) {
	r, id := nuevoRepoCon(t, 5)

	if err := r.DescontarStock(id, 3); err != nil {
		t.Fatalf("descontar 3 de 5: %v", err)
	}
	if err := r.DescontarStock(id, 3); !errors.Is(err, ErrStockInsuficiente) {
		t.Fatalf("descontar 3 de 2: se esperaba ErrStockInsuficiente, llegó %v", err)
	}
	if err := r.DescontarStock(id, 0); !errors.Is(err, ErrCantidadInvalida) {
		t.Fatalf("cantidad 0: se esperaba ErrCantidadInvalida, llegó %v", err)
	}
	if err := r.DescontarStock(999, 1); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("producto inexistente: se esperaba ErrNoEncontrado, llegó %v", err)
	}
	_ = r.Desactivar(id)
	if err := r.DescontarStock(id, 1); !errors.Is(err, ErrProductoInactivo) {
		t.Fatalf("producto inactivo: se esperaba ErrProductoInactivo, llegó %v", err)
	}
	p, _ := r.BuscarPorID(id)
	if p.Stock() != 2 {
		t.Fatalf("stock final = %d, se esperaba 2", p.Stock())
	}
}

func TestActualizarInvalidoNoModificaOriginal(t *testing.T) {
	r, id := nuevoRepoCon(t, 5)
	if err := r.Actualizar(id, "", "X", 10); !errors.Is(err, ErrNombreVacio) {
		t.Fatalf("se esperaba ErrNombreVacio, llegó %v", err)
	}
	p, _ := r.BuscarPorID(id)
	if p.Nombre() != "Mouse" || p.Precio() != 20 {
		t.Fatalf("el producto cambió tras una actualización inválida: %+v", p)
	}
}

func TestListarYBuscar(t *testing.T) {
	r := NuevoRepoMemoria()
	for _, n := range []string{"Mouse gamer", "Teclado", "Mouse pad"} {
		p, _ := NuevoProducto(n, "X", 5, 1)
		_, _ = r.Guardar(p)
	}
	_ = r.Desactivar(3)
	if n := len(r.Listar()); n != 2 {
		t.Fatalf("Listar devolvió %d productos activos, se esperaban 2", n)
	}
	if n := len(r.BuscarPorNombre("MOUSE")); n != 1 {
		t.Fatalf("BuscarPorNombre devolvió %d, se esperaba 1 (el desactivado no cuenta)", n)
	}
}

// Prueba de concurrencia: 100 goroutines intentan llevarse 1 unidad de un
// producto con stock 10. Deben ganar exactamente 10 y el stock quedar en 0.
// Ejecutar con: go test -race ./...
func TestDescontarStock_Concurrente(t *testing.T) {
	r, id := nuevoRepoCon(t, 10)

	var wg sync.WaitGroup
	var mu sync.Mutex
	exitos := 0
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if r.DescontarStock(id, 1) == nil {
				mu.Lock()
				exitos++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	p, _ := r.BuscarPorID(id)
	if exitos != 10 || p.Stock() != 0 {
		t.Fatalf("éxitos = %d, stock = %d; se esperaba 10 y 0", exitos, p.Stock())
	}
}
