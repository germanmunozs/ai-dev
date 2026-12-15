# 019 · Self-Update and New-Version Notice

[English](019-self-update.md) · **Español**

La feature 019 permite que ai-dev se reemplace por el último release, verificado igual que lo verifica [`scripts/install.sh`](../../scripts/install.sh), y te avisa mientras trabajas de que existe un release más nuevo. Es la primera vez que el propio binario de ai-dev usa la red, y solo para leer los releases públicos del proyecto en GitHub.

## Actualizar

```sh
ai-dev update --check     # solo informa: versión instalada y última
ai-dev update             # instala el último release (o: ai-dev --update)
ai-dev update --format json
```

- **Pasos, en el orden del script de instalación:** busca el último release `vX.Y.Z`, descarga el archivo de esta plataforma y `SHA256SUMS`, verifica el checksum, verifica la attestation de procedencia firmada si la CLI de GitHub (`gh`) está instalada (sin `gh`, avisa de que solo verificó el checksum), extrae solo el archivo `ai-dev`, comprueba que informa de la versión del release y lo renombra sobre el archivo instalado.
- **Qué archivo:** aquel desde el que se arrancó el ai-dev en ejecución. Si es un enlace simbólico, se reemplaza el archivo al que apunta y el enlace se conserva.
- **Nada a medias:** cualquier fallo, o Ctrl-C, `kill` o cerrar la terminal, deja el ai-dev instalado exactamente como estaba, sin archivos preparados ni descargados.
- **Rechazos, antes de cualquier descarga:** una build de desarrollo (`v0.6.1-dev+…`) o un `go build` sin más (`unknown`) no es un release; una plataforma sin archivos de release; un directorio en el que no puedes escribir. ai-dev nunca pide ni usa `sudo`: reinstala con `sh install.sh --prefix <un directorio en el que puedas escribir>`, o en Windows con `install.ps1 -Prefix` ([020](020-windows-native.es.md)).
- **Nunca más antiguo:** si la build instalada es el último release, o más nueva, no se descarga nada.
- **Códigos de salida:** 0 actualizado, al día o actualización disponible (`--check`); 1 rechazado o fallido, con un código de motivo; 2 uso incorrecto.

## Aviso de versión nueva

Tras un comando ejecutado en una terminal, cuando se conoce un release más nuevo, una línea en la salida de error:

```text
ai-dev: v0.7.0 is available (this is v0.6.0); run: ai-dev update
```

- **Como mucho una vez al día,** ai-dev consulta el último release, en paralelo con el comando. La salida y el código de salida del comando nunca dependen de ello, y termina como mucho un segundo más tarde, solo en la consulta de ese día. Una consulta fallida no dice nada y espera otro día.
- **Nunca en:** salida JSON, una tubería o una redirección, `version`, `help`, `completion` o `update`, una ejecución de CI (`CI` definida), ni en una build de desarrollo.
- **En el cockpit,** la línea inferior dice `update v0.7.0 available: ai-dev update`. Los comandos lanzados desde el cockpit no muestran el aviso.
- **Desactívalo** con `AI_DEV_NO_UPDATE_CHECK=1` (cualquier valor no vacío), por ejemplo en el archivo de inicio de tu shell.
- **Caché:** la hora de la última consulta y el último release visto, en `~/Library/Application Support/ai-dev/state/update-check.json` en macOS, o en `$XDG_STATE_HOME/ai-dev/update-check.json` (`~/.local/state/ai-dev/update-check.json`) en Linux, o en `%LOCALAPPDATA%\ai-dev\state\update-check.json` en Windows. Puedes borrarla cuando quieras.

## Qué viaja por la red

Solo peticiones HTTPS a los releases públicos de `germanmunozs/ai-dev`: adónde redirige `/releases/latest`, el archivo de tu plataforma y `SHA256SUMS`. Las redirecciones solo se siguen hacia los hosts de releases de GitHub. Las peticiones llevan `User-Agent: ai-dev` y nada más sobre ti, tu máquina o tu proyecto: ni credenciales, ni cookies, ni rutas, ni la versión. ai-dev no envía telemetría. El origen de los releases va integrado en ai-dev; ninguna variable ni opción lo cambia. `gh attestation verify`, si está instalado, usa la red con tu propia configuración de la CLI de GitHub.

## Volver a una versión anterior

`ai-dev update` nunca instala una versión más antigua. Para volver atrás, usa el script de instalación, que esta feature no cambia:

```sh
sh install.sh --version v0.6.0
```

La especificación, el plan, el contrato y las tareas están en [`specs/019-self-update/`](../../specs/019-self-update/).
