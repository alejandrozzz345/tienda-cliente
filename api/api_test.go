package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"tienda/catalogo"
	"tienda/clientes"
	"tienda/pedidos"
)

// nuevoServidorDePrueba levanta la API real en un puerto temporal
// (httptest.Server) con 2 productos y 1 cliente.
func nuevoServidorDePrueba(t *testing.T) *httptest.Server {
	t.Helper()
	prods := catalogo.NuevoRepoMemoria()
	p1, _ := catalogo.NuevoProducto("Teclado", "Periféricos", 45.90, 10)
	p2, _ := catalogo.NuevoProducto("Monitor", "Pantallas", 139, 3)
	_, _ = prods.Guardar(p1)
	_, _ = prods.Guardar(p2)
	cli := clientes.NuevoRepoMemoria()
	c, _ := clientes.NuevoCliente("Ana", "ana@correo.com", "099", "Quito")
	_, _ = cli.Guardar(c)

	ventas := pedidos.NuevoServicio(prods, cli, pedidos.NuevoRepoPedidosMemoria())
	srv := httptest.NewServer(NuevoServidor(prods, cli, ventas).Rutas())
	t.Cleanup(srv.Close)
	return srv
}

// llamar hace una petición HTTP real y decodifica la respuesta JSON en destino.
func llamar(t *testing.T, srv *httptest.Server, metodo, ruta, cuerpo string, destino any) int {
	t.Helper()
	var body io.Reader
	if cuerpo != "" {
		body = bytes.NewBufferString(cuerpo)
	}
	req, _ := http.NewRequest(metodo, srv.URL+ruta, body)
	req.Header.Set("Content-Type", "application/json")
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if destino != nil {
		if err := json.NewDecoder(res.Body).Decode(destino); err != nil {
			t.Fatalf("%s %s: respuesta no es JSON válido: %v", metodo, ruta, err)
		}
	}
	return res.StatusCode
}

// ---------- Pruebas de integración: cada servicio web con sus códigos HTTP ----------

func TestServicios_CodigosHTTP(t *testing.T) {
	srv := nuevoServidorDePrueba(t)
	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		codigo                       int
	}{
		{"salud", "GET", "/api/salud", "", 200},
		{"listar productos", "GET", "/api/productos", "", 200},
		{"buscar productos", "GET", "/api/productos?q=tecl", "", 200},
		{"obtener producto", "GET", "/api/productos/1", "", 200},
		{"producto inexistente", "GET", "/api/productos/99", "", 404},
		{"id no numérico", "GET", "/api/productos/abc", "", 400},
		{"crear producto", "POST", "/api/productos", `{"nombre":"Cable","categoria":"X","precio":3,"stock":5}`, 201},
		{"crear producto precio 0", "POST", "/api/productos", `{"nombre":"Cable","precio":0,"stock":5}`, 400},
		{"JSON mal formado", "POST", "/api/productos", `{"nombre":`, 400},
		{"campo desconocido", "POST", "/api/productos", `{"nombre":"A","precioo":3}`, 400},
		{"cuerpo vacío", "POST", "/api/productos", ``, 400},
		{"actualizar producto", "PUT", "/api/productos/1", `{"nombre":"Teclado RGB","categoria":"Periféricos","precio":50}`, 200},
		{"reponer stock", "POST", "/api/productos/2/stock", `{"cantidad":5}`, 200},
		{"reponer stock inválido", "POST", "/api/productos/2/stock", `{"cantidad":-1}`, 400},
		{"listar clientes", "GET", "/api/clientes", "", 200},
		{"crear cliente", "POST", "/api/clientes", `{"nombre":"Luis","correo":"luis@correo.com","direccion":"Loja"}`, 201},
		{"cliente correo duplicado", "POST", "/api/clientes", `{"nombre":"X","correo":"ANA@correo.com","direccion":"Y"}`, 409},
		{"cliente correo inválido", "POST", "/api/clientes", `{"nombre":"X","correo":"x","direccion":"Y"}`, 400},
		{"actualizar cliente", "PUT", "/api/clientes/1", `{"nombre":"Ana P.","correo":"ana@correo.com","direccion":"Cuenca"}`, 200},
		{"cliente inexistente", "GET", "/api/clientes/50", "", 404},
		{"carrito de cliente inexistente", "GET", "/api/clientes/50/carrito", "", 404},
		{"agregar sin stock suficiente", "POST", "/api/clientes/1/carrito", `{"producto_id":1,"cantidad":500}`, 409},
		{"confirmar carrito vacío", "POST", "/api/clientes/1/pedidos", "", 409},
		{"quitar ítem ausente", "DELETE", "/api/clientes/1/carrito/1", "", 404},
		{"pedido inexistente", "GET", "/api/pedidos/77", "", 404},
		{"estadísticas", "GET", "/api/estadisticas", "", 200},
		{"desactivar producto", "DELETE", "/api/productos/2", "", 204},
		{"agregar producto desactivado", "POST", "/api/clientes/1/carrito", `{"producto_id":2,"cantidad":1}`, 409},
		{"método no permitido", "DELETE", "/api/clientes/1", "", 405},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var cuerpo any
			if c.codigo == 204 || c.codigo == 405 {
				cuerpo = nil
			} else {
				cuerpo = new(any)
			}
			if got := llamar(t, srv, c.metodo, c.ruta, c.cuerpo, cuerpo); got != c.codigo {
				t.Fatalf("%s %s = %d, se esperaba %d", c.metodo, c.ruta, got, c.codigo)
			}
		})
	}
}

func TestSerializacionJSON_Producto(t *testing.T) {
	srv := nuevoServidorDePrueba(t)
	var p map[string]any
	llamar(t, srv, "GET", "/api/productos/1", "", &p)
	for _, campo := range []string{"id", "nombre", "categoria", "precio", "stock", "activo"} {
		if _, ok := p[campo]; !ok {
			t.Errorf("falta el campo %q en el JSON: %v", campo, p)
		}
	}
	if p["nombre"] != "Teclado" || p["precio"] != 45.9 {
		t.Fatalf("valores inesperados: %v", p)
	}
}

func TestInterfazWeb(t *testing.T) {
	srv := nuevoServidorDePrueba(t)
	res, err := srv.Client().Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	html, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !bytes.Contains(html, []byte("Sistema de gestión e-commerce")) {
		t.Fatalf("la página principal no se sirvió correctamente (%d)", res.StatusCode)
	}
}

// ---------- Prueba de aceptación: el recorrido completo de un cliente ----------

// Historia de usuario: "Como cliente nuevo quiero registrarme, armar mi
// carrito, comprar y seguir mi pedido hasta que llegue."
func TestAceptacion_CompraCompleta(t *testing.T) {
	srv := nuevoServidorDePrueba(t)

	var cliente struct{ ID int }
	if c := llamar(t, srv, "POST", "/api/clientes",
		`{"nombre":"Marta Ruiz","correo":"marta@correo.com","telefono":"0981112233","direccion":"Av. 6 de Diciembre, Quito"}`, &cliente); c != 201 {
		t.Fatalf("registro: %d", c)
	}
	base := "/api/clientes/" + itoa(cliente.ID)

	var car struct {
		Items   []pedidos.Item
		Totales pedidos.Totales
	}
	llamar(t, srv, "POST", base+"/carrito", `{"producto_id":1,"cantidad":2}`, &car)
	llamar(t, srv, "POST", base+"/carrito", `{"producto_id":2,"cantidad":1}`, &car)
	llamar(t, srv, "DELETE", base+"/carrito/2", "", &car) // cambia de opinión con el monitor
	if len(car.Items) != 1 || car.Totales.Total != 105.57 {
		t.Fatalf("carrito inesperado: %+v", car)
	}

	var pedido struct {
		ID      int
		Estado  string
		Totales pedidos.Totales
	}
	if c := llamar(t, srv, "POST", base+"/pedidos", "", &pedido); c != 201 || pedido.Estado != "pendiente" {
		t.Fatalf("confirmar: %d %+v", c, pedido)
	}

	ruta := "/api/pedidos/" + itoa(pedido.ID) + "/estado"
	for _, e := range []string{"pagado", "enviado", "entregado"} {
		if c := llamar(t, srv, "PATCH", ruta, `{"estado":"`+e+`"}`, &pedido); c != 200 || pedido.Estado != e {
			t.Fatalf("pasar a %s: %d %+v", e, c, pedido)
		}
	}
	// Un pedido entregado ya no se puede cancelar.
	if c := llamar(t, srv, "PATCH", ruta, `{"estado":"cancelado"}`, new(any)); c != 409 {
		t.Fatalf("cancelar entregado = %d, se esperaba 409", c)
	}

	var prod struct{ Stock int }
	llamar(t, srv, "GET", "/api/productos/1", "", &prod)
	if prod.Stock != 8 {
		t.Fatalf("stock del teclado = %d, se esperaba 8", prod.Stock)
	}
	var lista []any
	llamar(t, srv, "GET", "/api/pedidos?cliente="+itoa(cliente.ID)+"&estado=entregado", "", &lista)
	if len(lista) != 1 {
		t.Fatalf("historial del cliente: %d pedidos, se esperaba 1", len(lista))
	}
	var est pedidos.Resumen
	llamar(t, srv, "GET", "/api/estadisticas", "", &est)
	if est.Ingresos != 105.57 || est.MasVendidos[0].Unidades != 2 {
		t.Fatalf("estadísticas: %+v", est)
	}
}

// ---------- Concurrencia a través de HTTP ----------

// 60 peticiones HTTP simultáneas compran el monitor (stock 3).
// Exactamente 3 deben recibir 201 y las demás 409.
func TestConcurrencia_PeticionesHTTPSimultaneas(t *testing.T) {
	srv := nuevoServidorDePrueba(t)

	var wg sync.WaitGroup
	var mu sync.Mutex
	codigos := map[int]int{}
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Cada petición usa su propio carrito: se crea un cliente distinto.
			var c struct{ ID int }
			llamar(t, srv, "POST", "/api/clientes",
				`{"nombre":"C","correo":"c`+itoa(i)+`@x.com","direccion":"Q"}`, &c)
			base := "/api/clientes/" + itoa(c.ID)
			llamar(t, srv, "POST", base+"/carrito", `{"producto_id":2,"cantidad":1}`, new(any))
			codigo := llamar(t, srv, "POST", base+"/pedidos", "", new(any))
			mu.Lock()
			codigos[codigo]++
			mu.Unlock()
		}()
	}
	wg.Wait()

	if codigos[201] != 3 || codigos[201]+codigos[409] != 60 {
		t.Fatalf("códigos recibidos: %v; se esperaban 3 × 201 y 57 × 409", codigos)
	}
	var prod struct{ Stock int }
	llamar(t, srv, "GET", "/api/productos/2", "", &prod)
	if prod.Stock != 0 {
		t.Fatalf("stock final = %d, se esperaba 0", prod.Stock)
	}
}

func TestServicioSimulacion(t *testing.T) {
	srv := nuevoServidorDePrueba(t)
	var r pedidos.ResultadoSimulacion
	if c := llamar(t, srv, "POST", "/api/simulaciones/compras", `{"cliente_id":1,"producto_id":1,"compradores":100}`, &r); c != 200 {
		t.Fatalf("simulación: %d", c)
	}
	if r.Exitosas != 10 || r.Rechazadas != 90 || r.StockFinal != 0 || !r.Consistente {
		t.Fatalf("resultado: %+v", r)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
