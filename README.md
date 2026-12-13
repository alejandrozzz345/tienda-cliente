# Tienda: sistema de gestión de e-commerce en Go

API REST con interfaz web para administrar el catálogo, los clientes, los carritos y los pedidos de una tienda en línea. Está escrita en Go usando solo la biblioteca estándar.

| Dato | Valor |
|---|---|
| Integrante | _[Nombre y apellido]_ |
| Asignatura | _[Nombre de la asignatura]_ |
| Docente | _[Nombre del docente]_ |
| Fecha | 12 de diciembre de 2026 |
| Repositorio | https://github.com/alejandrozzz345/tienda-cliente |

## Objetivo

Construir un sistema de gestión de e-commerce que permita registrar productos y clientes, armar carritos, confirmar pedidos y seguirlos hasta su entrega. El sistema expone 20 servicios web en formato JSON y atiende peticiones simultáneas sin vender dos veces la misma unidad.

## Funcionalidades principales

- **Catálogo:** alta con validación, edición, baja lógica, búsqueda por nombre y categoría, reposición de stock.
- **Clientes:** registro con validación de correo y detección de correos duplicados sin importar mayúsculas.
- **Carrito:** un carrito por cliente. Valida el stock al agregar y calcula los totales: 10 % de descuento desde $100 e IVA del 15 % sobre el valor ya descontado.
- **Pedidos:** al confirmar, el precio se congela y el stock se descuenta. La operación es de todo o nada: si un producto se agota a mitad de la compra, se devuelve el stock ya descontado.
- **Estados del pedido:** `pendiente → pagado → enviado → entregado`. Un pedido se puede cancelar mientras está pendiente o pagado, y al cancelarlo el stock vuelve al catálogo.
- **Estadísticas:** pedidos por estado, ingresos, ticket promedio y productos más vendidos.
- **Simulación de concurrencia:** lanza N compradores simultáneos (una goroutine cada uno) sobre el mismo producto.
- **Interfaz web** en `http://localhost:8080`, incluida dentro del binario con `embed`.

## Servicios web (JSON)

| # | Método | Ruta | Descripción |
|---|---|---|---|
| 1 | GET | `/api/salud` | Estado del servicio |
| 2 | GET | `/api/productos?q=&categoria=` | Listar y buscar productos |
| 3 | GET | `/api/productos/{id}` | Obtener un producto |
| 4 | POST | `/api/productos` | Crear producto |
| 5 | PUT | `/api/productos/{id}` | Actualizar producto |
| 6 | DELETE | `/api/productos/{id}` | Desactivar producto (baja lógica) |
| 7 | POST | `/api/productos/{id}/stock` | Reponer stock |
| 8 | GET | `/api/clientes` | Listar clientes |
| 9 | GET | `/api/clientes/{id}` | Obtener un cliente |
| 10 | POST | `/api/clientes` | Registrar cliente |
| 11 | PUT | `/api/clientes/{id}` | Actualizar cliente |
| 12 | GET | `/api/clientes/{id}/carrito` | Ver carrito y totales |
| 13 | POST | `/api/clientes/{id}/carrito` | Agregar producto al carrito |
| 14 | DELETE | `/api/clientes/{id}/carrito/{productoID}` | Quitar producto del carrito |
| 15 | POST | `/api/clientes/{id}/pedidos` | Confirmar pedido (checkout) |
| 16 | GET | `/api/pedidos?cliente=&estado=` | Listar pedidos |
| 17 | GET | `/api/pedidos/{id}` | Obtener un pedido |
| 18 | PATCH | `/api/pedidos/{id}/estado` | Cambiar el estado de un pedido |
| 19 | GET | `/api/estadisticas` | Resumen de ventas |
| 20 | POST | `/api/simulaciones/compras` | Simular compras concurrentes |

Códigos de respuesta: `200/201/204` éxito, `400` datos inválidos, `404` no encontrado, `409` conflicto (stock insuficiente, correo duplicado, transición de estado no permitida), `405` método no permitido.

Ejemplo:

```bash
curl -X POST localhost:8080/api/clientes/1/carrito \
  -H 'Content-Type: application/json' \
  -d '{"producto_id": 1, "cantidad": 2}'
```

```json
{
  "cliente_id": 1,
  "items": [{ "producto_id": 1, "nombre": "Teclado mecánico", "cantidad": 2, "precio_unitario": 45.9 }],
  "totales": { "subtotal": 91.8, "descuento": 0, "impuestos": 13.77, "total": 105.57 }
}
```

## Cómo ejecutarlo

Requiere Go 1.22 o superior.

```bash
git clone https://github.com/alejandrozzz345/tienda-cliente.git
cd tienda-cliente
go run .                 # servidor en http://localhost:8080 con datos de ejemplo
go run . -puerto 9000    # en otro puerto
go run . -vacio          # sin datos de ejemplo
go run . -demo           # demo por consola de los módulos, sin servidor
bash scripts/demo.sh     # recorre los servicios con curl (con el servidor encendido)
```

## Pruebas

```bash
go test ./...            # todas las pruebas
go test -race ./...      # con el detector de condiciones de carrera
go test -cover ./...     # con cobertura
```

| Tipo | Dónde | Qué comprueban |
|---|---|---|
| Unitarias | `catalogo`, `clientes`, `pedidos` | Validaciones, stock, totales con descuento e IVA, transiciones de estado, reversión de stock |
| Integración | `api/api_test.go` | 29 casos HTTP reales con `httptest`: códigos de estado y formato JSON |
| Aceptación | `TestAceptacion_CompraCompleta` | Recorrido completo: registro, carrito, compra, pago, envío y entrega |
| Concurrencia | `*_Concurrente`, `TestConcurrencia_*` | 100 goroutines sobre stock 10 y 60 peticiones HTTP simultáneas sobre stock 3: nunca se vende de más |

Resultado: 23 funciones de prueba (66 casos con subpruebas), todas aprobadas con `-race`. Cobertura: `pedidos` 84 %, `catalogo` 80 %, `api` 76 %, `clientes` 65 %.

## Conceptos aplicados

- **Programación orientada a objetos en Go:** structs con métodos, **encapsulación** (campos privados, constructores que validan, getters), **interfaces** (`Repositorio`, `RepositorioPedidos`) y composición en lugar de herencia.
- **Inyección de dependencias:** `Servicio` y `Servidor` reciben interfaces. Se puede cambiar la memoria por una base de datos sin tocar la lógica.
- **Manejo de errores:** errores centinela (`ErrStockInsuficiente`…), envueltos con `%w`, comparados con `errors.Is` y traducidos a códigos HTTP en un solo lugar (`api/json.go`).
- **Programación funcional:** funciones de orden superior (`filtrar` genérica, `filtrar` del repositorio de pedidos), funciones puras (`calcularTotales`) y middlewares que envuelven manejadores.
- **Serialización JSON:** etiquetas `json:"..."` y `MarshalJSON` propio para tipos con campos privados. `DisallowUnknownFields` rechaza campos mal escritos.
- **Concurrencia:** `net/http` atiende cada petición en su goroutine; `sync.RWMutex` en los repositorios; la verificación y el descuento de stock ocurren bajo el mismo candado; un candado por carrito evita el doble checkout; `WaitGroup` y canales en la simulación; apagado ordenado con `context` y señales.
- **Seguridad básica:** límite de 1 MB por petición, timeouts del servidor (contra Slowloris), recuperación de `panic` y escape de HTML en la interfaz (contra XSS).

## Estructura

```
tienda/
├── main.go               # servidor HTTP y apagado ordenado
├── semilla.go            # datos de ejemplo
├── demo.go, demo_carrito.go   # demo por consola (go run . -demo)
├── api/
│   ├── servidor.go       # registro de los 20 servicios
│   ├── manejadores.go    # un manejador por servicio
│   ├── json.go           # lectura/escritura JSON y errores → códigos HTTP
│   ├── middleware.go     # registro de peticiones y recuperación de panics
│   ├── static/index.html # interfaz web
│   └── api_test.go       # pruebas de integración, aceptación y concurrencia
├── catalogo/             # Producto + Repositorio
├── clientes/             # Cliente + Repositorio
├── pedidos/              # Carrito, Pedido, Estado, Servicio
├── docs/                 # diagrama de clases, captura de la interfaz y guion del video
└── scripts/demo.sh       # demostración con curl
```

## Diagrama de clases

```mermaid
classDiagram
    direction LR
    class RepositorioCatalogo { <<interface>> }
    class RepositorioClientes { <<interface>> }
    class RepositorioPedidos { <<interface>> }
    RepositorioCatalogo <|.. RepoMemoriaCatalogo
    RepositorioClientes <|.. RepoMemoriaClientes
    RepositorioPedidos <|.. RepoPedidosMemoria
    RepoMemoriaCatalogo o-- Producto
    RepoMemoriaClientes o-- Cliente
    RepoPedidosMemoria o-- Pedido
    Pedido *-- Item
    Pedido *-- Totales
    Pedido --> Estado
    Servicio o-- Carrito
    Carrito --> RepositorioCatalogo
    Servicio --> RepositorioCatalogo
    Servicio --> RepositorioClientes
    Servicio --> RepositorioPedidos
    Servidor --> Servicio
```

El diagrama completo, con atributos y métodos, está en [`docs/diagrama-clases.png`](docs/diagrama-clases.png).

## Limitaciones

- Los datos viven en memoria y se pierden al reiniciar. Gracias a las interfaces, el siguiente paso es un repositorio con PostgreSQL o SQLite.
- No hay autenticación: cualquiera puede llamar a los servicios de administración.
- El stock se valida al agregar al carrito, pero solo se reserva al confirmar el pedido.
