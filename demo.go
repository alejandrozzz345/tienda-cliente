package main

import (
	"errors"
	"fmt"

	"tienda/catalogo"
	"tienda/clientes"
)

// ejecutarDemo muestra en consola el funcionamiento de cada módulo sin
// levantar el servidor (go run . -demo). Es la demo de las etapas anteriores.
func ejecutarDemo() {
	demoCatalogo()
	fmt.Println()
	demoClientes()
	fmt.Println()
	demoCarrito()
}

func demoCatalogo() {
	var repo catalogo.Repositorio = catalogo.NuevoRepoMemoria()

	datos := []struct {
		nombre, categoria string
		precio            float64
		stock             int
	}{
		{"Teclado mecánico", "Periféricos", 45.90, 10},
		{"Mouse inalámbrico", "Periféricos", 19.99, 25},
		{"Monitor 24", "Pantallas", 139, 5},
	}
	for _, d := range datos {
		p, err := catalogo.NuevoProducto(d.nombre, d.categoria, d.precio, d.stock)
		if err == nil {
			_, err = repo.Guardar(p)
		}
		if err != nil {
			fmt.Println("error:", err)
		}
	}

	if _, err := catalogo.NuevoProducto("", "Periféricos", 10, 1); err != nil {
		fmt.Println("agregar inválido:", err)
	}
	if _, err := catalogo.NuevoProducto("Cable", "Accesorios", 3, -2); errors.Is(err, catalogo.ErrStockInvalido) {
		fmt.Println("agregar inválido:", err)
	}
	if err := repo.Actualizar(99, "X", "Y", 5); errors.Is(err, catalogo.ErrNoEncontrado) {
		fmt.Println("detectado:", err)
	}

	_ = repo.Actualizar(2, "Mouse gamer", "Periféricos", 24.50)
	_ = repo.Desactivar(3)

	// Prueba de stock: 10 - 3 = 7; luego se piden 50 y se rechaza.
	if err := repo.DescontarStock(1, 3); err != nil {
		fmt.Println("error:", err)
	}
	if err := repo.DescontarStock(1, 50); errors.Is(err, catalogo.ErrStockInsuficiente) {
		fmt.Println("rechazado:", err)
	}
	if err := repo.DescontarStock(3, 1); errors.Is(err, catalogo.ErrProductoInactivo) {
		fmt.Println("rechazado:", err)
	}

	fmt.Println("Catálogo activo:")
	for _, p := range repo.Listar() {
		fmt.Printf("  #%d %s (%s) $%.2f - stock %d\n", p.ID(), p.Nombre(), p.Categoria(), p.Precio(), p.Stock())
	}
	fmt.Println("Búsqueda 'mouse':", repo.BuscarPorNombre("mouse"))
}

func demoClientes() {
	var repo clientes.Repositorio = clientes.NuevoRepoMemoria()

	c, err := clientes.NuevoCliente("Ana Pérez", "Ana@Correo.com", "0991234567", "Av. Principal 123")
	if err == nil {
		c, err = repo.Guardar(c)
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Cliente #%d: %s <%s>\n", c.ID(), c.Nombre(), c.Correo())

	// Correo mal escrito: se rechaza al crear.
	if _, err := clientes.NuevoCliente("Luis", "correo-malo", "", "Calle 1"); errors.Is(err, clientes.ErrCorreoInvalido) {
		fmt.Println("rechazado:", err)
	}

	// Mismo correo que Ana (en otra capitalización): se rechaza al guardar.
	clon, _ := clientes.NuevoCliente("Ana clon", "ANA@correo.com", "", "Calle 2")
	if _, err := repo.Guardar(clon); errors.Is(err, clientes.ErrCorreoDuplicado) {
		fmt.Println("rechazado:", err)
	}

	if err := repo.Actualizar(c.ID(), "Ana P.", "ana@correo.com", "0990000000", "Nueva dirección 45"); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("Clientes:")
	for _, cl := range repo.Listar() {
		fmt.Printf("  #%d %s - %s\n", cl.ID(), cl.Nombre(), cl.Direccion())
	}
}
