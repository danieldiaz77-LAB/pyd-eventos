# Acceso por operación

## Rechazos

- GET /api/eventos: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- POST /api/eventos: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/eventos/{id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- PATCH /api/eventos/{id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/eventos/{id}/gastos: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- POST /api/eventos/{id}/gastos: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- GET /api/eventos/{id}/mercaderia: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- PUT /api/eventos/{id}/mercaderia/{producto_id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403
- DELETE /api/eventos/{id}/gastos/{gasto_id}: sin token 401, vencido 401, otra llave 401, sin permisos 403, con los otros permisos 403

## Los rechazos no dejaron cambios

- eventos: 1
- Protegida · Plaza Central · 2027-03-10 a 2027-03-12 · fondo 50000 · planificado
- gastos: 1
- aaaaaaaa-0000-4000-8000-000000000001 · cargada 10 · devuelta 1

## Solo con el permiso correcto

- GET /api/eventos con eventos:consultar: 200
- POST /api/eventos con eventos:administrar: 201
- GET /api/eventos/{id} con eventos:consultar: 200
- PATCH /api/eventos/{id} con eventos:administrar: 200
- GET /api/eventos/{id}/gastos con eventos:operar: 200
- POST /api/eventos/{id}/gastos con eventos:operar: 201
- GET /api/eventos/{id}/mercaderia con eventos:operar: 200
- PUT /api/eventos/{id}/mercaderia/{producto_id} con eventos:operar: 200
- DELETE /api/eventos/{id}/gastos/{gasto_id} con eventos:operar: 204
