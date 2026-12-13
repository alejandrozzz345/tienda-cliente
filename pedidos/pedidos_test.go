package pedidos

import (
	"errors"
	"sync"
	"testing"

	"tienda/catalogo"
	"tienda/clientes"
)

// entorno arma un servicio con 3 productos y 1 cliente para las pruebas.
func entorno(t *testing.T) (*Servicio, *catalogo.RepoMemoria, int) {
	t.Helper()
	prods := catalogo.NuevoRepoMemoria()
	for _, d := range []struct {
		n string
		p float64
		s int
	}{{"Teclado", 45.90, 10}, {"Mouse", 24.50, 25}, {"Monitor", 139, 2}} {
		p, _ := catalogo.NuevoProducto(d.n, "X", d.p, d.s)
		_, _ = prods.Guardar(p)
	}
	cli := clientes.NuevoRepoMemoria()
	c, _ := clientes.NuevoCliente("Ana", "ana@correo.com", "", "Quito")
	c, _ = cli.Guardar(c)
	return NuevoServicio(prods, cli, NuevoRepoPedidosMemoria()), prods, c.ID()
}

func stock(t *testing.T, r catalogo.Repositorio, id int) int {
	t.Helper()
	p, err := r.BuscarPorID(id)
	if err != nil {
		t.Fatal(err)
	}
	return p.Stock()
}

func TestCalcularTotales(t *testing.T) {
	casos := []struct {
		nombre string
		items  []Item
		espera Totales
	}{
		{"sin descuento (< $100)", []Item{{Cantidad: 2, PrecioUnitario: 24.50}},
			Totales{Subtotal: 49, Descuento: 0, Impuestos: 7.35, Total: 56.35}},
		{"con descuento (>= $100)", []Item{{Cantidad: 2, PrecioUnitario: 45.90}, {Cantidad: 1, PrecioUnitario: 24.50}},
			Totales{Subtotal: 116.30, Descuento: 11.63, Impuestos: 15.70, Total: 120.37}},
		{"justo en el límite", []Item{{Cantidad: 1, PrecioUnitario: 100}},
			Totales{Subtotal: 100, Descuento: 10, Impuestos: 13.5, Total: 103.5}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := calcularTotales(c.items); got != c.espera {
				t.Fatalf("totales = %+v, se esperaba %+v", got, c.espera)
			}
		})
	}
}

func TestTransicionesDeEstado(t *testing.T) {
	casos := []struct {
		desde, hacia Estado
		permitido    bool
	}{
		{Pendiente, Pagado, true}, {Pendiente, Cancelado, true}, {Pendiente, Enviado, false},
		{Pagado, Enviado, true}, {Pagado, Cancelado, true},
		{Enviado, Entregado, true}, {Enviado, Cancelado, false},
		{Entregado, Cancelado, false}, {Cancelado, Pagado, false},
	}
	for _, c := range casos {
		if got := c.desde.PuedePasarA(c.hacia); got != c.permitido {
			t.Errorf("%s -> %s = %v, se esperaba %v", c.desde, c.hacia, got, c.permitido)
		}
	}
}

func TestCarrito_NoSuperaStock(t *testing.T) {
	s, _, cli := entorno(t)
	car, _ := s.Carrito(cli)
	if err := car.Agregar(3, 2); err != nil {
		t.Fatal(err)
	}
	// Ya hay 2 monitores en el carrito y el stock es 2: uno más debe fallar.
	if err := car.Agregar(3, 1); !errors.Is(err, catalogo.ErrStockInsuficiente) {
		t.Fatalf("se esperaba ErrStockInsuficiente, llegó %v", err)
	}
	if err := car.Quitar(1); !errors.Is(err, ErrItemNoEncontrado) {
		t.Fatalf("se esperaba ErrItemNoEncontrado, llegó %v", err)
	}
}

func TestConfirmar_DescuentaStockYVaciaCarrito(t *testing.T) {
	s, prods, cli := entorno(t)
	car, _ := s.Carrito(cli)
	_ = car.Agregar(1, 2)
	_ = car.Agregar(2, 1)

	p, err := s.Confirmar(cli)
	if err != nil {
		t.Fatal(err)
	}
	if p.Estado() != Pendiente || p.Totales().Total != 120.37 || len(p.Items()) != 2 {
		t.Fatalf("pedido inesperado: %+v", p)
	}
	if stock(t, prods, 1) != 8 || stock(t, prods, 2) != 24 {
		t.Fatal("el stock no se descontó")
	}
	if !car.EstaVacio() {
		t.Fatal("el carrito debería quedar vacío")
	}
	if _, err := s.Confirmar(cli); !errors.Is(err, ErrCarritoVacio) {
		t.Fatalf("confirmar carrito vacío: se esperaba ErrCarritoVacio, llegó %v", err)
	}
}

// Si el último producto ya no tiene stock, los anteriores deben recuperar
// las unidades descontadas (todo o nada).
func TestConfirmar_RevierteStockSiFalla(t *testing.T) {
	s, prods, cli := entorno(t)
	car, _ := s.Carrito(cli)
	_ = car.Agregar(1, 3)
	_ = car.Agregar(3, 2)
	_ = prods.DescontarStock(3, 1) // otro cliente compró un monitor mientras tanto

	if _, err := s.Confirmar(cli); !errors.Is(err, catalogo.ErrStockInsuficiente) {
		t.Fatalf("se esperaba ErrStockInsuficiente, llegó %v", err)
	}
	if stock(t, prods, 1) != 10 {
		t.Fatalf("el stock del teclado debía volver a 10, está en %d", stock(t, prods, 1))
	}
	if len(s.Pedidos(0)) != 0 {
		t.Fatal("no debía crearse ningún pedido")
	}
}

func TestCancelar_DevuelveStock(t *testing.T) {
	s, prods, cli := entorno(t)
	p, err := s.ComprarDirecto(cli, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CambiarEstado(p.ID(), Pagado); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CambiarEstado(p.ID(), Cancelado); err != nil {
		t.Fatal(err)
	}
	if stock(t, prods, 2) != 25 {
		t.Fatalf("stock = %d, se esperaba 25 tras cancelar", stock(t, prods, 2))
	}
	if _, err := s.CambiarEstado(p.ID(), Pagado); !errors.Is(err, ErrTransicionInvalida) {
		t.Fatalf("se esperaba ErrTransicionInvalida, llegó %v", err)
	}
	if _, err := s.CambiarEstado(p.ID(), "perdido"); !errors.Is(err, ErrEstadoDesconocido) {
		t.Fatalf("se esperaba ErrEstadoDesconocido, llegó %v", err)
	}
}

// Doble clic en "Comprar": dos confirmaciones simultáneas del mismo carrito
// deben producir un solo pedido.
func TestConfirmar_ConcurrenteMismoCarrito(t *testing.T) {
	s, prods, cli := entorno(t)
	car, _ := s.Carrito(cli)
	_ = car.Agregar(1, 1)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.Confirmar(cli) }()
	}
	wg.Wait()

	if n := len(s.Pedidos(cli)); n != 1 {
		t.Fatalf("se crearon %d pedidos, se esperaba 1", n)
	}
	if stock(t, prods, 1) != 9 {
		t.Fatalf("stock = %d, se esperaba 9", stock(t, prods, 1))
	}
}

func TestSimularCompras(t *testing.T) {
	s, prods, cli := entorno(t)
	r, err := s.SimularCompras(cli, 3, 200) // 200 compradores, stock 2
	if err != nil {
		t.Fatal(err)
	}
	if r.Exitosas != 2 || r.Rechazadas != 198 || r.StockFinal != 0 || !r.Consistente {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if stock(t, prods, 3) != 0 || len(s.Pedidos(0)) != 2 {
		t.Fatal("el stock o la cantidad de pedidos no coinciden")
	}
	if _, err := s.SimularCompras(cli, 3, 0); !errors.Is(err, catalogo.ErrCantidadInvalida) {
		t.Fatalf("se esperaba ErrCantidadInvalida, llegó %v", err)
	}
}

func TestEstadisticas_IgnoraCancelados(t *testing.T) {
	s, _, cli := entorno(t)
	_, _ = s.ComprarDirecto(cli, 2, 2) // 49 + IVA = 56.35
	p, _ := s.ComprarDirecto(cli, 1, 1)
	_, _ = s.CambiarEstado(p.ID(), Cancelado)

	e := s.Estadisticas()
	if e.TotalPedidos != 2 || e.PedidosPorEstado[Cancelado] != 1 || e.Ingresos != 56.35 {
		t.Fatalf("estadísticas inesperadas: %+v", e)
	}
	if len(e.MasVendidos) != 1 || e.MasVendidos[0].Unidades != 2 {
		t.Fatalf("más vendidos inesperado: %+v", e.MasVendidos)
	}
}
