package main

import (
	"log"

	"tienda/catalogo"
	"tienda/clientes"
)

// cargarDatosDeEjemplo llena la tienda con productos y clientes para que la
// interfaz web y la demostración tengan datos desde el inicio.
func cargarDatosDeEjemplo(p catalogo.Repositorio, c clientes.Repositorio) {
	productos := []struct {
		nombre, categoria string
		precio            float64
		stock             int
	}{
		{"Teclado mecánico", "Periféricos", 45.90, 10},
		{"Mouse gamer", "Periféricos", 24.50, 25},
		{"Monitor 24\"", "Pantallas", 139.00, 5},
		{"Audífonos inalámbricos", "Audio", 59.99, 12},
		{"Webcam Full HD", "Periféricos", 34.75, 8},
		{"Disco SSD 1 TB", "Almacenamiento", 79.90, 15},
	}
	for _, d := range productos {
		nuevo, err := catalogo.NuevoProducto(d.nombre, d.categoria, d.precio, d.stock)
		if err == nil {
			_, err = p.Guardar(nuevo)
		}
		if err != nil {
			log.Printf("datos de ejemplo: %v", err)
		}
	}

	personas := [][4]string{
		{"Ana Pérez", "ana@correo.com", "0991234567", "Av. Amazonas 123, Quito"},
		{"Luis Mora", "luis@correo.com", "0987654321", "Calle 10 de Agosto 45, Guayaquil"},
	}
	for _, d := range personas {
		nuevo, err := clientes.NuevoCliente(d[0], d[1], d[2], d[3])
		if err == nil {
			_, err = c.Guardar(nuevo)
		}
		if err != nil {
			log.Printf("datos de ejemplo: %v", err)
		}
	}
}
