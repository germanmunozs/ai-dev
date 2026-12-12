# Política de seguridad

[English](SECURITY.md) · **Español**

## Versiones soportadas

Solo se corrigen vulnerabilidades en el último release publicado (hoy la serie 0.7.x) y en la rama `dev`, que es la línea de desarrollo activa. Mientras la versión mayor sea 0, una corrección llega en un release nuevo y no se publica en versiones anteriores.

Plataformas soportadas: macOS y Linux, y desde v0.8.0 Windows nativo (10 22H2 o posterior, 11, Server 2022 o posterior, en NTFS local), amd64 y arm64 ([020](docs/features/020-windows-native.es.md)).

## Cómo reportar una vulnerabilidad

**No abras un issue público ni un pull request para reportar una vulnerabilidad.**

Repórtala de forma privada con el formulario **Report a vulnerability** de la pestaña [Security](https://github.com/germanmunozs/ai-dev/security) del repositorio (GitHub private vulnerability reporting).

Incluye, si puedes:
- la versión afectada (`ai-dev version --format json`), el sistema operativo y el filesystem;
- los pasos mínimos para reproducirla;
- el impacto que observaste o que esperas.

No incluyas credenciales, tokens ni datos personales reales en el reporte.

El responsable confirmará la recepción y coordinará contigo la corrección y la fecha de divulgación. Es un proyecto mantenido por una persona, así que no hay plazos de respuesta garantizados.

## Alcance

Interesan especialmente los fallos de las garantías descritas en el [modelo de seguridad](docs/security-model.es.md#modelo-de-seguridad):
- una señal automática que conceda autoridad, apruebe o mute sin una aprobación humana explícita;
- una mutación de Git sin el plan confirmado y su autorización emitida (`MutationPermit`);
- la ejecución de hooks, de un shell o de acceso a la red desde las invocaciones de Git;
- credenciales o secretos que aparezcan en la salida o en los registros duraderos;
- rutas que sigan enlaces simbólicos, o escrituras fuera del proyecto o del almacén de estado;
- informes de texto que, pegados en un shell, ejecuten o expandan algo;
- un éxito parcial reportado como éxito, en lugar de un refusal tipado;
- en el cockpit (`ai-dev tui`), una secuencia de escape, OSC o control bidireccional que llegue a la terminal sin escapar, o una acción que se ejecute sin la revisión y la confirmación explícita;
- en Neovim (`ai-dev open` y el plugin de `nvim/`), un nombre de archivo, selección o instrucción que Ex o un shell expandan, que se lea como opción o que se divida; un `$NVIM` que no sea un socket del usuario y aun así se use; texto que llegue a la pantalla sin escapar; o una ejecución de agente o una decisión sin la vista previa y la confirmación explícita;
- en `ai-dev advise`, una escritura fuera de `advise apply`, o un proceso distinto de sus lecturas de Git y del agente de `--ask`; la URL de un remoto o una credencial en cualquier salida o plan; una plantilla que copie texto del proyecto, relaje los permisos de un agente o descargue un paquete sin fijar versión; o un `advise apply` que escriba sin el digest confirmado, fuera del proyecto, dentro de `.git`, a través de un enlace simbólico o en un destino que cambió desde el plan;
- en `ai-dev new`, una escritura antes de escribir el digest del plan que no sea el archivo del plan, o en el destino que no sea el rename final; un `.git`, un enlace o un archivo especial generado que llegue al destino; un archivo del arnés que sustituya a uno generado o se mezcle con él; un metadato leído como opción o interpretado por una shell; una aceptación automática distinta de las dos que muestra el plan; o un repositorio Git, una configuración de agentes o un registro de Workflow creados por `ai-dev new`;
- en `ai-dev update` y el aviso de versión nueva, una petición a un host distinto de los de releases de GitHub o por HTTP sin cifrar; una petición que lleve una credencial, una cookie, una ruta o un valor del entorno; un origen de releases cambiado por el entorno; un archivo instalado reemplazado antes de verificar el checksum, la attestation (si `gh` está instalado) y la versión, o que quede a medias; texto de una respuesta que llegue a la terminal sin escapar; o un comando cuya salida o código de salida cambie por el aviso;
- en Windows, una instrucción o un valor que llegue a la interpretación de `cmd.exe`; un directorio de estado personal que otro usuario pueda abrir, o uno que se acepte aunque dé acceso a otro usuario; una junction u otro reparse point que se siga donde se rechaza un enlace simbólico; un pipe de `$NVIM` que no sea del usuario y aun así se use; o un proceso arrancado por un comando interrumpido que siga ejecutándose;
- una vulnerabilidad en una dependencia de terceros (Bubble Tea, Lip Gloss y sus módulos) que sea alcanzable desde ai-dev.

Quedan fuera de alcance las [limitaciones conocidas](docs/known-limitations.es.md#limitaciones-conocidas) y los riesgos residuales aceptados que documentan las especificaciones (por ejemplo REC-06, REC-07 y DUR-01 en [`specs/008-git-management`](specs/008-git-management/)).

**Modelo de confianza de `$NVIM` (Feature 014).** `ai-dev open` confía en `$NVIM` solo hasta donde llegan estas comprobaciones: una ruta absoluta cuyo `Lstat` indica un socket del usuario actual, y un par que responde a la API de Neovim con la versión 0.11.7 o posterior. Un proceso que puede cambiar `$NVIM` ya se ejecuta como el usuario. No se comprueban las credenciales del par tras conectar, porque la biblioteca estándar no tiene una llamada portable para ello en macOS; sustituir el socket entre la comprobación y la conexión requiere permiso de escritura en el propio directorio de sockets del usuario ([R-03](specs/014-neovim-integration/research.md)). El archivo se abre con un fragmento Lua constante que recibe la ruta como argumento y llama a `nvim_cmd` sin expansión de nombres de archivo, así que `%`, `#` y las comillas invertidas de un nombre nunca se expanden ni se ejecutan ([R-02](specs/014-neovim-integration/research.md)). En Windows, `$NVIM` debe ser una ruta local `\\.\pipe\…`; el pipe se abre con nivel de identificación, y tanto su propietario como el proceso que lo sirve deben ser el usuario actual ([R-16](specs/020-windows-native/research.md)).

**Extensiones de agentes (Feature 016).** Las plantillas de `ai-dev advise` son tablas cerradas: sus parámetros salen de conjuntos fijos, nunca de texto del proyecto. `advise apply` solo escribe los archivos de un plan cuyo digest ha confirmado el desarrollador, hecho para el directorio donde se ejecuta, y solo los destinos que las reglas integradas vuelven a planificar para el proyecto tal como está; escribe dentro de un `os.Root` del proyecto y no añade nada al índice. Un proceso que se ejecute a la vez en el proyecto y cambie un directorio por un enlace entre la última comprobación de apply y su escritura es un riesgo residual aceptado ([R-09](specs/016-agent-extension-advisor/research.md)): ese proceso ya puede escribir en cualquier parte del proyecto. Un hook o una entrada MCP que crea se ejecuta con los permisos del desarrollador cada vez que el agente lo activa, y el hook de los archivos de autoridad solo protege las herramientas de edición del agente, no sus comandos de shell. Lo que haga un agente con `--ask` queda fuera del control de ai-dev.

**Generadores de proyectos (Feature 017).** `ai-dev new` ejecuta el generador oficial de cada ecosistema, que instalas tú, con tus permisos y tu entorno más unas variables fijas que desactivan el color y las preguntas, igual que se ejecutan los agentes (002). Su salida no es de confianza: antes de que nada llegue al destino, ai-dev rechaza un directorio `.git`, un enlace simbólico, un archivo especial o una salida que supere sus límites de tamaño, y un archivo del arnés que choque con uno generado. Lo que haga un generador fuera de su carpeta de staging no se puede impedir sin un sandbox; lee las líneas de comandos del plan antes de escribir su digest. Los generadores que se descargan al ejecutarse van fijados (`create-vite@9.4.0`, Django mediante `uvx`, el plugin de arquetipos de Maven), y solo se aceptan automáticamente dos preguntas, ambas mostradas en el plan: la de descarga de npm para create-vite, fijado, y la confirmación de carpeta no vacía de Spec Kit en una carpeta de staging que solo contiene la constitución base ([R-03](specs/017-project-initializer/research.md)).

## Dependencias de terceros

Las dependencias se fijan por versión y checksum en `go.mod` y `go.sum`. Se elige la versión más reciente con al menos 14 días de publicada, y govulncheck se ejecuta en cada CI. La política completa está en el [README](docs/development.es.md#dependencias-de-terceros).
