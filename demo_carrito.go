package main

import (
	"errors"
	"fmt"

	"tienda/catalogo"
	"tienda/pedidos"
)

func demoCarrito() {
	repo := catalogo.NuevoRepoMemoria()
	for _, d := range []struct {
		nombre string
		precio float64
		stock  int
	}{
		{"Teclado mecánico", 45.90, 10},
		{"Mouse gamer", 24.50, 25},
		{"Monitor 24", 139, 2},
	} {
		p, _ := catalogo.NuevoProducto(d.nombre, "General", d.precio, d.stock)
		_, _ = repo.Guardar(p)
	}

	carrito := pedidos.NuevoCarrito(repo)
	_ = carrito.Agregar(1, 2) // 2 teclados
	_ = carrito.Agregar(2, 1) // 1 mouse

	// Más unidades de las que hay en stock (el monitor tiene 2).
	if err := carrito.Agregar(3, 5); errors.Is(err, catalogo.ErrStockInsuficiente) {
		fmt.Println("rechazado:", err)
	}
	// Producto que no existe.
	if err := carrito.Agregar(99, 1); errors.Is(err, catalogo.ErrNoEncontrado) {
		fmt.Println("rechazado:", err)
	}

	items, _ := carrito.Items()
	fmt.Println("Carrito:")
	for _, it := range items {
		fmt.Printf("  %dx %s a $%.2f = $%.2f\n", it.Cantidad, it.Nombre, it.PrecioUnitario, it.Subtotal())
	}
	t, _ := carrito.Totales()
	fmt.Printf("Subtotal: $%.2f\n", t.Subtotal)
	fmt.Printf("Descuento: -$%.2f\n", t.Descuento)
	fmt.Printf("IVA (15%%): $%.2f\n", t.Impuestos)
	fmt.Printf("Total: $%.2f\n", t.Total)

	// Al quitar el mouse el subtotal baja de $100 y se pierde el descuento.
	_ = carrito.Quitar(2)
	t, _ = carrito.Totales()
	fmt.Printf("Tras quitar el mouse -> total: $%.2f\n", t.Total)

	// Reglas de cambio de estado de un pedido.
	fmt.Println("pendiente -> pagado:", pedidos.Pendiente.PuedePasarA(pedidos.Pagado))
	fmt.Println("cancelado -> enviado:", pedidos.Cancelado.PuedePasarA(pedidos.Enviado))
}
