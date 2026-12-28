# Modos de falla técnicos — Hito 0

Este esqueleto no define el servicio ni reemplaza el contrato funcional de Manuel.
Las pruebas deben fallar cuando no exista PostgreSQL real; no usan una base simulada.

| Falla                                              | Protección                                             | Verificación prevista                                        |
| -------------------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------------ |
| Configuración incompleta o puerto distinto de 8080 | Validación al arrancar                                 | Proceso real termina con error                               |
| PostgreSQL inaccesible                             | `/readyz` hace ping con timeout; `/healthz` sigue vivo | E2E con conexión inválida y concurrente                      |
| Filtración del error SQL o credenciales            | Error público genérico RFC 9457                        | E2E compara cuerpo sin detalles internos                     |
| Contrato publicado en producción                   | Registro de docs condicionado por API_ENV              | E2E exige 404 en prod                                        |
| Contrato o tipos desactualizados                   | Regeneración y estado Git, incluidos archivos nuevos   | Script CI falla ante diferencia                              |
| Primer PR sin contrato anterior                    | Inspección del árbol de la base existente              | Se informa primera línea base; errores Git siguen bloqueando |
| Regresión incompatible                             | oasdiff contra SHA base del PR o SHA anterior del push | Prueba con eliminación de operación                          |
| Sonar sin configurar o sin cobertura               | Preflight explícito y Quality Gate bloqueante          | Job falla; no se omite el análisis                           |
| API expuesta sin migrar                            | Compose espera salida exitosa de migrate               | Compose completo y migración PostgreSQL real aprobados       |
| Proxy web sin backend                              | Timeout y respuesta 502 genérica                       | Prueba del servidor SPA                                      |

Los modos de falla de eventos, gastos y mercadería están al final de este documento. Siguen
pendientes los de ventas, resultado y cierre, incluida su idempotencia.

## Límites de archivos y arranque

- Una ruta HTTP no debe consultar archivos fuera del bundle ni seguir enlaces simbólicos.
  El servidor carga un catálogo inmutable al iniciar, rechaza enlaces y sirve solo ese catálogo.
  Se prueba un enlace a un archivo externo, traversal codificado y acceso legítimo a assets.
- Configuración inválida, puerto ocupado y healthcheck no saludable deben fallar con salida
  no cero. Los e2e ejecutan los binarios reales y comprueban errores y cierres.
- El generador OpenAPI debe producir el contrato esperado; se ejecuta instrumentado y su
  salida se compara con el contrato versionado, sin excluirlo del alcance de cobertura.

## Eventos, gastos y mercadería

Todo se prueba por HTTP contra el binario real (`apps/api/e2e`). Los datos están en memoria: se
pierden al reiniciar la API, hasta que el PR 3 los pase a PostgreSQL.

| Falla                                                     | Protección                                              | Respuesta               | Verificación                              |
| --------------------------------------------------------- | ------------------------------------------------------- | ----------------------- | ----------------------------------------- |
| Petición sin token, vencido o firmado con otra llave      | `Proteger`                                              | 401                     | `TestAccesoReal`, las 9 operaciones       |
| Token válido sin el permiso de la operación               | `autorizar` compara `x-permiso` con el claim `permisos` | 403                     | `TestAccesoReal`, las 9 operaciones       |
| Una ruta queda montada sin `Proteger`                     | `autorizar` falla cerrada                               | 401                     | `TestAutorizarSegunPermisoDeclarado`      |
| Cambiar un evento cerrado, sus gastos o su mercadería     | `exigirAbierto`, con el evento bloqueado                | 422 en `path.id`        | `TestEventoCerradoReal` y tests unitarios |
| Cerrar o devolver a planificado por PATCH                 | Contrato (`enum`) y service                             | 422 en `body.estado`    | `TestEventosReal`                         |
| Fin anterior al inicio, también moviendo una sola fecha   | Service, sobre el evento como quedaría                  | 422 en la fecha enviada | `TestEventosReal`                         |
| Dos cambios de fecha válidos por separado, pero no juntos | La regla se revisa dentro del candado del store         | Uno 200 y otro 422      | `TestPeticionesSimultaneasReal`           |
| Devolver más mercadería de la cargada                     | Service                                                 | 422 en `body.devuelta`  | `TestMercaderiaReal`                      |
| Repetir el PUT de mercadería                              | Las cantidades son totales, no sumas                    | 200, mismo resultado    | `TestMercaderiaReal`                      |
| El mismo producto con su id en mayúsculas y minúsculas    | Los ids se pasan a minúsculas                           | Una sola línea          | `TestMercaderiaReal`                      |
| Monto cero, negativo, con decimales o enorme              | Contrato (`minimum`, `maximum`, entero) y service       | 422 en el campo         | `TestGastosReal`, `TestEventosReal`       |
| Un campo repetido en mayúsculas se salta la validación    | `huma.ValidateStrictCasing`                             | 422 en ese campo        | `TestEventosReal`                         |
| Falta un campo obligatorio y el error no dice cuál        | `ubicarCampoFaltante`                                   | 422 en `body.<campo>`   | Los tres e2e                              |
| Borrar un gasto desde otro evento                         | El gasto se busca dentro de su evento                   | 404                     | `TestGastosReal`                          |
| Escrituras simultáneas que se pisan                       | Candado del store en memoria                            | Ninguna se pierde       | `TestPeticionesSimultaneasReal`           |
| Un servidor en otra zona horaria corre las fechas         | Las fechas son días, sin hora                           | La misma fecha enviada  | `TestFechasSinZonaHoraria`                |
| Datos ficticios fuera de desarrollo                       | Se cargan solo con `API_ENV=dev`                        | Lista vacía             | `TestProdSinDatosDeEjemplo`               |

### Protecciones rotas a propósito (28-12-2026)

Cada una se quitó, se corrieron las pruebas unitarias y el e2e completo, y después se revirtió.

| Qué se rompió                                           | Qué falló en el e2e                                                        | Qué falló en los unitarios                                                                                  |
| ------------------------------------------------------- | -------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `autorizar` deja de comparar el permiso                 | `TestAccesoReal`: 200, 201 y 204 donde se esperaba 403                     | `TestAutorizarSegunPermisoDeclarado`                                                                        |
| Se acepta `devuelta` mayor que `cargada`                | `TestMercaderiaReal`: 200 en vez de 422, y el golden cambia                | `TestReglasDeMercaderia`                                                                                    |
| `exigirAbierto` deja pasar un evento cerrado            | `TestEventoCerradoReal`: los 6 cambios se aceptan                          | `TestEventoCerradoNoSeEdita`, `TestEventoCerradoNoCambiaSusGastos`, `TestEventoCerradoNoCambiaSuMercaderia` |
| Las escrituras del store en memoria no toman el candado | `TestPeticionesSimultaneasReal`: la API se cae con `concurrent map writes` | Ninguno: solo se nota con peticiones simultáneas                                                            |

La API todavía no puede cerrar un evento. Por HTTP se usa el evento cerrado de los datos de
ejemplo de `dev`; en el service, uno escrito directo en el store.
