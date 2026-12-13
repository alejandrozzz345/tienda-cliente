package clientes

import (
	"errors"
	"testing"
)

func TestNuevoCliente_Validaciones(t *testing.T) {
	casos := []struct {
		nombre, cliNom, correo, direccion string
		errEspera                         error
	}{
		{"válido", "Ana", "ana@correo.com", "Quito", nil},
		{"nombre vacío", "", "ana@correo.com", "Quito", ErrNombreVacio},
		{"correo sin arroba", "Ana", "ana.correo.com", "Quito", ErrCorreoInvalido},
		{"correo con nombre", "Ana", "Ana <ana@correo.com>", "Quito", ErrCorreoInvalido},
		{"dirección vacía", "Ana", "ana@correo.com", " ", ErrDireccionVacia},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := NuevoCliente(c.cliNom, c.correo, "", c.direccion)
			if !errors.Is(err, c.errEspera) {
				t.Fatalf("error = %v, se esperaba %v", err, c.errEspera)
			}
		})
	}
}

func TestCorreoDuplicado_SinImportarMayusculas(t *testing.T) {
	r := NuevoRepoMemoria()
	a, _ := NuevoCliente("Ana", "Ana@Correo.com", "", "Quito")
	if _, err := r.Guardar(a); err != nil {
		t.Fatal(err)
	}
	b, _ := NuevoCliente("Otra Ana", "ANA@correo.COM", "", "Cuenca")
	if _, err := r.Guardar(b); !errors.Is(err, ErrCorreoDuplicado) {
		t.Fatalf("se esperaba ErrCorreoDuplicado, llegó %v", err)
	}
}

func TestActualizar_NoPuedeTomarCorreoDeOtro(t *testing.T) {
	r := NuevoRepoMemoria()
	a, _ := NuevoCliente("Ana", "ana@correo.com", "", "Quito")
	b, _ := NuevoCliente("Luis", "luis@correo.com", "", "Guayaquil")
	a, _ = r.Guardar(a)
	b, _ = r.Guardar(b)

	if err := r.Actualizar(b.ID(), "Luis", "ana@correo.com", "", "Guayaquil"); !errors.Is(err, ErrCorreoDuplicado) {
		t.Fatalf("se esperaba ErrCorreoDuplicado, llegó %v", err)
	}
	// Cambiar a un correo libre sí funciona, y el viejo queda disponible.
	if err := r.Actualizar(a.ID(), "Ana", "ana.nueva@correo.com", "", "Quito"); err != nil {
		t.Fatal(err)
	}
	c, _ := NuevoCliente("Ana 2", "ana@correo.com", "", "Loja")
	if _, err := r.Guardar(c); err != nil {
		t.Fatalf("el correo anterior debería estar libre: %v", err)
	}
}
