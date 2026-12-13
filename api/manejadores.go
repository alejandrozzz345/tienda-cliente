package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"tienda/catalogo"
	"tienda/clientes"
	"tienda/pedidos"
)

// ---------- Cuerpos de las peticiones (lo que el cliente envía en JSON) ----------

type productoEntrada struct {
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

type cantidadEntrada struct {
	Cantidad int `json:"cantidad"`
}

type clienteEntrada struct {
	Nombre    string `json:"nombre"`
	Correo    string `json:"correo"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
}

type itemEntrada struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

type estadoEntrada struct {
	Estado pedidos.Estado `json:"estado"`
}

type simulacionEntrada struct {
	ClienteID   int `json:"cliente_id"`
	ProductoID  int `json:"producto_id"`
	Compradores int `json:"compradores"`
}

// carritoSalida es la respuesta de los servicios del carrito.
type carritoSalida struct {
	ClienteID int             `json:"cliente_id"`
	Items     []pedidos.Item  `json:"items"`
	Totales   pedidos.Totales `json:"totales"`
}

// ---------- Productos ----------

// listarProductos: GET /api/productos?q=texto&categoria=nombre
func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {
	lista := s.productos.Listar()
	if q := r.URL.Query().Get("q"); q != "" {
		lista = s.productos.BuscarPorNombre(q)
	}
	if cat := r.URL.Query().Get("categoria"); cat != "" {
		lista = filtrar(lista, func(p catalogo.Producto) bool {
			return strings.EqualFold(p.Categoria(), cat)
		})
	}
	escribirJSON(w, http.StatusOK, lista)
}

// obtenerProducto: GET /api/productos/{id}
func (s *Servidor) obtenerProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.productos.BuscarPorID(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, p)
}

// crearProducto: POST /api/productos
func (s *Servidor) crearProducto(w http.ResponseWriter, r *http.Request) {
	var in productoEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	p, err := catalogo.NuevoProducto(in.Nombre, in.Categoria, in.Precio, in.Stock)
	if err == nil {
		p, err = s.productos.Guardar(p)
	}
	if err != nil {
		escribirError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/productos/%d", p.ID()))
	escribirJSON(w, http.StatusCreated, p)
}

// actualizarProducto: PUT /api/productos/{id}
// El stock no se cambia aquí: tiene su propio servicio para que quede claro
// cuándo entra mercadería.
func (s *Servidor) actualizarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var in productoEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	if err := s.productos.Actualizar(id, in.Nombre, in.Categoria, in.Precio); err != nil {
		escribirError(w, err)
		return
	}
	p, _ := s.productos.BuscarPorID(id)
	escribirJSON(w, http.StatusOK, p)
}

// desactivarProducto: DELETE /api/productos/{id} (baja lógica)
func (s *Servidor) desactivarProducto(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := s.productos.Desactivar(id); err != nil {
		escribirError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reponerStock: POST /api/productos/{id}/stock  {"cantidad": 10}
func (s *Servidor) reponerStock(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var in cantidadEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	if err := s.productos.ReponerStock(id, in.Cantidad); err != nil {
		escribirError(w, err)
		return
	}
	p, _ := s.productos.BuscarPorID(id)
	escribirJSON(w, http.StatusOK, p)
}

// ---------- Clientes ----------

// listarClientes: GET /api/clientes
func (s *Servidor) listarClientes(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, s.clientes.Listar())
}

// obtenerCliente: GET /api/clientes/{id}
func (s *Servidor) obtenerCliente(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	c, err := s.clientes.BuscarPorID(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, c)
}

// crearCliente: POST /api/clientes
func (s *Servidor) crearCliente(w http.ResponseWriter, r *http.Request) {
	var in clienteEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	c, err := clientes.NuevoCliente(in.Nombre, in.Correo, in.Telefono, in.Direccion)
	if err == nil {
		c, err = s.clientes.Guardar(c)
	}
	if err != nil {
		escribirError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/clientes/%d", c.ID()))
	escribirJSON(w, http.StatusCreated, c)
}

// actualizarCliente: PUT /api/clientes/{id}
func (s *Servidor) actualizarCliente(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var in clienteEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	if err := s.clientes.Actualizar(id, in.Nombre, in.Correo, in.Telefono, in.Direccion); err != nil {
		escribirError(w, err)
		return
	}
	c, _ := s.clientes.BuscarPorID(id)
	escribirJSON(w, http.StatusOK, c)
}

// ---------- Carrito ----------

// responderCarrito envía el contenido y los totales del carrito.
func (s *Servidor) responderCarrito(w http.ResponseWriter, clienteID int, car *pedidos.Carrito) {
	items, err := car.Items()
	if err != nil {
		escribirError(w, err)
		return
	}
	t, err := car.Totales()
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, carritoSalida{ClienteID: clienteID, Items: items, Totales: t})
}

// verCarrito: GET /api/clientes/{id}/carrito
func (s *Servidor) verCarrito(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	car, err := s.ventas.Carrito(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	s.responderCarrito(w, id, car)
}

// agregarAlCarrito: POST /api/clientes/{id}/carrito  {"producto_id": 1, "cantidad": 2}
func (s *Servidor) agregarAlCarrito(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var in itemEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	car, err := s.ventas.Carrito(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := car.Agregar(in.ProductoID, in.Cantidad); err != nil {
		escribirError(w, err)
		return
	}
	s.responderCarrito(w, id, car)
}

// quitarDelCarrito: DELETE /api/clientes/{id}/carrito/{productoID}
func (s *Servidor) quitarDelCarrito(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	productoID, err := idDeRuta(r, "productoID")
	if err != nil {
		escribirError(w, err)
		return
	}
	car, err := s.ventas.Carrito(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	if err := car.Quitar(productoID); err != nil {
		escribirError(w, err)
		return
	}
	s.responderCarrito(w, id, car)
}

// ---------- Pedidos ----------

// confirmarPedido: POST /api/clientes/{id}/pedidos (convierte el carrito en pedido)
func (s *Servidor) confirmarPedido(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.ventas.Confirmar(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/pedidos/%d", p.ID()))
	escribirJSON(w, http.StatusCreated, p)
}

// listarPedidos: GET /api/pedidos?cliente=1&estado=pagado
func (s *Servidor) listarPedidos(w http.ResponseWriter, r *http.Request) {
	clienteID := 0
	if texto := r.URL.Query().Get("cliente"); texto != "" {
		n, err := strconv.Atoi(texto)
		if err != nil || n <= 0 {
			escribirError(w, fmt.Errorf("%w: cliente %q no es un número válido", errPeticion, texto))
			return
		}
		clienteID = n
	}
	lista := s.ventas.Pedidos(clienteID)
	if estado := pedidos.Estado(r.URL.Query().Get("estado")); estado != "" {
		lista = filtrar(lista, func(p pedidos.Pedido) bool { return p.Estado() == estado })
	}
	escribirJSON(w, http.StatusOK, lista)
}

// obtenerPedido: GET /api/pedidos/{id}
func (s *Servidor) obtenerPedido(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.ventas.Pedido(id)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, p)
}

// cambiarEstado: PATCH /api/pedidos/{id}/estado  {"estado": "pagado"}
func (s *Servidor) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := idDeRuta(r, "id")
	if err != nil {
		escribirError(w, err)
		return
	}
	var in estadoEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	p, err := s.ventas.CambiarEstado(id, in.Estado)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, p)
}

// ---------- Reportes y concurrencia ----------

// estadisticas: GET /api/estadisticas
func (s *Servidor) estadisticas(w http.ResponseWriter, _ *http.Request) {
	escribirJSON(w, http.StatusOK, s.ventas.Estadisticas())
}

// simularCompras: POST /api/simulaciones/compras
// {"cliente_id": 1, "producto_id": 3, "compradores": 50}
// Lanza muchas compras simultáneas del mismo producto para demostrar que el
// stock nunca queda negativo ni se vende dos veces la misma unidad.
func (s *Servidor) simularCompras(w http.ResponseWriter, r *http.Request) {
	var in simulacionEntrada
	if err := leerJSON(w, r, &in); err != nil {
		escribirError(w, err)
		return
	}
	res, err := s.ventas.SimularCompras(in.ClienteID, in.ProductoID, in.Compradores)
	if err != nil {
		escribirError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, res)
}

// filtrar es una función genérica (Go 1.18+) de orden superior: recibe una
// lista de cualquier tipo y una función que decide qué elementos conservar.
func filtrar[T any](lista []T, cumple func(T) bool) []T {
	resultado := make([]T, 0, len(lista))
	for _, v := range lista {
		if cumple(v) {
			resultado = append(resultado, v)
		}
	}
	return resultado
}
