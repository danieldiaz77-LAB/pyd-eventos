# Mercadería por HTTP

## Cargar y devolver

- un evento nuevo no tiene mercadería: 200, total 0
- cargar el segundo producto: 200 → bbbbbbbb-0000-4000-8000-000000000002 · cargada 5 · devuelta 0
- cargar el primero: 200 → aaaaaaaa-0000-4000-8000-000000000001 · cargada 40 · devuelta 0
- registrar lo devuelto: 200 → aaaaaaaa-0000-4000-8000-000000000001 · cargada 40 · devuelta 3
- repetir la misma petición: 200 → aaaaaaaa-0000-4000-8000-000000000001 · cargada 40 · devuelta 3
- repetirla con el id en mayúsculas: 200 → aaaaaaaa-0000-4000-8000-000000000001 · cargada 40 · devuelta 3
- devolver todo: 200 → bbbbbbbb-0000-4000-8000-000000000002 · cargada 5 · devuelta 5

## Rechazos

- devolver más de lo cargado: 422 en body.devuelta
- bajar lo cargado a menos de lo devuelto: 422 en body.devuelta
- cargada negativa: 422 en body.cargada
- devuelta negativa: 422 en body.devuelta
- cargada con decimales: 422 en body.cargada
- cargada más grande de lo permitido: 422 en body.cargada
- sin devuelta: 422 en body.devuelta
- campo desconocido: 422 en body.vendida
- producto que no es UUID: 422 en path.producto_id, path.producto_id
- guardar en un evento que no existe: 404
- listar la de un evento que no existe: 404

## Cómo queda

- una línea por producto, sin cambios de los rechazos: total 2
- aaaaaaaa-0000-4000-8000-000000000001 · cargada 40 · devuelta 3
- bbbbbbbb-0000-4000-8000-000000000002 · cargada 5 · devuelta 5
