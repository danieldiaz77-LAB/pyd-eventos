# Gastos por HTTP

## Registrar

- un evento nuevo no tiene gastos: 200, total 0
- crear: 201 → stand · Pago stand · 1 · de caja: true
- crear: 201 → patente · Pago patente · 2 · de caja: false
- crear: 201 → arriendo · Pago arriendo · 3 · de caja: true
- crear: 201 → transporte · Pago transporte · 4 · de caja: false
- crear: 201 → estacionamiento · Pago estacionamiento · 5 · de caja: true
- crear: 201 → colacion · Pago colacion · 6 · de caja: false
- crear: 201 → otro · Pago otro · 7 · de caja: true

## Rechazos

- monto cero: 422 en body.monto
- monto negativo: 422 en body.monto
- monto con decimales: 422 en body.monto
- monto null: 422 en body.monto
- sin monto: 422 en body.monto
- monto más grande de lo permitido: 422 en body.monto
- tipo inventado: 422 en body.tipo
- concepto solo con espacios: 422 en body.concepto
- concepto de 201 letras: 422 en body.concepto
- sin pagado_de_caja: 422 en body.pagado_de_caja
- campo desconocido: 422 en body.iva
- crear en un evento que no existe: 404
- listar los de un evento que no existe: 404
- borrar uno que no existe: 404
- borrar desde otro evento: 404
- borrar en un evento que no existe: 404
- borrar con un id que no es UUID: 422 en path.gasto_id, path.gasto_id
- después de los rechazos siguen los mismos: total 7

## Eliminar

- borrar el último: 204
- borrarlo de nuevo: 404
- quedan 6
- stand · Pago stand · 1 · de caja: true
- patente · Pago patente · 2 · de caja: false
- arriendo · Pago arriendo · 3 · de caja: true
- transporte · Pago transporte · 4 · de caja: false
- estacionamiento · Pago estacionamiento · 5 · de caja: true
- colacion · Pago colacion · 6 · de caja: false
