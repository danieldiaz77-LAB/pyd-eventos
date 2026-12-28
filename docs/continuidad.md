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

## 2026-12-08: estado al cierre de sesión y decisiones del equipo

### Estado

- **Rama:** `main`. **SHA:** `2a0df17` ("Crear pyd-eventos desde pyd-compras (5b2c202, plantilla 8460c02)"), igual a `origin/main` después de `git fetch --prune origin`. Working tree limpio, sin stash.
- **Hecho:** repo creado desde pyd-compras con la base técnica y la bitácora inicial. El estado del pipeline y de Sonar después del push no se verificó en esta sesión.
- **No hecho:**
  - contrato de eventos (el servicio solo expone `/healthz` y `/readyz`);
  - `docs/modos-de-falla.md` de eventos;
  - `contracts/externos/`;
  - propuesta de `.github/dependabot.yml`, que sigue sin aplicar;
  - número de servicio N.
- **Análisis de pyd-bazar-app:** `C:\dev\pyd-bazar\_analisis\plan-pyd-bazar-app.md`, fuera de los repos, del 30-11.

### PRs de Dependabot vistos

Ramas `dependabot/*` en el remoto, relacionadas con su PR por SHA (`git ls-remote origin 'refs/pull/*/head'`). 18 PR abiertos de Dependabot en cada repo (revisado en GitHub el 08/12).

|    PR    | Cambio                                         | Observación                                                            |
| :------: | :--------------------------------------------- | :--------------------------------------------------------------------- |
|   #15    | node 22.22.0 → 26.14.0 (`apps/web/Dockerfile`) | **No permitido por el DAS** (Node 22): cerrar con `@dependabot ignore` |
|   #10    | alpine 3.23.7 → 3.24.4 (migrate)               | Revisar                                                                |
|  #2, #6  | distroless `f7f8f72` → `8ce6dd8` (api y web)   | Revisar                                                                |
|   #11    | sonarqube-scan-action 8.4.0 → 8.5.1            | Revisar                                                                |
|    #7    | setup-go 7.0.0 → 7.1.0                         | Revisar                                                                |
|   #14    | setup-node 7.1.0 → 7.2.0                       | Revisar                                                                |
|    #3    | upload-artifact 4.6.2 → 7.0.2                  | Revisar; esta acción tampoco está en el DAS                            |
|   #12    | pnpm/action-setup 6.1.0 → 6.1.1                | Revisar                                                                |
|   #13    | keyfunc 3.9.1 → 3.9.2                          | Revisar                                                                |
|    #9    | huma 2.34.1 → 2.41.0                           | En pyd-compras subía la directiva `go` a 1.26.10                       |
|   #16    | golang-jwt 5.3.1 → 5.4.0                       | Revisar                                                                |
|    #8    | pgx 5.10.0 → 5.13.0                            | Revisar                                                                |
|   #17    | react-dom y @types/react-dom                   | Revisar                                                                |
|   #20    | prettier 3.9.6 → 3.10.2                        | Revisar                                                                |
|   #19    | vite 8.1.6 → 8.4.1                             | Revisar                                                                |
| #18, #21 | vitest y @vitest/coverage-v8 4.1.12 → 5.1.2    | Versión mayor                                                          |

Toda subida de versión va en un PR propio, con aprobación y justificada respecto del DAS en `docs/versiones.md`.

### Decisiones del equipo

- **Se mantiene el plan de microservicios:** `pyd-compras` y `pyd-eventos` separados, y `pyd-bazar-app` por crear.
- **Despliegue:** una sola VM con Docker Compose, Caddy, un PostgreSQL con una base por servicio e imágenes de GHCR fijadas por SHA.
- **Base común:** solo se despliegan los servicios que PyD necesita. La tabla de derivación está por confirmar con el cliente.

### Próximos pasos

1. Revisar los PRs de Dependabot.
2. Copiar los contratos de los grupos de PINGESO-EJECU a `contracts/externos/`, empezando por G3, G8 y G9.
3. Hacer el contrato borrador en Go/Huma con datos simulados y `docs/modos-de-falla.md`.
4. Crear `pyd-bazar-app`.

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

## 2026-12-10: Dependabot pausado

- **Rama:** `chore/pausar-dependabot`, creada desde `main` en `616a485` (igual a `origin/main`).
- **Decisión:** el mismo cambio que en pyd-compras (PR #23, merge `7ae1737`). Daniel, jefe de proyecto, pausa los PR de actualización de Dependabot para que el equipo se enfoque en el ensamblaje del 21/12. Es una pausa temporal: la configuración no se borra, porque el DAS exige Dependabot o Renovate.
- **Qué cambió:**
  - `.github/dependabot.yml`: `open-pull-requests-limit: 0` en las 5 entradas (github-actions, npm, gomod y docker en `/apps/api` y `/apps/web`), más un comentario que dice cómo reactivarlo. No cambió nada más; el archivo queda idéntico al de pyd-compras en `main`.
  - `docs/versiones.md`: fila "Dependabot" en "Otras diferencias con el DAS oficial".
  - Esta bitácora: entrada del 08/12 (no se había subido).
- **Qué no cambia:** las alertas de seguridad siguen activas. Toda subida de versión sigue yendo en un PR propio, justificada en `docs/versiones.md`.
- **Para reactivar:** quitar `open-pull-requests-limit: 0` de cada entrada.

### Siguiente paso

1. Daniel hace commit, push y el PR; después del merge, cierra los 18 PR abiertos de Dependabot y borra sus ramas con `gh pr close --delete-branch`.

## 2026-12-10: contratos externos

- **Rama:** `feat/contratos-externos`, creada desde `main` en `c4ddb53` (igual a `origin/main`, después del merge del PR #23).
- **Qué cambió:**
  - `contracts/externos/`: copias fijas de los contratos de G8 (stock), G9 (registro de ventas), G5 (ranking y rentabilidad) y G6 (base técnica), descargadas sin editar desde un commit fijo de cada repo. Contra ellas se programan los mocks de MSW. Las de G8 y G6 son idénticas, byte a byte, a las de pyd-compras (`126c7e8`).
  - `contracts/externos/README.md`: para qué sirve la carpeta, la tabla con repo, commit, SHA-256 y qué usamos de cada contrato, cómo actualizar uno y las preguntas abiertas.
  - `.prettierignore`: `contracts/externos/`, para que nadie reformatee las copias.
- **Qué no cambió:** `ci.yml`, `sonar-project.properties`, `contracts/openapi.yaml` y el código.

### Contratos fijados

| Grupo | Archivo                        | Commit     | SHA-256                 |
| :---- | :----------------------------- | :--------- | :---------------------- |
| G8    | `g8-stock.openapi.yaml`        | `c47183d…` | `2556fbc2…70554e0c1d77` |
| G9    | `g9-ventas.openapi.yaml`       | `978d21e…` | `2e1bb871…cf26fadcdaa4` |
| G5    | `g5-ranking.openapi.yaml`      | `dbcfe31…` | `26c8c698…4db469ff8125` |
| G6    | `g6-base-tecnica.openapi.yaml` | `1685b34…` | `bd7040dd…7688b8644940` |

Valores completos en `contracts/externos/README.md`. Los 4 tienen fin de línea LF, así que `.gitattributes` (`eol=lf`) no cambia sus bytes al hacer commit.

### Qué herramientas leen `contracts/`

Son las mismas que en pyd-compras: `package.json`, `lefthook.yml`, `.prettierignore`, `scripts/contrato.mjs`, `scripts/tareas.mjs` y `ci.yml` no tienen otra diferencia que el nombre del repo.

| Herramienta                                          | Efecto sobre `contracts/externos/`                                                                                                                                |
| :--------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pnpm format` (dentro de `pnpm verify`)              | Sin la línea en `.prettierignore` fallaba en los 4 contratos (`prettier --check --ignore-path .no-existe`: exit 1). Con ella, los salta                           |
| `lefthook` pre-commit (`prettier --write`)           | Sin el ignore los habría reformateado al hacer commit y cambiado su SHA-256. Prettier respeta `.prettierignore` también con archivos explícitos                   |
| `scripts/contrato.mjs generated` (`check:generated`) | Revisa toda la carpeta `contracts`: falla si hay archivos sin seguimiento o diferencias con `HEAD`. Pasa una vez hecho el commit; antes del commit falla en local |
| `codegen`, `check:contract` (oasdiff), e2e           | Solo leen o escriben `contracts/openapi.yaml`; no tocan `externos/`                                                                                               |
| gitleaks (pre-commit y CI)                           | `gitleaks dir contracts/externos`: "no leaks found"                                                                                                               |
| Trivy fs (`misconfig`, `secret`)                     | No se corrió en local (Trivy no está instalado en este equipo); lo corre el job `seguridad` de la CI                                                              |
| oxlint, `arquitectura.mjs`, Sonar, hadolint          | No leen `contracts/` (`apps/web/src`, `sonar.sources` y Dockerfiles)                                                                                              |

### Verificación (Windows, PowerShell 5.1, herramientas de `scripts/entorno-local.ps1`)

| Comando                                                                               | Resultado                                                                                                     |
| :------------------------------------------------------------------------------------ | :------------------------------------------------------------------------------------------------------------ |
| `curl.exe -sSfL -o contracts/externos/<archivo> <url>` (4 archivos)                   | exit 0 en los 4                                                                                               |
| `Get-FileHash -Algorithm SHA256`                                                      | Los 4 coinciden con el valor esperado                                                                         |
| `pnpm verify`                                                                         | exit 0: prettier ok; Go `e2e`, `internal/api` e `internal/config` ok; Vitest 2 archivos, 3 pruebas; builds ok |
| `pnpm format` (todo el repo) y `prettier --check --ignore-path .no-existe` del README | exit 0 en los dos                                                                                             |
| Búsqueda de términos prohibidos (repo completo y archivos nuevos)                     | Sin resultados                                                                                                |

### Preguntas abiertas

- **G9:** cómo se marca el canal o el evento de una venta (RF-VEN-06), que hoy no existe; si `GET /api/ventas` va a filtrar por fecha (y por evento); qué valores toma `estado`.
- **G5:** cuándo se quita `/api/v1/ejemplos` (viene de la plantilla) y qué endpoints de ranking y rentabilidad quedan; qué permiso piden sus rutas, que exigen sesión pero no lo declaran.
- **G8:** si habrá ubicaciones y traslados (hoy solo `entrada`, `salida` y `ajuste`). `Idempotency-Key` ya es obligatorio en `POST /api/v1/movimientos`; falta saber cuánto tiempo se guarda cada clave.

### Siguiente paso

1. Daniel hace commit, push y el PR.
2. Mocks de MSW para G8, G9, G5 y G6 a partir de estos contratos.
3. Enviar las preguntas abiertas a G9, G5 y G8.

## 2026-12-28: Go 1.26.12 y Vite 8.1.7

- **Rama:** `chore/go-1.26.12-vite-8.1.7`. **Base:** `main` en `a7908bc`. **Responsable:** Eduardo.
- **Motivo:** Go 1.26.12 corrige fallas de seguridad en `mime`, `mime/multipart` y `net/http`; Vite 8.1.7 corrige GHSA-p4f5-76q4-ffq7 (CRITICAL). Son las mismas versiones que usa `ejecu-productos`.
- **Qué cambió:** toolchain de Go, `go-version` del CI (2 jobs), imagen `golang` de build de los 3 Dockerfiles (ahora `alpine3.24`), Vite en el catalog y el lockfile, y la guía de herramientas de Windows.
- **Imagen de migraciones:** `busybox`, `busybox-binsh` y `ssl_client` pasan de 1.37.0-r31 a 1.37.0-r34. Alpine retiró la r31 y la imagen ya no se podía construir.
- **Sin cambios:** código de la API y del frontend, contrato, migraciones, imágenes finales (distroless y `alpine:3.23.7`) y umbrales del pipeline.

### Siguiente paso

1. En Windows, instalar Go 1.26.12 en `.tools\go1.26.12` siguiendo el README; `scripts/entorno-local.ps1` ya apunta ahí.
2. Contrato de Eventos con datos simulados y `docs/modos-de-falla.md`.

## 2026-12-28: contrato de eventos, gastos y mercadería

- **Rama:** `feat/contrato-eventos`, creada sobre `chore/go-1.26.12-vite-8.1.7`. **Responsable:** Eduardo.
- **Qué cambió:** 9 operaciones de eventos, gastos y mercadería, con permiso por operación (`x-permiso`). Capas Handler → Service → Store y datos en memoria.
- **Para el PR 3:** implementar `store.Store` con PostgreSQL. Las funciones `cambiar` y `permitir` que recibe el store deben correr dentro de la transacción, con la fila del evento bloqueada (`SELECT … FOR UPDATE`).
- **Sin cambios:** tablas, frontend (salvo los tipos generados), versiones, CI y umbrales.

### Preguntas abiertas

- El listado responde `{ eventos, total }`, como `ejecu-productos`, que no tiene páginas. ¿Se necesitará paginar?
- Un evento cerrado responde 422, como los rechazos por estado de `ejecu-productos`. ¿El equipo prefiere 409?
- `info.title` del contrato y el campo `servicio` del log todavía dicen "Base técnica", como en la plantilla.

### Siguiente paso

1. Mergear primero el PR de versiones y después este.
2. PR 3: eventos, gastos y mercadería en PostgreSQL.
