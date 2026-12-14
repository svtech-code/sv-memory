# Configuración de Agentes

Conecta sv-memory a tu asistente de IA usando dos comandos claramente separados:

1. **`sv-memory configure`** *(una vez por equipo)* — registra el servidor MCP de forma global (`~/.config/opencode/opencode.json` / `.jsonc`, `mcp_config.json` de Antigravity, `claude mcp add`, `~/.codex/config.toml`, Zed) y otorga los permisos globales de herramientas MCP (`~/.claude/settings.json`, `~/.gemini/antigravity-cli/settings.json`).
2. **`sv-memory init`** *(por proyecto)* — inicializa el repositorio (registro SQLite, grafo de código, `.sv-memory/conventions.md`, `AGENTS.md`, hook de Git) y cablea los archivos locales del proyecto sin tocar configuraciones globales de `$HOME` (avisa si falta el MCP global).

## Agentes soportados

| Agente          | Comando en proyecto              | Qué se instala (global vía `configure` + proyecto vía `init`)                                    |
| :-------------- | :------------------------------- | :----------------------------------------------------------------------------------------------- |
| Claude Code     | `sv-memory init --agent claude-code` | Global: `claude mcp add` + allow-list en `~/.claude/settings.json` (`configure`). Proyecto: hooks `PreToolUse` + ciclo de vida, `AGENTS.md` (`.mcp.json` si falta el CLI `claude`). |
| OpenCode        | `sv-memory init --agent opencode`    | Global: `opencode.json` / `opencode.jsonc` MCP + `instructions` (`configure`). Proyecto: `SKILL.md`, `.sv-memory/conventions.md`, `AGENTS.md`. |
| Cursor          | `sv-memory init --agent cursor`      | Config MCP `.cursor/mcp.json`, inyección de protocolo en `.cursorrules` |
| Antigravity CLI | `sv-memory init --agent antigravity` | Global: `mcp_config.json` + allow-list (`configure`). Proyecto: skill nativa, hooks `PreToolUse` + `PreInvocation`, regla, `AGENTS.md`. |
| Codex           | `sv-memory init --agent codex`       | Global: `~/.codex/config.toml` (`configure`). Proyecto: `.codex/config.toml`, `AGENTS.md`, `instructions` MCP nativas. |
| Pi              | `sv-memory init --agent pi`          | Config MCP `.pi/mcp.json`, protocolo en `AGENTS.md` (Pi lee AGENTS.md nativamente) |
| Git             | `sv-memory hooks install --platform git` | Hook `.git/hooks/post-commit` para captura pasiva automática de commits |

## Inicio rápido

```bash
# 1. Una vez por equipo: registra el servidor MCP global + permisos
sv-memory configure

# 2. Por proyecto: inicializa el repositorio + cablea los agentes del proyecto
cd /ruta/a/tu-proyecto
sv-memory init                # inicialización interactiva (pregunta asistentes, instala hook post-commit de Git)
sv-memory init --agent antigravity # inicializa y configura un agente específico directamente
sv-memory init --agents claude-code,cursor # inicializa y configura múltiples agentes
sv-memory init --all          # inicializa y configura todos los agentes sin preguntar
sv-memory init --status       # muestra el estado de instalación por asistente y Git (solo lectura)
sv-memory hooks status        # muestra el estado de hooks PreToolUse, skills y MCP
```

`sv-memory init --status` es de solo lectura: imprime el estado de instalación de
cada agente soportado y Git. `sv-memory init` es idempotente — repetirlo refresca la config
del proyecto sin duplicar entradas ni tocar archivos globales en `$HOME`. Después de instalar,
**reinicia tu asistente** para que cargue la config MCP y los hooks.

### Flags de Init

- `--agent <nombre>`: configura únicamente el asistente especificado durante init (ej. `antigravity`, `claude-code`).
- `--agents <a,b,c>`: lista separada por comas de asistentes a configurar durante init.
- `--all`: configura todos los asistentes soportados sin menú interactivo.
- `--status`: muestra el estado de instalación por asistente y Git en este proyecto (solo lectura).
- `--skip-setup`: inicializa base de datos, reglas y hook de Git, omitiendo la configuración de asistentes.
- `--soft`: desactivar el modo graph-first (estricto) por defecto y usar solo-nudge (`--strict` se acepta por compatibilidad pero es redundante ya que graph-first ahora es el defecto en todas las plataformas).

## Actualizar sv-memory (post-actualización)

`sv-memory update` reemplaza el binario de forma atómica. Para refrescar permisos globales/MCP y actualizar skills, hooks y reglas de protocolo en tus proyectos existentes:

```bash
sv-memory update                # 1. reemplaza el binario
sv-memory configure             # 2. actualiza MCP global + permisos de nuevas herramientas
cd /ruta/a/tu-proyecto
sv-memory init                  # 3. auto-reconcilia skills, hooks, conventions.md y AGENTS.md del proyecto
```

Por qué los pasos 2 y 3 son recomendados:
- `sv-memory configure` re-escanea las herramientas actuales y **concede cualquier nueva herramienta MCP** en las listas de permisos globales (`~/.claude/settings.json`, `~/.gemini/antigravity-cli/settings.json`) de forma idempotente.
- `sv-memory init` **re-inyecta el protocolo** (`AGENTS.md` / `.cursorrules`), proyecta `.sv-memory/conventions.md` y refresca las skills (`.agents/skills/sv-memory/SKILL.md`, `SKILL.md` de OpenCode), asegurando que las instrucciones del agente coincidan con la versión actualizada.
- Ambos comandos son **idempotentes y no destructivos** — preservan la configuración existente del usuario y nunca sobrescriben archivos JSON malformados.

Luego reinicia tu asistente para que recargue la configuración MCP y las nuevas herramientas. Verifica con `sv-memory version` y `sv-memory init --status` (tabla de estado de solo lectura).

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
- **Hooks:** `sv-memory init --agent claude-code` instala seis scripts bajo `.claude/hooks/` y los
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
  system prompt. Además, `sv-memory init` proyecta las memorias fijadas y los
  estándares principales en `.sv-memory/conventions.md`, y `sv-memory configure` lo registra en
  `opencode.json` / `opencode.jsonc` (`instructions`) para cargar las convenciones en el Turno 0. No se instala ningún plugin TypeScript.
- **Protocolo:** las reglas sv-memory se inyectan en `AGENTS.md`.
- **Superficie de tools curada (`tool_profile`):** el servidor MCP define **42 herramientas en
  total** y usa por defecto `tool_profile: core` (**15 herramientas esenciales**) para reducir
  el costo de tokens del esquema por turno. Configura `tool_profile` en `standard` (34 tools)
  o `full` (42 tools), o define `SV_MEMORY_FULL_TOOLS=1` en el entorno del servidor para
  habilitar todas.
- **Modo dormido por inicialización (`require_init`, por defecto `true`):** aunque el MCP esté configurado globalmente, `sv-memory mcp` permanece en reposo (**0 tools**, cero escrituras en BD) fuera de directorios inicializados con `sv-memory init` (y nunca se activa en `$HOME`, raíces temporales o `~/.config/**`). Usa `--project <dir>` o `SV_MEMORY_PROJECT_DIR` si un cliente se lanza desde `$HOME`, o `SV_MEMORY_REQUIRE_INIT=0` para restaurar el comportamiento anterior.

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
sv-memory init --status          # estado de instalación por agente
sv-memory hooks status          # estado de hooks + inyección de contexto
sv-memory hooks uninstall       # elimina hooks/skills/plugins
sv-memory permissions revoke    # elimina el allow-list de herramientas MCP
```

Consulta [spect_ES.md](spect_ES.md) y el [README_ES](../README_ES.md) para la referencia
completa de CLI y herramientas MCP.
