# Verificación de tareas pendientes (2.7, 9.2, 9.3, 10.2, 13.1)

Fecha: 2026-12-22. Todas las pruebas usaron perfiles temporales bajo `/tmp`, nunca `~/.config/Dotnote` ni credenciales/cuenta reales. Los perfiles temporales se eliminaron al terminar.

## 2.7 — Drag out, drop interno, payloads y terminal real

- E2E suite completa (54/54): `drag: notes drag out as a plain-text Markdown link` verificó `text/plain = [Title](dotnote:<uuid>)` y `drag: notebook drags out with name, ID and uri-list` verificó `text/plain = Name (<uuid>)` y `text/uri-list = dotnote:<uuid>`.
- E2E drop interno (`drag: dropping a note on the editor inserts a link`): PASS; inserta el link `dotnote:` en el punto de drop.
- Arrastre real en X11 con la app `dotnote-e2e` (perfil `/tmp/dotnote-drag`, copia de `full.json`) sobre terminales reales instalados:
  - **Terminator 2.1.6** (`/tmp/dropped2.txt`): recibió `dotnote:a0000000-0000-4000-8000-000000000007`.
  - **Konsole 26.12.0** (`/tmp/dropped3.txt`): recibió `dotnote:a0000000-0000-4000-8000-000000000007`.
- Resultado: ambos terminales reales prefieren el target `text/uri-list` ofrecido por WebKitGTK frente a `text/plain`; por tanto el terminal recibe el URI `dotnote:<id>`, no el Markdown `[Title](dotnote:<id>)` que exige el escenario de spec. El payload `text/plain` correcto sí está presente en el DataTransfer (E2E). **Tarea 2.7 queda sin marcar** por esta discrepancia real de terminal/WebKitGTK.

## 9.2 — Ventana --capture en X11 y Wayland

- **X11 real** (`DISPLAY=:0`, Xwayland, `GDK_BACKEND=x11`, perfil `/tmp/dotnote-capture-x11` con `sample.json`):
  - `--quick-note` abrió ventana `Quick note`; texto `"Fictional X11 capture body"` guardado como nota nueva (4 notas, nota `fictional x11 capture body` presente).
  - Segundo `--quick-note` cerrado vacío con Escape: sigue habiendo 4 notas (nota vacía descartada).
- **Wayland real** (`WAYLAND_DISPLAY=wayland-0`, compositor `mango`, `GDK_BACKEND=wayland`, perfil `/tmp/dotnote-capture-wayland` con `sample.json`):
  - `--quick-note` abrió ventana de captura; `wtype` escribió `"Fictional Wayland capture body"` y Escape guardó la nota (4 notas, cuerpo conservado).
  - Segundo `--quick-note` cerrado vacío con `wtype -k Escape`: sigue habiendo 4 notas.
- Ambos perfiles temporales borrados. **9.2 verificada y completada**.

## 9.3 — GlobalShortcuts y fallback

- Portal XDG real en la sesión (`org.freedesktop.portal.Desktop`): no expone la interfaz `org.freedesktop.portal.GlobalShortcuts` (solo están disponibles, entre otras, Screenshot, FileChooser, ScreenCast, GlobalShortcuts ausente); los backends instalados son `gtk.portal` y `wlr.portal`, ninguno soporta GlobalShortcuts. No es posible verificar registro/activación contra un portal real en este entorno.
- D-Bus de test privado (`dbus-run-session`):
  - Sin portal: `Register` devuelve `available=false` y los comandos fallback `dotnote --toggle-window --user-data-dir ...` y `dotnote --quick-note --user-data-dir ...` (log en `design/evidence/shortcuts-verify.log`).
  - Con portal falso `org.freedesktop.portal.GlobalShortcuts` en el bus de test: `Register` devuelve `available=true`, registra los dos shortcuts (`show-hide`, `quick-note`) con sus triggers y las señales `Activated` disparan ambos handlers (`FAKE_PORTAL_ACTIVATED show-hide`, `FAKE_PORTAL_ACTIVATED quick-note`).
- Resultado: la ruta de registro/activación funciona en bus de test y el fallback funciona sin portal; falta un compositor real que exponga `GlobalShortcuts`. **9.3 queda sin marcar** por ausencia del portal real GlobalShortcuts en el entorno.

## 10.2 — Export PDF desde la app (perfil temporal)

- Verificación con `appcontext` real sobre perfil temporal `/tmp/dotnote-pdf-verify` (migrado desde JSON, nota ficticia `Fictional PDF Verification`), invocando `ExportAPI.ExportNotePDF`:
  - **A4**: `Pages: 1`, `Page size: 595 x 842 pts (A4)`, `File size: 608883 bytes`.
  - **Letter**: `Pages: 1`, `Page size: 612 x 792 pts (letter)`, `File size: 608833 bytes`.
  - `pdftotext` contiene `Fictional PDF Verification`, `This fictional note verifies A4 and Letter PDF export.`, `func VerifyPDF() string { return "fictional-content" }`, tabla `Key/Value result/verified` y la ecuación.
  - Capturas de página 1: `design/evidence/pdf-A4.png`, `design/evidence/pdf-Letter.png`; log: `design/evidence/pdf-export.log`.
- Perfil temporal eliminado. **10.2 verificada y completada**.

## 13.1 — Integración post-SQLite

- `go build ./...`, `go vet ./...`, `go test ./...` OK.
- `cd frontend && npm run build` OK; `npm run test:editor`, `npm run test:preview`, `npm run test:services`, `npm run test:modal` OK.
- Suite E2E completa en perfil temporal `/tmp/dotnote-e2e-canonical` (copia de `testdata/library/full.json` como `notes.json`, migración inicial a `library.sqlite`, `VITE_CAPTURE_HOOKS=1`, mock IA local en `127.0.0.1:8777`, fixtures temporales): **54/54 OK**.
  - `notes.json` permaneció byte-por-byte igual (SHA-256 verificado); se creó `library.sqlite` y backup fechado; el perfil se eliminó al final.
- Verificación de migración/reopen/backup restore y runtime que ignora el JSON archivado mediante tests Go de integración (`sqliteindex` y `backups`), incluyendo DB corrupta restaurada desde snapshot SQLite y regeneración FTS/conteos.
- **13.1 verificada y completada**.
