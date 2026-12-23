# 008 · Git Management

[English](008-git-management.md) · **Español**

Inicializa y configura repositorios Git de forma **supervisada, determinista y auditada** en macOS (APFS), Linux (ext4 local) y, desde v0.9.0, Windows (NTFS local, con Git for Windows; ver [020](020-windows-native.es.md#git-management)). Separa estrictamente cuatro fases: **inspeccionar → planificar → autorizar → aplicar**, más una **reconciliación** de solo lectura.

```mermaid
flowchart LR
    I["init inspect<br/>solo lectura"] --> P["init plan<br/>plan canónico + digest"]
    P --> F[("plan.json<br/>fuera del proyecto")]
    F --> A1["init apply<br/>--issue-authorization<br/>(emite y aplica)"]
    F --> A2["init apply<br/>(consume una<br/>autorización emitida)"]
    A1 & A2 --> K{{"Safety kernel"}}
    K --> R1["applied / already_applied"]
    K --> R2["refused · failed ·<br/>partially_applied ·<br/>state_indeterminate"]
    R2 --> REC["init reconcile<br/>informe sin autoridad"]
    REC -. "plan nuevo +<br/>--reconciles-authorization" .-> A1
```

## Estrategias

| Estrategia | Ramas | Notas |
|---|---|---|
| `basic` | `--initial-branch` | Repositorio mínimo |
| `github-flow` | `--initial-branch` | Rama principal + ramas cortas |
| `trunk-based` | `--trunk-branch` | Una sola rama troncal |
| `git-flow` | `--initial-branch`, `--production-branch`, `--development-branch` + prefijos `feature/bugfix/release/hotfix/support/version-tag` | Dialectos `avh` (exactamente 8 claves `gitflow.*`) y `git-flow-next` |

```mermaid
gitGraph
    commit id: "initial_commit + initial_ref_cas"
    branch develop
    checkout main
```

En Git Flow, la rama de desarrollo se crea con un CAS (`development_ref_cas`) que la apunta al commit inicial; no crea un commit nuevo. Si todavía no hay historial, queda como dependencia pendiente (`development_branch_pending_initial_history`) en lugar de inventarse.

## Inspección

`init inspect` informa de:
- la identidad física del proyecto (device + inode);
- el estado del repositorio, HEAD, refs, índice y worktree;
- operaciones en curso (sequencer);
- la configuración local y Git Flow;
- los riesgos de conversión (`.gitattributes`);
- la configuración de proyecto `.ai-dev/config.json`;
- el filesystem;
- la identidad de la herramienta Git.

Todo se ejecuta bajo un entorno Git saneado: sin configuración del sistema, sin prompts, sin red ni helpers de credenciales.

## Plan

`init plan` produce un plan **canónico y determinista** identificado por su digest `sha256`. Contiene:
- la lista ordenada de operaciones, con el argv exacto de cada una;
- las precondiciones y postcondiciones;
- las tuplas de aprobación de cada archivo del commit inicial;
- un informe de estrategia.

El plan se escribe solo fuera del proyecto y rechaza destinos inseguros. Regenerarlo sobre el mismo estado produce el mismo digest.

Operaciones posibles:
- `repository_init` y `git_config_write`;
- `create_project_config_directory` y `project_config_write`;
- `initial_commit`, `initial_ref_cas` y `prepared_index`;
- `development_ref_cas`;
- `verification`.

## Commit inicial opcional

Con `--initial-commit` se planifica un commit a partir de una lista explícita de archivos (`--include`), con su mensaje, autor, committer y fechas.

- **Antes de escribir nada:** el mensaje se valida como Conventional Commit y los archivos se examinan en busca de secretos.
- **Construcción del commit:** blobs, árboles y commit se calculan en proceso y se crean como objetos. La ref se actualiza con CAS sobre una ref inexistente.
- **Índice:** se instala con un protocolo de 13 pasos sobre `index.lock`.
- **Aprobación:** cada archivo exige su tupla (`--approve-file`, o `--approve-ignored-file` si está ignorado), además de `--confirm-initial-commit`.
- **Finales de línea:** con un `core.autocrlf` efectivo de `true` o `input` (el instalador de Git for Windows fija `true`), el commit solo se planifica si todos los archivos incluidos son archivos regulares sin ningún byte CR, porque solo entonces los bytes confirmados son los del archivo; si no, el plan se rechaza con `attributes_incompatible`.

## Autorización y su ciclo de vida

Una autorización liga un plan, por su digest, a un proyecto, por su identidad física, y a sus aprobaciones. Se consume **una sola vez**.

```mermaid
stateDiagram-v2
    [*] --> issued: --issue-authorization
    issued --> claimed: CAS del intento propietario
    claimed --> issued: refusal sin efectos (claim liberado)
    claimed --> mutation_started: intención de mutación duradera
    mutation_started --> applied
    mutation_started --> failed
    mutation_started --> partially_applied
    mutation_started --> state_indeterminate
    applied --> [*]
    failed --> [*]
    partially_applied --> [*]
    state_indeterminate --> [*]
```

Repetir `apply` con una autorización ya `applied` del mismo plan devuelve `already_applied`, tras verificar de nuevo las postcondiciones bajo el lock. No vuelve a ejecutar nada.

## Secuencia de apply (safety kernel)

```mermaid
sequenceDiagram
    actor O as Operador
    participant AP as init apply
    participant GM as gitmanager.Apply
    participant K as Safety kernel
    participant ST as gitstore
    participant D as OperationDispatcher
    participant G as gitprocess (Git)

    O->>AP: --plan, --confirm-plan sha256:…, --authorization-id
    AP->>GM: ApplyRequest
    GM->>ST: registro duradero del intento
    GM->>GM: inspección fresca + regeneración del plan
    GM->>GM: digest regenerado == confirmado (si no: plan_stale)
    opt --issue-authorization
        GM->>ST: emisión exclusiva (issued)
    end
    GM->>K: vincular plan, proyecto, alcance y aprobaciones
    K->>ST: apply lock por device/inode
    K->>ST: CAS issued → claimed
    K->>GM: preflight (mensaje, secretos, objetos)
    K->>ST: audit mutation_intent + CAS → mutation_started
    loop cada operación, en orden
        K->>D: Execute(op, MutationPermit)
        D->>D: revalida precondiciones
        D->>G: argv exacto
        G-->>D: resultado
        D-->>K: completed | failed | indeterminate
        Note over K: se detiene al primer fallo,<br/>sin rollback ni reintento
    end
    K->>GM: verificación de postcondiciones
    K->>ST: liberación auditada de recursos
    K->>ST: CAS terminal (único cierre: terminal.go)
    K-->>AP: GitApplyResult
    AP-->>O: status, reason, exit
```

Garantías clave:
- **Sin rollback ni reintento:** ante un fallo, la ejecución se detiene. Las operaciones restantes se informan como no iniciadas y el estado refleja solo la evidencia verificada.
- **Un solo cierre terminal:** `terminal.go` es el único lugar que cierra un intento. Los fallos del almacén cuyo resultado no se puede verificar producen `state_indeterminate`, nunca un éxito supuesto.
- **Ganador único:** ante ejecuciones concurrentes, el CAS del claim y el apply lock garantizan que solo un intento muta.
- **Reconciliación supervisada:** `init reconcile` es de solo lectura y no concede autoridad (`grants_mutation_authority: false`). Para reanudar se necesita un plan nuevo y una autorización nueva que declare `--reconciles-authorization`. Un plan sobre un repositorio que ai-dev ya inicializó adopta la rama registrada en `.ai-dev/config.json`, pero solo si reproduce ese archivo byte a byte (REC-05). Así, la recuperación de una inicialización interrumpida no choca con su propia configuración.
- **Interrupciones (INT-01):**
  - Un Ctrl-C (SIGINT) o un SIGTERM **antes** de mutar se rechaza limpiamente con la *reason* `interrupted`, y la autorización sigue usable.
  - **Durante** la mutación, la interrupción se aplaza: la operación en curso, la verificación, la liberación y el cierre terminal siempre terminan, y no empieza ninguna operación nueva. Git corre en su propio grupo de procesos, así que el Ctrl-C del terminal nunca lo mata a mitad.
  - SIGKILL no se puede aplazar, pero está cubierto por la recuperación tras un crash.
- **Locks de Git:** un `index.lock`, `config.lock`, `HEAD.lock`, `packed-refs.lock` o `refs/**.lock` que haya dejado otro proceso rechaza el plan con `lock_conflict`. Si aparece después, rechaza la operación antes de crear ningún objeto. ai-dev nunca borra un lock ajeno.
- **Efectos no demostrables:** un efecto que no se puede demostrar ausente nunca se informa como `failed`, sino como `state_indeterminate`.

## Configuración de proyecto

Una vez aplicado, el plan deja `.ai-dev/config.json` (0644) con la estrategia y las ramas. Se escribe con el ciclo temp 0600 → chmod → fsync → verificación del digest → `link` al destino ausente. **Nunca sobrescribe** un archivo existente. Un plan posterior compara la configuración con el repositorio (`compatible` o `configuration_mismatch`).

## Asistente interactivo

`ai-dev init` sin subcomando guía paso a paso:
1. Elegir la estrategia (no hay valor por defecto).
2. Decidir si se inicializa el repositorio.
3. Indicar las ramas.
4. Indicar el destino del plan y confirmar la escritura.
5. **Teclear el digest del plan.**
6. Indicar el operador declarado.

Hasta completar todas las confirmaciones no se crea ninguna autoridad. Sin TTY se rechaza con `interactive_terminal_required`, y la cancelación o un EOF terminan sin efectos.

## Validador Conventional Commits

`ai-dev git commit validate` es independiente de Git: valida tipo, ámbito, `!`, descripción, cuerpo, footers y `BREAKING CHANGE` con un límite de tamaño. Es el mismo validador que usa el commit inicial.

```sh
ai-dev git commit validate --message "feat(git): add initial commit"
```

## Ejemplo no interactivo de principio a fin

```sh
ai-dev init inspect --project-dir ./mi-proyecto

ai-dev init plan --project-dir ./mi-proyecto --strategy trunk-based \
  --initialize-repository --trunk-branch trunk \
  --initial-commit --initial-commit-message-file ../msg.txt --include README.md \
  --author-name Ada --author-email ada@example.org \
  --committer-name Ada --committer-email ada@example.org \
  --author-date 2026-11-18T10:00:00Z --committer-date 2026-11-18T10:00:00Z \
  --output ../plan.json --format json

ai-dev init apply --plan ../plan.json --confirm-plan sha256:<digest> \
  --authorization-id <uuid> --issue-authorization --authorized-by operator \
  --confirm-initial-commit --approve-file '<tupla del plan>'

ai-dev init reconcile --plan ../plan.json --authorization-id <uuid>
```
