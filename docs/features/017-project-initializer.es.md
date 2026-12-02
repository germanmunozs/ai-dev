# 017 · Project Initializer

[English](017-project-initializer.md) · **Español**

**`ai-dev new [--project-dir PATH]`** crea un proyecto nuevo. Pregunta la pila paso a paso, genera el esqueleto con el generador oficial de cada ecosistema y añade un arnés desde plantillas integradas. No escribe nada hasta que escribes el digest del plan. El contrato completo está en [`specs/017-project-initializer/contracts/new.md`](../../specs/017-project-initializer/contracts/new.md).

- **El catálogo de pilas (`stack-catalog/1`, `ai-dev new options`):**

  | Lenguaje | Versiones (por defecto) | Frameworks | Herramientas de build |
  |---|---|---|---|
  | Java | 21, 25 (25) | ninguno; Spring Boot 4.2.0 | Gradle, Maven |
  | Kotlin | 21, 25 (25) | ninguno; Spring Boot 4.2.0 | Gradle |
  | Go | 1.26, 1.27 (1.27) | ninguno | go |
  | Python | 3.14, 3.15 (3.15) | ninguno; Django 6.1.3 | uv |
  | TypeScript | Node 22, 24, 26 (24) | ninguno (plantilla vanilla de Vite); React (create-vite 9.4.0) | npm |
  | JavaScript | Node 22, 24, 26 (24) | ninguno (plantilla vanilla de Vite); React (create-vite 9.4.0) | npm |

  Cada entrada registra su fuente oficial, la versión verificada y la fecha. Cada paso ofrece solo las opciones compatibles con las anteriores; una combinación que `new plan` recibe y rompe una regla se rechaza con el nombre de la regla (por ejemplo `kotlin-gradle-only`). Los generadores son `spring init`, `gradle init`, el arquetipo quickstart de Maven, `go mod init`, `uv init` con `django-admin startproject` mediante `uvx`, `create-vite` mediante `npm exec` y `specify` para Spec Kit. ai-dev nunca los instala: si falta uno, lo nombra con su página de instalación. FastAPI no se ofrece porque no tiene generador de proyectos.
- **El arnés, elegido por proyecto:**
  - `tests-lint-format`: un framework de tests, un linter, un formateador y un test de ejemplo por pila (Vitest, oxlint y Prettier; pytest y ruff; JUnit con Checkstyle, google-java-format o ktlint mediante un init script de Gradle o goals fijados de Maven; las herramientas propias de Go). Las entradas del manifiesto se fijan con el comando del propio ecosistema (`npm pkg set`, `uv add --dev --frozen`), que el plan muestra. No se edita ningún archivo de build.
  - `ci-commands`: un `Makefile` con `build`, `test`, `lint` y `format`, y un workflow de GitHub Actions que ejecuta build, test y lint con la versión elegida. Sus acciones van fijadas por el SHA completo del commit. `make lint` solo ejecuta un linter; `make format` aplica el formateador, y CI nunca comprueba el formato, porque el código generado no sigue el estilo de todos los formateadores.
  - `agent-harness`: para cada agente elegido, los archivos que dan las reglas y plantillas de 016 para la pila (archivo de instrucciones, guarda de los archivos de autoridad, hook de formato, skill de tests, subagente revisor).
  - `speckit-constitution`: Spec Kit inicializado para los agentes elegidos, y una constitución base que pasa `ai-dev doctor` y pide revisión cruzada entre agentes ("cross-agent review").
- **Plan y apply:** `ai-dev new plan … --output FILE` escribe un plan canónico fuera del destino y fuera de su work tree de Git, con las reglas de ubicación de 008. Contiene cada línea de comandos con sus avisos y cada archivo del arnés con su contenido. `ai-dev new apply --plan FILE --confirm-plan sha256:DIGEST` comprueba el digest, vuelve a planificar las elecciones con el catálogo integrado (`plan_not_reproduced` si no coincide) y ejecuta los generadores en una carpeta oculta `.ai-dev-new-*` junto al destino, con tu entorno más unas variables fijas que desactivan el color y las preguntas. Después verifica su salida (sin `.git`, sin enlaces ni archivos especiales, con límites de tamaño) y añade el arnés. Un archivo del arnés nunca sustituye a uno generado (`harness_collision`). El resultado llega al destino con un único rename; con cualquier otro resultado no llega nada y la carpeta de staging se borra. Cada paso de un generador corre en su propio grupo de procesos: SIGINT, SIGTERM y SIGHUP interrumpen el grupo entero (`cancelled`), y lo que un paso deje en marcha se mata al terminar, así que nada escribe después de la verificación. Con `--project-dir .` el rename sustituye el directorio en el que está tu shell: después ejecuta `cd .`. Spec Kit se ejecuta en su propia carpeta de staging, que solo contiene la constitución base, así que su `--force` solo se salta su confirmación de carpeta no vacía; su salida se mueve después sin mezclar nada. El destino tiene que estar ausente o vacío, y apply solo funciona en macOS y Linux.

  | Resultado | Código de salida |
  |---|---|
  | `report_produced`, `plan_written`, `created` | 0 |
  | `incompatible`, `generator_missing`, `target_not_empty`, `target_parent_missing`; `digest_mismatch`, `plan_modified`, `plan_invalid`, `plan_not_reproduced`, `generator_failed`, `generator_timeout`, `unsafe_output`, `output_too_large`, `harness_collision`, `platform_unsupported` | 1 |
  | error de uso; sin terminal; `output_exists`, `unsafe_output_path`, `output_failed`; `cancelled`, `internal_failure` | 2 |

- **Avisos del plan:** cada paso dice si usa la red, si descarga y ejecuta código de terceros, o si acepta una pregunta automáticamente. Solo hay dos aceptaciones: la pregunta de descarga de npm para `create-vite@9.4.0`, fijado, y la confirmación de carpeta no vacía de Spec Kit en su propia carpeta. Los generadores que son tu versión instalada (`spring`, `gradle`, `go`, `uv`, `specify`) llevan `generator_unpinned`. El plan también avisa si la versión elegida del lenguaje no parece instalada; ese aviso queda fuera del digest.
- **Con el proyecto creado:** el asistente ofrece `ai-dev init` y `ai-dev setup` en el proyecto nuevo. Cada uno se ejecuta solo si respondes que sí, como si lo escribieras allí, con sus propias confirmaciones. `ai-dev new` no crea por sí mismo ningún repositorio Git, no escribe configuración de agentes y no registra estado de Workflow.
