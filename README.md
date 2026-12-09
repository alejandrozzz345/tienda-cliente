# Tienda: sistema de gestión de e-commerce en Go

Proyecto de la asignatura para aprender Go construyendo un sistema de gestión de e-commerce. Por ahora funciona en memoria y se prueba desde la consola; el siguiente paso es exponerlo como una API HTTP.

## Módulos

| Paquete | Qué hace |
|---|---|
| `catalogo` | Productos: alta con validación, actualización, baja lógica, búsqueda por nombre y control de stock (descontar y reponer). |
| `clientes` | Clientes: alta con validación de correo, detección de correos duplicados y actualización de datos. |
| `pedidos` | Carrito de compras (agregar, quitar, totales con descuento e IVA) y estados del pedido con sus transiciones permitidas. |

## Conceptos aplicados

- **Encapsulación:** los campos de `Producto` y `Cliente` son privados; solo se crean con `NuevoProducto` / `NuevoCliente`, que validan los datos, y se leen con getters.
- **Interfaces:** cada módulo define una interfaz `Repositorio`. La implementación actual (`RepoMemoria`) puede cambiarse por una base de datos sin tocar el resto del sistema.
- **Manejo de errores:** errores definidos como variables (`ErrStockInsuficiente`, `ErrCorreoDuplicado`…), envueltos con `%w` y comparados con `errors.Is`.
- **Estructuras de datos:** mapas para buscar por ID en O(1), un índice por correo para detectar duplicados, slices ordenados para listados estables y un mapa de transiciones para los estados del pedido.
- **Concurrencia segura:** los repositorios usan `sync.RWMutex` para poder atender varias peticiones a la vez.

## Reglas de negocio

- IVA del 15 % sobre el valor ya descontado.
- 10 % de descuento cuando el subtotal llega a $100.
- Estados del pedido: `pendiente → pagado → enviado → entregado`; se puede cancelar mientras esté pendiente o pagado.

## Cómo ejecutarlo

Requiere Go 1.22 o superior.

```bash
git clone <url-del-repositorio>
cd tienda
go run .
```

La salida muestra la demo de cada módulo, incluidos los casos que se rechazan a propósito (stock insuficiente, correo inválido, producto inexistente…).

## Estructura

```
tienda/
├── main.go            # demos de catálogo y clientes
├── demo_carrito.go    # demo del carrito y de los estados
├── catalogo/
│   ├── producto.go
│   └── repositorio.go
├── clientes/
│   ├── cliente.go
│   └── repositorio.go
└── pedidos/
    ├── carrito.go
    └── estado.go
```

## Próximos pasos

- [ ] `Pedido`, `Confirmar` y repositorio de pedidos
- [ ] API HTTP con `net/http`
