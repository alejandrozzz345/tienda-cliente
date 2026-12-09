package clientes

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Repositorio define qué se puede hacer con los clientes, sin decir cómo se
// guardan. El módulo de pedidos dependerá de esta interfaz, no de RepoMemoria.
type Repositorio interface {
	Guardar(c Cliente) (Cliente, error)
	BuscarPorID(id int) (Cliente, error)
	Actualizar(id int, nombre, correo, telefono, direccion string) error
	Listar() []Cliente
}

// RepoMemoria implementa Repositorio con mapas.
type RepoMemoria struct {
	mu        sync.RWMutex
	clientes  map[int]Cliente
	porCorreo map[string]int // índice correo -> ID, para detectar duplicados en O(1)
	ultimoID  int
}

var _ Repositorio = (*RepoMemoria)(nil)

// NuevoRepoMemoria crea un repositorio vacío.
func NuevoRepoMemoria() *RepoMemoria {
	return &RepoMemoria{
		clientes:  make(map[int]Cliente),
		porCorreo: make(map[string]int),
	}
}

// Guardar valida, comprueba que el correo no exista y asigna un ID nuevo.
func (r *RepoMemoria) Guardar(c Cliente) (Cliente, error) {
	if err := c.validar(); err != nil {
		return Cliente{}, fmt.Errorf("guardar cliente: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, existe := r.porCorreo[c.correo]; existe {
		return Cliente{}, fmt.Errorf("guardar cliente: %w", ErrCorreoDuplicado)
	}
	r.ultimoID++
	c.id = r.ultimoID
	r.clientes[c.id] = c
	r.porCorreo[c.correo] = c.id
	return c, nil
}

// BuscarPorID devuelve el cliente con ese ID.
func (r *RepoMemoria) BuscarPorID(id int) (Cliente, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.clientes[id]
	if !ok {
		return Cliente{}, fmt.Errorf("buscar cliente %d: %w", id, ErrNoEncontrado)
	}
	return c, nil
}

// Actualizar cambia los datos de un cliente conservando su ID.
func (r *RepoMemoria) Actualizar(id int, nombre, correo, telefono, direccion string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	actual, ok := r.clientes[id]
	if !ok {
		return fmt.Errorf("actualizar cliente %d: %w", id, ErrNoEncontrado)
	}
	// Se valida sobre una copia: si algo falla, el original queda intacto.
	nuevo := actual
	nuevo.nombre = strings.TrimSpace(nombre)
	nuevo.correo = strings.ToLower(strings.TrimSpace(correo))
	nuevo.telefono = strings.TrimSpace(telefono)
	nuevo.direccion = strings.TrimSpace(direccion)
	if err := nuevo.validar(); err != nil {
		return fmt.Errorf("actualizar cliente %d: %w", id, err)
	}
	// Si cambió el correo, no puede chocar con el de otro cliente.
	if nuevo.correo != actual.correo {
		if _, existe := r.porCorreo[nuevo.correo]; existe {
			return fmt.Errorf("actualizar cliente %d: %w", id, ErrCorreoDuplicado)
		}
		delete(r.porCorreo, actual.correo)
		r.porCorreo[nuevo.correo] = id
	}
	r.clientes[id] = nuevo
	return nil
}

// Listar devuelve todos los clientes ordenados por ID.
func (r *RepoMemoria) Listar() []Cliente {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]Cliente, 0, len(r.clientes))
	for _, c := range r.clientes {
		lista = append(lista, c)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].id < lista[j].id })
	return lista
}
