# Eventos por HTTP

## Crear y leer

- fuera de dev parte sin datos: 200, total 0
- crear, quitando espacios de los bordes: 201 → Feria de marzo · Plaza Central · 2027-03-10 a 2027-03-12 · fondo 50000 · planificado
- crear de un solo día y sin fondo: 201 → Feria de un día · Plaza Central · 2027-04-01 a 2027-04-01 · fondo 0 · planificado
- leer con el id en mayúsculas: 200 → Feria de marzo · Plaza Central · 2027-03-10 a 2027-03-12 · fondo 50000 · planificado

## Rechazos al crear

- sin nombre: 422 en body.nombre
- nombre vacío: 422 en body.nombre
- nombre solo con espacios: 422 en body.nombre
- nombre de 201 letras: 422 en body.nombre
- lugar solo con espacios: 422 en body.lugar
- fecha que no existe: 422 en body.fecha_inicio
- fecha con hora: 422 en body.fecha_fin
- fin anterior al inicio: 422 en body.fecha_fin
- fondo negativo: 422 en body.fondo_inicial
- fondo con decimales: 422 en body.fondo_inicial
- fondo como texto: 422 en body.fondo_inicial
- fondo más grande de lo permitido: 422 en body.fondo_inicial
- estado enviado por el cliente: 422 en body.estado
- campo repetido en mayúsculas: 422 en body.FONDO_INICIAL
- JSON mal formado: 400 en body

## Listar

- los rechazos no crearon nada: total 2
- Feria de un día · Plaza Central · 2027-04-01 a 2027-04-01 · fondo 0 · planificado
- Feria de marzo · Plaza Central · 2027-03-10 a 2027-03-12 · fondo 50000 · planificado

## Editar

- sin cambios: 200 → Feria de marzo · Plaza Central · 2027-03-10 a 2027-03-12 · fondo 50000 · planificado
- todos los datos: 200 → Feria renombrada · Parque · 2027-03-11 a 2027-03-14 · fondo 80000 · planificado
- pasar a en curso: 200 → Feria renombrada · Parque · 2027-03-11 a 2027-03-14 · fondo 80000 · en_curso
- repetirlo no cambia nada: 200 → Feria renombrada · Parque · 2027-03-11 a 2027-03-14 · fondo 80000 · en_curso

## Rechazos al editar

- cerrar por PATCH: 422 en body.estado
- volver a planificado: 422 en body.estado
- inicio después del fin guardado: 422 en body.fecha_inicio
- fin antes del inicio guardado: 422 en body.fecha_fin
- un dato bueno y uno malo: 422 en body.fecha_fin
- nombre solo con espacios: 422 en body.nombre
- fondo negativo: 422 en body.fondo_inicial
- campo desconocido: 422 en body.id
- editar uno que no existe: 404
- leer uno que no existe: 404
- id que no es UUID: 422 en path.id, path.id
- id con forma de urn: 422 en path.id
- filtro con estado inventado: 422 en query.estado
- después de los rechazos sigue igual: Feria renombrada · Parque · 2027-03-11 a 2027-03-14 · fondo 80000 · en_curso

## Filtrar por estado

- planificado: total 1
- en_curso: total 1
- cerrado: total 0
