# Contratos externos

Esta carpeta guarda **copias fijas** de los contratos OpenAPI de los grupos de los que depende pyd-eventos. Programamos contra ellas con mocks de MSW (`apps/web/src/mocks/`) mientras esos servicios no estén disponibles.

Reglas:

- **No se editan a mano.** Cada archivo es idéntico, byte a byte, al del commit indicado en la tabla. El SHA-256 lo comprueba.
- `.prettierignore` excluye esta carpeta para que nadie los reformatee; si prettier los tocara, el SHA-256 dejaría de coincidir.
- No son nuestro contrato. El nuestro es `contracts/openapi.yaml`, que se genera desde el código Go con `pnpm codegen`.

## Contratos fijados

| Grupo | Repo                                                                                                          | Commit fijado                              | SHA-256                                                            | Archivo                        | Qué usamos                                                                                                                                                                                                                                                                                                                                                                                                       |
| :---- | :------------------------------------------------------------------------------------------------------------ | :----------------------------------------- | :----------------------------------------------------------------- | :----------------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| G8    | [PINGESO-EJECU/stock_pingeso](https://github.com/PINGESO-EJECU/stock_pingeso)                                 | `c47183deef1017691445ea53ba39bacf1b2bb824` | `2556fbc20c3c9c388be83d35d9fef99eb81a00c66ad80c9f2e1e70554e0c1d77` | `g8-stock.openapi.yaml`        | Stock que se mueve en cada evento (RF-EVE): `GET /api/v1/existencias/{producto_id}` (`cantidad`, `version`) antes de cargar la mercadería; `POST /api/v1/movimientos` con `tipo` `salida` para la mercadería que sale al evento y `entrada` para la que vuelve; `GET /api/v1/movimientos` (filtros `producto_id` y `tipo`) para el historial                                                                     |
| G9    | [PINGESO-EJECU/ejecu-registro-ventas](https://github.com/PINGESO-EJECU/ejecu-registro-ventas)                 | `978d21e5a0cd13d8579d2696bf198d42f48b3b10` | `2e1bb87147a0cf7bf65c28421d40bda9b7bb0c49453edc732509cf26fadcdaa4` | `g9-ventas.openapi.yaml`       | Ventas del evento (RF-EVE): `GET /api/ventas` (`limite`, `desplazamiento`) y `GET /api/ventas/{id}`. De la `Venta`: `fecha`, `medio_pago`, `estado`, `total` y `detalles` (`producto_id`, `cantidad`, `precio_unitario`, `costo_unitario`, `subtotal`), para el cierre del evento (efectivo y electrónico, unidades y costo de lo vendido). Hoy la venta no dice a qué evento pertenece (ver preguntas abiertas) |
| G5    | [PINGESO-EJECU/ejecu-ranking-grupo5](https://github.com/PINGESO-EJECU/ejecu-ranking-grupo5)                   | `dbcfe31d635d6bea4530164c99c52e0d48b5a439` | `26c8c698bcfd2b8f5b6587660e5b9f5e20befb04e58e646cea1a4db469ff8125` | `g5-ranking.openapi.yaml`      | Rentabilidad del período, para comparar con los gastos fijos, el costo diario y la meta (RF-GAS): `GET /api/v1/rentabilidad/total` (`ingresos_totales_clp`, `costos_totales_clp`, `resultado_total_clp`) y `GET /api/v1/rentabilidad/productos`, ambos con `desde` y `hasta`. `GET /api/v1/rankings/productos` queda para los reportes. `/api/v1/ejemplos` viene de la plantilla y no se usa                     |
| G6    | [PINGESO-EJECU/ejecu-microservicio-BT-grupo6](https://github.com/PINGESO-EJECU/ejecu-microservicio-BT-grupo6) | `1685b345d47a889b722c403e706ac7f48a21f081` | `bd7040dd29be70a5f3154a4b754671172fb8cc4c3a2a612572f57688b8644940` | `g6-base-tecnica.openapi.yaml` | Login: `POST /api/sesiones`, `GET /api/sesiones/actual` y `DELETE /api/sesiones` (cookie `sesion`), para saber quién abre y cierra un evento o registra un gasto. JWKS: `GET /.well-known/jwks.json`, para validar la sesión en pyd-eventos                                                                                                                                                                      |

Cada archivo se descargó desde `https://raw.githubusercontent.com/<repo>/<commit>/contracts/openapi.yaml`.

### Detalles que hay que respetar en los mocks

- **G8:**
  - `POST /api/v1/movimientos` exige el header `Idempotency-Key` (8 a 128 caracteres, `^[A-Za-z0-9._:-]+$`). Repetir la misma clave con el mismo contenido devuelve el mismo movimiento (201); la misma clave con otro contenido devuelve 409.
  - En un `ajuste`, `cantidad` es el nuevo saldo absoluto y `version_esperada` es obligatoria; si no coincide, la respuesta es 409.
  - Permisos: `stock:consultar` para leer, `stock:operar` para entrada y salida, y `stock:administrar` para ajuste.
- **G9:**
  - Todas las rutas exigen la cookie `sesion`. Permisos: `ventas:consultar` para `GET /api/ventas` y `GET /api/ventas/{id}`; `ventas:operar` para crear, editar y borrar, y para `GET /api/ventas/productos/{id}`.
  - `POST /api/ventas` exige el header `Idempotency-Key` (1 a 128 caracteres, sin patrón; distinto de G8). El cuerpo lleva un solo `medio_pago` (`efectivo`, `debito`, `credito` o `transferencia`) y `productos` (1 a 100 ítems, `cantidad` de 1 a 1.000.000).
  - `PUT` y `DELETE /api/ventas/{id}` exigen el header `X-Venta-Version` con la `version` de la venta. `PUT` solo cambia `productos`.
  - Montos en pesos, enteros (`int64`). `estado` es texto libre: el contrato no lista sus valores. `cambio_pendiente` es opcional en la `Venta`.
  - `GET /api/ventas` solo pagina (`limite` de 1 a 100, por defecto 50; `desplazamiento`): no filtra por fecha.
- **G5:**
  - Ranking y rentabilidad exigen la cookie `sesion`, pero no declaran qué permiso piden (no tienen `x-permiso`, a diferencia de G8 y G9). `/api/v1/ejemplos` no exige sesión.
  - `desde` y `hasta` son obligatorios, con formato fecha (`2026-11-01`), inclusivos y en hora de America/Santiago.
  - Montos en pesos (`_clp`). Si falta un costo, `costos_clp`, `margen_clp`, `costos_totales_clp` y `resultado_total_clp` vienen en `null`. `margen_porcentaje` solo llega con `incluir_porcentaje=true`.
  - El ranking ordena por unidades vendidas (descendente) y, si empatan, por UUID; `limite` va de 1 a 100, por defecto 10.
  - `info.title` todavía dice "Base técnica PINGESO" y la versión es `0.0.0`, como en la plantilla.
- **G6:** la sesión viaja en la cookie `sesion` (JWT). Cada ruta de usuarios y roles indica el permiso que exige (`usuarios:leer`, `usuarios:crear`, `usuarios:editar`, `roles:leer`).

## Cómo actualizar un contrato

Siempre en un PR propio, uno por grupo:

1. Descargar el archivo desde el nuevo commit, sin editarlo:

   ```powershell
   curl.exe -sSfL -o contracts/externos/<archivo> https://raw.githubusercontent.com/<repo>/<commit nuevo>/contracts/openapi.yaml
   ```

2. Calcular el hash con `Get-FileHash -Algorithm SHA256 contracts/externos/<archivo>` y compararlo con el que confirme el grupo dueño.
3. Actualizar el commit y el SHA-256 en la tabla.
4. Revisar con `git diff` qué cambió en el contrato y ajustar los mocks de MSW y el código que lo usa.
5. Anotar el cambio en `docs/continuidad.md`.

## Preguntas abiertas

| Para | Pregunta                                                                                                                                                                                |
| :--- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| G9   | ¿Cómo se marca el canal o el evento de una venta (RF-VEN-06)? Hoy ni `Solicitud` ni `Venta` tienen ese campo, así que no se pueden separar las ventas de un evento de las de la tienda. |
| G9   | `GET /api/ventas` solo tiene `limite` y `desplazamiento`. ¿Va a filtrar por fecha (y por evento, cuando exista el campo)?                                                               |
| G9   | `estado` es texto libre en la `Venta`. ¿Qué valores puede tomar?                                                                                                                        |
| G5   | ¿Cuándo se quita `/api/v1/ejemplos`, que viene de la plantilla? ¿Qué endpoints de ranking y rentabilidad quedan?                                                                        |
| G5   | Ranking y rentabilidad exigen la cookie `sesion`, pero no declaran permiso. ¿Qué permiso van a pedir?                                                                                   |
| G8   | ¿Habrá ubicaciones y traslados? Hoy `tipo` solo admite `entrada`, `salida` y `ajuste`, y no hay campo de ubicación.                                                                     |
| G8   | `Idempotency-Key` ya es obligatorio en `POST /api/v1/movimientos`. ¿Cuánto tiempo se guarda una clave? ¿Una clave sirve para siempre o vence?                                           |
