// Paquete pedidos administra el carrito de compras y los pedidos.
package pedidos

import "errors"

// ErrTransicionInvalida se devuelve cuando se intenta un cambio de estado
// que las reglas del negocio no permiten.
var ErrTransicionInvalida = errors.New("cambio de estado no permitido")

// Estado es la etapa en la que está un pedido.
// Se define como tipo propio (no como string suelto) para que el compilador
// impida mezclarlo con otros textos por error.
type Estado string

const (
	Pendiente Estado = "pendiente"
	Pagado    Estado = "pagado"
	Enviado   Estado = "enviado"
	Entregado Estado = "entregado"
	Cancelado Estado = "cancelado"
)

// transiciones dice a qué estados se puede pasar desde cada uno.
// Entregado y Cancelado son estados finales: no tienen salida.
// No se puede cancelar un pedido ya enviado, porque la mercadería ya salió.
var transiciones = map[Estado][]Estado{
	Pendiente: {Pagado, Cancelado},
	Pagado:    {Enviado, Cancelado},
	Enviado:   {Entregado},
	Entregado: {},
	Cancelado: {},
}

// PuedePasarA indica si el cambio de estado está permitido.
func (e Estado) PuedePasarA(nuevo Estado) bool {
	for _, permitido := range transiciones[e] {
		if permitido == nuevo {
			return true
		}
	}
	return false
}
