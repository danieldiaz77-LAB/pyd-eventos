# Bitácora de continuidad: pyd-eventos

Registro de avances para el equipo y para quien revise el repositorio. Cada entrada indica fecha, rama y SHA, qué cambió, comandos con su resultado, decisiones o bloqueos y siguiente paso.

`pyd-eventos` es el servicio de eventos y ferias, gastos fijos y meta diaria de PyD Bazar (RF-EVE-01 a 05 y RF-GAS-01 a 03). Lo programa el Integrante 4.

## 2026-11-30: creación del repositorio desde pyd-compras

- **Rama:** `main`. **Base:** `13084ffff97419f3a23090f3048e619803a8d336` ("Initial commit", README de una línea creado por GitHub). Nuestro commit va encima, sin reescribir el historial.
- **Origen:**
  - [`pyd-compras`](https://github.com/danieldiaz77-LAB/pyd-compras), `main` en `5b2c202ac271ad1738ca9203d6fd47948dc1cfd9`, con el pipeline en verde (`calidad`, `seguridad` e `imagen`), ruleset activo y Sonar con el gate Sonar way.
  - pyd-compras viene de la plantilla del Grupo 5 [`pingeso-grupo5`](https://github.com/danieldiaz77-LAB/pingeso-grupo5) en `8460c02c8fd4d4dbe8e93d1d461f46cb58683b26`. Partir de pyd-compras evita repetir la limpieza de ejemplos.
- **Detalle de todo lo heredado:** [bitácora de pyd-compras en `5b2c202`](https://github.com/danieldiaz77-LAB/pyd-compras/blob/5b2c202ac271ad1738ca9203d6fd47948dc1cfd9/docs/continuidad.md).
- **Estado:** cambios en el working tree, **sin commit**. El commit y el push los hace Daniel.
- **Ya preparado por Daniel:** el repo en GitHub y el proyecto `danieldiaz77-LAB_pyd-eventos` en SonarCloud, con los secrets cargados.

### Decisiones heredadas de pyd-compras

- **Reemplazo equivalente de los checks de ejemplos.** Al quitar el código de ejemplo, cada check que lo exigía se adaptó a la base técnica sin bajar su exigencia:
  - la marca de `scripts/contrato.mjs` pasó a `/healthz`;
  - los tests de auth y middleware usan `/api/v1/protegida`;
  - el e2e de autenticación usa `/api/openapi.json`;
  - `TestAislamientoDeEsquemas` usa una tabla sonda;
  - `levantarEntorno` exige la migración 00001 aplicada;
  - de la lista obligatoria de `tareas.mjs` salieron solo los 4 tests del código borrado.

  Tabla completa, con las pruebas de rotura, en la sección 5 de la bitácora de pyd-compras.

- **Query técnica temporal.** `apps/api/db/queries/base_tecnica.sql` (`VersionServidor`) existe solo porque sqlc v1.29.0 exige al menos una query. Se reemplaza por la primera query real de eventos.
- **DAS oficial más versiones justificadas.** `docs/referencias/` tiene el DAS oficial sin cambios y la versión con las actualizaciones del PR #3 del Grupo 5 (`5979582`). [docs/versiones.md](versiones.md) documenta cada actualización respecto del DAS oficial y queda igual que en pyd-compras.
- **Lecciones de Sonar:**
  - `SONAR_HOST_URL` se escribe a mano en los secrets del repositorio.
  - El primer análisis deja el Quality Gate en "Not computed"; el segundo ya lo calcula.
  - Los PR de Dependabot fallan en el paso de Sonar porque no reciben los secrets del repositorio.

### 1. Clon y copia

| Paso              | Comando                                                                    | Resultado                                                                                                                                                                                                                             |
| :---------------- | :------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Estado del origen | `git log` y `git status` en pyd-compras                                    | `5b2c202` = `origin/main`, working tree limpio                                                                                                                                                                                        |
| Clon              | `git clone https://github.com/danieldiaz77-LAB/pyd-eventos`                | exit 0; `13084ff` en `main`, solo `README.md` ("# pyd-eventos")                                                                                                                                                                       |
| Copia             | Archivos versionados de pyd-compras (`git ls-files`)                       | 86 archivos, 0 diferencias de SHA-256 tras copiar. Quedan fuera `.git`, `.tools`, `.tmp`, `node_modules` y `coverage`. Los únicos `.env*` son los dos `.env.example` versionados (plantillas sin secretos); no hay ningún `.env` real |
| `.tools`          | Acceso local a `C:\dev\pyd-bazar\.tools` (solo en el computador de Daniel) | `git check-ignore -v` → `.gitignore:8:.tools/`; 0 apariciones en `git status`                                                                                                                                                         |

### 2. Cambio de nombre

- **Módulo Go:** `github.com/danieldiaz77-LAB/pyd-eventos/apps/api` (`go.mod` y 7 imports).
- **package.json:** `pyd-eventos` en la raíz y `@pyd-eventos/web` en `apps/web`.
- **Compose:** `name: pyd-eventos` en `docker-compose.yaml` y en `docker-compose.integracion.yaml`.
- **Sonar:** `sonar.projectKey=danieldiaz77-LAB_pyd-eventos` en `sonar-project.properties` y en `scripts/sonar.mjs`; la organización sigue siendo `danieldiaz77-lab`.
- **Comentarios:** "compras" → "eventos" en `db/queries/base_tecnica.sql` (sqlc lo regeneró en `internal/repository/base_tecnica.sql.go` y `querier.go`) y en `apps/web/src/mocks/handlers.ts`.
- **README:** descripción de pyd-eventos, origen (pyd-compras `5b2c202` y plantilla `8460c02`) y clon de `pyd-eventos`. Sale el pendiente de Sonar, que ya está hecho.
- **Lo que queda con "compras":** ver el resultado de la búsqueda en la sección 4.
- **Sin cambios:** versiones, umbrales, Quality Gate (80 % en código nuevo), reglas de Trivy, `ci.yml` y `docs/versiones.md`.

### 3. Verificación (Windows, PowerShell 5.1)

| Comando                                                                                              | Resultado                                                                                                                             |
| :--------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------ |
| `. .\scripts\entorno-local.ps1; $env:GOTOOLCHAIN='local'`, luego `node -v`, `pnpm -v` y `go version` | v22.22.0, 10.13.1, go1.26.11 windows/amd64                                                                                            |
| `pnpm install --frozen-lockfile`                                                                     | exit 0                                                                                                                                |
| `pnpm exec lefthook install`                                                                         | exit 0; hooks pre-commit y pre-push                                                                                                   |
| `pnpm codegen`                                                                                       | exit 0; contrato solo con `/healthz` y `/readyz`. `openapi.yaml`, `schema.d.ts`, `db.go` y `models.go` quedan idénticos a pyd-compras |
| `pnpm verify`                                                                                        | exit 0. Vitest: 2 archivos, 3 pruebas; Go: `e2e`, `internal/api` e `internal/config` ok; build web y API ok                           |
| `pnpm test:api`                                                                                      | exit 0                                                                                                                                |
| `go vet -tags=e2e ./...`                                                                             | exit 0                                                                                                                                |
| gitleaks (archivos candidatos al commit, uno por uno, y `gitleaks git .`)                            | Ver la sección 4                                                                                                                      |
| `pnpm test:e2e:api`                                                                                  | **No ejecutado**: necesita Linux y Docker; lo cubre la CI                                                                             |

### 4. Búsqueda final y secretos

- **Búsqueda de "compras"** (sin `.tools`, `node_modules`, `.tmp` ni `dist`): solo quedan menciones a propósito del repo `pyd-compras`. Son dos en el README (repo hermano y origen) y las de esta bitácora (origen, enlaces y decisiones heredadas). No queda ningún nombre del servicio.
- **gitleaks:** 86 archivos candidatos al commit, uno por uno, sin hallazgos; `gitleaks git .`: 1 commit, "no leaks found", exit 0.

### 5. Propuesta de Dependabot (no aplicada)

En pyd-compras, Dependabot abrió los PR #3 y #4 (imagen `golang` 1.27.4 en los Dockerfile) y el #1 (imagen `node` 26.13.1 en `apps/web/Dockerfile`). El DAS no los permite y Daniel los cerró con "@dependabot ignore". Los tres son del ecosistema `docker`.

Se propone un cambio a `.github/dependabot.yml`, igual para los dos repos y en un PR aparte:

- `ignore` en docker para `golang >= 1.27` y `node >= 23`, y en npm para `@types/node >= 23`;
- un grupo `patterns: ['*']` por ecosistema;
- las dos carpetas de docker en una sola entrada con `directories`.

La documentación de GitHub no menciona las directivas `go`/`toolchain` de `go.mod`. En los PR de gomod de pyd-compras, solo el de huma 2.41.0 (#7) cambió `go 1.26.0` → `go 1.26.10`, y ninguno tocó `toolchain`.

### Pendientes

| Responsable          | Pendiente                                                                                                      |
| :------------------- | :------------------------------------------------------------------------------------------------------------- |
| Daniel               | Hacer commit y push a `main`, y activar el ruleset de `main` como en pyd-compras                               |
| Daniel               | Aprobar la propuesta de Dependabot (PR aparte en los dos repos)                                                |
| Daniel / curso       | Número de servicio N para los puertos 51N0/51N1                                                                |
| CI                   | Primer push: pipeline y Quality Gate ("Not computed" en el primer análisis)                                    |
| Integrante 4         | Contrato de eventos en Go/Huma con datos simulados y `docs/modos-de-falla.md`                                  |
| Integrante 4         | Reemplazar la query técnica y agregar a la lista obligatoria de `tareas.mjs` los tests del primer recurso real |
| Grupos de desarrollo | Contratos para `contracts/externos/`                                                                           |
| Equipo               | `scripts/verificar-versiones.py` toma el primer `DAS*.md` y hay dos (heredado de pyd-compras)                  |

### Siguiente paso

Daniel hace el commit y el push. Después: revisar la CI y el segundo análisis de Sonar, y decidir sobre el PR de Dependabot.

## 2026-12-10: parche de Alpine en la imagen migrate

- **Rama:** `fix/parche-alpine-migrate`, creada desde `main` en `2a0df17` (igual a `origin/main`).
- **Problema:** la base `alpine:3.23.7` de la imagen migrate trae 7 hallazgos HIGH con arreglo disponible, los mismos que hicieron fallar el paso "Trivy migrate" del check `imagen` en pyd-compras:
  - `busybox`, `busybox-binsh` y `ssl_client` 1.37.0-r30 → corregidos en 1.37.0-r31 (CVE-2026-140044);
  - `libcrypto3` y `libssl3` 3.5.9-r0 → corregidos en 3.5.10-r0 (CVE-2026-107494 y CVE-2026-124709).
- **Decisión:** el mismo parche que en pyd-compras (PR #24, commit `b3e4a5f`). Se mantiene `alpine:3.23.7` con su digest y se actualizan solo esos 5 paquetes, con versiones fijas, desde la rama v3.23. El PR #10 de Dependabot propone subir a `alpine:3.24.4`; no hace falta cambiar de base.
- **Qué cambió:**
  - `apps/api/Dockerfile.migrate`: bajo el `FROM` de runtime, `RUN apk add --no-cache busybox=1.37.0-r31 busybox-binsh=1.37.0-r31 ssl_client=1.37.0-r31 libcrypto3=3.5.10-r0 libssl3=3.5.10-r0`, con un comentario. Va antes de `USER 65532:65532`, porque `apk` necesita root. El archivo queda idéntico al de pyd-compras en `main`.
  - `docs/versiones.md`: fila "Paquetes de Alpine en la imagen migrate" en "Actualizaciones".

### Verificación (Windows, Docker 29.2.1, contenedores temporales con `--rm`)

| Comando                                                                                                                                  | Resultado                                                                                                                                    |
| :--------------------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------- |
| `docker run --rm alpine:3.23.7@sha256:ff7f0c72… sh -c "apk update -q && apk policy busybox busybox-binsh ssl_client libcrypto3 libssl3"` | Instaladas 1.37.0-r30 y 3.5.9-r0; disponibles 1.37.0-r31 y 3.5.10-r0 en `https://dl-cdn.alpinelinux.org/alpine/v3.23/main`                   |
| hadolint v2.15.1 (`--failure-threshold error`, como en la CI)                                                                            | exit 0, sin avisos                                                                                                                           |
| `docker build --pull -f apps/api/Dockerfile.migrate -t pyd-eventos-migrate:parche .`                                                     | exit 0                                                                                                                                       |
| `apk list --installed` dentro de la imagen                                                                                               | `busybox`, `busybox-binsh` y `ssl_client` 1.37.0-r31; `libcrypto3` y `libssl3` 3.5.10-r0; la imagen corre como `uid=65532`                   |
| Trivy 0.76.1 `image --scanners vuln,secret --severity HIGH,CRITICAL --ignore-unfixed --exit-code 1` (sobre `docker save` de la imagen)   | exit 0: 0 vulnerabilidades en Alpine y en `goose`                                                                                            |
| Prueba de rotura: el mismo Trivy sobre la base `alpine:3.23.7` sin el parche                                                             | exit 1: 7 HIGH (CVE-2026-140044 en `busybox`, `busybox-binsh` y `ssl_client`; CVE-2026-107494 y CVE-2026-124709 en `libcrypto3` y `libssl3`) |

### Siguiente paso

1. Daniel hace commit, push y el PR del parche.
2. Pausa de Dependabot en `pyd-eventos`, en la rama `chore/pausar-dependabot`, con la entrada del 08/12 que quedó en el stash.
