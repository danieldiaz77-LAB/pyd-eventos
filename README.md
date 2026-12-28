# pyd-eventos

Servicio de **eventos y ferias, gastos fijos y meta diaria** de PyD Bazar SpA, la tienda de artículos de colección, libros de arte, juegos de mesa y juguetería. Cubre los requisitos RF-EVE-01 a 05 y RF-GAS-01 a 03. Forma parte del sistema que arma el grupo cliente de PyD Bazar en el curso PINGESO (USACH), junto con `pyd-compras` y la aplicación `pyd-bazar-app`.

Parte de la plantilla técnica del Grupo 5 de desarrollo, [`danieldiaz77-LAB/pingeso-grupo5`](https://github.com/danieldiaz77-LAB/pingeso-grupo5) (commit `8460c02c8fd4d4dbe8e93d1d461f46cb58683b26`), ya limpia de código de ejemplo en [`pyd-compras`](https://github.com/danieldiaz77-LAB/pyd-compras) (commit `5b2c202`). Hoy expone el contrato de eventos, gastos y mercadería, con los datos en memoria: se pierden al reiniciar la API. Con `API_ENV=dev` parte con eventos ficticios y publica la documentación en `/api/docs`. El detalle está en [docs/continuidad.md](docs/continuidad.md).

Arquitectura: API en Go con Huma (capas Handler → Service → Store, contrato OpenAPI generado desde el código), PostgreSQL 17.11 y frontend React + Vite con microcomponentes en `apps/web/src/componentes/<nombre>/`.

## Versiones

Las reglas técnicas y las versiones salen del DAS oficial del curso, [DAS — Desarrollo de Microservicios](docs/referencias/DAS%20—%20Desarrollo%20de%20Microservicios.md), que no se modifica.

Este repositorio usa esas versiones, más algunas **actualizaciones justificadas por seguridad** respecto del DAS oficial: Go, golang.org/x/text y x/sync, Goose, Vite y Vitest. Cada una, con su motivo y el lugar donde se fija, está en [docs/versiones.md](docs/versiones.md). La copia del DAS con esas actualizaciones y su anexo está en [DAS — Desarrollo de Microservicios (versiones actualizadas)](<docs/referencias/DAS%20—%20Desarrollo%20de%20Microservicios%20(versiones%20actualizadas).md>).

Las versiones de las dependencias de JavaScript se fijan sin `^` en el catalog de `pnpm-workspace.yaml`.

## Instalar las herramientas desde cero (Windows)

Esta guía es para quien clona el repositorio por primera vez. Las herramientas de desarrollo quedan dentro del repositorio, en `.tools\` (que Git ignora), así cada repo usa exactamente las versiones acordadas sin tocar lo que tengas instalado en el sistema.

### 1. Programas del sistema

| Programa           | Para qué                                 | Dónde se descarga                                                                                     |
| :----------------- | :--------------------------------------- | :---------------------------------------------------------------------------------------------------- |
| Git para Windows   | Control de versiones                     | <https://git-scm.com/downloads/win>                                                                   |
| WSL 2 (con Ubuntu) | Ejecutar las pruebas que necesitan Linux | <https://learn.microsoft.com/windows/wsl/install> (en PowerShell como administrador: `wsl --install`) |
| Docker Desktop     | PostgreSQL, Compose e imágenes           | <https://docs.docker.com/desktop/setup/install/windows-install/>                                      |

Después de instalar Git, activa las rutas largas: `git config --global core.longpaths true`.

### 2. Dónde clonar

Clona los repositorios **fuera de OneDrive**, por ejemplo en `C:\dev\pyd-bazar`. OneDrive intenta sincronizar `node_modules`, las cachés de Go y `.tools`, y eso pone lenta la máquina.

```powershell
New-Item -ItemType Directory -Force C:\dev\pyd-bazar
Set-Location C:\dev\pyd-bazar
git clone https://github.com/danieldiaz77-LAB/pyd-eventos
Set-Location pyd-eventos
```

### 3. Herramientas en `.tools\`

`scripts/entorno-local.ps1` espera exactamente esta estructura:

```text
.tools\
  node-v22.22.0-win-x64\     node.exe, npm.cmd
  go1.26.12\bin\             go.exe
  pnpm\node_modules\.bin\    pnpm.cmd
  gitleaks\                  gitleaks.exe
  actionlint\                actionlint.exe
  gopath\                    (vacía; Go la llena)
  gocache\                   (vacía; Go la llena)
```

Descarga cada archivo desde su sitio o release oficial y compara su SHA-256 con el publicado antes de descomprimirlo:

| Herramienta      | Archivo para Windows x64             | Descarga                                                                                          | Checksums oficiales                                                                            | SHA-256                                                            |
| :--------------- | :----------------------------------- | :------------------------------------------------------------------------------------------------ | :--------------------------------------------------------------------------------------------- | :----------------------------------------------------------------- |
| Node.js 22.22.0  | `node-v22.22.0-win-x64.zip`          | <https://nodejs.org/dist/v22.22.0/node-v22.22.0-win-x64.zip>                                      | <https://nodejs.org/dist/v22.22.0/SHASUMS256.txt>                                              | `c97fa376d2becdc8863fcd3ca2dd9a83a9f3468ee7ccf7a6d076ec66a645c77a` |
| Go 1.26.12       | `go1.26.12.windows-amd64.zip`        | <https://go.dev/dl/go1.26.12.windows-amd64.zip>                                                   | Columna SHA256 en <https://go.dev/dl/>                                                         | `9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4` |
| Gitleaks 8.30.1  | `gitleaks_8.30.1_windows_x64.zip`    | <https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_windows_x64.zip>  | <https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_checksums.txt> | `d29144deff3a68aa93ced33dddf84b7fdc26070add4aa0f4513094c8332afc4e` |
| actionlint 1.7.7 | `actionlint_1.7.7_windows_amd64.zip` | <https://github.com/rhysd/actionlint/releases/download/v1.7.7/actionlint_1.7.7_windows_amd64.zip> | <https://github.com/rhysd/actionlint/releases/download/v1.7.7/actionlint_1.7.7_checksums.txt>  | `7f12f1801bca3d480d67aaf7774f4c2a6359a3ca8eebe382c95c10c9704aa731` |

Desde la raíz del repositorio, en PowerShell (los zip quedan en `.tmp\`, que Git ignora):

```powershell
New-Item -ItemType Directory -Force .tools, .tools\gopath, .tools\gocache, .tmp
function Get-Herramienta($url, $sha256) {
  $zip = Join-Path .tmp (Split-Path $url -Leaf)
  Invoke-WebRequest -UseBasicParsing $url -OutFile $zip
  $real = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
  if ($real -ne $sha256) { throw "Checksum distinto en ${zip}: $real" }
  $zip
}

# Node: el zip ya trae la carpeta node-v22.22.0-win-x64
$zip = Get-Herramienta 'https://nodejs.org/dist/v22.22.0/node-v22.22.0-win-x64.zip' 'c97fa376d2becdc8863fcd3ca2dd9a83a9f3468ee7ccf7a6d076ec66a645c77a'
Expand-Archive $zip -DestinationPath .tools

# Go: el zip trae una carpeta "go"; se renombra a go1.26.12
$zip = Get-Herramienta 'https://go.dev/dl/go1.26.12.windows-amd64.zip' '9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4'
Expand-Archive $zip -DestinationPath .tmp\go-zip
Move-Item .tmp\go-zip\go .tools\go1.26.12

# Gitleaks y actionlint: el ejecutable va directo en su carpeta
$zip = Get-Herramienta 'https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_windows_x64.zip' 'd29144deff3a68aa93ced33dddf84b7fdc26070add4aa0f4513094c8332afc4e'
Expand-Archive $zip -DestinationPath .tools\gitleaks
$zip = Get-Herramienta 'https://github.com/rhysd/actionlint/releases/download/v1.7.7/actionlint_1.7.7_windows_amd64.zip' '7f12f1801bca3d480d67aaf7774f4c2a6359a3ca8eebe382c95c10c9704aa731'
Expand-Archive $zip -DestinationPath .tools\actionlint
```

**pnpm 10.13.1** se instala con el npm del Node portátil, con la versión exacta y solo dentro de `.tools\pnpm`. No toca el Node ni el npm globales:

```powershell
$env:PATH = "$PWD\.tools\node-v22.22.0-win-x64;$env:PATH"
npm install --prefix .tools\pnpm --save-exact pnpm@10.13.1
```

`.tools\pnpm\package.json` debe quedar con `"pnpm": "10.13.1"`, sin `^`.

### 4. Verificar

En cada terminal nueva, desde la raíz del repositorio:

```powershell
. .\scripts\entorno-local.ps1
$env:GOTOOLCHAIN = 'local'
node -v            # v22.22.0
pnpm -v            # 10.13.1
go version         # go version go1.26.12 windows/amd64
gitleaks version   # 8.30.1
```

`GOTOOLCHAIN=local` impide que Go descargue otra versión por su cuenta.

### 5. Primeros comandos

```powershell
pnpm install --frozen-lockfile
pnpm exec lefthook install
pnpm verify
pnpm --dir apps/web exec playwright install chromium
```

- `pnpm verify` revisa formato, lint, tipos, Go (gofmt, vet y pruebas), pruebas del front y build.
- La última línea descarga el Chromium que usa Playwright para `pnpm test:e2e:web`.

## Variables de entorno por terminal

| Variable                                | Cuándo                                         | Por qué                                                                              |
| :-------------------------------------- | :--------------------------------------------- | :----------------------------------------------------------------------------------- |
| `$env:GOTOOLCHAIN = 'local'`            | Siempre, después de cargar `entorno-local.ps1` | Usa el Go 1.26.12 de `.tools` y no descarga otro                                     |
| `$env:NO_COLOR = '1'; $env:CI = 'true'` | Antes de `git commit` y `git push`             | Los hooks de lefthook corren sin animación; sin esto la terminal de Windows se traba |

## Comandos útiles

| Comando             | Qué hace                                                                                                                               |
| :------------------ | :------------------------------------------------------------------------------------------------------------------------------------- |
| `pnpm codegen`      | Regenera sqlc, `contracts/openapi.yaml` (desde el código Go) y `apps/web/src/api/schema.d.ts`. El contrato nunca se edita a mano       |
| `pnpm test:api`     | Pruebas de Go                                                                                                                          |
| `pnpm test`         | Pruebas del front con cobertura                                                                                                        |
| `pnpm test:e2e:api` | E2E con el binario real y PostgreSQL 17.11. Necesita Linux (WSL) y una base efímera `pingeso_integracion_*`; en Windows lo cubre la CI |
| `pnpm dev:web:mock` | Front con mocks MSW, sin backend                                                                                                       |

## Pendientes

- Número de servicio N para los puertos `51N0` (web) y `51N1` (API) en `.env.example` y `docker-compose.yaml`.
- Contratos de los grupos de desarrollo en `contracts/externos/`.

El estado al día está en [docs/continuidad.md](docs/continuidad.md).
