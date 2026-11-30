# Configuración de Agentes

Conecta sv-memory a tu asistente de IA. El comando unificado `sv-memory setup <agente>`
configura todo en un solo paso — configuración del servidor MCP, hooks/skills/plugins,
inyección de protocolo (`AGENTS.md`) y permisos de herramientas MCP — replicando el estilo
de integración de un solo comando de Engram (`engram setup`).

## Agentes soportados

| Agente          | Comando                      | Qué se instala                                                                                   |
| :-------------- | :--------------------------- | :----------------------------------------------------------------------------------------------- |
| Claude Code     | `sv-memory setup claude-code` | Config MCP, hooks `PreToolUse` + ciclo de vida (`SessionStart`, `SessionEnd`, `PreCompact`, `SubagentStop`), protocolo en `AGENTS.md`, allow-list de las 42 herramientas |
| OpenCode        | `sv-memory setup opencode`    | Config MCP, skill `SKILL.md`, inyección de `instructions` MCP, protocolo en `AGENTS.md` |
| Cursor          | `sv-memory setup cursor`      | Config MCP `.cursor/mcp.json`, inyección de protocolo en `.cursorrules` |
| Antigravity CLI | `sv-memory setup antigravity` | Config MCP, skill nativa (`.agents/skills/sv-memory/SKILL.md`), hooks `PreToolUse` (soft/strict), protocolo en `AGENTS.md`, allow-list de las 42 herramientas |
| Codex           | `sv-memory setup codex`       | Config MCP `.codex/config.toml`, protocolo en `AGENTS.md`, `instructions` MCP nativas |
| Pi              | `sv-memory setup pi`          | Config MCP `.pi/mcp.json`, protocolo en `AGENTS.md` (Pi lee AGENTS.md nativamente) |
| Git             | `sv-memory hooks install --platform git` | Hook `.git/hooks/post-commit` para captura pasiva automática de commits |

## Inicio rápido

```bash
cd /ruta/a/tu-proyecto
sv-memory init                # inicialización interactiva (pregunta asistentes, instala hook post-commit de Git)
sv-memory init --agent antigravity # inicializa y configura un agente específico directamente
sv-memory init --agents claude-code,cursor # inicializa y configura múltiples agentes
sv-memory init --all          # inicializa y configura todos los agentes sin preguntar
sv-memory setup claude-code   # configura un agente posteriormente
sv-memory setup               # muestra el estado de instalación por asistente y Git
sv-memory hooks status        # muestra el estado de hooks PreToolUse, skills y MCP
```

`sv-memory setup` sin argumentos es de solo lectura: imprime el estado de instalación de
cada agente soportado y Git. `setup <agente>` es idempotente — repetirlo refresca la config sin
duplicar entradas. Después de instalar, **reinicia tu asistente** para que cargue la config
MCP y los hooks.

### Flags de Init

- `--agent <nombre>`: configura únicamente el asistente especificado durante init (ej. `antigravity`, `claude-code`).
- `--agents <a,b,c>`: lista separada por comas de asistentes a configurar durante init.
- `--all`: configura todos los asistentes soportados sin menú interactivo.
- `--skip-setup`: inicializa base de datos, reglas y hook de Git, omitiendo la configuración de asistentes.
- `--soft`: desactivar el modo graph-first (estricto) por defecto y usar solo-nudge (`--strict` se acepta por compatibilidad pero es redundante ya que graph-first ahora es el defecto en todas las plataformas).

## Actualizar sv-memory (post-actualización)

`sv-memory update` reemplaza el binario de forma atómica. Para refrescar skills, hooks, reglas de protocolo y otorgar permisos a nuevas herramientas MCP en tus proyectos existentes, simplemente ejecuta `sv-memory init` dentro de cada proyecto:

```bash
sv-memory update                # 1. reemplaza el binario
cd /ruta/a/tu-proyecto
sv-memory init                  # 2. auto-reconcilia skills, hooks, AGENTS.md y permisos MCP
```

Por qué el paso 2 es recomendado:
- `sv-memory init` re-escanea las herramientas actuales y **concede cualquier nueva herramienta MCP** en las listas de permisos (`~/.claude/settings.json`, `opencode.json`, `.cursor/mcp.json`, `mcp_config.json` de Antigravity).
- **Re-inyecta el protocolo** (`AGENTS.md` / `.cursorrules`) y refresca las skills (`.agents/skills/sv-memory/SKILL.md`, `SKILL.md` de OpenCode), asegurando que las instrucciones del agente coincidan con la versión actualizada.
- Es **idempotente y no destructivo** — detecta los asistentes configurados y actualiza solo lo necesario.

Luego reinicia tu asistente para que recargue la configuración MCP y las nuevas herramientas. Verifica con `sv-memory version` y `sv-memory setup` (tabla de estado de solo lectura).

## Recordar las convenciones del proyecto

sv-memory hace que las convenciones registradas sean vinculantes, no solo
buscables:

- **Guarda las convenciones como `standard`** (y fija las críticas con
  `sv_mem_pin`). El Auto-Boot Context Bundle renderiza las Pinned memories y la
  sección Standards & Conventions **con su regla** (`learned`, con fallback a
  `why`) y las marca como autoritativas, así los agentes las aplican sin que
  tengas que repetirlas. Además, `sv_mem_save` sugiere `category="standard"`
  cuando un journal parece una convención.
- **Fallback de auto-boot lazy (`autoboot_mode`).** En clientes sin hook de ciclo
  de vida (OpenCode, Codex, Cursor, Pi), si el modelo omite
  `sv_mem_session_start`, el servidor MCP igualmente antepone las convenciones
  del proyecto en la primera llamada a herramienta:
  - `conventions` (default) — un digest compacto de memorias fijadas + top
    standards con sus reglas (acotado: pinned 5, standards 3, cada una truncada a
    `bundle_why_chars`).
  - `banner` — solo el aviso de una línea (máxima economía de tokens).
  - `full` — el Auto-Boot Context Bundle completo.

  Configúralo por proyecto o global, p. ej.
  `sv-memory configure set autoboot_mode banner`.

## Detalles por agente

> **Fallback de sesión en todos los clientes:** los hooks son la vía preferida
> para iniciar sesión con el Auto-Boot Context Bundle completo, pero no son
> obligatorios. Si ningún hook inició una sesión, el servidor MCP la crea de
> forma lazy en la primera llamada a una herramienta que no sea de sesión,
> antepone un banner único `[sv-memory Auto-Boot]` y adopta esa fila cuando el
> agente llama después a `sv_mem_session_start` (persistiendo su `goal`/
> `directory` explícitos).

### Claude Code

- **Config MCP:** si el CLI `claude` está en tu PATH, ejecuta el comando impreso
  `claude mcp add sv-memory ...` para registrar el servidor en el ámbito de usuario. En caso
  contrario se escribe un `.mcp.json` local del proyecto que Claude Code detecta solo.
- **Hooks:** `sv-memory setup claude-code` instala seis scripts bajo `.claude/hooks/` y los
  registra en `.claude/settings.json`:
  - `PreToolUse` (matcher `Read|Glob|Grep`) — sugiere al agente consultar memoria/grafo antes
    de leer archivos. Con la inyección silenciosa de contexto opt-in
    (`sv-memory hooks install --platform claude-code --context-injection`), la primera `Read`
    de cada archivo inyecta además un context pack compacto grafo+memoria como
    `additionalContext`.
  - `UserPromptSubmit` — **determinista**: persiste cada prompt del usuario vía
    `sv-memory capture prompt` (captura de prompts agnóstica al modelo).
  - `SessionStart` — **determinista**: arranca la sesión sv-memory (si no hay una activa) e
    inyecta el Auto-Boot Context Bundle como `additionalContext`, de modo que cualquier
    modelo recibe el contexto previo sin llamar a `sv_mem_session_start`.
  - `SessionEnd` — **determinista**: cierra la sesión con `sv-memory session end`
    (idempotente, preserva el resumen guardado), de modo que no queden sesiones activas.
  - `PreCompact` — se dispara justo antes de la compactación y le pide al agente guardar un
    resumen de sesión primero (recuperación de contexto).
  - `SubagentStop` — recuerda persistir hallazgos duraderos de los subagentes.
- **Permisos:** las 42 herramientas sv-memory se añaden al allow-list de
  `~/.claude/settings.json` (`mcp__sv-memory__<tool>`) para que el agente las llame sin
  pedir aprobación.

### OpenCode

- **Config MCP:** se escribe en `~/.config/opencode/opencode.json` (fusionado, preservando
  servidores existentes).
- **Skill:** `SKILL.md` se instala en `.opencode/skills/sv-memory/` para que el agente cargue
  el flujo sv-memory con la herramienta `skill`. Contiene el flujo completo: ciclo de sesión,
  exploración graph-first, spec cycle, topic keys, tabla de cuándo guardar, y mantenimiento.
- **Instrucciones MCP y convenciones Turn-0 (nativas):** OpenCode (V1 y V2) inyecta
  automáticamente el campo compacto `instructions` del servidor MCP (≤ 480 caracteres) en el
  system prompt. Además, `sv-memory setup opencode` proyecta las memorias fijadas y los
  estándares principales en `.sv-memory/conventions.md` y lo registra en `opencode.json`
  (`instructions`) para cargar las convenciones en el Turno 0. No se instala ningún plugin TypeScript.
- **Protocolo:** las reglas sv-memory se inyectan en `AGENTS.md`.
- **Superficie de tools curada (`tool_profile`):** el servidor MCP define **42 herramientas en
  total** y usa por defecto `tool_profile: core` (**15 herramientas esenciales**) para reducir
  el costo de tokens del esquema por turno. Configura `tool_profile` en `standard` (34 tools)
  o `full` (42 tools), o define `SV_MEMORY_FULL_TOOLS=1` en el entorno del servidor para
  habilitar todas.

### Cursor

- **Config MCP:** se escribe `.cursor/mcp.json` en la raíz del proyecto (fusionado). Cursor
  lo lee automáticamente.
- **Protocolo:** las reglas sv-memory se inyectan en `.cursorrules`.

### Antigravity CLI (agy)

- **Config MCP:** se escribe en el `mcp_config.json` de Antigravity (fusionado).
- **Skill:** skill nativa instalada bajo `.agents/skills/sv-memory/SKILL.md` con frontmatter YAML
  para descubrimiento progresivo bajo demanda por el agente. Contiene el flujo completo
  (sesión, graph-first, spec cycle, topic keys, mantenimiento), idéntico al de OpenCode excepto
  la nota de sesión (Antigravity auto-inicia la sesión vía su hook `PreInvocation`).
- **Hooks:** `.agents/hooks.json` invocando subcomandos CLI nativos en Go:
  `sv-memory hooks agy-pretool` (PreToolUse, matcher `read_file|view_file|grep_search|list_dir`)
  y `sv-memory hooks agy-preinvocation` (PreInvocation). El hook `PreInvocation` arranca la
  sesión de forma determinista e inyecta el Auto-Boot Context Bundle (o `ConventionsDigest`
  si ya existe una sesión activa previa) mediante `systemMessage` en la primera invocación de
  una conversación, y luego inyecta un recordatorio compacto adaptativo (spec changes
  activos) en invocaciones posteriores — así cualquier modelo Gemini usa sv-memory sin un
  `sv_mem_session_start` manual. El modo soft siempre permite la lectura; `--strict`
  bloquea la primera lectura cruda de archivo de cada conversación con una decisión JSON
  `deny` + motivo graph-first. El modo estricto es fail-open: nunca bloquea el agente cuando
  sv-memory falta o `SV_MEMORY_STRICT_DISABLE=1` está definido.
- **Regla:** una regla corta always-on en `.agents/rules/sv-memory.md` (`trigger: always_on`)
  mantiene el protocolo graph-first/spec-first presente en modelos que diluyen el gran
  `AGENTS.md` inyectado.
- **Permisos:** las 42 herramientas sv-memory se añaden al allow-list de Antigravity
  (`mcp(sv-memory/<tool>)`).

### Codex

- **Config MCP:** se escribe el bloque `[mcp_servers.sv-memory]` en el `.codex/config.toml`
  del proyecto (o se crea). Codex lo lee para proyectos de confianza.
- **Instrucciones nativas:** Codex lee el campo `instructions` del servidor MCP y lo inyecta
  como guía de ámbito servidor, y el protocolo se inyecta en `AGENTS.md` — no se requiere hook.

### Pi

- **Config MCP:** se escribe `.pi/mcp.json` en la raíz del proyecto (fusionado). Pi lo lee
  para servidores de proyecto una vez que el proyecto es de confianza.
- **Protocolo:** las reglas sv-memory se inyectan en `AGENTS.md`, que Pi lee nativamente al
  arrancar (ámbito global y de proyecto).

## Sobrevivir a la compactación

El protocolo sv-memory (inyectado en `AGENTS.md` / `.cursorrules`)
indica al agente que, tras una compactación de contexto o reset:

1. llame `sv_mem_session_summary` con el contenido del resumen compactado,
2. llame `sv_mem_context` para recuperar el estado de la última sesión,
3. solo entonces continúe trabajando.

Este flujo de recuperación es lo que hace que sv-memory sobreviva a la compactación — el
bloque de protocolo en el system prompt (no un hook) garantiza que el agente recuerde
restaurar el contexto aunque se pierda la ventana de trabajo.

## Estado y desinstalación

```bash
sv-memory setup                 # estado de instalación por agente
sv-memory hooks status          # estado de hooks + inyección de contexto
sv-memory hooks uninstall       # elimina hooks/skills/plugins
sv-memory permissions revoke    # elimina el allow-list de herramientas MCP
```

Consulta [spect_ES.md](spect_ES.md) y el [README_ES](../README_ES.md) para la referencia
completa de CLI y herramientas MCP.
