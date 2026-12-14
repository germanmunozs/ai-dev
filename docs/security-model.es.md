# Modelo de seguridad

[English](security-model.md) · **Español**

```mermaid
flowchart TB
    subgraph signals["Señales automáticas: NO conceden autoridad"]
        s1["agent_succeeded"]
        s2["artefacto existente"]
        s3["recomendación SDD"]
        s4["transition_valid"]
        s5["informe de estrategia / reconcile"]
        s6["guía de workflow (007)"]
    end
    subgraph authority["Autoridad humana explícita"]
        h1["workflow approve/abandon<br/>--approver"]
        h2["digest del plan confirmado<br/>+ autorización emitida"]
    end
    h1 --> ws[("Workflow State")]
    h2 --> permit["MutationPermit<br/>(solo safety.go)"] --> repo[("Repositorio Git")]
    signals -. "✗" .-> ws
    signals -. "✗" .-> repo
```

- **Autoridad humana:** ninguna señal automática aprueba, transiciona ni muta.
- **Sin shell ni red:** Git se invoca con argv exacto, sin `sh -c`. Lleva `protocol.allow=never`, `credential.helper=`, `core.sshCommand=false`, `GIT_TERMINAL_PROMPT=0` y `GIT_CONFIG_NOSYSTEM=1`.
- **Sin secretos en la salida:** las credenciales de la configuración del usuario nunca aparecen en la salida ni en los registros duraderos. Los archivos del commit inicial se examinan en busca de secretos antes de crear el primer objeto.
- **Informes que se pueden pegar sin riesgo:** los valores suministrados en los informes de texto de 004–007 (identificador, aprobador, motivo, destino) van entre comillas dobles, con `$`, las comillas invertidas y `!` escapados (004 FR-028, enmienda 5). Pegar una línea de informe en un shell no ejecuta ni expande nada de lo que contenga.
- **Rutas literales:** se rechazan rutas no literales y enlaces simbólicos. Cada componente se abre con `O_NOFOLLOW` y se vuelve a comprobar su identidad tras la lectura.
- **Fallo cerrado:** plataformas o filesystems no soportados (tmpfs, remotos, de solo lectura) devuelven un refusal tipado y nunca un éxito parcial supuesto.
- **Vigilar solo informa (015):** `ai-dev watch` no puede escribir estado, cosa que impone un test estructural, y ninguno de sus eventos lleva el resultado de una Human Gate. Una decisión registrada se muestra tal como está registrada, y solo para el cambio que causó.
- **Aconsejar solo informa (016):** `ai-dev advise` solo lee, cosa que impone un test estructural, y no concede autoridad de Workflow ni de Human Gate. Solo `advise apply` escribe, y solo los archivos de un plan cuyo digest has confirmado, hecho para este directorio, y que las reglas integradas vuelven a planificar para el proyecto tal como está. Lo que crea se ejecuta con tus permisos.
- **Red, solo para releases (019):** el proceso de ai-dev solo llega a la red a través de `internal/update`, cosa que impone un test estructural, y solo por HTTPS hacia los hosts de releases de GitHub de `germanmunozs/ai-dev`, un origen integrado en ai-dev que ninguna variable ni opción cambia. Las peticiones no llevan credenciales, cookies, rutas, valores del entorno ni la versión, y ai-dev no envía telemetría. Las respuestas no son de confianza: tienen límites de tamaño y de tiempo, y solo un `vX.Y.Z` válido llega a la terminal. `ai-dev update` reemplaza el archivo instalado solo tras verificar el checksum, la attestation (si `gh` está instalado) y la versión del binario nuevo, con un rename atómico y nunca con `sudo`. Los programas que ai-dev ejecuta (agentes, generadores, `gh`) usan la red por su cuenta, como hasta ahora. `AI_DEV_NO_UPDATE_CHECK=1` desactiva la consulta diaria.
- **Crear no da otra autoridad (017):** `ai-dev new` solo escribe el proyecto nuevo, después de escribir su digest, y antes solo su archivo de plan. Los generadores se ejecutan con tus permisos y tu entorno, como los agentes; su salida se comprueba antes de llegar al destino, pero lo que haga un generador fuera de su carpeta de staging no se puede impedir. `internal/stack` solo lee y no ejecuta nada, cosa que imponen tests estructurales.
- **Windows nativo (020):**
  - *Sin interpretación de `cmd.exe`:* Windows ejecuta un archivo `.cmd` o `.bat` a través de `cmd.exe`, cuya interpretación ningún entrecomillado hace segura para un texto arbitrario. ai-dev nunca arranca el lanzador batch de un agente: el lanzador de npm, reconocido con exactitud, se evita arrancando `node` con el script del agente, y cualquier otro se rechaza con `unsafe_launcher`. Los generadores y las herramientas del advisor solo pueden ejecutar un archivo batch con argumentos del catálogo de ai-dev formados por caracteres a los que `cmd.exe` no da ningún significado.
  - *Estado solo del propietario:* `%LOCALAPPDATA%\ai-dev\state` y sus subdirectorios se crean con una lista de control de acceso protegida que solo da acceso a tu usuario, SYSTEM y Administradores, y uno existente que dé acceso a cualquier otro se rechaza.
  - *Reparse points:* las junctions y cualquier otro reparse point se rechazan allí donde se rechaza un enlace simbólico, y los nombres que Windows reserva o altera se rechazan donde ai-dev crea o acepta un nombre.
  - *Volúmenes:* las operaciones que guardan estado solo se aceptan en volúmenes NTFS locales de discos fijos; los volúmenes de red, extraíbles, FAT, exFAT, ReFS y Dev Drive se rechazan con `filesystem_unsupported`.
  - *Named pipe de Neovim:* `ai-dev open` solo acepta una ruta local `\\.\pipe\…` cuyo propietario y cuyo proceso servidor son tuyos, abierta con nivel de identificación para que el servidor no pueda actuar como tú.
  - *Árboles de procesos:* los agentes y generadores arrancan suspendidos dentro de un Job Object sin permiso para salir de él, así que lo que arrancan directamente queda dentro; la cancelación envía Ctrl-Break y, tras el periodo de gracia, termina todo el job, y el job de un generador también termina cuando el generador termina. Lo que un proceso haga arrancar fuera del job (por ejemplo, a través del Programador de tareas, WMI o un servidor COM) no queda cubierto.
  - *Archivos del release:* los archivos de Windows están en `SHA256SUMS` y en la attestation de procedencia firmada, como los demás; el binario no está firmado con Authenticode.
