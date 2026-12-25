# testdata

Fixtures y resultados de referencia ("golden") para la implementación Go + Vue + Wails. Los tests Go los comparan para conservar el comportamiento y la compatibilidad de datos durante la migración.

Los fixtures y golden están versionados. Para regenerarlos o cambiar su formato, actualiza primero los tests y casos Go correspondientes y verifica que el diff sea intencional.

## Contenido

`library/` (38 fixtures): `empty`, `sample` (`initialData()` con fecha/IDs fijos), `full` (cuadernos anidados, tags, 4 estados, fijadas, papelera, revisiones, plantillas personalizadas, `sourceTemplateId`, referencias `dotnote-asset:`, campos desconocidos `futureField`/`color` para el round-trip), `edge-limits` (válida en los límites) y 33 `invalid-*` que `validateData` rechaza.

`golden/`:

| Archivo | Qué fija |
|---|---|
| `validation.json` | fixture → válido o mensaje de error exacto de `model.js` |
| `search.json` | consultas (`visibleNotes`) sobre las fixtures → IDs esperados en orden; incluye `options` completas (`notebookId`, `search`, `tag`, `status`, `pinnedOnly`, `order`) |
| `templates.json` | catálogo de 35 plantillas, `applyTemplate` (fecha fija), `renderTemplateTitle`, `stripTemplateInstructions` |
| `workspace-settings.json` | `normalizeWorkspaceSettings`, `updateWorkspaceSettings` (resultado o error), `editorFontFamilyCss`, `normalizeShortcut` |
| `notebooks.json` | `notebookSubtree` y `deleteNotebook` sobre `full` |
| `markdown/NN-*.md/.html/.outline.json` | `renderMarkdown` e `inspectDocument` (29 documentos) |
| `agent/*.json` | `exactPatch`, `setTaskChecked`, `makeAgentProposal`/`readAgentNote` (alcance, versión obsoleta, caducidad 10 min), `queryAgentNotes`, `prepareAgentEdit`, revisiones, `parseNoteReference`/`noteLinkText`, `proposalExcerpt` |

Los casos de error guardan `{ "error": "<mensaje>" }`; los correctos `{ "result": ... }`.

## Notas para las implementaciones Go

- El orden por título usa `localeCompare(..., { numeric: true })` de ICU (sin locale explícito, `en-US`): "2 things" < "10 things", sin distinguir mayúsculas primero. Go necesita un collator equivalente (`golang.org/x/text/collate` con `collate.Numeric`); si hay diferencias inevitables, documentarlas y aprobarlas.
- Búsqueda: `NFKC` + `toLocaleLowerCase` sobre título, cuerpo y tags.
- Longitudes de JS son en unidades UTF-16 (`maxBody`, 200 de excerpt, 180 de título); `query.json` incluye un caso con emoji que lo evidencia.
- HTML de Markdown: las imágenes adjuntas salen como `dotnote-media://local/<id>`; en Go (D5) será `/media/<id>`. Normalizar esa URL al comparar. Cualquier otra diferencia de markdown-it vs goldmark debe aprobarse (tarea 3.1).
- `agent/proposals.json`: las versiones (`version`) son UUID secuenciales inyectados; los tests Go deben pasar la versión que devuelve su propia lectura, no compararla literalmente.
- El HTML de los documentos sin sustituir tiene salto final de línea tal cual lo emite markdown-it.
