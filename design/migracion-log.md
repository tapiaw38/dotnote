# Registro de migración

## Auditoría de modales

**Alcance y método (2026-12-22):** inspección estática de los componentes Vue y sus estilos, contrastada con la estructura del shell Electron (`app/index.html`, `app/styles.css`, `app/workspace-ui.js`, `app/views-ui.js`). No se ejecutó una sesión visual de mocks ni se verificó el comportamiento en tamaños de ventana reales; por eso las observaciones de foco/scroll describen el código y no una prueba manual. `cd frontend && npm run test:modal` no está disponible: npm informa que no existe ese script (aunque una memoria local lo menciona). El árbol ya tenía `notes.json` sin seguimiento antes de este informe; no se incluyó.

| Modal / flujo | Componente usado | Diferencias con Electron | Inconsistencias observadas | Severidad |
|---|---|---|---|---|
| Formularios comunes (crear/editar plantilla, guardar plantilla, confirmaciones, mover, Path/importar/renombrar objetos, diálogos de contexto, outline, link, revisiones, guía, AI y agentes) | Mayormente `ModalForm.vue`, montado por `ModalHost.vue` | Electron comparte header/body/footer mediante `workspaceForm`; Vue limita formularios a 460 px (580 wide), header 46 px y body con padding 14/16; las variantes no-form mantienen tamaño distinto. | Es la base correcta, con body scrollable y footer fijo. `icon` es opcional y la mayoría omite icono, a diferencia de la cabecera con icono/título del shell Electron. `@click.self` cierra al hacer clic fuera, además de Escape y ×; hay que confirmar que sea paridad intencional. | Media |
| Nuevo/renombrar notebook | `NotebookNameModal.vue` (`#bookDialog`) | Conserva el título contextual y foco/selección del input, pero no usa el header común ni icono. | Sin botón ×; Escape cierra, clic fuera no está implementado; layout/footer y medidas son propios. El submit guarda con Enter y los botones Cancel/Save no siguen explícitamente el patrón común Cancel izquierda/primaria derecha. | Media |
| Quick Open | `QuickOpenModal.vue` (`#quickDialog`) | Electron tiene un diálogo compacto de búsqueda/resultados; Vue replica búsqueda y teclado. | No comparte header/icono/footer ni botón ×; foco inicial sí. Escape/clic fuera cierran. No se observó límite de altura/scroll explícito equivalente a un body interno; revisar resultados en ventana baja. | Media |
| Preferences (incluye Library & backups, integraciones, temas y Get started desde preferencias) | `PreferencesDialog.vue` más `Pref*` | Conserva un diálogo amplio con navegación y contenido desplazable; no es un formulario de acción única, coherente con Electron. | Cabecera solo texto + × (sin icono); Escape sí, clic fuera no. No hay foco inicial explícito. Footer Cancel/acción primaria no aplica a sus paneles persistentes; controles internos usan pies propios. | Baja |
| Selector de plantillas | `TemplatePickerModal.vue` dentro de `ModalForm` | El picker Electron es una ventana ancha con preview; Vue conserva patrón y ancho especial. | Use/Remove están dentro del preview, no en el footer común; antes de elegir plantilla el footer común queda vacío. Foco inicial en búsqueda. Scroll interno de lista/preview configurado; validar altura pequeña. | Baja |
| Propuestas y revisión de agentes | `AgentProposalsModal.vue`, `AgentReviewModal.vue`, ambos en `ModalForm` | Electron disponía de vistas de agente dentro de Preferences/flujo de revisión; Vue los presenta como modales separados. | Sin iconos; acciones de aceptar/rechazar se ubican según contenido y no necesariamente como acción primaria de footer. `AgentReview` y lista son ventanas distintas, pero mismo título visual genérico para revisión; verificar contexto/ícono dinámico. | Media |
| Confirmar borrar nota, notebook o plantilla | `ConfirmModal.vue` / `ModalForm` | Misma intención de confirmación que los prompts Electron. | Falta icono de advertencia y no todos distinguen suficientemente contexto en cabecera; revisar que acción destructiva sea la primaria y quede a la derecha, cancel a la izquierda. | Media |
| Menús/selects dentro de modal | `DnMenu.vue`, `DnActionMenu.vue`, `TagInput.vue` | `DnMenu` ya dirige su portal a un host compatible con `<dialog>`; los portales al body no participan de la capa modal nativa. | `DnActionMenu.vue` y `TagInput.vue` siguen usando `Teleport to="body"`; pueden quedar detrás del diálogo o fuera de su foco/inertness. Es una diferencia concreta frente al arreglo reciente de DnMenu (b4772fc). Los selects nativos y `DnSelect` requieren prueba dentro de cada modal. | Alta |
| Importar, mover y gestionar biblioteca/backups | `PathModal.vue`, `MoveTargetModal.vue`, `LibraryModal.vue` vía `ModalForm` | Reutilizan el esqueleto de formulario Electron; Library es una vista de herramientas más que un formulario. | Foco inicial depende de `data-autofocus` en ModalForm; revisar que cada flujo lo marque y que los selects/menús sobrevivan a la capa del diálogo. Iconos solo se transmiten donde PathModal define `copy.icon`; no hay consistencia global. | Media |
| Get started | `GuideModal.vue` vía `ModalForm`; tarjeta/sidebar es `GetStartedCard.vue` | El contenido se migró a un modal compartido para la guía. | Título/icono se pasan desde GuideModal pero comprobar en UI; body scrollable. No es modal de una sola acción y puede presentar enlaces/acciones en el cuerpo. | Baja |

**Comportamientos transversales detectados:** `ModalForm` usa `<dialog>.showModal()`, cierra con Escape, botón × y backdrop (`click.self`), e intenta foco en `[data-autofocus]`; no hay en este componente un focus trap/restauración explícita fuera de lo que provee el navegador. Los diálogos independientes Quick Open y Preferences usan `showModal()` y Escape; NotebookName usa Escape. El CSS de temas usa tokens compartidos, pero no se hizo comprobación visual en claro/oscuro. `ModalForm` aporta body con `overflow:auto` y footer fijo; diálogos independientes tienen reglas/alturas propias. Las variantes Preferences, Quick Open y NotebookName son excepciones reales al componente compartido, justificables por su función, aunque requieren documentar sus reglas para evitar divergencia.

### Arreglos propuestos, por prioridad

1. **Alta —** cambiar `DnActionMenu` y `TagInput` a un portal/host que los mantenga dentro de la capa activa del `<dialog>` (como el host de `DnMenu`); añadir prueba automatizada de apertura, selección, foco y cierre dentro de cada modal.
2. **Alta —** añadir cobertura de modal real en el frontend (el script `test:modal` no existe actualmente): todos los tipos, Escape, backdrop, ×, foco inicial/restauración, select/menú, scroll de ventana baja y tema claro/oscuro. Ejecutar con mocks aislados y capturas; no usar el perfil real.
3. **Media —** definir metadatos consistentes de título + icono por tipo en `ModalHost`/`ModalForm` (incluidos confirmaciones, contextos, propuestas, revisiones y quick/settings) y revisar títulos dinámicos para que identifiquen claramente la acción abierta.
4. **Media —** alinear `NotebookNameModal` con el esqueleto común, conservando autofocus/selección: header con ×, body/footer estables, Cancel izquierda/Save derecha y backdrop coherente; comprobar accesibilidad del submit.
5. **Media —** revisar y unificar tamaños, padding y límites de altura de Quick Open, Preferences y formularios. Hacer body/listas desplazables en pantallas bajas y comprobar que el footer no desaparezca ni haya scroll doble.
6. **Media —** acordar una política de cierre por clic fuera (uniforme o explícitamente deshabilitada para formularios destructivos/edición) y aplicarla a todos los diálogos.
7. **Baja —** decidir si TemplatePicker mantiene acciones dentro de la preview o las mueve al footer común; asegurar que el estado sin selección no muestre un pie vacío.
8. **Baja —** validar visualmente ambos temas y documentar cuáles son pickers especializados y por qué no usan el formulario genérico.

## Modales: arreglos de la auditoría (verificados con navegador)

**Prueba automática:** `cd frontend && npm run test:modal` (`frontend/scripts/check-modals.mjs`). Levanta Vite en el puerto 5198, usa `playwright-core` con el Chromium de `~/.cache/ms-playwright` (o `CHROME=`), bindings Wails simulados y datos de ejemplo (nunca el perfil real). Por cada tipo de modal y en claro/oscuro comprueba: título, ícono de cabecera, botón ×, foco inicial, selección de texto en NotebookName, pie Cancel a la izquierda / acción primaria a la derecha, acción destructiva en las confirmaciones, clic fuera (no cierra), Escape, ×, y a 900×500 que el diálogo cabe y el pie sigue visible sin scroll doble. Además prueba `DnDropdown` dentro de Preferences, mover nota e importar, y monta una sonda con `TagInput` y `DnActionMenu` dentro de un `ModalForm`. Capturas en `/tmp/dotnote-ui-shell/modals/` (`<modal>-<tema>.png`, `-low.png` para 900×500). Resultado actual: 492/492 (incluye que los datos simulados se vean como una biblioteca real, sin banner de error). `npm run test:services` comprueba que los services normalicen `null` de Go (slices nil) a listas vacías.

**Menús dentro de diálogos:** `DnActionMenu` y `TagInput` teletransportan al `<dialog>` que contiene su ancla (igual que `DnMenu`, b4772fc) y a `body` si no hay diálogo.

**Cierre:** Electron no cierra ningún diálogo por clic fuera (`<dialog>` nativo), solo con Escape, × o Cancel; Escape se bloquea mientras hay una operación en curso (`libraryBusy`, `agentApplying`). Vue ahora sigue lo mismo: `ModalForm` y Quick Open ya no cierran al hacer clic en el backdrop, y `ModalForm` tiene `locked` (usado por `PathModal` durante la importación/exportación) que bloquea Escape, × y Cancel.

**Esqueleto común:** los diálogos sin formulario también usan cabecera fija + cuerpo con scroll interno (`.modal-plain`), de modo que × y título no se pierden en ventanas bajas (antes scrolleaba el diálogo entero). El selector de plantillas ajusta su altura a la ventana.

**Cabeceras:** todos los modales de `ModalForm` llevan ícono y los títulos de Electron. Confirmaciones (borrar nota/cuaderno, quitar plantilla) usan `triangle-alert` (Lucide) en lugar de `trash-2`; plantillas `layout-template`/`square-pen`; propuestas y revisión de agentes `agent`; contextos de nota/cuaderno `file-text`/`notebook`; guía `guide-rocket`; Edit with AI `square-pen`; outline `file-text`; enlace `search`; historial `file-text` y vista previa `eye`. `NotebookNameModal` ahora usa `ModalForm` (×, cabecera con ícono, Cancel a la izquierda y Save a la derecha, Enter guarda) y conserva foco y selección del nombre.

**Excepciones deliberadas** (mismas reglas de cierre, foco y scroll, pero estructura propia):
- *Quick Open:* diálogo compacto de búsqueda con lista; en Electron tampoco tiene cabecera/pie, solo input + lista + pista de teclado. Lista con altura máxima y scroll propio.
- *Preferences:* panel amplio con navegación lateral y contenido persistente; no hay acción única de pie. Su cabecera no lleva ícono, como en Electron.
- *Selector de plantillas:* lista + vista previa; Use/Remove viven en la vista previa porque dependen de la plantilla seleccionada, y no hay pie vacío porque no usa el formulario.

## Grupo 1 — Esqueleto de escritorio

**Change:** `migrate-to-wails-go-vue` · **Rama:** `migration/wails-vue-go` · **Plataforma probada:** Linux, Wayland y X11

### Implementado

- Módulo `dotnote` con Go 1.26 y Wails v2.15.0; configuración Wails, entrada de escritorio, despacho del subcomando `mcp` y generación de bindings.
- Frontend de prueba Vue 3.5, TypeScript, Pinia, Vite, `vue-tsc` y Prettier. Incluye una fila de título sin marco y una vista temporal de compatibilidad WebKitGTK.
- Resolución de XDG y `--user-data-dir`, error de aplicación y escritura atómica privada (0600) con prueba de interrupción simulada.
- Icono Orbit y entrada `build/linux/dotnote.desktop`.
- Drop configurado con `options.DragAndDrop.EnableFileDrop`, `DisableWebViewDrop` y `OnFileDrop` sobre el target CSS de la vista de prueba. Keyring resuelto según D7: `github.com/zalando/go-keyring` (Secret Service).
- Los menús emergentes anclados quedan para el grupo 4 según D9: se implementarán como `DnActionMenu` en Vue; no se añade puente cgo a GTK.

### Verificación completada

- `go test ./...` — correcto.
- `go build ./...` — correcto.
- `go build -tags webkit2_41 ./...` — correcto.
- `go run -tags bindings .` — generó `frontend/wailsjs`.
- `cd frontend && npm run build` — correcto (`vue-tsc --noEmit` y Vite).
- `cd frontend && npm run format:check` — correcto.
- `cd app && npm test` — 56/56 pruebas correctas; `app/` no se modificó.
- `build/linux/dotnote.desktop` pasó `desktop-file-validate` con una sugerencia informativa sobre categorías.
- Se abrió la ventana con `--user-data-dir` temporal en Wayland y X11. El perfil temporal quedó con permisos 0700. En la misma ruta de perfil, una segunda instancia terminó sin abrir una segunda ventana y restauró/enfocó la existente.
- Se verificó visualmente la ventana sin marco, la fila de título y los controles en Wayland y X11; en X11 se observó el cambio de tamaño al maximizar y el cierre al accionar cerrar. Una segunda instancia con el mismo perfil terminó sin abrir una segunda ventana. El menú nativo de Wails con el submenú Note tools abrió en X11. El filtro `backdrop-filter` se ve aplicado en la vista de prueba.
- Se escribió texto con acentos en el campo de prueba. La operación con xdotool no sirve como validación fiable del IME configurado ni del portapapeles/drop del compositor; esos escenarios quedan anotados debajo. Tampoco se verificaron de forma fiable el desplazamiento al arrastrar, restaurar/recuperar foco ni la apertura desde el launcher.

### Pendiente de verificación manual del usuario

Ejecutar en cada sesión gráfica con un perfil desechable. No usar ni copiar datos de `~/.config/Dotnote`.

1. Construir y arrancar en Wayland:

   ```sh
   go build -tags 'production,webkit2_41' -o /tmp/dotnote-wails-check .
   PROFILE=$(mktemp -d /tmp/dotnote-profile-wayland-XXXXXX)
   GDK_BACKEND=wayland /tmp/dotnote-wails-check --user-data-dir "$PROFILE"
   ```

   Repetir desde una sesión X11 (manteniendo el `DISPLAY` de esa sesión):

   ```sh
   PROFILE=$(mktemp -d /tmp/dotnote-profile-x11-XXXXXX)
   GDK_BACKEND=x11 /tmp/dotnote-wails-check --user-data-dir "$PROFILE"
   ```

2. **Arrastre de ventana:** arrastrar una zona vacía de la fila de título, sin tomar los controles; confirmar que la ventana se desplaza. Repetir en Wayland y X11.
3. **Pegado de texto:** enfocar el campo “Clipboard and IME”, copiar texto desde otra aplicación nativa y usar Ctrl+V; confirmar que aparece en el campo.
4. **Pegado de imagen:** copiar una imagen PNG al portapapeles desde otra aplicación, enfocar el mismo campo y usar Ctrl+V; confirmar que aparece la indicación y la miniatura “Pasted clipboard image”.
5. **Drop de archivos:** crear un archivo de prueba con `printf 'drop test\n' >/tmp/dotnote-drop-test.txt`, arrastrarlo desde un gestor de archivos al recuadro “Native file drop” y confirmar que se muestra su ruta. Repetir en Wayland y X11.
6. **IME/acentos:** con el método de entrada configurado en la sesión, componer `áéíóúñ` y texto CJK en el campo; confirmar que la composición y el texto final se muestran correctamente. Repetir en Wayland y X11.
7. **Instancia/foco:** minimizar la ventana y volver a ejecutar el mismo binario con el mismo `PROFILE`; confirmar que la instancia existente se restaura y toma foco, sin abrir otra ventana.
8. **Launcher:** instalar temporalmente `build/linux/dotnote.desktop` y `build/linux/dotnote.png` en las rutas de datos de usuario del entorno de QA, abrir Dotnote desde el launcher y comprobar icono y agrupación. No cambiar el launcher habitual.

La entrada `.desktop` y el icono están presentes; abrir desde el launcher y comprobar identidad/agrupación también queda para la prueba manual de integración de escritorio.

### Ajustes de revisión del grupo 1

El conductor de escritorio se movió de `internal/app` a `internal/adapters/wails` (sin incorporar lógica de negocio). El `SingleInstanceLock` usa `config.Profile.InstanceID()` y se deshabilitó `EnableDefaultContextMenu` en producción. Se regeneraron los bindings Wails para el nuevo paquete.

Verificación: `go test ./...`, `go build ./...`, `cd frontend && npm run build && npm run format:check` — correctos. `app/` no fue modificado.

### 2.2 Dominio y validación

Se creó `internal/domain` con tipos para biblioteca, cuadernos, notas, estados, revisiones y plantillas, más `ValidateJSON` que replica la validación/error exacto de `app/model.js` (incluido el límite de 20 revisiones). Prueba de tabla ejecuta los 38 casos de `testdata/golden/validation.json`; todos coinciden.

Verificación: `go test ./...`, `cd frontend && npm run build && npm run format:check` — correctos.

### 2.3 Persistencia JSON

Se implementó `internal/adapters/datasources/jsonstore`: carga validada y guardado con `platform/fsutil.WriteFile` (temporal + rename privado). Al guardar mezcla el modelo conocido con el documento actual por id y retiene claves desconocidas de raíz y entidades anidadas. Tests de round-trip JSON semántico para fixtures válidas y preservación de `futureField`/`color` en `full.json`.

Verificación: `go test ./...`, `cd frontend && npm run build && npm run format:check` — correctos.

### 2.4 Protección y compatibilidad del perfil

Antes de Wails se inspecciona `SingletonLock` y se aborta si apunta a un PID local vivo; luego se intenta `flock(LOCK_EX|LOCK_NB)` sin abortar al fallar, para que `SingleInstanceLock` de Wails pueda enfocar la instancia Go. En `OnStartup`, solo con el flock se crea una copia única `backups/wails-first-run-<UTC>` antes de cualquier persistencia. Si el flock no se obtuvo, la ventana muestra «Otro proceso de Dotnote está usando este perfil» y no carga ni escribe datos.

Margen: la resolución ya no renombra en la fase de parseo. Se bloquea primero el directorio fuente, luego se mueve `Margen` a `Dotnote`; si falla, se conserva y usa `Margen`. Si ambos existen, se usa Dotnote y se deja Margen intacto. Tests cubren Electron vivo/muerto, flock ocupado, snapshot único (incluye backups previos) y los tres escenarios de Margen.

Verificación: `go test ./...`, `cd frontend && npm run build && npm run format:check`, `git diff --check` — correctos. No se tocaron `frontend/src` ni el menú Wails.

### Revisión jsonstore

`merge` ahora trata como autoritarias las claves conocidas por tipo (biblioteca, cuaderno, nota, revisión, plantilla): omitir un campo conocido lo elimina; conserva solo claves desconocidas, asociando entidades por id. Se agregaron casos de restaurar papelera, desfijar, limpiar origen de plantilla/revisiones/plantillas y preservar `futureField`/`color`. También se conserva `templates: []` en round-trip y se omite cuando el modelo lo deja nil.

Verificación: `go test ./...`, build y formato del frontend — correctos.

### 2.5 Búsqueda

Se implementó `internal/usecases/search` con cualificadores, exclusiones, NFKC + lower, filtros, cuadernos descendientes, fijadas primero y los seis órdenes. Títulos usan `x/text/collate` con `collate.Numeric`; los golden completos de `search.json` coinciden.

Verificación: `go test ./...`, build/formato frontend y `git diff --check` — correctos.

### 2.6 Casos de uso

Se añadieron casos de uso de notas (edición con revisiones, estado, pin, movimiento, papelera/restauración/eliminación), cuadernos (subárbol), plantillas, preferencias normalizadas contra todos los golden de `workspace-settings.json`, onboarding y estado UI por puertos. Adaptadores de persistencia para `notes.json` y documentos de perfil usan `fsutil` atómico. Tests de repositorios en memoria y adaptación; cobertura: `domain` 97.2 %, `usecases` ≥87 % por paquete.

Verificación: `go test ./...`, build/formato frontend, `git diff --check` — correctos.

### 2.7 APIs Wails y Markdown

Se exponen `LibraryAPI` (carga, búsqueda y mutaciones específicas), `SettingsAPI`, `UIStateAPI` y `MarkdownAPI` (Render/Outline vía `adapters/markdown` goldmark). Se añadieron a `Run` y `main_bindings.go`; `go run -tags bindings .` generó los bindings TypeScript en `frontend/wailsjs`. Test API carga `full.json`, muta/restaura una nota, comprueba ausencia de `deletedAt` y preservación `futureField`/`color`, y prueba ajustes/onboarding/UI state/Markdown.

Verificación: `go test ./...`, `domain` 97.2 % y `usecases` 87.3–96.6 %, frontend build/formato y `git diff --check` correctos. `npm ci` fue necesario tras integrar el editor, porque faltaban dependencias CodeMirror/Mermaid en `node_modules`.

La UI integrada todavía usa `temporarySampleGateway.ts` y `temporaryMarkdownItGateway.ts`; quedan listos `LibraryAPI` y `MarkdownAPI` para que la sesión Sonnet reemplace esos gateways.

### Revisión 2.5–2.7 aprobada: ajustes de concurrencia y hexagonalidad

`library.Service` serializa lecturas y todas las mutaciones con un mutex; un test concurrente fuerza carreras de lectura y verifica que autosave del cuerpo y cambio de estado se conservan conjuntamente. Se añadieron `SetNoteTags`, `DuplicateNote` y `CreateNoteFromTemplate` (incluye `sourceTemplateId`) a servicio y binding.

`platform/appcontext` ensambla repositorio JSON, archivos de perfil, servicios de casos de uso y renderer Markdown. `adapters/wails` recibe dependencias por constructor; carga y búsqueda pasan por `library.Service`, y el gate de perfil bloquea todos los accesos a datos si no se tomó el flock.

Verificación: `go test -race ./...` — correcto. No se modificó `frontend/src`.

### 5.2 — Puente y herramientas MCP

Se completó el puente Go para socket Unix privado en `<perfil>/agent-bridge/mcp.sock` (directorio 0700, socket 0600), acceso por cuadernos explícitos, sesiones/actividad y propuestas que requieren revisión humana. Las versiones vencen a los 10 minutos; `agent-bridge-settings.json` restaura únicamente con opt-in y sin sesiones/propuestas anteriores. `dotnote mcp` registra exactamente ocho herramientas con esquemas y mensajes portados del servidor Electron. AgentAPI expone Get/Configure/Review/Claim/Finish y emite `agent:state`.

Pruebas bridge comparan los golden `proposals`, `query`, `readVersions`, `prepareEdit` y `revisions`. `internal/adapters/mcpserver/integration_test.go` levanta el socket en un perfil temporal y conecta un cliente real del SDK MCP; verifica exactamente las ocho herramientas, alcance explícito, lectura por URI y enlace Markdown, rechazo read-only, propuesta pending, versión obsoleta y error al deshabilitar el puente.

Verificación final: `go test -race ./...` — correcto.

Verificación: `go test -race ./...` y `go run -tags bindings .` correctos. No se modificó `frontend/src`.

## Grupo 3 — Markdown, adjuntos y herramientas de biblioteca

### 3.1 Adaptador Markdown (goldmark)

Paquete `internal/adapters/markdown` (`New()`, `Render(src) string`, `Outline(src) []Heading`; solo depende de goldmark y `x/text`/`x/net`). Pruebas: `go test ./internal/adapters/markdown/...` compara contra los 29 documentos de `testdata/golden/markdown/` (`.html` con `dotnote-media://local/` → `/media/`, y `.outline.json`); `go vet` limpio. Los 29 documentos coinciden byte a byte.

Política (D5): HTML crudo como texto (sin parser de bloques/inline HTML), typographer estilo markdown-it (comillas con goldmark; `(c)`, `+-`, `--`, `---`, `...` con reglas portadas), tablas, tachado (`<s>`), task lists (`md-task-check` deshabilitado + `md-task-done`), IDs `dn-heading-<slug>` con sufijos como `markdown.js`, validación de `dotnote:`/`dotnote-asset:` y de esquemas peligrosos (enlaces rechazados quedan como texto literal), imágenes solo si son adjuntos ráster (`/media/<id>`); cualquier otra imagen se reduce a su etiqueta. Saltos de línea CRLF/CR se normalizan a `\n` como markdown-it.

**Diferencias inevitables / conocidas respecto de markdown-it — pendientes de aprobación:**

1. **Etiqueta de imagen no adjunta:** markdown-it muestra el texto fuente crudo (`![**negrita** x](https://…)` → `**negrita** x`); el adaptador muestra el texto plano (`negrita x`). Solo afecta etiquetas con formato inline.
2. **Tachado con una sola tilde:** goldmark acepta `~a~` como `<s>`; markdown-it solo `~~a~~`. No hay opción para desactivarlo.
3. **Comillas ambiguas y apóstrofos al inicio:** `"a"b` y `'tis` salen con comillas tipográficas en Go y rectas en markdown-it (el algoritmo de flanking de goldmark difiere). Las comillas que goldmark no empareja se curvan con una regla simple (abre tras inicio/espacio, cierra en otro caso). Los pares normales coinciden en los golden.
4. **Reglas de reemplazo tipográfico por tramo de texto:** se aplican a tramos de texto contiguos; un `--` pegado a una comilla o a otro nodo inline (p. ej. `**a**--b`) puede resolverse distinto porque markdown-it ve el texto ya unido.
5. **Texto del outline y slug:** se obtienen del texto fuente (código inline, texto, etiquetas de imagen planas, tipografía de reemplazo), no del token de markdown-it; coincide en los 29 documentos, pero etiquetas de imagen con formato inline producen texto plano (ver 1) y las comillas tipográficas del título no se reflejan en el outline (no afectan al slug).
6. **Atributo `title` de enlaces/imágenes:** se emite escapado; markdown-it normaliza sus entidades de forma ligeramente distinta (no cubierto por los golden).
7. **Normalización de URL:** se porta con codificación porcentual y punycode de host para `http(s):`/`mailto:` (`x/net/idna`, perfil Lookup); no replica el recorte de `mdurl` en URLs mal formadas.
8. **Mermaid:** el bloque sale como `<pre><code class="language-mermaid">` idéntico; el render queda en el frontend.

Pendiente de la tarea 3.1 (no tocada): marcar `tasks.md` y conectar el adaptador a un caso de uso (grupo siguiente).

**Revisión 3.1:** diferencias 1–7 aprobadas (impacto menor, documentadas). Integrado en `migration/wails-vue-go`.

### 3.2 Adjuntos y AssetServer

Se añadió store por SHA-256 con límite 10 MB, dedupe, nombres saneados, escrituras 0600 atómicas, lectura sin symlinks y verificación hash/magic bytes. Binding Wails `AttachmentAPI` acepta bytes (paste/drop), ofrece picker y attach de rutas; Wails file-drop emite `dotnote:file-drop`. `AssetServer.Handler` sirve exclusivamente GET `/media/<id>` raster PNG/JPEG/GIF/WebP con `nosniff`; rutas/IDs/tipos inválidos dan 404. Referencias Markdown salen como `dotnote-asset:`.

### 3.3 Importación/exportación Markdown

Se implementaron escaneo de archivos/carpetas (UTF-8, symlinks no seguidos, ocultos excluidos, límites 4 MB/nota, 50 MB/operación, 2,500 notas, 32 niveles/20,000 entradas), import con cuadernos anidados y nombres sin colisión, export portable de subárbol o nota. Los adjuntos gestionados se copian y sus URLs se reescriben; el parser omite código inline y cercas, el export excluye Trash. Bindings `LibraryIOAPI` disponibles para la UI. Tests portan los escenarios de importación, exportación, colisiones y adjuntos.

Verificación 3.2–3.3: `go test -race ./...`, `go build ./...`, build/formato frontend y `app npm test` (56/56) correctos. No se tocó `frontend/src`.

### 3.4 Respaldos automáticos, restauración y sync de carpeta

Se completaron los respaldos manuales versionados con adjuntos y recuperación previa, más el respaldo automático en `Dotnote Backup/data/library.json`. Cada perfil recibe owner persistente y marcador `.dotnote-backup.json`; otro owner no puede pisarlo. Los cambios de `notes.json` se agrupan con debounce de 650 ms; `BackupAPI` expone `Get`, `Choose` (diálogo + apply), `Disable` y `Now`, y emite `backup:state`. `OnBeforeClose` y `OnShutdown` hacen flush. Una biblioteca ausente pausa el backup, y un destino desconectado o datos inválidos reportan error sin reemplazar el snapshot anterior.

El sync de Markdown conserva importación de cambios externos, escritura de cambios locales, conflictos sin resolver (ambas versiones intactas) y borrados no destructivos; los directorios y archivos escritos rechazan symlinks. `FolderSyncAPI` expone enable/disable/status/syncNow.

Verificación: tests de owner distinto, debounce/flush, desactivación, biblioteca ausente, JSON inválido y destino desconectado; sync cubre edición externa/local, conflicto y borrado. `go test -race ./...`, `go build ./...` y `go run -tags bindings .` correctos. Sin verificación manual de UI para el selector de carpeta.

### 4.1 / 4.2 (adelantadas) — Shell, sidebar y lista de notas

Rama `migration/ui-shell`. La vista PlatformProbe se reemplazó por `AppShell` (sidebar, lista, editor) con los CSS y SVG de Electron portados sin cambios de tokens ni medidas (`frontend/src/styles/app.css`, `icons.css`, `assets/icons/`; solo se añadió `--wails-draggable` a `.title-drag`, más `shell.css` para los popups que en Electron usan `popover`).

- **Adaptador temporal (marcado para eliminar):** `frontend/src/services/library/temporarySampleGateway.ts` carga `testdata/library/sample.json` embebido y desplaza las fechas para que “ahora” sea la hora actual. Implementa la interfaz `LibraryGateway`; cuando exista la API Go de biblioteca (2.7) se sustituye solo ese archivo. La búsqueda/orden de `utils/noteQuery.ts` también es un puerto TS **temporal** de `note-query.js`; se retira con `usecases/search` (2.5).
- Estado solo en memoria: título, cuerpo (textarea de texto plano; CodeMirror es 4.3), cuaderno, estado y tags se editan en el store sin persistir; anchos de paneles y “Get started” tampoco persisten (vendrá con `ui-state.json`, D8). La vista split/preview muestra un aviso hasta conectar Markdown.
- Menú nativo de Wails eliminado (`internal/adapters/wails/app.go`). `PlatformProbe` queda solo en `npm run dev` con `#probe`.
- Locale de fechas/orden fijo en `en-US` (`uiLocale`), como Electron; WebKit usaba el del sistema.
- Splitters 254/300 por defecto con arrastre, teclado y doble clic para restablecer; ocultar sidebar y modo foco con las clases de Electron.

**Verificación** (viewport 1053×1012, Wayland nativo, DPR 1): capturas en `/tmp/dotnote-ui-shell/wails-{dark,light}.png` y referencia Electron en `/tmp/dotnote-ui-shell/electron/preview-ui-{dark,light}.png` (`verify-shell.cjs`). Sidebar 254, lista 300, tarjeta 106 desde y=119, barra 40, píldora de orden en (265, 83) 96×22. RMSE de sidebar+lista contra Electron: 3,4 % oscuro y 4,0 % claro (antialiasing de texto). La captura clara se obtiene con la media query oscura desactivada en un build de captura, porque WebKitGTK sigue la preferencia del portal e ignora `GTK_THEME`.

**Diferencias a aprobar:**
1. El cuerpo se ve como texto plano monoespaciado, sin el resaltado Markdown de CodeMirror (4.3).
2. **WebKitGTK sobre X11 aplica `Xft.dpi` como `devicePixelRatio`** (140 dpi → 1,458): bajo XWayland/X11 toda la interfaz sale ~1,46× más grande que en Electron en esta máquina; en Wayland nativo el DPR es 1 y coincide. Hay que decidir en 1.6 si se fuerza `GDK_BACKEND=wayland` o se compensa.
3. Los botones de menú de aplicación, ajustes, nueva nota/cuaderno y herramientas de nota están presentes pero aún sin acción.

**Decisión Xft.dpi (aprobada):** no se compensa. Se respeta el comportamiento de GTK: Wayland nativo por defecto (DPR 1) y, bajo X11, la interfaz escala con `Xft.dpi` igual que Chromium. Sin cambios en 1.6 salvo documentarlo para el usuario.

### 4.3 Editor CodeMirror 6 y vistas edit/split/preview

Rama `migration/editor`. Port de `editor-entry.js`, `editor-presentation.js` y `editor-suggestions.js` a `frontend/src/editor/` (`markdownEditor.ts`, `presentation.ts`, `highlight.ts`, `format.ts`, `suggestions.ts`, `editor.types.ts`) con las mismas versiones de CodeMirror/Lezer que `app/` (fijadas en `frontend/package.json`). El editor se monta una vez (`useMarkdownEditor`) y cambia de `EditorState` por nota (`setNote`), de modo que el historial de deshacer es independiente por nota. Presentación Markdown idéntica (encabezados por nivel, marcas, código inline y en bloque con resaltado de lenguajes, citas, tareas tachadas, enlaces), Ctrl+B / Ctrl+I / Ctrl+Shift+` , números de línea, wrap, línea activa, spellcheck y tipografía (`--editor-font-*`, vía `editorStore`, con la misma validación de familia/peso/altura que `workspace-settings.js`). Las sugerencias de IA quedan desactivadas (`setSuggestions(false)`, transporte inactivo) hasta 5.1.

Flujo: `markdownService` / `diagramService` → `editorStore` → `useMarkdownEditor` / `useNotePreview` → `MarkdownEditorHost`, `MarkdownPreview`, `EditorFooter`. Mermaid se carga bajo demanda (import dinámico, `securityLevel: 'strict'`, tema según `color-scheme`) y reemplaza los bloques ```mermaid de la vista previa.

**Temporal (a eliminar):**
- `frontend/src/services/markdown/temporaryMarkdownItGateway.ts` renderiza la vista previa con `markdown-it` 15.1.1 (mismas reglas que `app/markdown.js`, imágenes como `/media/<id>`) porque aún no existe el binding Wails del adaptador goldmark (`internal/adapters/markdown`). Al exponerlo, solo se cambia el gateway dentro de `markdownService` y se retira la dependencia `markdown-it`.
- `temporarySampleGateway.ts` acepta `VITE_CAPTURE_SPECIMEN=1|preview` en tiempo de build para cargar el Markdown de muestra de `verify-shell.cjs` (solo para capturas).
- Preferencias del editor y números de línea viven en `editorStore` con valores por defecto (sin persistencia; la UI de Preferencias es 4.5).

**Verificación:** `npm run build` y `format:check` en verde. Capturas Wails (Wayland nativo, 499×510 recortadas igual que `verify-shell.cjs`) contra Electron con el mismo Markdown: `/tmp/dotnote-ui-shell/wails-md-{dark,light}.png` vs `electron/preview-md-{dark,light}.png`, RMSE 4,7 % oscuro y 5,0 % claro (antialiasing de texto; visualmente idénticas). Comprobación funcional en X11 (`/tmp/dotnote-ui-shell/func-*.png`): vistas edit, split y preview con tabla, tareas y diagrama Mermaid, y edición de texto. **No verificado automáticamente:** los atajos con Ctrl (xdotool no transmite modificadores al compositor); su código es el del editor de Electron sin cambios y los botones del pie (`#`, B, I, `</>`) los invocan desde la barra de estado, que está oculta por defecto como en Electron.

### 4.2 / 4.4 (parcial) — Menús emergentes y cabecera de nota

Rama `migration/menus` (solo frontend). Componentes nuevos:

- `DnActionMenu` + `DnMenuPanel` (D9): menú con submenús anidados, separadores, atajos y chevrones; teclado (↑ ↓ Inicio Fin, → abre submenú, ← lo cierra, Enter/Espacio activa, Esc cierra el nivel o el menú, Tab cierra), puntero con apertura al pasar, cierre al hacer clic fuera y devolución del foco al botón. Aspecto medido sobre el menú actual de Electron en Wayland: fondo `#2f2f2f` / `#fff`, selección `#15539e` / `#3584e4`, filas de 34 px, padding vertical de 12 px, radio 12 px, texto a 20 px, submenú alineado con la fila padre; clara y oscura según `prefers-color-scheme` (como el menú actual, que sigue el tema GTK del sistema y no el de la aplicación).
- ☰ (`appMenuItems`: File, Edit, Note, View, Navigate, Help con las entradas de `app/app-menu.js`) y ⋮ (`noteToolsMenuItems`, las de `noteToolItems`).
- `TagInput` (campo inline que crece con el texto, sugerencias ordenadas como `renderer.js`, Enter/Tab/coma, Backspace borra la última, Esc, ×), cuaderno con búsqueda y estado con marcas como `DnDropdown` (variantes `menu` y `field`), Sort by y popover de filtros con campos `field` como `dropdown-ui.js`. Get started se oculta con ✕ y reaparece con Help → Get Started.

**Temporal (operan en memoria sobre el gateway temporal, a sustituir por la API Go de la otra sesión):** New Note, New Notebook (crea “New notebook” sin modal; el formulario es 4.5), Duplicate, Pin / Unpin y Move to Trash pasan por `libraryService` → `temporarySampleGateway` (ids con `crypto.randomUUID`, fechas con `Date.now`) y `libraryStore`. Edit (Undo/Redo/Cut/Copy/Paste/Delete/Select All) usa el editor CodeMirror; View, Navigate, Quit y pantalla completa usan estado de interfaz y el runtime de Wails. Las entradas sin backend todavía (templates, import, library, preferences, integrations, AI, adjuntos, outline, revisiones, export, Quick Open, historial, atajos) muestran un aviso “… is not available in this build yet.” (`uiStore.notice`).

**Diferencias a aprobar:**
1. El menú de Electron dibuja “Library  Backups…” (el `&` se pierde como mnemónico); el nuevo muestra “Library & Backups…”.
2. Un menú Vue no puede salir de la ventana: el popup ⋮ se desplaza hacia la izquierda para quedar dentro (en Electron sobresale por la derecha).
3. La fuente del menú es 14,6 px “Open Sans” (la del sistema en esta máquina); con otra fuente de interfaz del sistema los anchos variarán algunos píxeles.
4. El `WebKitGTK` del popover de filtros no usa anclaje CSS; se posiciona por JS en el mismo sitio.

**Verificación:** `npm run build` y `format:check` en verde. Capturas de cada menú abierto, Wails (izquierda: Electron, derecha: Wails) en Wayland nativo, claro y oscuro, en `/tmp/dotnote-ui-shell/menus/out/cmp-{app-open,file,edit,note,view,navigate,help,tools}-{dark,light}.png`; menús web (Sort by, filtros, cuaderno, estado, sugerencias de tags) en `/tmp/dotnote-ui-shell/menus/cmp-{sort,filters,notebook,status,tags}-dark.png`. Las capturas se generan con `capel.sh`, `capwails.sh` y `capweb.sh` (teclado con `wtype`, CDP para Electron y variables `VITE_CAPTURE_OPEN` de `utils/captureHooks.ts`, que solo actúan en builds de captura).

### 4.x — Frontend conectado al backend Go (`migration/wire-backend`)

Se eliminaron `temporarySampleGateway`, `temporaryMarkdownItGateway`, `utils/noteQuery.ts` y la dependencia `markdown-it`. Ahora:

- `libraryService` llama a `LibraryAPI` (carga, `SearchNotes`, mutaciones específicas: `CreateNote`, `SetNoteStatus`, `SetNoteTags`, `MoveNote`, `SetNotePinned`, `DuplicateNote`, `TrashNote`, `AddNotebook`, `UpdateNote`, `UpdateNoteBody`). La búsqueda y el orden de la lista vienen de `SearchNotes`; el orden activo es `SettingsAPI.order`. Los contadores de la barra lateral (cuadernos, estados, tags) se calculan en el cliente a partir de `LoadLibrary`.
- `markdownService` usa `MarkdownAPI.Render` (goldmark); Mermaid sigue en el frontend.
- **Autosave:** las ediciones de cuerpo y título se agrupan 400 ms y se envían con `UpdateNoteBody` / `UpdateNote`; las demás mutaciones vacían primero esa cola. El pie muestra “Saving…”, “Saved locally” o “Save failed” y cualquier error del backend (perfil bloqueado, archivo ilegible, fallo al guardar) aparece en la franja roja superior del panel del editor (clic para cerrar). Si una mutación falla se recarga la biblioteca.
- **Persistencia de interfaz (cierra 4.1):** `UIStateAPI` guarda `view`, `sidebarWidth`, `listWidth`, `sidebarHidden`, `statusesOpen`, `tagsOpen`, `lineNumbers`, `collapsed` y la selección (`notebookId`, `noteId`, `collection`, `pinnedOnly`, `tag`, `status`); `SettingsAPI` guarda las preferencias del editor y el orden; `GetOnboarding/UpdateOnboarding` alimentan “Get started” (se marca “Create a note/notebook” al crear).

**Verificación con perfiles temporales** (`/tmp/dotnote-ui-shell/wire/e2e{1,2,3,4}.sh`, Wayland nativo, teclado con `wtype`):
1. Perfil con `empty.json`: crear nota desde ☰ → File → New Note, escribir título, etiqueta y cuerpo; `notes.json` contiene la nota; al reiniciar con el mismo perfil aparece con “Get started” al 25 % (`run2-restart.png`).
2. Copia de `testdata/library/full.json`: se abre con 7 cuadernos anidados, 22 notas activas, fijadas primero y fechas correctas (`full-open.png`); tras duplicar una nota, `notes.json` conserva `futureField`, `color` de cuaderno y las 3 plantillas (`full-duplicated.png`).
3. `ui-state.json` sembrado con anchos 300/340, vista split y números de línea se restaura (`ui-restored.png`); alternar la barra lateral escribe `sidebarHidden`.
4. `notes.json` corrupto: se muestra “Invalid notes file” (`error-corrupt.png`).

**Pendiente en el backend (internal/, otra sesión):** con un perfil nuevo, `LoadLibrary` falla con `read library: open …/notes.json: no such file or directory`. Electron crea en ese caso la biblioteca inicial (`initialData`: Projects/Writing/Journal y tres notas de bienvenida); `LoadLibrary` debería hacer lo mismo (o al menos devolver una biblioteca vacía). Además, `TrashNote`, `UpdateNoteBody` y los demás setters no devuelven `updatedAt`/`deletedAt`; el cliente usa `Date.now()` y la lista se reordena con `SearchNotes` tras cada guardado.

### 4.2 / 4.4 (resto) — Vistas, modales y navegación (`migration/views`)

Solo frontend, con los bindings existentes:

- **Modales** (`ModalForm`, mismo `<dialog id="workspaceDialog">` y clases `modal-form` de Electron): selector de plantillas con vista previa (Markdown vía `MarkdownAPI`), guardar como plantilla, editar/quitar plantilla, borrar definitivamente (confirmación), esquema de la nota (ir a la línea / sección de la vista previa), insertar enlace a nota (selector de nota y sección, con `noteLinkText`), historial de revisiones con vista previa y restauración (`RestoreRevision`), nombre de cuaderno (`bookDialog`) y Quick Open (`quickMatch` portado de `quick-match.js`; Ctrl+K).
- **Vistas de colección** en la lista y el panel de detalle: Templates (agrupadas por categoría, “Use template”, editar/quitar las propias) y Trash (Restore / Delete…, `RestoreNote`, `DeleteNote`); la búsqueda de la lista filtra localmente en ambas, como Electron. Pinned ya existía.
- **Historial atrás/adelante** (botones y Alt+←/→), enlaces `dotnote:` y `#ancla` de la vista previa, y atajos configurables de `SettingsAPI` (Ctrl+N/T/K/E/P/F/Shift+D y `/`). “New notebook” ya pide el nombre.
- La caja de búsqueda sigue usando `SearchNotes` con todos los qualifiers (`tag:`, `status:`, `book:`, `notebook:`, `title:`, `is:pinned`, exclusiones y frases).

**Temporal / pendiente en backend (internal/):**
1. No hay binding con el catálogo de plantillas integradas. `frontend/src/services/templates/builtinTemplates.json` se genera desde `app/builtin-templates.js` (35 plantillas) y `utils/templates.ts` porta `applyTemplate` (título dinámico, etiquetas, cuaderno, estado, bloques `> # !…`); coincide con los 203 casos de `testdata/golden/templates.json`. Las notas se crean con `CreateNote` (con `sourceTemplateId`). Pido a Luna un `ListTemplates()` (integradas + propias, con `category`, `status`, `meta`) y que `CreateNoteFromTemplate` acepte las integradas y aplique `meta`; entonces se borran ambos archivos.
2. `CreateNote` no devuelve la nota ni `LoadLibrary` el orden de las plantillas (hoy: propias primero en la vista, integradas primero en el selector, como Electron).

**Verificación** (copia de `full.json`, `/tmp/dotnote-ui-shell/views/`): flujo real contra el backend (`flow.sh`): restaurar de la papelera, borrar definitivamente, crear nota desde “Retro”, guardar “Flow template” y restaurar una revisión → `notes.json` queda con 23 notas, 4 plantillas, cuerpo “Old body” restaurado y `futureField` intacto. Capturas Wails (izquierda) vs Electron (derecha), ambos en X11 al mismo `Xft.dpi`: `out/cmp-{picker,view-templates,view-trash,confirm-delete,quick,outline,link,revisions,revision-preview,save-template,notebook-name}.png`. Diferencias menores: el modal del Electron se centra en una ventana más ancha (su ventana por defecto mide 900 px CSS frente a 722 aquí).

### 4.5 (parcial) — Menús contextuales, Preferencias, importación/exportación y adjuntos (`migration/preferences`)

- **Mutaciones:** el frontend usa la nota que devuelven (`b304ff1`); `Date.now()` solo se conserva como marca optimista mientras se escribe.
- **Menú contextual de cuaderno** (clic derecho, tecla ContextMenu, Shift+F10 y botones `+`/`✎` al pasar el ratón): Rename, New child notebook, Import Markdown files/folder…, Folder sync (estado, Enable/Change/Disable), Move notebook… (excluye su subárbol), Export options y Delete notebook… con la confirmación `confirmNotebookRemoval` (hijos y notas que pasan a la papelera; `DeleteNotebook`).
- **Menú contextual de nota:** Pin/Unpin, Duplicate, Move…, Copy Markdown link, Export Markdown, Move to Trash.
- **Preferencias** (`settingsDialog`): Themes (Follow system / Light / Dark, aplicado con `data-theme` y guardado en `ui-state.json`; `themes.css` replica los tokens de `styles.css`), Editing con Text Appearance, Preview, Keybindings editables, Notes, Library, Integrations y Backup, con `DnDropdown` de campo; **Library & backups** con importar/exportar/respaldo/restaurar con confirmación.
- **Adjuntos:** pegar (portapapeles), soltar (evento `dotnote:file-drop`) y “Attach files…”/“Paste image” del menú; las imágenes se ven en la vista previa por `/media/<id>`.
- El ✕ nativo del campo de búsqueda usa el icono `x` (como Chromium).

**Integrado tras el rebase sobre `origin`:** `MoveNotebook` (Move notebook… funciona), `BackupAPI` automático (`Get/Choose/Disable/Now` y el evento `backup:state`, pestaña Backup) y `ListTemplates` + `CreateNoteFromTemplate` con integradas: se eliminaron `builtinTemplates.json` y el `applyTemplate` TypeScript.

**Bindings que faltan (pedir a Luna):**
1. Diálogos nativos para JS (`ChooseFile`, `ChooseDirectory`, `ChooseSaveFile`): Wails v2 no los expone al frontend, así que importar, exportar, sincronizar y guardar/restaurar respaldos manuales piden la ruta en un campo de texto (`Choose` de respaldo automático sí abre el diálogo nativo).
2. IA y puente MCP (pestaña Integrations “Available soon”) y `SaveAttachment` para los enlaces `dotnote-asset:` no raster.
3. Observación: con `FolderSyncAPI.Enable` + `SyncNow`, un `c.md` nuevo de la carpeta no apareció como nota en el perfil de prueba tras 5 s (la vinculación sí se guardó en `folder-sync.json`).

**Verificación** (copia de `full.json`, `/tmp/dotnote-ui-shell/prefs/`): `flow2.sh` renombra Journal→Diary, importa una carpeta en el cuaderno, activa sync, borra el cuaderno Archive con confirmación, duplica una nota, exporta una nota, guarda un respaldo y cambia el tamaño de fuente (persistido en `workspace-settings.json`); `attach.sh` adjunta una imagen y se ve en la vista previa. Capturas Wails (izq.) vs Electron (der.): `out/cmp-{ctx-notebook,ctx-note,prefs,prefs-editing,prefs-keys,prefs-notes,prefs-backup,library,delete-notebook}.png`.

### Paridad con Electron — lista de verificación (parcial)

Fuentes: `app/README.md` y `app/scripts/smoke-*.cjs`. El recorrido es automático: `frontend/src/utils/parityHooks.ts` (solo en builds con `VITE_CAPTURE_HOOKS=1`) ejecuta cada escenario contra el backend real con un perfil temporal (copia de `full.json`) y guarda el resultado en `ui-state.json` (`parityReport`). Estado en la última corrida (rama `migration/ai-ui`): **42 de 42 OK**.

| Escenario Electron (smoke / README) | Estado en Wails |
|---|---|
| editor: Get started sobre All Notes, filtros de cuadernos y tags, iconos SVG, estilos Markdown, 13 px / 1,5, fecha “Date Updated ↓”, sin barras de estado | OK |
| panes: redimensionar con teclado, persistir y restablecer con doble clic | OK (**bug corregido**: `aria-valuenow` y el paso del teclado usaban un ancho obsoleto) |
| secciones de la barra lateral colapsables y persistentes; sidebar oculta y modo foco mantienen Preferencias | OK |
| crear nota → onboarding 25 %; escribir; Ctrl+B / Ctrl+Z; Ctrl+P (vista previa 15 px); números de línea; historial aislado por nota | OK |
| Outline, Templates (vista, vista previa, nota integrada `YYYY-MM-DD - Meeting`), revisiones (restaurar recarga el editor), Guardar como plantilla, enlaces a notas (selector con secciones, navegación, Alt+←/→) | OK |
| menú del pie (Pinned notes), Trash (ocultar, vista previa, restaurar, borrado definitivo con confirmación), búsqueda con qualifiers | OK |
| importar carpeta, exportar nota, respaldo manual y restauración con confirmación (cancelar no reemplaza) | OK |
| onboarding: ocultar y recuperar “Get started” | OK |
| tema claro y oscuro (`data-theme`) | OK |
| Preferencias: editor (tamaño, ajuste de línea, compacto, barras de estado), vista previa, atajo personalizado que abre el selector de plantillas | OK (**bug corregido**: dos cambios seguidos de preferencias podían pisarse según el orden de las respuestas; ahora se serializan) |
| menú Sort by, duplicar desde el menú contextual, ContextMenu y Shift+F10 en notas y cuadernos | OK |
| adjuntos: pegar imagen (imagen local en la vista previa), soltar archivo | OK |
| diagramas Mermaid (SVG, error legible conservando el código, tablas) | OK |
| arrastrar una nota (texto plano con el enlace Markdown) | OK (arrastre añadido en esta rama) |
| IA: sin proveedor se explica cómo conectarlo; campos de proveedor en Preferencias | OK (UI conectada a `AIAPI`; sin probar contra un proveedor real) |
| Backup automático: estado en Preferencias | OK (estado); **sin revisar**: aplicar carpeta (diálogo nativo) y copias tras editar |
| IA: conectar un proveedor compatible con OpenAI, probar la conexión, Edit with AI (Ctrl+Enter, preajustes, revisar antes de aplicar) y sugerencias (Tab acepta, Esc descarta) | OK contra un servidor simulado; la clave no queda en texto plano en el perfil |

**Sin revisar todavía:**
- adjuntar con el selector nativo, guardar un enlace `dotnote-asset:` no raster (diálogo nativo), exportar con adjuntos relativos (`smoke-attachments`);
- respaldo automático extremo a extremo (`smoke-backup`), restauración desde carpeta;
- soltar un archivo en la posición exacta del editor y soltar una nota en otra (`smoke-drag`, la posición de soltado la gestiona CodeMirror);
- flujo completo de IA con servidor simulado (`smoke-ai`, `smoke-custom-ai`) y sugerencias;
- puente MCP / panel de agentes (`smoke-agent`, `smoke-restore`): ver 5.3 (UI) más abajo;
- importar/exportar con los diálogos nativos (rama `migration/ai-ui`).

### 5.1 (UI) — Diálogos nativos e IA (`migration/ai-ui`)

- **DialogAPI:** importar archivo/carpeta, sincronizar, exportar nota/árbol, respaldo manual y restauración usan `ChooseFile`, `ChooseDirectory` y `ChooseSaveFile`; los campos de ruta a mano desaparecieron. Cada formulario ofrece el botón “Choose …” como en Electron (cancelar no cambia nada; restaurar pide confirmación tras elegir el archivo). Para pruebas automáticas, los builds con `VITE_CAPTURE_HOOKS=1` aceptan respuestas simuladas en `window.__dotnoteDialogs`.
- **IA:** Integrations → AI provider (Anthropic, OpenAI o compatible, modelo, modelo de sugerencias, clave, Test connection, Save & use, Remove key, sugerencias opt-in) y Edit with AI (Ctrl+Enter, preajustes, revisión antes de reemplazar/insertar) conectados a `AIAPI`; las sugerencias del editor usan `Suggest`/`CancelSuggestion`, Tab acepta y Esc descarta. Pestaña “Agent bridge (MCP)” sigue como “Available soon” hasta 5.3.
- **Verificación:** `parityHooks` contra un servidor local simulado (`mock-ai.mjs`): cabecera `Authorization: Bearer`, modelo normal y de sugerencias distintos, conexión de prueba “Reply with the word OK.”, reescritura aplicada, sugerencia aceptada con Tab y descartada con Esc; capturas en `/tmp/dotnote-ui-shell/ai/out/`.

### 5.3 (UI) — Puente de agentes y revisión de propuestas (`migration/agents-ui`)

- **Capas:** `services/agent/agentService.ts` (única importación de `AgentAPI` y del evento `agent:state`) → `stores/agentStore.ts` (estado del puente, distribución del panel, resaltados, sesiones) → composables `useAgentSettings`, `useAgentPanel`, `useAgentReview` → `PrefAgentBridge`, `AgentActivityPanel`, `AgentProposalsModal`, `AgentReviewModal`. La altura y el despliegue del panel se guardan en `ui-state.json` (`agentPanel`); el store de biblioteca aplica la propuesta aceptada (`applyProposal`: crear, parche con revisión, estado) y la tarjeta de nota recibe `agentMark` (borde teal al leer, ámbar al escribir durante 9 s).
- **Preferences → Integrations → Agent bridge:** cuadernos permitidos, “Allow proposals for manual review”, “Restore bridge on launch”, Enable/Update access/Disable y selector Codex / Claude Code / otro cliente con el comando `dotnote mcp --user-data-dir '<perfil>'` (el perfil sale de `socketPath`), Copy command y “Review proposals”.
- **Panel lateral:** “N agents connected” con íconos de cliente, sesiones “cliente · proyecto”, filas ojo/lápiz/x con antigüedad (`now`, `5m`, `2h`), redimensionable con puntero y con ↑/↓, botón “Review N proposals” visible aunque el panel esté plegado.
- **Revisión:** lista de propuestas → diff Antes/Propuesto (extracto con 2 líneas de contexto) → Reject / Accept change. Aceptar guarda primero lo pendiente del editor, pide `Claim` (el backend rechaza con “The note version is stale…” si la nota cambió), aplica con la API de biblioteca, llama a `Finish(accepted)` y abre la nota; si algo falla tras `Claim` envía `Finish(retry)`.
- **Verificación:** binario con `VITE_CAPTURE_HOOKS=1` (`captureHook: agents` / `agents-restore`, `utils/agentHooks.ts`) más `/tmp/dotnote-ui-shell/agents/run.mjs`: perfil temporal (copia de `full.json`), cliente MCP real del SDK de Node hablando con `dotnote mcp --user-data-dir <perfil>` por stdio, una segunda sesión por el socket privado, y capturas reales de la ventana. Recorrido: apagado por defecto → habilitar Projects + propuestas + restaurar → comando por cliente → conexión y lectura (fila verde en el panel y en la lista) → hijo no compartido rechazado → propuesta en cola con el panel plegado → lista y diff → edición local y rechazo por versión vieja → Reject → nueva propuesta aceptada (editor actualizado, revisión guardada, fila ámbar) → casilla de tarea y nota nueva → cambio de estado → redimensionar con teclado y con arrastre real (xdotool) y persistencia → reinicio con restauración (mismos cuadernos y permisos, sin sesiones ni propuestas) → Disable (socket eliminado). Resultado: 16/16 comprobaciones de interfaz OK y 18/19 del lado del cliente (la restante, el orden de `tools/list`, es una diferencia del backend). Capturas Wails (izq.) vs Electron (der.): `/tmp/dotnote-ui-shell/agents/out/cmp-{prefs-agent-off,prefs-agent-on,sidebar-idle,sidebar-activity,sidebar-pending,proposals,review}.png`; el estado “on” de Electron viene de `smoke-agent.cjs` con `DOTNOTE_AGENT_SCREENSHOTS`.
- **Bugs de backend encontrados (no corregidos aquí):**
  1. `internal/adapters/mcpserver/server.go` `ConnectBridge` envía `hello` con el nombre fijo `"MCP client"` antes de `initialize`; Electron conecta en `oninitialized` y usa `getClientVersion().name`. Resultado: el panel muestra “MCP client · proyecto” y nunca “Codex”/“Claude Code” (ni su ícono de color) con un cliente real. Arreglo: conectar al puente tras `initialized` y enviar el nombre del cliente.
  2. `tools/list` devuelve las 8 herramientas en orden alfabético (`read_note` y `search_notes` al final); el spec exige el conjunto, pero Electron las listaba en el orden del spec (`list_notebooks, search_notes, read_note, …`).
- **Sin revisar:** caso de “restaurar al iniciar” con cierre forzado, múltiples ventanas de agente simultáneas con muchas sesiones (scroll del panel) y el arrastre del panel en pantallas con escala distinta de 1.

### 6.1 — Instalación y build de Wails

Se añadió `install.sh`: comprueba Go, Node/npm, Wails CLI, GTK 3 y WebKitGTK 4.1; construye con `wails build -tags webkit2_41`; instala el binario en `~/.local/bin/dotnote`, el icono en `~/.local/share/icons/hicolor/512x512/apps` y el lanzador en `~/.local/share/applications`. Conserva cualquier `dotnote.desktop` previo (incluido Electron) y en caso de colisión crea `dotnote-wails.desktop` con icono distinto. `README-wails.md` documenta dev/build, pruebas y vuelta a Electron.

Verificación en el checkout actual: `npm ci && npm run build`, `go test ./...` y `wails build -tags webkit2_41` correctos. Para reproducir sin archivos previos se usó un clon limpio de la rama; `--user-data-dir` y HOME temporales evitan tocar `~/.config/Dotnote` o el launcher habitual. Se inició y cerró el binario con Node fuera de `PATH`. La prueba de instalación verificó el caso de colisión con lanzador Electron y la creación de `dotnote-wails.desktop`.

## Round-trip Electron ↔ Go

Prueba reproducible: `scripts/roundtrip-electron.sh`. El script crea y elimina perfiles de `/tmp`; no accede a `~/.config/Dotnote`. Genera el bundle del editor Electron (`npm run build` en `app/`), inicia Electron con `--user-data-dir` temporal y, desde la ventana real, guarda una biblioteca con IDs estables, dos cuadernos, adjunto PNG gestionado, papelera, revisiones, plantilla personalizada y campos desconocidos de raíz/nota.

Después usa `scripts/roundtrip-go.go` contra el mismo perfil mediante `appcontext` y los casos de uso reales, tras `CheckElectronLock`, `TryAcquireLock` y snapshot de primer uso. Go edita cuerpo/título, cambia estado, mueve la nota, restaura la nota de la papelera y elimina la plantilla propia. Electron se vuelve a iniciar sobre ese directorio y valida los cambios, el adjunto en disco, revisiones, y preservación de campos desconocidos. Finalmente, con Electron manteniendo abierto el perfil, el helper Go comprueba que `SingletonLock` impide la escritura y compara `notes.json` antes/después.

Resultado: `scripts/roundtrip-electron.sh` — PASS en las cuatro fases (siembra Electron → mutaciones Go → lectura Electron → bloqueo Electron vivo). Se ejecutó en Linux/Wayland; Chromium imprimió un warning no fatal de VA-API (`vaInitialize failed`), sin afectar la prueba. Los directorios temporales se eliminaron al salir.

## Cierre de 6.2 (lista de funciones en la app actual)

Binario con `VITE_CAPTURE_HOOKS=1`, compositor aislado, perfil temporal con `testdata/library/full.json`, llavero privado y proveedor de IA simulado. `parityHooks`: **54/54**.

El perfil se sembró sustituyendo las dos referencias `dotnote-asset:` de `full.json`, que apuntan a adjuntos inexistentes: con ellas el respaldo falla a propósito («cannot back up referenced attachment»). Se corrigió una comprobación que leía la selección de un enlace a rango antes de que la app la aplicara.

Pendientes del recorrido anterior:

| Punto | Estado |
| --- | --- |
| Soltar una nota en otra | verificado con ratón real en Wayland y X11 (tarea 2.7 de paridad) |
| Sugerencias de IA, panel de agentes y propuestas | verificados en la app (improve-inline-ai-context, agent-sounds), con proveedor simulado |
| Respaldo automático, restauración y adjuntos en respaldo | pruebas Go (`usecases/backups`) |
| Exportar con adjuntos relativos | pruebas Go (`markdownio`) |
| Selectores nativos de archivo y carpeta (importar, exportar, adjuntar, guardar adjunto) | **sin verificar**: las pruebas simulan su respuesta |
| Soltar un archivo en una posición exacta del editor | **sin verificar** |

Diferencias con Electron: las 1–7 de Markdown y la de `Xft.dpi` están aprobadas. **Sin aprobación registrada:** las cuatro de menús emergentes (grupo 4.2/4.4: «&» visible en «Library & Backups…», popup que no sale de la ventana, fuente del sistema, posicionado del popover de filtros) y el centrado de los modales en una ventana más estrecha.
