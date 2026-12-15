# Desarrollo y calidad

[English](development.md) · **Español**

```sh
gofmt -l .                               # debe no listar nada
go vet ./...
go test ./...
go test -race -timeout 60m ./internal/gitstore ./internal/gitmanager ./internal/app ./cmd/ai-dev
```

La suite combina:
- **Pruebas unitarias** de cada dominio.
- **Fuzzing:** codificación canónica, decodificación del plan, atributos y Conventional Commits.
- **Integración con Git real**, en directorios temporales aislados.
- **Una matriz de fallos** (T110) que inyecta errores antes y después de cada paso duradero del almacén.
- **Pruebas de carrera** (T111) para CAS, locks y cierre terminal.
- **Pruebas estructurales:** fronteras entre paquetes, imposibilidad de saltarse el `MutationPermit` y trazabilidad de FR-001–192 y AC-001–032 hacia archivos y pruebas existentes.
- **Pruebas end-to-end** de la CLI pública por subproceso.

Las pruebas que aplican cambios reales con Git exigen un **filesystem de producción** en el directorio temporal: APFS en macOS, ext4 local en Linux. En tmpfs se saltan, porque el producto lo rechaza correctamente.

Evidencia verificada (2026-11-18), con el mismo código en ambas plataformas:

| Plataforma | Git | Suite | `-race -count=3` |
|---|---|---|---|
| macOS 27 / APFS (arm64) | 2.54.0 | 2322 PASS, 0 FAIL | sin carreras |
| Linux 7.1 / ext4 (loop en VM, Fedora 44, usuario no root) | 2.56.1 | 2322 PASS, 0 FAIL | sin carreras |

Incluye:
- **Recuperación tras un crash:** 92 SIGKILL reales, uno antes y otro después de cada paso duradero.
- **Interrupciones:** 168 interrupciones reales (SIGINT, SIGTERM y SIGHUP) y la salida forzada con una segunda interrupción.
- **Fallos de I/O:** inyección de EIO, ENOSPC y EDQUOT en cada paso.
- **Hooks:** ninguno se ejecuta con Git real, con un control negativo que demuestra que los hooks estaban activos.
- **Git Flow:** `git-flow-next` validado con la herramienta real 2.1.0.

La revisión independiente está en [`specs/008-git-management/review.md`](../specs/008-git-management/review.md). El workflow de CI ([`.github/workflows/ci.yml`](../.github/workflows/ci.yml)) pasa en GitHub Actions en macOS (Git de Homebrew) y Ubuntu (ext4): gofmt, vet, cross-builds, pruebas, `-race -count=3` y fuzzing. El job `static-analysis` ejecuta govulncheck y staticcheck, y todas las actions están fijadas por SHA de commit.

**Windows (020).** El responsable no tiene una máquina con Windows: Windows se verifica solo en GitHub Actions. El job obligatorio `windows` se ejecuta en `windows-latest` (amd64) y `windows-11-arm`, con un directorio temporal en NTFS: la suite completa, el detector de carreras (solo en amd64; Go no lo tiene para windows/arm64), fuzzing, las pruebas de pegado y autocompletado de PowerShell en Windows PowerShell 5.1 y PowerShell 7, las pruebas de Neovim y PSScriptAnalyzer sobre `install.ps1`; `static-analysis` ejecuta además staticcheck con `GOOS=windows`, y `release-dry-run` construye dos veces los archivos del release y exige que sean idénticos. El workflow [`windows-evidence`](../.github/workflows/windows-evidence.yml) (bajo demanda, y en los pull requests que lo cambian) construye los archivos del release para el commit, los instala con `install.ps1` y ejecuta los escenarios de extremo a extremo de [`quickstart.md`](../specs/020-windows-native/quickstart.md), y sube un informe por runner:

```sh
gh workflow run windows-evidence.yml --ref dev
gh run download <run-id>
```

Una prueba solo puede saltarse en Windows con un motivo que diga por qué el caso no puede darse allí: `ntfs-name`, `posix-shell`, `posix-mechanism`, `terminal-bytes`, `no-race`, `tool-missing`, o `not-yet: Txxx` para una tarea aún no hecha; un test sobre el código fuente impone la lista, y falla con un `not-yet` cuya tarea está marcada como hecha.

## Dependencias de terceros

Desde la Feature 012 el binario depende de Bubble Tea v2 y Lip Gloss v2 (22 módulos en total, todos con licencia MIT o BSD). Hasta entonces solo usaba la biblioteca estándar.

- **Versiones fijadas:** `go.mod` y `go.sum` fijan cada módulo con su checksum, y `go mod verify` debe pasar.
- **Regla de los 14 días:** se toma la versión más reciente con al menos 14 días de publicada en la fecha en que se añade o actualiza. Nunca se sube una versión de forma implícita: `go mod tidy` puede intentarlo, así que cada actualización se revisa en el diff de `go.mod`.
- **Vulnerabilidades:** govulncheck corre en CI y una vulnerabilidad alcanzable hace fallar el job.
- **Actualizaciones:** Dependabot propone cada semana las actualizaciones de los módulos Go, 14 días después de su publicación (las de seguridad, sin esa espera). Cada propuesta es un pull request que se revisa como cualquier otro: el diff de `go.mod`, la licencia y los checks.
- **Licencias:** solo MIT, BSD o Apache-2.0, comprobadas en el LICENSE de cada módulo al añadirlo. La lista con fechas y licencias está en [`specs/012-terminal-cockpit/tasks.md`](../specs/012-terminal-cockpit/tasks.md).
- **`golang.org/x/sys`:** dependencia directa desde la Feature 020, para las llamadas al sistema de Windows; solo la importan archivos de Windows.
- **Frontera:** solo `internal/cockpit` importa estas bibliotecas, y un test de frontera le impide importar paquetes de dominio, `os/exec`, `net` o `syscall`, y llamar funciones que escriban.

## Instalar una versión de desarrollo para probar

Para probar cambios que aún no están en un release, [`scripts/install-dev.sh`](../scripts/install-dev.sh) compila este checkout y deja el binario en `~/.local/bin/ai-dev`. Marca la versión como `v0.7.1-dev+<commit>`, con `.dirty` si hay cambios sin commit. No edita archivos de arranque del shell, configuración ni credenciales: si `~/.local/bin` no está en el `PATH`, indica qué añadir.

```sh
scripts/install-dev.sh                      # compilar e instalar (--prefix DIR para otro destino)
scripts/install-dev.sh --sandbox ~/ai-dev-pruebas
cd ~/ai-dev-pruebas/project
PATH="$HOME/ai-dev-pruebas/fake-agents:$PATH" ai-dev tui   # con agentes falsos que solo imprimen sus argumentos
scripts/install-dev.sh --uninstall          # quita el binario, solo si es ai-dev
rm -rf ~/ai-dev-pruebas
```

El sandbox es un repositorio git con una feature (`specs/001-demo`) y unos `claude` y `codex` falsos, para probar `ai-dev setup`, `ai-dev tui` y `ai-dev agent run` sin lanzar agentes reales. Sin el `PATH` de los falsos se usan los agentes reales.

Un build local informa de la versión que Go le asigna y de su commit. Para un release se fija la versión al enlazar:

```sh
go build -ldflags "-X github.com/germanmunozs/ai-dev/internal/version.Version=v0.7.0" -o ai-dev ./cmd/ai-dev
```

También se puede instalar con `go install github.com/germanmunozs/ai-dev/cmd/ai-dev@latest`, o descargar un binario de [Releases](https://github.com/germanmunozs/ai-dev/releases). Cada release trae un archivo por plataforma (macOS y Linux, amd64 y arm64, `.tar.gz`; Windows amd64 y arm64, `.zip`, desde v0.8.0), `SHA256SUMS` y una attestation de procedencia firmada. Para verificarlo antes de usarlo:

```sh
shasum -a 256 -c SHA256SUMS --ignore-missing
gh attestation verify ai-dev_v0.7.0_darwin_arm64.tar.gz --repo germanmunozs/ai-dev
```

**Publicar un release** (responsable del proyecto):
1. En `dev`, la sección `[Unreleased]` de [`CHANGELOG.md`](../CHANGELOG.md) (inglés) y de [`CHANGELOG.es.md`](../CHANGELOG.es.md) (español) pasa a `[X.Y.Z] - AAAA-MM-DD`.
2. `dev` se integra en `main` mediante un pull request con los checks en verde.
3. Se crea y se publica la etiqueta `vX.Y.Z` sobre ese commit de `main`. Un ruleset del repositorio solo permite crear, mover o borrar etiquetas `v*` a sus administradores.

El workflow [`release.yml`](../.github/workflows/release.yml) rechaza etiquetas que no sean `vX.Y.Z`, que no estén en `main` o que no tengan sección en `CHANGELOG.md`, cuyo texto en inglés son las notas del release. Compila con la versión de la etiqueta, genera los archivos y `SHA256SUMS`, firma la procedencia y crea el release.

## Proceso de ingeniería

El proyecto sigue **Spec Kit** y una [constitución](../.specify/memory/constitution.md) con nueve principios:

1. Specification First
2. Architecture Before Framework
3. Simplicity / YAGNI
4. Testable by Design
5. Security by Design
6. Observability by Design
7. Reproducibility and Automation
8. AI-Assisted Engineering
9. Human Authority

```mermaid
flowchart LR
    s["/speckit-specify<br/>spec.md"] --> c["/speckit-clarify"]
    c --> p["/speckit-plan<br/>plan.md, contracts/,<br/>data-model.md"]
    p --> t["/speckit-tasks<br/>tasks.md"]
    t --> an["/speckit-analyze"]
    an --> im["/speckit-implement"]
    im --> rv["revisión independiente<br/>(Constitución VIII)"]
    rv --> hg{{"Human Gate"}}
```

Un agente nunca registra una aprobación humana en nombre de una persona. Las desviaciones de diseño se anotan como "propuestas, pendientes de aprobación humana" en `tasks.md` y en `contracts/` hasta que el responsable las aprueba. En la Feature 008, el responsable delegó esas decisiones el 2026-11-18, así que quedaron registradas como "aceptadas bajo delegación" después de la revisión independiente, nunca como una aprobación individual suya.
