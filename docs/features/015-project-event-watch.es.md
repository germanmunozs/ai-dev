# 015 · Project Event Watch

[English](015-project-event-watch.md) · **Español**

**`ai-dev watch [--format text|json] [--feature ID]… [--debounce D] [--heartbeat D] [--environment-interval D] [--once]`** observa el proyecto e informa de cada cambio en cuanto ocurre. Es de solo lectura y sigue en marcha hasta que se le detiene. Un cliente gráfico, un editor o un script lo mantiene en marcha en lugar de consultar los otros comandos cada cierto tiempo.

- **El primer evento es una foto completa** (`snapshot`): cada feature con su estado, artefactos y siguiente paso, los agentes y la asignación de roles, y los checks del entorno. Sus objetos `state`, `next`, `setup` y `environment` son exactamente lo que imprimen `workflow state`, `workflow next`, `setup show` y `doctor` con `--format json`.
- **Después, un evento por cada resultado que cambia,** tras un debounce de `--debounce` (250 ms por defecto, de 50 ms a 5 s) que empieza con el primer cambio:
  - `workflow_state_changed`, `artifacts_changed` y `next_step_changed`, para un feature;
  - `feature_added` y `feature_removed`, para un directorio de `specs/`;
  - `agents_config_changed`, cuando cambia `.ai-dev/agents.json` o la disponibilidad de un agente;
  - `environment_changed`, solo con los checks que cambiaron, evaluados de nuevo cada `--environment-interval` (60 s por defecto; `0` nunca);
  - `heartbeat`, cada `--heartbeat` (15 s por defecto).
- **Los eventos informan; nunca aprueban.** `workflow_state_changed` informa del nuevo estado con el resultado de `workflow state`, nunca con el de una Human Gate. Lleva la decisión tal como está registrada (`human_gate`) solo si apareció una entrada nueva en el historial y lleva a ese estado. Un estado cambiado a mano, con `git checkout` o con `git pull` lleva `"human_gate": null`.
- **Contrato `ai-dev.watch/v1`:** un objeto JSON por línea, con `schema_version`, `seq` (1, 2, 3… por cada evento emitido), `type`, `time` (UTC), `project` y `data`. Dentro de v1 se pueden añadir miembros y tipos de evento nuevos, y los clientes deben ignorar lo que no conozcan. El contrato completo está en [`specs/015-watch/contracts/watch.md`](../../specs/015-watch/contracts/watch.md).

  ```json
  {"schema_version":"ai-dev.watch/v1","seq":3,"type":"workflow_state_changed","time":"2026-11-26T10:02:08.120Z","project":"/Users/ana/dev/app","data":{"feature":"004-login","from":"implemented","to":"approved","outcome":"state_reported","state":{"feature_id":"004-login","state":"approved","terminal":true,"outcome":"state_reported"},"human_gate":{"decision":"approval","approver":"ana@example.com","from_state":"implemented","to_state":"approved","decided_at":"2026-11-25T14:32:07Z","reason":"Revisado"}}}
  ```

- **Recuperación:** tras `resync_required`, o al arrancar `watch` de nuevo, sustituye todo el estado que tengas por la foto completa que llega a continuación. Mientras el cliente no lee, esperan como máximo 1.000 eventos; a partir de ahí se descartan, y cuando vuelve a leer llegan `resync_required` y una foto completa nueva.
- **Detectar si está disponible:** `ai-dev watch --help` solo funciona en las versiones que incluyen la Feature 015 (`ai-dev version`). Con versiones anteriores, los clientes siguen consultando.
- **Terminación:**

  | Evento o caso | Código de salida |
  |---|---|
  | `SIGINT` o `SIGTERM`: `watch_stopped` con `signal` (espera como máximo 2 s a un cliente que no lee) | 0 |
  | `--once`: solo la foto completa, en cualquier plataforma | 0 |
  | `watch_stopped` con `project_gone` (el directorio del proyecto se borró o se movió) o `watch_unavailable` | 1 |
  | `watch_stopped` con `internal_error`; salida estándar cerrada | 2 |

- **Plataformas y límites:** kqueue en macOS e inotify en Linux, con la biblioteca estándar de Go; en otras plataformas responde `watch_unavailable`. Si se alcanza `fs.inotify.max_user_watches` o `fs.inotify.max_user_instances` en Linux, o el límite de archivos abiertos en macOS, `watch_stopped` nombra el límite y cómo ampliarlo.
- **Solo lectura:** `watch` no escribe, bloquea ni renombra nada, y el único proceso que arranca es el `git rev-parse --is-inside-work-tree` del check de `doctor`. Los eventos solo llevan metadatos (presencia, tamaño y fecha de modificación), nunca el contenido de un artefacto. En formato texto, cada nombre que viene del proyecto va entrecomillado como en los demás informes.
