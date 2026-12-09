package catalogo

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Repositorio define QUÉ se puede hacer con el catálogo, sin decir CÓMO se
// guarda. Hoy hay una versión en memoria; mañana podría haber una con base de
// datos y el resto del sistema (clientes, pedidos) no tendría que cambiar.
type Repositorio interface {
	Guardar(p Producto) (Producto, error)
	BuscarPorID(id int) (Producto, error)
	Actualizar(id int, nombre, categoria string, precio float64) error
	Desactivar(id int) error
	DescontarStock(id, cantidad int) error
	ReponerStock(id, cantidad int) error
	Listar() []Producto
	BuscarPorNombre(texto string) []Producto
}

// RepoMemoria implementa Repositorio usando un mapa.
// Se usa map[int]Producto en lugar de un slice porque buscar por ID es O(1);
// con slice habría que recorrer todo el catálogo en cada consulta.
type RepoMemoria struct {
	mu        sync.RWMutex // un servidor HTTP atiende peticiones en paralelo
	productos map[int]Producto
	ultimoID  int
}

// Comprobación en tiempo de compilación de que RepoMemoria cumple la interfaz.
var _ Repositorio = (*RepoMemoria)(nil)

// NuevoRepoMemoria crea un repositorio vacío.
func NuevoRepoMemoria() *RepoMemoria {
	return &RepoMemoria{productos: make(map[int]Producto)}
}

// Guardar asigna un ID nuevo y almacena el producto.
func (r *RepoMemoria) Guardar(p Producto) (Producto, error) {
	if err := p.validar(); err != nil {
		return Producto{}, fmt.Errorf("guardar producto: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.ultimoID++ // contador propio: un ID nunca se reutiliza aunque se desactive un producto
	p.id = r.ultimoID
	p.activo = true
	r.productos[p.id] = p
	return p, nil
}

// BuscarPorID devuelve el producto (activo o no) con ese ID.
func (r *RepoMemoria) BuscarPorID(id int) (Producto, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.productos[id]
	if !ok {
		return Producto{}, fmt.Errorf("buscar producto %d: %w", id, ErrNoEncontrado)
	}
	return p, nil
}

// Actualizar cambia los datos de un producto conservando su ID y su estado.
func (r *RepoMemoria) Actualizar(id int, nombre, categoria string, precio float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	actual, ok := r.productos[id]
	if !ok {
		return fmt.Errorf("actualizar producto %d: %w", id, ErrNoEncontrado)
	}
	// Se valida sobre una copia: si falla, el original queda intacto.
	nuevo := actual
	nuevo.nombre = strings.TrimSpace(nombre)
	nuevo.categoria = strings.TrimSpace(categoria)
	nuevo.precio = precio
	if err := nuevo.validar(); err != nil {
		return fmt.Errorf("actualizar producto %d: %w", id, err)
	}
	r.productos[id] = nuevo
	return nil
}

// Desactivar hace una baja lógica: el producto se conserva (los pedidos
// antiguos lo siguen referenciando) pero deja de aparecer en los listados.
func (r *RepoMemoria) Desactivar(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.productos[id]
	if !ok {
		return fmt.Errorf("desactivar producto %d: %w", id, ErrNoEncontrado)
	}
	p.activo = false
	r.productos[id] = p
	return nil
}

// Listar devuelve los productos activos ordenados por ID.
// Los mapas en Go no tienen orden, así que se ordena para que la salida sea
// siempre la misma.
func (r *RepoMemoria) Listar() []Producto {
	r.mu.RLock()
	defer r.mu.RUnlock()

	activos := make([]Producto, 0, len(r.productos))
	for _, p := range r.productos {
		if p.activo {
			activos = append(activos, p)
		}
	}
	sort.Slice(activos, func(i, j int) bool { return activos[i].id < activos[j].id })
	return activos
}

// BuscarPorNombre filtra los productos activos cuyo nombre contiene el texto,
// sin distinguir mayúsculas.
func (r *RepoMemoria) BuscarPorNombre(texto string) []Producto {
	texto = strings.ToLower(texto)
	resultado := []Producto{}
	for _, p := range r.Listar() {
		if strings.Contains(strings.ToLower(p.nombre), texto) {
			resultado = append(resultado, p)
		}
	}
	return resultado
}

// DescontarStock resta unidades al stock (por ejemplo, al confirmar un pedido).
// La comprobación y la resta ocurren dentro del MISMO candado: si fueran dos
// pasos separados, dos pedidos simultáneos podrían ver "queda 1" y llevarse
// ambos la última unidad, dejando el stock en negativo.
func (r *RepoMemoria) DescontarStock(id, cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("descontar stock del producto %d: %w", id, ErrCantidadInvalida)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.productos[id]
	if !ok {
		return fmt.Errorf("descontar stock del producto %d: %w", id, ErrNoEncontrado)
	}
	if !p.activo {
		return fmt.Errorf("descontar stock del producto %d: %w", id, ErrProductoInactivo)
	}
	if p.stock < cantidad {
		return fmt.Errorf("descontar stock del producto %d (hay %d, se piden %d): %w",
			id, p.stock, cantidad, ErrStockInsuficiente)
	}
	p.stock -= cantidad
	r.productos[id] = p
	return nil
}

// ReponerStock suma unidades al stock (por ejemplo, al cancelar un pedido
// o al recibir mercadería). Sí se permite en productos desactivados.
func (r *RepoMemoria) ReponerStock(id, cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("reponer stock del producto %d: %w", id, ErrCantidadInvalida)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.productos[id]
	if !ok {
		return fmt.Errorf("reponer stock del producto %d: %w", id, ErrNoEncontrado)
	}
	p.stock += cantidad
	r.productos[id] = p
	return nil
}
