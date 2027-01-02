# Errores y mejoras de mobile: revisión del 01/01/2027

Estado: borrador para revisar. Alcance: solo la app del celular (Capacitor sobre el frontend Vue, `frontend/src/mobile.ts` y `layouts/MobileShell.vue`), salvo donde se aclara que un cambio también toca escritorio.

Las rutas de este documento salen del código de `main` (v0.8.1). Lo marcado como **(inferido)** no se probó en un dispositivo y hay que verificarlo antes de implementar.

## Resumen

| # | Tema | Tipo | Tamaño |
|---|---|---|---|
| 1 | Check y botones desalineados en Sync y AI | Error | Chico |
| 2 | Bottom sheets que no se cierran al arrastrar | Error | Mediano |
| 3 | Redimensionar imágenes y diagramas Mermaid | Mejora | Grande |
| 4 | Insertar y pegar imágenes en mobile | Mejora | Mediano |
| 5 | Compartir una nota con una IA | Mejora | Chico |
| — | Notificaciones y websockets | Fuera de alcance | — |

Orden sugerido: 1, 2, 5, 4, 3.

---

## 1. Check y botones desalineados en Sync y AI

### Lo que se ve

Captura del 02/01 en Preferencias > Sync (Android):

- El checkbox de compresión aparece solo, centrado y sin su texto ("Compress images before uploading"), con la explicación debajo.
- Los botones de **Unused images** (Refresh, Delete unused images) y los de la cuenta (Sync now, Show recovery code, Turn off, Delete cloud copy) quedan alineados a la derecha y se parten en filas de distinto ancho.
- El texto de compresión dice "The originals on this computer stay unchanged", que en un teléfono no corresponde.

Segunda captura, en Preferencias > AI (Android): los botones Remove key, Test connection y Save & use quedan a la derecha con espacio vacío a la izquierda. Es el mismo patrón.

Los tres puntos de la lista ("check en configuración de sync", "en sync también está desalineado el check" y "botones en unused images") se tratan como un solo problema de layout.

### Causa

- **Checkbox:** `components/preferences/PrefSyncCompression.vue` usa su propia clase `compression-label` en vez de la clase compartida `preference-check`. Por eso le aplica la regla general `dialog input, dialog select { width: 100% }` de `styles/app/08-dialogs.css:14`. El checkbox ocupa todo el ancho (tiene `flex: none`), queda centrado y empuja el texto fuera de la fila. Las demás preferencias con checkbox (`PrefAiSuggestions.vue`, `PrefTerminal.vue`, `PrefAgentBridge.vue`) usan `preference-check`, que fija `width: auto` (`08-dialogs.css:32` y `:46`). Es probable que en escritorio pase lo mismo **(inferido)**.
- **Botones:** `.dialog-actions` está definido para escritorio como `display: flex; justify-content: flex-end` (`styles/app/10-workspace.css:64`). En mobile no hay una regla propia para las acciones de preferencias, así que se alinean a la derecha y cortan en filas desparejas. No hay un componente de grupo de botones: cada pantalla escribe su propio `<div class="dialog-actions">`, y todas heredan esa regla. Lo usan `PrefSyncActive.vue` (dos grupos seguidos, con `prefSync.css` separándolos), `PrefSyncUnused.vue` y `PrefAiProvider.vue` (Remove key, Test connection, Save & use). Además, dentro de `.dialog-actions` la clase `danger` solo cambia el color al pasar el mouse (`styles/app/05-editor-toolbar.css:33`), así que en el teléfono "Delete cloud copy" se ve como un botón común.

### Cambio

1. En `PrefSyncCompression.vue`, usar `<label class="preference-check">` y borrar el estilo scoped `compression-label`.
2. Agregar en `styles/mobile/07-preferences.css` una regla para `.mobile-app .preference-content .dialog-actions`: una grilla de dos columnas iguales (`grid-template-columns: repeat(2, minmax(0, 1fr))`), botones a todo el ancho de su celda, texto centrado y que pueda partirse en dos líneas. Un botón suelto, el último de un número impar, ocupa las dos columnas. Walter pidió dos por fila, con el mismo ancho y alineados, porque uno por fila quedaba feo.
   - **Propuesta, a confirmar:** el botón `primary` (por ejemplo "Save & use") va solo en su fila, a todo el ancho y al final del grupo. En AI quedaría Remove key y Test connection arriba, y Save & use abajo.
   - **Propuesta, a confirmar:** los botones `danger` ("Delete cloud copy", "Delete unused images") se muestran en rojo (`--error-ink`) también sin pasar el mouse, y "Delete cloud copy" queda separado del resto, en su propia fila al final.
   - Como la causa es una sola clase compartida, la regla arregla Sync, Unused images y AI a la vez, sin tocar los componentes.
3. Cambiar el texto de compresión según la plataforma: "on this device" en mobile, "on this computer" en escritorio (con `usePlatform().isMobile`). Los textos siguen en inglés.
4. Revisar con la misma regla las otras pantallas de preferencias que usan `.dialog-actions` en mobile (Backup, Publishing, Local API) para no dejar otra pantalla desalineada.

### Criterios de aceptación

- El checkbox queda a la izquierda con su texto al lado, en mobile y en escritorio.
- En Sync y en AI, cada grupo de botones ocupa el ancho completo en filas parejas de dos, sin espacio vacío a la izquierda.
- El texto de compresión dice "device" en el teléfono.
- `make check-arch` pasa (sin comentarios en CSS).

---

## 2. Bottom sheets que se cierran al arrastrar

### Lo que se ve

El menú de información (botón `info` al lado del ojo en `MobileNote.vue`) y el menú largo de una nota (Pin to top, Move to…, Duplicate, Copy Markdown link) suben como bottom sheet hasta la mitad de la pantalla y muestran la rayita arriba, pero al bajarlos con el dedo no se cierran. Según Walter, solo se cierran con la X.

### Qué hay hoy

No hay un componente de bottom sheet. Hay tres piezas distintas que en mobile se ven como sheet solo por CSS:

| Pieza | Dónde se usa | Cómo se ve como sheet | Cerrar hoy |
|---|---|---|---|
| `components/modals/ModalForm.vue` (`<dialog id="workspaceDialog">`) | Menú largo de nota y cuaderno (`MobileContextMenu.vue`), Move to, renombrar, confirmaciones, unas 24 pantallas | `styles/mobile/02-dialogs.css`: fijo abajo, bordes redondeados arriba | X, botón atrás de Android |
| `components/common/DnActionMenu.vue` (`.dn-action-root`) | Menú de información de la nota (`MobileNote.vue`), otros menús de acciones | Mismo archivo CSS | Tocar afuera (`MobileMenuBackdrop.vue`), botón atrás |
| `components/common/DnMenu.vue` (`.dn-select-panel`), usado por `DnDropdown.vue` | Selectores | Mismo archivo CSS | Tocar afuera, botón atrás |

- La rayita es un `::before` decorativo en `02-dialogs.css` para las tres piezas. No tiene ningún gesto asociado, y por eso arrastrar no hace nada.
- El botón atrás de Android ya funciona para las tres: `composables/useMobileNavigation.ts` (`closeTopLayer`) cierra el menú flotante de más arriba o dispara `cancel` sobre el último `dialog[open]`.
- `ModalForm` no cierra al tocar afuera: el `<dialog>` no escucha clics sobre su fondo.
- Que el menú de información "solo cierre con la X" no coincide con el código, porque `DnActionMenu` no tiene X y sí cierra al tocar el fondo. Hay que probarlo en el teléfono **(inferido: puede que Walter se refiera al menú largo, que sí es un `ModalForm`)**.

### Cambio

Un solo comportamiento para las tres piezas, así todos los sheets actúan igual:

1. **Composable `composables/useSheetDismiss.ts`** que recibe el elemento del sheet, un callback `close` y si está bloqueado (`locked`). Solo se activa con `usePlatform().isMobile`.
   - **Arrastrar para cerrar:** escucha `pointerdown` en la zona del handle y en el borde superior del sheet, y también en el contenido cuando su `scrollTop` es 0. Mientras el dedo baja, mueve el sheet con `transform: translateY(...)` y baja la opacidad del fondo. Al soltar, cierra si bajó más de un 25% de su alto o si la velocidad supera ~0,5 px/ms. Si no, vuelve a su lugar con una transición corta.
   - **Tocar afuera:** en `ModalForm`, cerrar cuando el clic cae sobre el propio `<dialog>` (el fondo) y no sobre su contenido. `DnActionMenu` y `DnMenu` ya lo hacen con el backdrop.
   - **Botón atrás:** se mantiene como está en `closeTopLayer`.
   - Si `locked` es verdadero (por ejemplo, una operación en curso en `ModalForm`), el sheet no se mueve ni se cierra.
   - Con `prefers-reduced-motion`, cerrar sin animación.
2. **Handle real:** reemplazar el `::before` por un elemento `<div class="sheet-handle" aria-hidden="true">` con un área táctil de al menos 44 px de alto, renderizado por las tres piezas solo en mobile. El estilo visual (36×4 px, color `--muted`) queda igual.
3. **Aplicarlo** en `ModalForm.vue`, `DnActionMenu.vue` y `DnMenu.vue`. Quedan afuera los diálogos de pantalla completa: `#settingsDialog` y los `ModalForm` que `02-dialogs.css` ya muestra a pantalla completa (template picker, link picker, revisiones, AI edit), y `ZoomViewer`.
4. Que el gesto no compita con el scroll: si el contenido del sheet tiene scroll y no está arriba de todo, arrastrar hacia abajo hace scroll y no cierra.

### Criterios de aceptación

- El menú de información, el menú largo de nota y cuaderno, Move to y un selector se cierran al bajarlos con el dedo, al tocar afuera y con el botón atrás.
- Un arrastre corto devuelve el sheet a su lugar.
- Un sheet con lista larga hace scroll normal y solo se cierra al arrastrar desde el handle o con la lista arriba de todo.
- Tests de `useSheetDismiss` con eventos de puntero simulados (umbral de distancia, velocidad, `locked`, contenido con scroll).

---

## 3. Redimensionar imágenes y diagramas Mermaid

### Qué hay hoy

- **El tamaño ya se guarda en el Markdown.** `frontend/src/editor/imageSize.ts` lee tokens `w:` y `h:` dentro del texto alternativo: `![foto w:240](…)` o `![foto w:50%](…)`. También respeta `width` y `height` de `<img>` en HTML. Lo usan los widgets del editor (`imageWidgets.ts`, `imageWidgetTypes.ts`) y la vista previa (`composables/useNotePreview.ts` con `sizeRenderedImages`). `docs/editor.md` explica que solo se usa CSS, sin medir el DOM, y que las alturas en porcentaje se ignoran.
- **El editor ya tiene tamaños fijos.** `editor/imageToolbar.ts` muestra Auto, Small (`w:240`), Half (`w:50%`) y Full (`w:100%`) cuando el cursor está dentro de una imagen. No hay handles para arrastrar.
- **Mermaid no tiene tamaño.** `preview/diagramService.ts` dibuja cada diagrama en un `<iframe srcdoc>` aislado con `width: 100%` y `max-width` igual al ancho natural del SVG. El iframe no recibe toques ni teclado (`docs/preview.md`), así que un handle tendría que ir en el contenedor de afuera. En el editor, Mermaid se muestra como código.

### Decisión propuesta

- **Se guarda solo el ancho** (`w:`), en píxeles o porcentaje. El alto siempre se calcula para mantener la proporción. Así no hay que guardar nada nuevo y el archivo sigue siendo Markdown legible en otras apps (que muestran `w:240` como parte del texto alternativo).
- **Mermaid usa el mismo token en la línea de apertura del bloque:** ` ```mermaid w:480 ` o ` ```mermaid w:60% `. Hay que confirmar que `editor/fenceLanguage.ts` y el resaltado toman solo la primera palabra como lenguaje **(inferido)**. Otros visores de Markdown ignoran lo que sigue al lenguaje.

### Cambio

**Escritorio (editor y vista previa):**

1. Handles en las esquinas inferiores de la imagen (y del contenedor de un diagrama en la vista previa) al pasar el mouse o seleccionarla. Arrastrar cambia el ancho en vivo, con el alto automático.
2. Al soltar, se escribe `w:NNN` en el texto alternativo (o en la línea del bloque Mermaid) con la misma función `withSize` que usa `imageToolbar.ts`, que conviene mover a `imageSize.ts` para compartirla. Un solo cambio en el historial, para que Deshacer lo revierta de una vez.
3. Con Shift, redondear a porcentajes (25, 50, 75, 100%). Doble clic en el handle vuelve a Auto.
4. En la vista previa, el cambio se aplica al texto de la nota. Si la nota es de solo lectura (revisiones, papelera), no se muestran handles.

**Mobile:**

1. Sin handles: con el dedo son difíciles de agarrar y chocan con el scroll.
2. Mantener presionada una imagen o un diagrama, en el editor o en la vista previa, abre un bottom sheet (el del punto 2) con Auto, Small, Half y Full, y "Open image" (el `ZoomViewer` que ya existe).
3. Los mismos tamaños que el toolbar de escritorio, para que una nota se vea igual en los dos lados.

**Exportar:** `preview/exportRenderer.ts` tiene que respetar `w:` en imágenes y diagramas al exportar HTML o PDF.

### Criterios de aceptación

- Redimensionar en escritorio deja `w:` en el Markdown y Deshacer lo revierte en un paso.
- La misma nota se ve con el mismo ancho en el editor, la vista previa, mobile y la exportación.
- Un diagrama Mermaid con `w:` se dibuja con ese ancho y el SVG no se deforma.
- Tests de `imageSize.ts` para el token en bloques Mermaid y de la función compartida `withSize`.

---

## 4. Insertar y pegar imágenes en mobile

### Qué hay hoy

- La barra de formato (`components/mobile/MobileFormatBar.vue`) tiene "Add photos", que abre el selector de archivos del sistema (`utils/pickFiles.ts`, `accept="image/*"`).
- "Paste image" está oculto en mobile: `MobileNote.vue` lo saca del menú con `unsupported = new Set(['export', 'pasteImage'])`.
- El editor sí toma imágenes que llegan por el evento `paste` (`usePasteAttachments` en `MarkdownEditorHost.vue`). Queda por probar si el teclado de Android (por ejemplo, pegar una captura desde el portapapeles de Gboard) entrega el archivo por ese evento **(inferido)**.

### Cambio

1. **Botón "Paste image" en la barra de formato**, al lado de "Add photos". Usa el `attachCommands.pasteImage` que ya existe (`navigator.clipboard.read()`). Si el WebView de Android no permite leer imágenes del portapapeles **(inferido: depende de la versión del WebView)**, el botón no se muestra y solo queda el pegado desde el teclado.
2. **Compartir a Dotnote desde la galería u otra app** (share target de Android): al compartir una o varias imágenes, Android ofrece Dotnote. La app abre el selector de notas, con la nota abierta primero, y agrega las imágenes al final de la nota elegida o en el cursor si ya estaba editando.
   - Necesita un `intent-filter` `ACTION_SEND` / `ACTION_SEND_MULTIPLE` con `image/*` en el manifest de Android, que vive en el repo `dotnote-app`, y un plugin de Capacitor que pase el intent al frontend. Elegir el paquete o escribir un plugin propio es una decisión de Walter. Este spec no instala nada.
   - También puede recibir texto (`text/plain`) para crear una nota nueva, como mejora opcional.
3. **Opción "Take photo"** en "Add photos", con `capture="environment"` en el input, así abre la cámara sin plugin.
4. **Compresión:** todas las imágenes que entran por estas vías pasan por la misma compresión del spec de la rama `docs/spec-compresion-imagenes` (`design/cloud-sync/compresion-imagenes.md`): se comprime antes de cifrar y subir.

### Criterios de aceptación

- Desde la galería se puede compartir una foto a una nota sin abrir Dotnote antes.
- Con una imagen en el portapapeles, se puede pegar desde la barra o desde el teclado.
- Las imágenes insertadas desde mobile quedan como adjuntos con su link relativo, igual que en escritorio.

---

## 5. Compartir una nota con una IA

### Contexto

En escritorio, la IA lee las notas con el MCP local. En la nube no puede haber un MCP porque las notas están cifradas de extremo a extremo, y el servidor no ve su texto. En el teléfono la nota está descifrada, así que la forma de pasarla a una app de IA es compartir su texto desde el propio dispositivo.

Hoy el menú largo de una nota (`MobileContextMenu.vue`) solo tiene "Copy Markdown link", que copia un link `dotnote:` que solo funciona dentro de la app. `composables/useNoteCopy.ts` ya tiene `copyPublishedLink` para notas publicadas (`note.published.url`).

### Cambio

En `noteActions()` de `MobileContextMenu.vue`:

1. **"Share"**: abre el menú de compartir de Android con el Markdown completo de la nota (título como asunto, cuerpo como texto). Sirve para mandarla a ChatGPT, Claude, Gemini o cualquier otra app.
   - El WebView de Android no implementa `navigator.share` **(inferido)**, así que hace falta el plugin oficial `@capacitor/share` o uno propio en `dotnote-app`. Instalarlo es decisión de Walter.
2. **"Copy content"**: copia el Markdown completo al portapapeles con el mensaje "Note copied." (en `useNoteCopy.ts`, junto a los otros).
3. **"Copy public link"**: solo aparece si la nota ya está publicada. Usa `copyPublishedLink`.
4. "Copy Markdown link" queda, más abajo en la lista.

**Imágenes:** se comparte solo el texto. Los links a adjuntos quedan como están, porque son rutas relativas que la IA no puede abrir. Compartir también las imágenes como archivos queda para después.

**Privacidad:** el texto sale del teléfono solo cuando la persona elige compartir o copiar. Dotnote no lo manda a ningún servidor.

### Criterios de aceptación

- Desde el menú largo, "Share" abre el menú de Android con el texto de la nota.
- "Copy content" deja el Markdown completo en el portapapeles.
- "Copy public link" aparece solo en notas publicadas.

---

## Fuera de alcance

- **Notificaciones y websockets en mobile** (avisos en segundo plano, reconexión automática). Walter pidió dejarlo para otro spec. Nota para ese spec: Android corta los websockets en segundo plano, así que los avisos tendrían que ir por push y el websocket solo con la app abierta.
- Rediseño visual de las pantallas. Se mantiene el estilo actual, como pide `AGENTS.md`.

## Reglas de implementación

- Textos de UI y errores en inglés. Sin comentarios en código ni CSS (`make check-arch`).
- Componentes con su `Component.types.ts`, composables en `composables/`, y tests por capa según `AGENTS.md`.
- Probar en Android con un perfil temporal, nunca con `~/.config/Dotnote`.

## Preguntas abiertas

1. **Menú de información:** ¿el que solo cierra con la X es el menú largo de la nota (`ModalForm`) o el de información (`DnActionMenu`)? Cambia dónde está el error, aunque la solución del punto 2 cubre a los dos.
2. **Plugins nativos:** compartir a Dotnote (punto 4) y compartir desde Dotnote (punto 5) necesitan plugins de Capacitor en `dotnote-app`. ¿Preferís los oficiales o uno propio?
3. **Token de tamaño en Mermaid:** ¿te sirve ` ```mermaid w:480 `, o preferís otra forma?
4. **Imágenes al compartir con IA:** ¿alcanza con el texto por ahora?
