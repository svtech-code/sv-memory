# 📖 Guía de Inicio Rápido: Instalación y Flujo Inicial de sv-memory

> **Idioma:** [English](getting_started_guide.md) | **Español**

**sv-memory** es un sistema de memoria arquitectónica persistente y grafo de dependencias de código diseñado para eliminar la amnesia de contexto en agentes de IA (Cursor, Claude Code, Antigravity CLI, OpenCode, Codex, Pi, etc.).

Esta guía explica paso a paso cómo instalar **sv-memory**, configurarlo en tu sistema y comenzar a usarlo en tus proyectos de desarrollo.

---

## 🎯 ¿Por qué usar sv-memory?

Cuando trabajas con asistentes de IA en repositorios medianos o grandes, suceden tres problemas recurrentes:

1. **Amnesia de Sesión:** La IA olvida las decisiones arquitectónicas tomadas en sesiones anteriores.
2. **Desperdicio de Tokens:** La IA necesita leer decenas de archivos fuente una y otra vez para entender la estructura del código.
3. **Falta de Continuidad:** Las decisiones técnicas quedan atrapadas en chats individuales en lugar de compartirse con el equipo.

**sv-memory** resuelve esto combinando **memorias persistentes indexadas con SQLite FTS5 BM25** y un **grafo de dependencias estructural de código** expuesto a través de 42 herramientas MCP (_Model Context Protocol_) (con `tool_profile: core` por defecto de 15 herramientas esenciales para economía de tokens).

---

## 🚀 Flujo de Inicio en 3 Pasos

```mermaid
flowchart TD
    P1[Paso 1: Instalación del Binario Global] --> P2[Paso 2: Configuración Global con 'sv-memory configure']
    P2 --> P3[Paso 3: Inicialización Todo-en-Uno con 'sv-memory init']
    P3 --> P4[Paso 4: Reiniciar Agente y Programar]
    P4 --> D[Flujo de Trabajo Diario Autónomo con IA & TUI]
```

---

### Paso 1: Instalación del Binario Global (Global Setup)

El ejecutable de `sv-memory` es un binario único en Go, completamente autocontenido y sin dependencias externas (usa SQLite integrado en puro Go).

#### Instalación con binario precompilado (recomendada)

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/svtech-code/sv-memory/main/install.sh | bash

# Windows (PowerShell)
iwr -useb https://raw.githubusercontent.com/svtech-code/sv-memory/main/install.ps1 | iex
```

#### Compilación desde código fuente

```bash
# 1. Clonar el repositorio
git clone https://github.com/svtech-code/sv-memory.git
cd sv-memory

# 2. Compilar el binario ejecutable
go build -o sv-memory ./cmd/sv-memory

# 3. Mover el binario a una ruta global del PATH (sin sudo)
mkdir -p ~/.local/bin
mv sv-memory ~/.local/bin/

# 4. Verificar la instalación
sv-memory --help
```

> **Nota (macOS Apple Silicon):** Usa siempre `mv` en lugar de `cp` para instalar el binario. Sobrescribir un binario existente in-place provoca un SIGKILL del kernel de macOS con "Code Signature Invalid" ([golang/go#63997](https://github.com/golang/go/issues/63997)).

> **¿Por qué este paso?**
> Al ubicar el ejecutable en `~/.local/bin/` (una ruta estándar del PATH de usuario), cualquier herramienta de terminal o editor de código en tu sistema podrá invocar `sv-memory mcp` o ejecutar comandos de diagnóstico sin importar en qué directorio te encuentres. El instalador automático (`install.sh` / `install.ps1`) hace este paso por ti sin requerir `sudo`.

#### Actualizar sv-memory

```bash
sv-memory update
```

El comando busca la última release publicada en GitHub, la compara con tu versión actual
(`sv-memory version`), y si hay una más nueva:

1. Te muestra ambas versiones y **pide confirmación** antes de hacer nada.
2. Descarga el binario correcto para tu sistema operativo y arquitectura.
3. **Verifica su checksum SHA-256** contra el publicado en la release.
4. Reemplaza el binario de forma atómica.
5. Tras actualizar, ejecuta `sv-memory init` dentro de tus proyectos existentes para refrescar automáticamente skills, hooks y permisos de nuevas herramientas MCP.

---

### Paso 2: Configuración Global de Editores y CLIs (`sv-memory configure`)

Para que tu editor o asistente de terminal (Cursor, Claude Code, Antigravity CLI, OpenCode, Codex, Pi, etc.) reconozca el servidor MCP de `sv-memory` a nivel global, ejecuta el asistente interactivo una sola vez:

```bash
sv-memory configure
```

#### ¿Qué hace este comando?

El asistente te guiará a través de fases interactivas en la terminal:

1. **Fase 1 (Editores GUI):** Registra automáticamente el servidor MCP en archivos de configuración de usuario para **Cursor**, **VS Code** o **Zed**.
2. **Fase 2 (Asistentes de Terminal):** Configura clientes CLI como **Claude Code**, **Antigravity CLI (agy)** u **OpenCode**.
3. **Fase 3 (Confirmación y aplicación):** Muestra el resumen de herramientas seleccionadas y aplica las configuraciones.
4. **Fase 4 (Permisos MCP):** Autoriza las **42 herramientas MCP de sv-memory** en las plataformas con allow-list estática.

---

### Paso 3: Inicialización Todo-en-Uno dentro de tu Proyecto (`sv-memory init`)

Navega a la raíz de cualquier repositorio o proyecto de código en el que vayas a trabajar con IA y ejecuta:

```bash
cd /ruta/a/tu-proyecto
sv-memory init
```

#### ¿Qué sucede automáticamente al ejecutar `sv-memory init`?

`sv-memory init` realiza la configuración completa del proyecto en un solo paso:

1. **Base de Datos SQLite y Registro:** Inicializa el almacenamiento local (`~/.config/sv-memory/storage.db`).
2. **Inyección de Reglas de Protocolo (`AGENTS.md` / `.cursorrules`):** Inyecta las instrucciones operativas para que cualquier agente de IA sepa consultar el grafo y guardar decisiones.
3. **Integración Automática de Asistentes (Skills y Hooks):**
   - **Antigravity CLI:** Instala `.agents/skills/sv-memory/SKILL.md` (skill nativa on-demand) y `.agents/hooks/`.
   - **OpenCode:** Instala `.opencode/skills/sv-memory/SKILL.md` (las `instructions` MCP se inyectan de forma nativa).
   - **Claude Code:** Instala `.claude/hooks/` (`SessionStart`, `SessionEnd`, `PreCompact`, `PreToolUse`).
   - **Cursor:** Escribe `.cursor/mcp.json`.
   - **Codex:** Escribe `.codex/config.toml` (lee las `instructions` MCP y `AGENTS.md` nativamente).
   - **Pi:** Escribe `.pi/mcp.json` (lee `AGENTS.md` nativamente).
4. **Permisos MCP Automáticos:** Concede permisos para las 42 herramientas MCP sin necesidad de confirmaciones manuales repetitivas.
5. **Sincronización Git:** Importa memorias compartidas desde `.sv-memory/memories.json` si existe.
6. **Grafo de Dependencias:** Escanea el árbol de código y construye el grafo estructural (imports, nodos god, comunidades Leiden). Un observador de archivos en segundo plano (fsnotify, habilitado por defecto con `graph_watcher_enabled`) mantiene el grafo sincronizado al detectar cambios en el código fuente, con rebote configurable (`graph_watch_debounce_ms`).

> **Re-ejecución en proyectos existentes:** `sv-memory init` es totalmente idempotente. Ejecutarlo en un proyecto existente reconcilia y actualiza todos los skills activos, hooks y nuevos permisos MCP sin alterar configuraciones previas.

> **Flags opcionales:**
> - El modo graph-first (estricto) ahora es el **valor por defecto** en todas las plataformas. El flag `--strict` se acepta por compatibilidad pero es redundante. Usa `--soft` para desactivarlo y usar modo solo-nudge.
> - `sv-memory init --agent antigravity`: inicializa o reconcilia un asistente específico.
> - `sv-memory init --skip-setup`: inicializa solo BD y grafo sin tocar integraciones de agentes.

Ejecuta este paso **dentro de la raíz de tu proyecto** (los hooks se instalan en `.agents/` del proyecto, no de forma global):

```bash
cd /ruta/a/tu-proyecto
sv-memory hooks install --platform antigravity
```

#### ¿Qué hace este comando?

Configura `.agents/hooks.json` invocando los subcomandos nativos en Go `sv-memory hooks agy-pretool` (PreToolUse) y `sv-memory hooks agy-preinvocation` (PreInvocation). El hook PreToolUse intercepta las lecturas de archivos (`read_file`, `view_file`, `grep_search`, `list_dir`) para que el agente consulte la memoria del proyecto antes de leer código a ciegas; el hook PreInvocation arranca la sesión de forma determinista e inyecta el Auto-Boot Context Bundle (o `ConventionsDigest` si ya hay una sesión activa) vía `systemMessage` en la primera invocación, o un recordatorio adaptativo en invocaciones posteriores, de modo que los modelos Gemini usan sv-memory sin un `sv_mem_session_start` manual. Además se escribe una regla always-on corta en `.agents/rules/sv-memory.md` que mantiene el protocolo graph-first/spec-first presente incluso cuando el modelo diluye el `AGENTS.md`.

Existen dos modos:

| Modo                   | Comando                                                   | Comportamiento                                                                                                                          |
| :--------------------- | :-------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------- |
| **Soft** (por defecto) | `sv-memory hooks install --platform antigravity`          | No bloquea nada. El "nudge" real lo hace el `AGENTS.md` inyectado en el Paso 3, que obliga al agente a consultar memoria.               |
| **Strict**             | `sv-memory hooks install --platform antigravity --strict` | Bloquea la **primera** lectura de archivo de cada conversación (Antigravity devuelve una decisión JSON `deny` con el motivo), forzando al agente a ejecutar `sv_mem_search`/`sv_graph_query` antes de leer. El recordatorio de spec antes de modificar código lo aporta el hook `PreInvocation`. |

> Puedes cambiar de modo re-ejecutando el comando con o sin `--strict`.

> **Degradación y fail-open:** los scripts de hook nunca llaman al servidor sv-memory solo inspeccionan archivos locales y variables de entorno. Si sv-memory no está inicializado (sin `.sv-memory/`), el binario no está en el PATH, o está `SV_MEMORY_STRICT_DISABLE=1`, el modo strict **permite** la lectura en lugar de bloquearla, de modo que un sv-memory ausente o mal configurado nunca deje al agente atascado. Ten en cuenta que el _bloqueo_ strict solo está implementado en Antigravity CLI; en Claude Code el modo strict es solo nudge (nunca bloquea).

> **Inyección silenciosa de contexto (opt-in, default off):** los hooks de Claude Code pueden auto-inyectar un context pack compacto grafo+memorias (salida de `sv-memory context <file>`) como `additionalContext` en la primera `Read` de cada archivo. Actívala con `sv-memory hooks install --platform claude-code --context-injection`, que crea el marcador `.sv-memory/context-injection-enabled`. La salida se cachea por archivo para la sesión y está acotada en tiempo (2s); el hook siempre sale con `exit 0`, de modo que un binario o `.sv-memory` ausente nunca rompe una llamada. Desactívala con `sv-memory hooks uninstall --context-injection`. Codex y OpenCode no soportan inyección por `additionalContext` y mantienen el mecanismo de nudge/skill (además de `.sv-memory/conventions.md` en OpenCode); Antigravity usa su hook `PreInvocation` nativo en Go (`injectSteps`/`systemMessage`) para auto-iniciar la sesión e inyectar contexto/convenciones.

> **Por proyecto:** Repite este comando en cada repositorio donde trabajes con IA. Las plataformas soportadas son `claude-code`, `codex`, `antigravity` y `opencode` (omite `--platform` para instalarlo en todas).

#### Modelo de dos comandos: `configure` (global) + `init` (proyecto)

1. **Una vez por equipo:** ejecuta `sv-memory configure` para registrar los servidores MCP globales (`~/.config/opencode/opencode.json` / `.jsonc`, `mcp_config.json` de Antigravity, `claude mcp add`, `~/.codex/config.toml`, Zed) y otorgar permisos globales de herramientas.
2. **Por proyecto:** ejecuta `sv-memory init` dentro de tu repositorio para inicializar el grafo, proyectar `.sv-memory/conventions.md`, inyectar `AGENTS.md` y cablear los archivos locales del proyecto (sin modificar archivos globales en `$HOME`):

```bash
cd /ruta/a/tu-proyecto
sv-memory init --agent claude-code   # Claude Code (hooks + AGENTS.md; .mcp.json si falta el CLI claude)
sv-memory init --agent opencode      # OpenCode (SKILL.md + conventions.md + AGENTS.md)
sv-memory init --agent cursor        # Cursor (.cursor/mcp.json + .cursorrules)
sv-memory init --agent antigravity   # Antigravity CLI (.agents/ hooks, skill, rule + AGENTS.md)
sv-memory init --agent codex         # Codex (.codex/config.toml + AGENTS.md)
sv-memory init --agent pi            # Pi (.pi/mcp.json + AGENTS.md)
sv-memory init --all                 # todos los agentes
sv-memory init --status              # estado por agente (solo lectura)
```

Para Claude Code, `init --agent claude-code` instala además los hooks de ciclo de vida
(`SessionStart`, `SessionEnd`, `PreCompact`, `SubagentStop`) para que el agente recuerde
iniciar/cerrar sesiones, guardar un resumen justo antes de la compactación y persistir
hallazgos de subagentes. Consulta [AGENT-SETUP_ES.md](AGENT-SETUP_ES.md) para la guía
completa por agente.

#### Migración de memorias entre equipos

Todo el estado global vive en **`~/.config/sv-memory/`** (`storage.db` y `config.yaml`):
1. Cierra procesos `sv-memory mcp` activos antes de copiar (o copia `storage.db`, `storage.db-wal` y `storage.db-shm` juntos, o usa `sv-memory export` / `sv-memory import`).
2. Ejecuta `sv-memory configure` una vez en el equipo nuevo para registrar los MCP globales y permisos.
3. Si la ruta del repositorio cambió en el nuevo equipo, ejecuta `sv-memory projects list` (muestra el `ID` de cada proyecto) y fusiona las memorias antiguas hacia la nueva ruta con `sv-memory projects consolidate <id-viejo> <id-nuevo>`.

---

### Paso 5: Reinicio del Agente y Verificación

Cierra y vuelve a abrir tu asistente de IA para que cargue el MCP, los permisos y los hooks recién configurados. Luego verifica el estado:

```bash
cd /ruta/a/tu-proyecto
sv-memory permissions status --platform antigravity   # Granted: 42 / 42
sv-memory hooks status                                # antigravity: ✅ installed
sv-memory diagnose                                    # 17 pass, 0 failures
```

---

### Paso 6: Flujo de Trabajo Diario (Agentes de IA y Uso Humano)

Una vez completados los pasos anteriores, ya estás listo para trabajar.

#### 🤖 1. Autonomía del Agente de IA (Transparente para ti)

Al abrir tu editor (Cursor, Claude Code, Codex, Pi, etc.) y enviar cualquier mensaje o tarea a la IA:

- **Arranque de Sesión (Auto-Boot Context Bundle):** El agente ejecuta de forma transparente `sv_mem_session_start`, recibiendo de inmediato las metas de la sesión anterior, los 3 principales hubs de código y los últimos postmortems / Q&A. Si un cliente omite esa llamada, el servidor MCP inicia la sesión de forma lazy en la primera llamada a una herramienta (banner único `[sv-memory Auto-Boot]`) y la adopta cuando `sv_mem_session_start` se ejecuta después.
- **Búsqueda Inteligente (FTS5 BM25 + Path Scoping + Graph Boost):** Cuando le haces una pregunta sobre un módulo o bug, la IA llama a `sv_mem_search` con filtrado por ruta para encontrar decisiones pasadas sin gastar miles de tokens. Con `graph_boost` (default activado), una búsqueda de módulo se expande a toda la comunidad del grafo en una sola llamada, anotando las filas de comunidad con un marcador `[graph]`.
- **Consulta de Grafo (<1ms):** Si la IA necesita saber qué archivos importan a un módulo antes de refactorizar, consulta `sv_graph_query`, recibiendo una respuesta instantánea gracias al caché LRU en RAM. Un observador de archivos en segundo plano (fsnotify, habilitado por defecto) sincroniza automáticamente el grafo al cambiar archivos fuente, manteniendo los datos de dependencia siempre frescos sin llamadas manuales a `sv_graph_sync`.
- **Context Pack (Grafo + Memoria en una llamada):** Antes de tocar un archivo, la IA llama a `sv_graph_explore` (o al CLI `sv-memory context <path>`) para obtener el rol estructural del nodo (fan-in/fan-out, comunidad) más las decisiones, estándares y bugfixes vinculados a esa ruta — una llamada acotada en lugar de varias búsquedas, con cada `why` truncado. En modo estricto, el hook de Claude Code nudgea al agente en el primer Write/Edit para capturar conocimiento antes de modificar código; en Antigravity ese recordatorio lo aporta el hook `PreInvocation`.
- **Inyección Silenciosa de Contexto (opt-in):** Con hooks de Claude Code + `--context-injection`, la primera `Read` de cada archivo inyecta automáticamente su context pack como `additionalContext` — contexto relevante en el momento exacto, sin round-trip de búsqueda.
- **Guardado Automático:** Al resolver un problema o definir un estándar, la IA ejecuta `sv_mem_save` registrando el aprendizaje en SQLite. Con el sync con Git activado (opt-in), también escribe `.sv-memory/chunks/` para tu control de versiones en Git.
- **Ledger de Tokens:** `sv_mem_stats` reporta los tokens estimados inyectados en la sesión desde `sv_mem_session_start` junto con el presupuesto `max_response_tokens`, para que el agente sepa cuándo compactar.

#### 📋 2. Decisiones Spec-Driven (Gobernanza)

Para cualquier cosa que vaya más allá de un arreglo trivial, el agente ejecuta el ciclo nativo **propose → validate → commit** antes de escribir código, llevando opcionalmente delta requirements estilo OpenSpec:

- **Consultar:** `sv_graph_explore(path="<file|pkg>", include_changes="true")` devuelve el rol del nodo, decisiones/estándares vinculados, cambios activos y las **capabilities implementadas en esa ruta** (resumen acotado de requirements) en una sola llamada.
- **Proponer:** `sv_propose_spec(slug="...", title=..., what=..., where_path=..., requirements=..., tasks=..., capability_path=...)` registra el cambio, ejecuta el pre-flight (una regla pinned que solapa → **BLOCK**, un solapamiento ordinario → **WARN**, si no → **PASS**) y guarda los delta requirements apuntando a una sola capability (por defecto el slug).
- **Aplicar y Actualizar Tareas:** A medida que avanza la implementación, `sv_update_spec(change_id=..., tasks=...)` marca tareas completadas (`- [x]`) y refina el diseño técnico o requerimientos en tiempo real.
- **Validar:** `sv_validate_decision(change_id=...)` re-verifica la propuesta (PASS/WARN/BLOCK) y valida los deltas — presencia de keywords RFC 2119 y escenarios eliminados en MODIFIED contra el estado actual de la capability.
- **Commit:** `sv_commit_spec(change_id=...)` guarda la memoria `decision`/`standard` duradera, fusiona los deltas en el estado de la capability (`.sv-memory/specs/capabilities/` + nodos `spec` del grafo) y marca el cambio `applied`. Un BLOCK o un conflicto de merge rechazan el commit.
- **Mirror:** cada cambio y capability se proyecta a `.sv-memory/specs/` y `openspec/` (sincronizado con Git). Los humanos pueden editar el Markdown; `sv-memory specs import <slug>` reconcilia las ediciones de vuelta al store autoritativo. `sv-memory specs capabilities` lista el estado actual de requirements.

**Formato de delta requirements (OpenSpec):**

```markdown
## ADDED Requirements

### Requirement: Selección de tema
La aplicación SHALL permitir al usuario alternar entre temas claro y oscuro,
usando la preferencia del sistema por defecto.

#### Scenario: El usuario alterna al modo oscuro
- **WHEN** el usuario hace clic en el alternador de tema
- **THEN** la aplicación cambia a modo oscuro y persiste la elección
```

Usa `## MODIFIED Requirements` para reemplazar un bloque completo de requirement (los escenarios no listados se descartan), `## REMOVED Requirements` para deprecar uno, y `## RENAMED Requirements` (`- **FROM:**` / `- **TO:**`) para renombrar un encabezado.

#### 👤 3. Exploración e Inspección Humana en Terminal (`sv-memory tui`)

Como desarrollador, puedes inspeccionar interactivamente el estado del conocimiento y la salud de tu proyecto ejecutando:

```bash
sv-memory tui
```

Desde la interfaz TUI puedes:

- **[1] Listar memorias recientes** clasificadas por categoría (`architecture`, `bugfix`, `decision`, etc.).
- **[2] Buscar en memoria** con motor FTS5 BM25.
- **[3] Inspeccionar detalles completos** de una decisión por su ID o Topic Key.
- **[4] Diagnosticar la salud del grafo** (enlaces rotos, nodos huérfanos).
- **[5] Exportar a una Bóveda de Obsidian** (notas `.md` vinculadas).
- **[6] Exportar scripts Cypher para Neo4j / FalkorDB**.

---

## 🛠️ Comandos de Referencia Rápida

| Comando                        | Descripción                                                              | ¿Cuándo usarlo?                                               |
| :----------------------------- | :----------------------------------------------------------------------- | :------------------------------------------------------------ |
| `sv-memory configure`          | Asistente interactivo de instalación MCP (incluye Fase 4 de permisos)    | Al instalar por primera vez o agregar un nuevo editor         |
| `sv-memory init`               | Inicializa el proyecto actual y crea `AGENTS.md`                         | Al comenzar a trabajar en un nuevo repositorio                |
| `sv-memory hooks install`      | Instala hooks PreToolUse para consultar memoria antes de leer archivos   | Al configurar Claude Code, Antigravity CLI u OpenCode         |
| `sv-memory permissions grant`  | Otorga herramientas MCP en la allow-list del agente (`--all` o `--tool`) | Cuando el agente pide permiso en cada llamada MCP             |
| `sv-memory permissions status` | Muestra permisos MCP otorgados/faltantes por plataforma                  | Para auditar el estado de permisos de los agentes             |
| `sv-memory permissions revoke` | Elimina los permisos MCP de sv-memory conservando el resto               | Si quieres quitar accesos de un agente                        |
| `sv-memory tui`                | Interfaz gráfica en terminal para consultar memorias                     | Cuando quieras explorar decisiones pasadas interactivamente   |
| `sv-memory sync`               | Sincroniza SQLite con archivos Git `.sv-memory/chunks/`                  | Antes de hacer `git commit` o tras hacer `git pull`           |
| `sv-memory specs export/list/import/archive/capabilities` | Gestiona el mirror de specs y el estado de capabilities bajo `.sv-memory/specs/` | Para revisar propuestas, reconciliar ediciones humanas o listar capabilities |
| `sv-memory diagnose`           | Chequeo de salud del sistema, permisos y BD                              | Si experimentas algún problema de conexión con la IA          |
| `sv-memory graph viz`          | Genera una visualización HTML del grafo de código                        | Para auditar visualmente la arquitectura de tu software       |
| `sv-memory obsidian-export`    | Exporta memorias como notas vinculadas para Obsidian                     | Para integrar el conocimiento técnico en tu Obsidian personal |

---

## 📌 Repositorios Públicos vs Privados y Mejores Prácticas para Equipos

1. **Repositorios Públicos / Open-Source / Individuales (Por defecto — `git_sync_enabled: false`):**
   - Ejecutar `sv-memory init` (sin `--git-sync`) añade automáticamente `.sv-memory/` a `.gitignore`.
   - **Nunca commitees `.sv-memory/` en un repositorio público** — las decisiones, journals y specs quedan visibles para todo el mundo al hacer push.
   - Si `.sv-memory/` fue commiteado por accidente anteriormente, pasa a modo solo-local y deja de trackearlo en Git sin borrar tus archivos locales:
     ```bash
     sv-memory configure set git_sync_enabled false --local
     git rm -r --cached .sv-memory && git add .gitignore
     git commit -m "chore(memory): keep .sv-memory local-only"
     ```
2. **Repositorios Privados de Equipo (Opt-in — `git_sync_enabled: true`):**
   - Activa el sync con Git al inicializar (`sv-memory init --git-sync`) o en cualquier momento con:
     ```bash
     sv-memory configure set git_sync_enabled true --local
     ```
   - `sv-memory` quita automáticamente el ignore global de `.sv-memory/` en `.gitignore` (dejando ignorado solo `.sv-memory/context-injection-enabled`) para que tu equipo pueda versionar `.sv-memory/config.json`, `.sv-memory/chunks/*.json` y `.sv-memory/specs/`.
   - Commitea el conocimiento compartido junto con tu código (o en un commit dedicado):
     ```bash
     git add .sv-memory/ .gitignore
     git commit -m "chore(memory): sync architectural decisions and specs"
     ```
   - Los IDs de memoria distintos nunca entran en conflicto al hacer merge. Si dos agentes editan la _misma_ memoria, resuelve los marcadores de conflicto de `{id}.json` y vuelve a ejecutar `sv-memory sync`.
3. **Revisa los commits antes de subir:** `sv-memory` actualiza los JSON de memoria localmente, pero nunca ejecuta `git commit` o `git push` automáticamente.
4. **Ejecuta `sv_mem_compact` periódicamente:** Si notas que un tema ha acumulado muchas revisiones, la IA o tú pueden ejecutar compactación para resumir el historial en una síntesis limpia.
5. **Mantén los secretos fuera del grafo:** `.env`, claves y credenciales nunca se indexan, y el texto de las memorias se redacta al guardar/importar. Añade `SECRETS.md` y archivos similares a `.sv-memoryignore` para que tampoco se indexen.
