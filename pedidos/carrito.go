package pedidos

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"

	"tienda/catalogo"
)

// Reglas de negocio. Están como constantes para cambiarlas en un solo lugar.
const (
	TasaIVA         = 0.15  // impuesto sobre el valor ya descontado
	DescuentoMinimo = 100.0 // desde este subtotal se aplica descuento
	TasaDescuento   = 0.10  // 10% de descuento
)

// ErrItemNoEncontrado se devuelve al quitar un producto que no está en el carrito.
var ErrItemNoEncontrado = errors.New("el producto no está en el carrito")

// Item es una línea del carrito: un producto con su cantidad y precio.
// Es una copia de solo lectura: cambiarla no afecta al carrito.
// Las etiquetas `json:"..."` indican el nombre de cada campo al serializar.
type Item struct {
	ProductoID     int     `json:"producto_id"`
	Nombre         string  `json:"nombre"`
	Cantidad       int     `json:"cantidad"`
	PrecioUnitario float64 `json:"precio_unitario"`
}

// Subtotal de la línea (cantidad x precio).
func (i Item) Subtotal() float64 {
	return redondear(float64(i.Cantidad) * i.PrecioUnitario)
}

// Totales agrupa los montos calculados de un carrito.
type Totales struct {
	Subtotal  float64 `json:"subtotal"`
	Descuento float64 `json:"descuento"`
	Impuestos float64 `json:"impuestos"`
	Total     float64 `json:"total"`
}

// Carrito guarda los productos que un cliente quiere comprar.
// Solo guarda ID -> cantidad; los precios se consultan al catálogo, así el
// carrito nunca tiene un precio desactualizado.
//
// Tiene su propio candado porque, en la API, el mismo cliente podría enviar
// dos peticiones a la vez (por ejemplo, dos pestañas del navegador).
type Carrito struct {
	mu        sync.Mutex           // protege items
	pago      sync.Mutex           // evita confirmar el mismo carrito dos veces a la vez
	productos catalogo.Repositorio // depende de la INTERFAZ, no de RepoMemoria
	items     map[int]int
}

// NuevoCarrito crea un carrito vacío que consulta productos en el catálogo dado.
func NuevoCarrito(productos catalogo.Repositorio) *Carrito {
	return &Carrito{productos: productos, items: make(map[int]int)}
}

// Agregar suma unidades de un producto al carrito.
// Se valida contra el stock en este momento para avisar temprano, pero el
// stock no se reserva: la comprobación definitiva ocurre al confirmar el pedido.
func (c *Carrito) Agregar(productoID, cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("agregar al carrito: %w", catalogo.ErrCantidadInvalida)
	}
	p, err := c.productos.BuscarPorID(productoID)
	if err != nil {
		return fmt.Errorf("agregar al carrito: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !p.Activo() {
		return fmt.Errorf("agregar al carrito el producto %d: %w", productoID, catalogo.ErrProductoInactivo)
	}
	// Se compara con lo que YA hay en el carrito más lo nuevo, no solo con lo nuevo.
	total := c.items[productoID] + cantidad
	if total > p.Stock() {
		return fmt.Errorf("agregar al carrito el producto %d (hay %d, el carrito tendría %d): %w",
			productoID, p.Stock(), total, catalogo.ErrStockInsuficiente)
	}
	c.items[productoID] = total
	return nil
}

// Quitar elimina por completo un producto del carrito.
func (c *Carrito) Quitar(productoID int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.items[productoID]; !ok {
		return fmt.Errorf("quitar producto %d del carrito: %w", productoID, ErrItemNoEncontrado)
	}
	delete(c.items, productoID)
	return nil
}

// EstaVacio indica si el carrito no tiene productos.
func (c *Carrito) EstaVacio() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items) == 0
}

// Vaciar elimina todos los productos (se usa después de confirmar un pedido).
func (c *Carrito) Vaciar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[int]int)
}

// Items devuelve las líneas del carrito ordenadas por ID de producto,
// con el nombre y precio actuales del catálogo.
// Se ordena porque los mapas de Go no tienen orden fijo.
func (c *Carrito) Items() ([]Item, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ids := make([]int, 0, len(c.items))
	for id := range c.items {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	items := make([]Item, 0, len(ids))
	for _, id := range ids {
		p, err := c.productos.BuscarPorID(id)
		if err != nil {
			return nil, fmt.Errorf("leer carrito: %w", err)
		}
		items = append(items, Item{
			ProductoID:     id,
			Nombre:         p.Nombre(),
			Cantidad:       c.items[id],
			PrecioUnitario: p.Precio(),
		})
	}
	return items, nil
}

// Totales calcula subtotal, descuento, impuestos y total del carrito.
func (c *Carrito) Totales() (Totales, error) {
	items, err := c.Items()
	if err != nil {
		return Totales{}, err
	}
	return calcularTotales(items), nil
}

// calcularTotales es una función aparte (y no parte de Carrito) para que el
// pedido pueda reutilizarla con los precios congelados al confirmar la compra.
func calcularTotales(items []Item) Totales {
	var subtotal float64
	for _, it := range items {
		subtotal += it.Subtotal()
	}
	subtotal = redondear(subtotal)

	// El descuento se aplica ANTES del impuesto: el IVA se cobra sobre lo que
	// el cliente realmente paga por los productos.
	var descuento float64
	if subtotal >= DescuentoMinimo {
		descuento = redondear(subtotal * TasaDescuento)
	}
	base := subtotal - descuento
	impuestos := redondear(base * TasaIVA)

	return Totales{
		Subtotal:  subtotal,
		Descuento: descuento,
		Impuestos: impuestos,
		Total:     redondear(base + impuestos),
	}
}

// redondear deja un monto con 2 decimales (centavos). Sin esto, los números
// decimales de la computadora acumulan errores como 11.630000000000001.
func redondear(monto float64) float64 {
	return math.Round(monto*100) / 100
}
