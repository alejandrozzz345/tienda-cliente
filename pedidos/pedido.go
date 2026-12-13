package pedidos

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Errores del módulo de pedidos.
var (
	ErrCarritoVacio       = errors.New("el carrito está vacío")
	ErrPedidoNoEncontrado = errors.New("pedido no encontrado")
	ErrEstadoDesconocido  = errors.New("estado desconocido")
)

// Pedido es una compra confirmada.
// A diferencia del carrito, guarda una COPIA de los ítems con el precio del
// momento de la compra: si mañana sube el precio de un producto, el pedido
// antiguo conserva lo que el cliente realmente pagó.
type Pedido struct {
	id        int
	clienteID int
	items     []Item
	totales   Totales
	estado    Estado
	creado    time.Time
}

// Getters de solo lectura. Items devuelve una copia para que nadie pueda
// modificar el pedido desde fuera del paquete.
func (p Pedido) ID() int           { return p.id }
func (p Pedido) ClienteID() int    { return p.clienteID }
func (p Pedido) Totales() Totales  { return p.totales }
func (p Pedido) Estado() Estado    { return p.estado }
func (p Pedido) Creado() time.Time { return p.creado }
func (p Pedido) Items() []Item     { return append([]Item(nil), p.items...) }

// MarshalJSON define cómo se convierte un Pedido a JSON.
// Hace falta porque los campos son privados y encoding/json solo ve los
// campos exportados; así se mantiene la encapsulación y aun así se serializa.
func (p Pedido) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ID        int       `json:"id"`
		ClienteID int       `json:"cliente_id"`
		Items     []Item    `json:"items"`
		Totales   Totales   `json:"totales"`
		Estado    Estado    `json:"estado"`
		Creado    time.Time `json:"creado"`
	}{p.id, p.clienteID, p.items, p.totales, p.estado, p.creado})
}

// EstadoValido indica si el texto corresponde a uno de los estados conocidos.
func EstadoValido(e Estado) bool {
	_, ok := transiciones[e]
	return ok
}

// RepositorioPedidos define cómo se guardan y consultan los pedidos.
type RepositorioPedidos interface {
	Guardar(p Pedido) (Pedido, error)
	BuscarPorID(id int) (Pedido, error)
	Listar() []Pedido
	ListarPorCliente(clienteID int) []Pedido
	CambiarEstado(id int, nuevo Estado) (Pedido, error)
}

// RepoPedidosMemoria implementa RepositorioPedidos en memoria.
type RepoPedidosMemoria struct {
	mu       sync.RWMutex
	pedidos  map[int]Pedido
	ultimoID int
}

var _ RepositorioPedidos = (*RepoPedidosMemoria)(nil)

// NuevoRepoPedidosMemoria crea un repositorio de pedidos vacío.
func NuevoRepoPedidosMemoria() *RepoPedidosMemoria {
	return &RepoPedidosMemoria{pedidos: make(map[int]Pedido)}
}

// Guardar asigna ID, estado inicial y fecha al pedido.
func (r *RepoPedidosMemoria) Guardar(p Pedido) (Pedido, error) {
	if len(p.items) == 0 {
		return Pedido{}, fmt.Errorf("guardar pedido: %w", ErrCarritoVacio)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.ultimoID++
	p.id = r.ultimoID
	p.estado = Pendiente
	if p.creado.IsZero() {
		p.creado = time.Now()
	}
	r.pedidos[p.id] = p
	return p, nil
}

// BuscarPorID devuelve el pedido con ese ID.
func (r *RepoPedidosMemoria) BuscarPorID(id int) (Pedido, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.pedidos[id]
	if !ok {
		return Pedido{}, fmt.Errorf("buscar pedido %d: %w", id, ErrPedidoNoEncontrado)
	}
	return p, nil
}

// Listar devuelve todos los pedidos ordenados por ID.
func (r *RepoPedidosMemoria) Listar() []Pedido {
	return r.filtrar(func(Pedido) bool { return true })
}

// ListarPorCliente devuelve solo los pedidos de un cliente.
func (r *RepoPedidosMemoria) ListarPorCliente(clienteID int) []Pedido {
	return r.filtrar(func(p Pedido) bool { return p.clienteID == clienteID })
}

// filtrar recorre los pedidos y se queda con los que cumplen la condición.
// Recibe una función como parámetro (programación funcional): así Listar y
// ListarPorCliente comparten el mismo código.
func (r *RepoPedidosMemoria) filtrar(cumple func(Pedido) bool) []Pedido {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := []Pedido{}
	for _, p := range r.pedidos {
		if cumple(p) {
			lista = append(lista, p)
		}
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}

// CambiarEstado aplica una transición respetando las reglas de estado.go.
// La lectura, la validación y la escritura ocurren bajo el mismo candado
// para que dos peticiones simultáneas no apliquen transiciones incompatibles
// (por ejemplo, "enviar" y "cancelar" a la vez).
func (r *RepoPedidosMemoria) CambiarEstado(id int, nuevo Estado) (Pedido, error) {
	if !EstadoValido(nuevo) {
		return Pedido{}, fmt.Errorf("cambiar estado del pedido %d a %q: %w", id, nuevo, ErrEstadoDesconocido)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.pedidos[id]
	if !ok {
		return Pedido{}, fmt.Errorf("cambiar estado del pedido %d: %w", id, ErrPedidoNoEncontrado)
	}
	if !p.estado.PuedePasarA(nuevo) {
		return Pedido{}, fmt.Errorf("pedido %d de %s a %s: %w", id, p.estado, nuevo, ErrTransicionInvalida)
	}
	p.estado = nuevo
	r.pedidos[id] = p
	return p, nil
}
