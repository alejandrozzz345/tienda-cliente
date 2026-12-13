package pedidos

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"tienda/catalogo"
	"tienda/clientes"
)

// Servicio coordina carritos, stock y pedidos.
// Depende solo de INTERFACES (catalogo.Repositorio, clientes.Repositorio,
// RepositorioPedidos), así que en las pruebas o en el futuro se puede
// cambiar el almacenamiento sin tocar esta lógica.
type Servicio struct {
	productos catalogo.Repositorio
	clientes  clientes.Repositorio
	pedidos   RepositorioPedidos

	mu       sync.Mutex       // protege el mapa de carritos
	carritos map[int]*Carrito // un carrito por cliente
}

// NuevoServicio arma el servicio con sus dependencias.
func NuevoServicio(p catalogo.Repositorio, c clientes.Repositorio, r RepositorioPedidos) *Servicio {
	return &Servicio{productos: p, clientes: c, pedidos: r, carritos: make(map[int]*Carrito)}
}

// Carrito devuelve el carrito del cliente; si aún no tiene uno, lo crea.
func (s *Servicio) Carrito(clienteID int) (*Carrito, error) {
	if _, err := s.clientes.BuscarPorID(clienteID); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.carritos[clienteID]
	if !ok {
		c = NuevoCarrito(s.productos)
		s.carritos[clienteID] = c
	}
	return c, nil
}

// Confirmar convierte el carrito del cliente en un pedido.
//
// Pasos: 1) congelar los ítems con su precio actual, 2) descontar el stock
// de cada producto, 3) guardar el pedido y 4) vaciar el carrito.
// Si el paso 2 falla a mitad (por ejemplo, otro cliente se llevó la última
// unidad del tercer producto), se DEVUELVE el stock ya descontado de los
// productos anteriores: el pedido se hace completo o no se hace.
func (s *Servicio) Confirmar(clienteID int) (Pedido, error) {
	car, err := s.Carrito(clienteID)
	if err != nil {
		return Pedido{}, fmt.Errorf("confirmar pedido: %w", err)
	}
	// Evita que el mismo carrito se confirme dos veces a la vez
	// (doble clic en "Comprar" o dos pestañas).
	car.pago.Lock()
	defer car.pago.Unlock()

	items, err := car.Items()
	if err != nil {
		return Pedido{}, fmt.Errorf("confirmar pedido: %w", err)
	}
	p, err := s.crearPedido(clienteID, items)
	if err != nil {
		return Pedido{}, err
	}
	car.Vaciar()
	return p, nil
}

// ComprarDirecto crea un pedido de un solo producto sin pasar por el carrito
// ("comprar ahora"). Es seguro llamarlo desde muchas goroutines a la vez.
func (s *Servicio) ComprarDirecto(clienteID, productoID, cantidad int) (Pedido, error) {
	if _, err := s.clientes.BuscarPorID(clienteID); err != nil {
		return Pedido{}, fmt.Errorf("comprar: %w", err)
	}
	if cantidad <= 0 {
		return Pedido{}, fmt.Errorf("comprar: %w", catalogo.ErrCantidadInvalida)
	}
	prod, err := s.productos.BuscarPorID(productoID)
	if err != nil {
		return Pedido{}, fmt.Errorf("comprar: %w", err)
	}
	item := Item{ProductoID: productoID, Nombre: prod.Nombre(), Cantidad: cantidad, PrecioUnitario: prod.Precio()}
	return s.crearPedido(clienteID, []Item{item})
}

// crearPedido descuenta el stock (con reversión si algo falla) y guarda el pedido.
func (s *Servicio) crearPedido(clienteID int, items []Item) (Pedido, error) {
	if len(items) == 0 {
		return Pedido{}, fmt.Errorf("confirmar pedido: %w", ErrCarritoVacio)
	}
	descontados := make([]Item, 0, len(items))
	for _, it := range items {
		if err := s.productos.DescontarStock(it.ProductoID, it.Cantidad); err != nil {
			s.devolverStock(descontados)
			return Pedido{}, fmt.Errorf("confirmar pedido: %w", err)
		}
		descontados = append(descontados, it)
	}
	p := Pedido{
		clienteID: clienteID,
		items:     items,
		totales:   calcularTotales(items),
		creado:    time.Now(),
	}
	guardado, err := s.pedidos.Guardar(p)
	if err != nil {
		s.devolverStock(descontados)
		return Pedido{}, err
	}
	return guardado, nil
}

// devolverStock repone las unidades de los ítems indicados.
func (s *Servicio) devolverStock(items []Item) {
	for _, it := range items {
		// ReponerStock solo falla si el producto no existe o la cantidad es
		// inválida; ninguno de los dos casos puede darse con ítems que ya se
		// descontaron, por eso se ignora el error.
		_ = s.productos.ReponerStock(it.ProductoID, it.Cantidad)
	}
}

// CambiarEstado mueve el pedido a otro estado. Si se cancela, el stock
// vuelve al catálogo.
func (s *Servicio) CambiarEstado(pedidoID int, nuevo Estado) (Pedido, error) {
	p, err := s.pedidos.CambiarEstado(pedidoID, nuevo)
	if err != nil {
		return Pedido{}, err
	}
	if nuevo == Cancelado {
		s.devolverStock(p.items)
	}
	return p, nil
}

// Pedido busca un pedido por ID.
func (s *Servicio) Pedido(id int) (Pedido, error) { return s.pedidos.BuscarPorID(id) }

// Pedidos lista todos los pedidos, o solo los de un cliente si clienteID > 0.
func (s *Servicio) Pedidos(clienteID int) []Pedido {
	if clienteID > 0 {
		return s.pedidos.ListarPorCliente(clienteID)
	}
	return s.pedidos.Listar()
}

// VentaProducto resume cuántas unidades se vendieron de un producto.
type VentaProducto struct {
	ProductoID int     `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	Unidades   int     `json:"unidades"`
	Ingresos   float64 `json:"ingresos"`
}

// Resumen son las estadísticas generales de la tienda.
type Resumen struct {
	TotalPedidos     int             `json:"total_pedidos"`
	PedidosPorEstado map[Estado]int  `json:"pedidos_por_estado"`
	Ingresos         float64         `json:"ingresos"`
	TicketPromedio   float64         `json:"ticket_promedio"`
	MasVendidos      []VentaProducto `json:"mas_vendidos"`
}

// Estadisticas calcula el resumen de ventas. Los pedidos cancelados se
// cuentan por estado, pero no suman ingresos ni unidades vendidas.
func (s *Servicio) Estadisticas() Resumen {
	todos := s.pedidos.Listar()
	r := Resumen{TotalPedidos: len(todos), PedidosPorEstado: map[Estado]int{}, MasVendidos: []VentaProducto{}}

	ventas := map[int]*VentaProducto{}
	validos := 0
	for _, p := range todos {
		r.PedidosPorEstado[p.estado]++
		if p.estado == Cancelado {
			continue
		}
		validos++
		r.Ingresos += p.totales.Total
		for _, it := range p.items {
			v, ok := ventas[it.ProductoID]
			if !ok {
				v = &VentaProducto{ProductoID: it.ProductoID, Nombre: it.Nombre}
				ventas[it.ProductoID] = v
			}
			v.Unidades += it.Cantidad
			v.Ingresos = redondear(v.Ingresos + it.Subtotal())
		}
	}
	r.Ingresos = redondear(r.Ingresos)
	if validos > 0 {
		r.TicketPromedio = redondear(r.Ingresos / float64(validos))
	}
	for _, v := range ventas {
		r.MasVendidos = append(r.MasVendidos, *v)
	}
	sort.Slice(r.MasVendidos, func(i, j int) bool {
		a, b := r.MasVendidos[i], r.MasVendidos[j]
		if a.Unidades != b.Unidades {
			return a.Unidades > b.Unidades
		}
		return a.ProductoID < b.ProductoID
	})
	if len(r.MasVendidos) > 5 {
		r.MasVendidos = r.MasVendidos[:5]
	}
	return r
}

// ResultadoSimulacion describe qué pasó cuando muchos compradores
// intentaron comprar el mismo producto al mismo tiempo.
type ResultadoSimulacion struct {
	ProductoID   int     `json:"producto_id"`
	Compradores  int     `json:"compradores"`
	StockInicial int     `json:"stock_inicial"`
	Exitosas     int     `json:"compras_exitosas"`
	Rechazadas   int     `json:"compras_rechazadas"`
	StockFinal   int     `json:"stock_final"`
	Consistente  bool    `json:"consistente"`
	DuracionMs   float64 `json:"duracion_ms"`
}

// SimularCompras lanza una goroutine por comprador; todos intentan comprar
// 1 unidad del mismo producto en el mismo instante.
//
// Demuestra la concurrencia: las goroutines corren en paralelo, un
// sync.WaitGroup espera a que terminen todas y un canal (chan) recoge el
// resultado de cada una. Gracias al candado de DescontarStock nunca se
// venden más unidades de las que existen: Exitosas == StockInicial
// (si hay más compradores que stock) y el stock final nunca es negativo.
func (s *Servicio) SimularCompras(clienteID, productoID, compradores int) (ResultadoSimulacion, error) {
	if compradores <= 0 || compradores > 1000 {
		return ResultadoSimulacion{}, fmt.Errorf("simulación: los compradores deben estar entre 1 y 1000: %w", catalogo.ErrCantidadInvalida)
	}
	prod, err := s.productos.BuscarPorID(productoID)
	if err != nil {
		return ResultadoSimulacion{}, fmt.Errorf("simulación: %w", err)
	}
	inicio := time.Now()

	resultados := make(chan error, compradores) // con búfer: ninguna goroutine se bloquea al enviar
	var wg sync.WaitGroup
	salida := make(chan struct{}) // "pistola de largada": todas arrancan a la vez

	for i := 0; i < compradores; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-salida
			_, err := s.ComprarDirecto(clienteID, productoID, 1)
			resultados <- err
		}()
	}
	close(salida) // se liberan todas las goroutines al mismo tiempo
	wg.Wait()
	close(resultados)

	res := ResultadoSimulacion{ProductoID: productoID, Compradores: compradores, StockInicial: prod.Stock()}
	for err := range resultados {
		if err == nil {
			res.Exitosas++
		} else {
			res.Rechazadas++
		}
	}
	final, _ := s.productos.BuscarPorID(productoID)
	res.StockFinal = final.Stock()
	res.Consistente = res.StockFinal >= 0 && res.StockInicial-res.Exitosas == res.StockFinal
	res.DuracionMs = float64(time.Since(inicio).Microseconds()) / 1000
	return res, nil
}
