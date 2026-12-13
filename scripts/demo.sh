#!/usr/bin/env bash
# Recorre los servicios web principales con curl (útil para el video).
# Uso: primero `go run .` en otra terminal, luego `bash scripts/demo.sh`
set -u
B=${B:-http://localhost:8080}
paso() { echo; echo "==> $*"; }
pedir() { echo "\$ curl -X $1 $2 ${3:+-d '$3'}"; curl -s -X "$1" "$B$2" ${3:+-H 'Content-Type: application/json' -d "$3"} -w "\n[HTTP %{http_code}]\n"; }

paso "1. Estado del servicio";          pedir GET  /api/salud
paso "2. Listar productos";             pedir GET  /api/productos
paso "3. Buscar productos por nombre";  pedir GET  "/api/productos?q=mouse"
paso "4. Crear producto";               pedir POST /api/productos '{"nombre":"Hub USB-C","categoria":"Accesorios","precio":29.9,"stock":6}'
paso "5. Error de validación (400)";    pedir POST /api/productos '{"nombre":"","precio":-1,"stock":1}'
paso "6. Registrar cliente";            pedir POST /api/clientes '{"nombre":"Marta Ruiz","correo":"marta@correo.com","telefono":"0981112233","direccion":"Quito"}'
paso "7. Correo duplicado (409)";       pedir POST /api/clientes '{"nombre":"Otra","correo":"MARTA@correo.com","direccion":"Loja"}'
paso "8. Agregar al carrito";           pedir POST /api/clientes/3/carrito '{"producto_id":1,"cantidad":2}'
pedir POST /api/clientes/3/carrito '{"producto_id":7,"cantidad":1}'
paso "9. Stock insuficiente (409)";     pedir POST /api/clientes/3/carrito '{"producto_id":3,"cantidad":99}'
paso "10. Confirmar pedido";            pedir POST /api/clientes/3/pedidos
paso "11. Cambiar estado del pedido";   pedir PATCH /api/pedidos/1/estado '{"estado":"pagado"}'
paso "12. Transición inválida (409)";   pedir PATCH /api/pedidos/1/estado '{"estado":"entregado"}'
paso "13. Concurrencia: 100 compradores, stock 5"; pedir POST /api/simulaciones/compras '{"cliente_id":1,"producto_id":3,"compradores":100}'
paso "14. Estadísticas de ventas";      pedir GET /api/estadisticas
