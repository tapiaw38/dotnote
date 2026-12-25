# Dotnote — migración de Electron a Go, Vue y Wails

**Estado:** propuesta para revisión · **Plataforma de entrega:** Linux x86-64, Wayland y X11 · **Objetivo:** reemplazar el runtime sin rediseñar Dotnote ni perder datos o funciones.

## Referencia: Sonara

Se toma como referencia `/home/tapia/Workspace/oceanstack/sonara`, no `sonara-legacy`. Sonara usa Go 1.26, Wails v2.15.0 y Vue 3.5 + TypeScript + Vite. En `main.go` embebe `frontend/dist` y `build/appicon.png`; `internal/app/run.go` concentra el arranque Wails; `frontend/src/` separa componentes, vistas y composables; `install.sh` construye con `wails build -tags webkit2_41`. Los métodos enlazados y los eventos de Wails son el patrón para sustituir el IPC de Electron. La propuesta parte de las mismas versiones, fijadas en manifiestos y lockfiles, previa verificación de toolchain y dependencias en Linux.

Se replica la estructura y el flujo de compilación, no los módulos de audio, el servidor de Sonara ni su base SQLite. Dotnote mantiene JSON en esta fase para reducir el riesgo de pérdida de datos y permitir una vuelta a Electron. No se añade sincronización, servidor web, autenticación ni soporte para otras plataformas en este cambio. Sonara no se modifica.

## Arquitectura propuesta

| Capa | Responsabilidad | Referencia en Dotnote actual |
|---|---|---|
| `main.go`, `wails.json`, `build/` | Binario de escritorio, recursos embebidos, icono Orbit, configuración de desarrollo y distribución | `app/main.js`, `app/Dotnote`, `app/assets/icons/` |
| `internal/app/` | Ciclo de vida, instancia única, comandos de ventana, diálogos nativos, métodos enlazados y eventos; DTO tipados | `app/main.js`, `app/preload.js`, `app/app-menu.js` |
| `internal/library/`, `internal/storage/`, `internal/markdown/` | Modelo, validación, búsquedas, revisiones, perfil JSON, importación/exportación, adjuntos, backups y render seguro | `app/model.js`, `app/store.js`, `app/note-query.js`, `app/markdown.js`, `app/library-*.js`, `app/attachment-*.js`, `app/automatic-backup.js` |
| `internal/ai/`, `internal/agent/` | Proveedores y credenciales; socket local, revisión de propuestas y CLI MCP por stdio | `app/ai-provider.js`, `app/agent-bridge.js`, `app/agent-core.js`, `app/agent-mcp.cjs` |
| `frontend/` | Vue 3 + TypeScript, vistas y composables, componentes, CSS e iconos actuales. CodeMirror 6 conserva extensiones y estado por nota | `app/index.html`, `app/renderer.js`, `app/*-ui.js`, `app/editor-*.js`, `app/styles.css` |

Vue usa un adaptador tipado sobre los bindings generados de Wails, no un reemplazo genérico de `window.dotnote`. Go es la autoridad para datos y escrituras; Vue maneja selección, navegación, edición local y guardado diferido. Las mutaciones son específicas (nota, cuaderno, preferencias, restauración), serializadas y confirmadas por el backend; un fallo deja el borrador pendiente y visible, no como guardado. Los eventos de respaldo y actividad se emiten desde Go con datos acotados y se desuscriben al desmontar la vista. No se requiere Node.js ni Vite en el equipo que ejecuta el binario final.

## Requisitos y criterios de aceptación

### R1. Perfil y vuelta a Electron

- Respetar `XDG_CONFIG_HOME` (por defecto `~/.config`), el perfil `Dotnote` y un argumento explícito `--user-data-dir` para QA. Conservar el comportamiento de `Margen`: no mezclar perfiles ni sobrescribir Dotnote; si no se puede renombrar Margen, ofrecer seguir con el perfil antiguo sin inicializar encima. Las pruebas y previews usan perfiles aislados.
- Antes del corte, cerrar Electron de forma ordenada y migrar primero una copia de prueba. En el primer uso real de Wails, crear un snapshot de recuperación local y versionado antes de escribir, validar notas, cuadernos, preferencias y adjuntos, y bloquear aperturas concurrentes de Wails sobre el mismo perfil. El lanzador de transición debe impedir escribir en un perfil ocupado por Electron; si no se puede establecer exclusión verificable con el binario anterior, Wails solo se habilita sobre una copia hasta el corte. No compartir el perfil entre runtimes activos.
- Preservar IDs y enlaces `dotnote:`, fechas, jerarquía, tags, estados, notas fijadas, papelera, revisiones, plantillas personalizadas y referencias a las integradas. Mantener `notes.json`, `appearance.json`, `onboarding.json`, `workspace-settings.json`, `attachments/` y `backup-settings.json` interoperables; conservar campos no reconocidos en las escrituras. Una biblioteca inválida o faltante en un perfil existente no se reemplaza con datos de ejemplo. Escrituras atómicas y permisos de usuario.
- **Aceptación:** con una copia representativa de Electron, Wails abre datos y preferencias, modifica una nota, reinicia y conserva el cambio. Electron vuelve a abrir esa misma copia, incluidos los cambios de Wails y sus adjuntos. Repetir con arranque interrumpido, archivo corrupto, `Margen`, doble apertura y recuperación desde snapshot. El rollback no requiere perder ediciones nuevas: cerrar Wails y volver al lanzador anterior; usar snapshot solo si hace falta recuperar.

### R2. Paridad de la interfaz y del editor

- Preservar las tres columnas, tamaños persistentes, temas, navegación/historial, Quick Open, menús, atajos personalizables y onboarding. Mantener filtros por estado/etiqueta, búsqueda acotada por cuaderno (incluidos los descendientes), sintaxis de búsqueda, criterios de orden y ordenamiento de fijadas.
- Mantener edición, vista previa y dividida, Markdown y enlaces a encabezados, formato, deshacer aislado por nota, revisiones, arrastre de enlaces, pegado de imágenes y autosave. La previsualización no ejecuta HTML, no carga imágenes remotas ni permite leer rutas arbitrarias. Usar CodeMirror sin que Vue destruya el editor en cada guardado.
- Mantener el catálogo actual de 35 plantillas, sus grupos, indicadores `Active`, buscador `Filter`, vista vacía y Markdown de previsualización. Mantener `Ctrl+N` contextual y las plantillas personalizadas. Las capturas vigentes de Dotnote (`preview-templates-current.png` y capturas frescas del paquete Electron) son la referencia, no las capturas históricas ni un nuevo rediseño.
- **Aceptación:** comparar capturas de ambos runtimes con mismo perfil de prueba, viewport y tema: notas, filtros aplicados, vista dividida, Plantillas sin selección y con vista previa, y Preferencias. En Wayland y X11 verificar foco, IME/acentos, arrastre, portapapeles, redimensionado y atajos. Documentar y aprobar diferencias nativas que no comprometan el flujo.

### R3. Biblioteca, adjuntos y respaldos

- Conservar formatos, versiones y límites actuales de importación, exportación y respaldo. La restauración pide confirmación, crea un respaldo de recuperación antes de sustituir datos y rechaza adjuntos dañados. Copiar blobs administrados sin modificar el origen, mantener identificadores existentes y producir enlaces relativos en exportaciones portables.
- Servir únicamente imágenes locales administradas mediante una ruta controlada del servidor de recursos embebido de Wails; validar ID, tipo y contenido, sin exponer el perfil ni aceptar rutas de disco. Los demás archivos se guardan mediante diálogo. Si WebKitGTK no soporta una interacción de drop existente, resolverla con un adaptador de plataforma y probarla antes del corte.
- Conservar la propiedad de la carpeta de respaldo automático (`owner` y marcador), su formato, guardados agrupados y el vaciado seguro al cerrar. No escribir sobre la última copia válida si falta la biblioteca, se desconecta el destino o la carpeta pertenece a otro perfil.
- **Aceptación:** round-trip de backups reales anonimizados, con y sin adjuntos, en ambos sentidos Electron ↔ Wails. Probar referencias en papelera, revisiones y plantillas; importación sin seguir symlinks; restauración fallida; y desconexión del destino sin pérdida de la última copia.

### R4. IA y agentes locales

- Mantener Anthropic y OpenAI, modelos configurados, reescritura con revisión previa, sugerencias opt-in y cancelación. Solicitar reingreso de claves: no asumir interoperabilidad con `safeStorage` de Electron; conservar su archivo intacto para rollback. Wails usa el almacén de credenciales del SO mediante una biblioteca mantenida, sin fallback a texto plano; las sugerencias permanecen desactivadas hasta nueva habilitación. Si el almacén no está disponible, falla la integración, no la biblioteca.
- Adoptar un subcomando `dotnote mcp` por stdio, como patrón de Sonara, detrás del mismo modelo de permisos de Dotnote: socket Unix privado, apagado al arrancar, cuadernos explícitos y sin herencia, propuestas sin escrituras hasta aprobación humana y validación de versiones. No exponer plantillas personalizadas, papelera ni adjuntos. Mostrar un comando de reconexión para clientes existentes y no modificar sus configuraciones automáticamente.
- **Aceptación:** probar proveedor simulado y cliente MCP real sin credenciales ni acceso externo; comprobar pérdida de acceso al cerrar/desactivar, alcance de cuadernos, rechazo de propuestas obsoletas y ausencia de claves o contenido sensible en logs, eventos y backups.

### R5. Compilación y launcher

- Documentar `wails dev -tags webkit2_41`, `wails build -tags webkit2_41`, `go test ./...`, instalación reproducible del frontend y chequeo de tipos. Replicar el patrón de Sonara para GTK 3/WebKitGTK 4.1, no sus dependencias de audio. Incluir el escritorio `dotnote.desktop` con el icono Orbit y conservar identidad de ventana y agrupación del launcher.
- **Aceptación:** generar el binario desde checkout limpio; instalar junto al legado en un entorno de QA; verificar que el acceso abre el binario probado y muestra su icono, y que puede volver a apuntar al anterior. Validar que el paquete de producción funciona sin procesos de Node.js ni servidor Vite. No sustituir la entrada habitual si fallan los requisitos R1–R5.

## Fases y puertas de salida

- [ ] **1. Prototipo de escritorio.** Montar esqueleto Go/Wails/Vue, bindings y assets embebidos; probar WebKitGTK, pegado de imágenes, arrastre nativo, menús/ventana y launcher en Wayland/X11. Resolver diferencias de plataforma antes de portar pantallas completas.
- [ ] **2. Núcleo y compatibilidad.** Crear fixtures sintéticos desde los formatos actuales; portar almacenamiento, validación, búsqueda, Markdown, adjuntos y backups. Automatizar escenarios cruzados con Electron y pruebas de fallo de E/S antes de abrir datos reales.
- [ ] **3. Interfaz y editor.** Portar la navegación y vistas Vue, integrar CodeMirror, probar guardado/edición y comparar capturas. Usar `app/scripts/smoke-editor.cjs`, `smoke-drag.cjs`, `smoke-attachments.cjs` y `smoke-backup.cjs` como inventario de escenarios, no como herramientas Wails directas.
- [ ] **4. Integraciones.** Portar IA y MCP, probar credenciales simuladas, aislamiento, propuestas y reinicio con `smoke-ai.cjs` y `smoke-agent.cjs` como referencia. Documentar reconexión y reingreso de claves.
- [ ] **5. Piloto y corte.** Verificar contra una copia del perfil real autorizada, tomar snapshot de recuperación, cerrar Electron y conmutar el launcher solo después de aprobar paridad y ensayar rollback. Conservar el binario de Electron durante el piloto.

**Decisiones pendientes del prototipo:** confirmar soporte WebKitGTK de pegado y drag/drop en ambos compositores y seleccionar la integración de almacén de credenciales que funcione en las sesiones Linux soportadas. Estas verificaciones son puertas de entrega, no permisos para quitar funciones del alcance.
