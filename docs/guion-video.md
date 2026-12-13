# Guion del video demostrativo (5 a 6 minutos)

Preparación: dos terminales abiertas en la carpeta `tienda`, el navegador en blanco y VS Code con el proyecto abierto. Grabar la pantalla completa con OBS o con la grabadora de GNOME (Ctrl+Alt+Shift+R).

| Tiempo | En pantalla | Qué decir |
|---|---|---|
| 0:00 a 0:30 | Diapositiva de portada | "Presento Tienda, un sistema de gestión de e-commerce en Go que expone 20 servicios web en JSON y atiende compras simultáneas sin vender dos veces la misma unidad." |
| 0:30 a 1:10 | VS Code: carpetas `catalogo`, `clientes`, `pedidos`, `api` | "El sistema tiene tres capas. Los repositorios guardan los datos, el servicio aplica las reglas y la API traduce HTTP y JSON. Todo se conecta con interfaces." Mostrar `catalogo/repositorio.go`: la interfaz `Repositorio` y `DescontarStock` con su candado. |
| 1:10 a 1:30 | Terminal 1: `go run .` | "Arranco el servidor. Cada petición se atiende en su propia goroutine." |
| 1:30 a 3:00 | Navegador en `localhost:8080` | 1) Agregar 2 teclados y 1 mouse: se ve el descuento del 10 % y el IVA. 2) Pulsar "+ Carrito" en el monitor seis veces (solo hay 5): la sexta muestra el error de stock insuficiente (409); luego quitar el monitor. 3) Confirmar el pedido. 4) Cambiarlo a pagado, enviado y entregado. 5) Registrar un cliente con un correo repetido: error de duplicado. |
| 3:00 a 3:40 | Navegador: "Prueba de concurrencia" | Elegir la webcam (stock 8) y 50 compradores. "50 goroutines compran a la vez. Solo 8 lo logran, 42 son rechazadas y el stock queda en 0. `consistente: true`." Mostrar que las estadísticas se actualizaron. |
| 3:40 a 4:20 | Terminal 2: `bash scripts/demo.sh` | "Los mismos servicios desde curl: se ven los códigos 200, 201, 400, 404 y 409 y las respuestas en JSON." Detenerse en la llamada 13, la simulación. |
| 4:20 a 5:20 | Terminal 2: `go test -race -v ./...` y luego `go test -cover ./...` | "Hay pruebas unitarias, de integración con peticiones HTTP reales, una prueba de aceptación con la compra completa y pruebas de concurrencia. Todas pasan con el detector de carreras." Mostrar `TestConcurrencia_PeticionesHTTPSimultaneas`: 60 compras, stock 3, exactamente 3 aprobadas. |
| 5:20 a 5:50 | Terminal 1: Ctrl+C | "Al apagar, el servidor espera a que terminen las peticiones en curso." Cerrar con el enlace del repositorio. |

Consejo: antes de grabar, reiniciar el servidor para que los datos de ejemplo estén limpios.
