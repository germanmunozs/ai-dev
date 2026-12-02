# 011 · Agent Detection and Role Configuration

[English](011-agent-detection-and-role-configuration.md) · **Español**

Detecta los agentes del catálogo instalados en la máquina (solo buscando su ejecutable, sin arrancarlos), deja elegir con cuáles trabaja el proyecto y qué agente usa cada rol, y lo guarda en `.ai-dev/agents.json`. Ese archivo está pensado para versionarse con el proyecto, así todo el equipo usa la misma asignación y sus cambios se revisan en pull requests; ai-dev nunca lo añade ni hace commit.

```sh
ai-dev setup show                    # agentes detectados y asignación vigente (built_in o project)
ai-dev setup                         # asistente: elegir agentes, asignar roles, confirmar con "yes"
ai-dev setup apply --agent claude-code --agent codex-cli \
  --role specification=claude-code --role planning=claude-code \
  --role implementation=codex-cli --role review=claude-code --role remediation=codex-cli
```

- Con una configuración válida, `ai-dev agent select` y `ai-dev workflow guide` usan su asignación e informan `source=project`. Sin configuración siguen igual que antes, con `source=built_in`.
- Una configuración inválida (JSON malformado, campos desconocidos, un agente fuera del catálogo, un rol sin agente, un enlace simbólico…) da `configuration_invalid` con cada motivo en `ai-dev setup show`, y nunca se vuelve en silencio a la asignación fija.
- El archivo llega con los repositorios clonados, así que se trata como entrada no confiable: tamaño máximo de 64 KiB, JSON estricto y solo identificadores del catálogo y nombres de rol. No puede nombrar ningún ejecutable, ruta ni argumento.
- Elegir agentes no restringe `ai-dev agent run`, que sigue ejecutando cualquier agente del catálogo que se nombre explícitamente.
- `.ai-dev/config.json` pertenece a la 008 (estrategia Git) y la 011 no lo lee ni lo escribe.
