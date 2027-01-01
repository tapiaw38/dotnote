# Front mobile: Dotnote para iOS y Android

**Estado:** propuesta para revisión · **Parte de:** [spec](spec.md) (R9) · **Core y sync:** [implementacion.md](implementacion.md)

La app mobile es el mismo frontend de `frontend/` (Vue 3.5, TypeScript, Pinia, CodeMirror 6, Vite) empaquetado con Capacitor, y habla con el core en Go compilado con `gomobile` (sección 7 de la implementación). No es un rediseño: se adapta el layout a pantallas chicas y táctiles y se esconde lo que no existe en el teléfono.

## 1. Decisiones y preguntas

**Decidido:** Capacitor con el frontend Vue actual; core en Go como plugin nativo; funciona sin conexión; el sync y la AI son los de [spec](spec.md). La suscripción se compra y se cambia en el panel de Dotnote Core, no dentro de la app (D14 del spec).

**Abierto:**

| # | Pregunta | Recomendación |
|---|---|---|
| M1 | ¿Tablet en la primera versión? | Sí con el layout de dos paneles que ya sale del diseño responsive; sin trabajo específico de iPad. |
| M3 | ¿Sync en segundo plano? | No en la primera versión: sync al abrir, al volver al primer plano, después de guardar y con pull-to-refresh. |
| M4 | ¿Modo Vim en mobile? | No; se esconde la opción. |
| M5 | ¿Builds de iOS? | Necesitan macOS, Xcode y cuenta de Apple Developer. Proponer un runner `macos-latest` en CI y firmar a mano las primeras versiones. |
| M6 | ¿Versión mínima? | Android 7 (API 24) e iOS 15, a confirmar según lo que pida la versión de Capacitor elegida. |
| M7 | ¿Hace falta el plugin de Google Sign-In nativo? | Sí en Android e iOS, para no salir de la app; requiere que `auth-api-be` acepte sus client IDs (A6 del spec). |

## 2. Estructura del proyecto

```text
frontend/                      mismo código Vue, con un segundo destino de build
  src/services/bridge/         transporte: desktop (Wails) o mobile (Capacitor)
mobile/
  capacitor.config.ts          appId, webDir = ../frontend/dist-mobile
  android/                     proyecto Android generado por Capacitor
  ios/                         proyecto Xcode generado por Capacitor
  plugins/dotnote-core/        plugin Capacitor: Kotlin, Swift y definiciones TS
  *.go                         paquete Go del core (gomobile bind)
```

- `npm run build:mobile` corre `vue-tsc --noEmit && vite build --mode mobile --outDir dist-mobile`, y después `npx cap sync` copia el resultado a los proyectos nativos.
- La versión de Capacitor se fija al empezar, la última estable de ese momento, con lockfile, igual que el resto de dependencias del frontend.

## 3. La capa de transporte

Hoy `services/` es la única capa que importa `wailsjs/go/**` y `wailsjs/runtime/**` (28 archivos). Es el corte natural: stores, composables y componentes no cambian.

- Se agrega `src/services/bridge/` con un contrato único:

```ts
export type Bridge = {
  call: <T>(method: string, request: unknown) => Promise<T>
  on: (event: string, callback: (payload: unknown) => void) => () => void
  capabilities: () => Promise<Capabilities>
}
```

- `desktopBridge.ts` envuelve los bindings generados de Wails y `EventsOn`. `mobileBridge.ts` llama al plugin `DotnoteCore.call({ method, request })` y escucha sus eventos.
- Vite resuelve `@bridge` a uno u otro según el modo, así el bundle de escritorio no incluye Capacitor y el de mobile no incluye `wailsjs`.
- Los servicios pasan de importar `wailsjs` a usar `bridge.call('library.SetNoteStatus', {...})`. Los nombres de método son los mismos en el core mobile y en un mapa del bridge de escritorio hacia los bindings generados, para no perder el tipado: cada servicio declara el tipo de su respuesta en `src/types/<dominio>.ts`.
- `scripts/check-arch.mjs` amplía la regla: solo `services/` importa `@bridge`, `wailsjs` o `@capacitor/*`. Ningún store, composable ni componente los toca.
- Los sobres `{data}` y `{code,message}` son iguales en los dos transportes, así `errorMessage(error)` y `uiStore` siguen igual.

La migración de servicios al bridge se puede hacer antes que la app mobile, un dominio por PR, y no cambia nada visible en escritorio.

## 4. Qué se ve en mobile

`bridge.capabilities()` devuelve los dominios del core. Un composable `usePlatform` expone `isMobile` y `has(domain)`, y los menús, la paleta de comandos y Preferences filtran con eso.

| Área | Mobile v1 | Notas |
|---|---|---|
| Cuadernos, notas, etiquetas, estados, fijadas, orden | Sí | |
| Editor y vista previa (Markdown, KaTeX, Mermaid, enlaces `dotnote:`) | Sí | Ver sección 6. |
| Búsqueda y Quick Open | Sí | Quick Open se abre desde un botón, sin atajo. |
| Plantillas (usar y guardar) | Sí | |
| Adjuntos | Sí | Ver fotos, agregar desde cámara o galería. |
| Papelera y revisiones | Sí | Revisiones en una hoja inferior. |
| Sync y cuenta de Dotnote Cloud | Sí | Sección 8. |
| AI (reescribir, sugerencias, proveedores) | Sí | Dotnote AI y clave propia. |
| Importar y exportar Markdown | Sí | Con la hoja de compartir del sistema. |
| Folder sync, terminal, agentes y MCP, enlaces de código, API local, captura rápida, atajos globales, controles de ventana | No | Son de escritorio. |
| Publicar Gist, backups automáticos | Después | El sync cubre el caso de respaldo. |

## 5. Navegación y layout

El frontend no usa `vue-router`; la navegación es estado en stores. Se mantiene así.

- **Teléfono (menos de 640 px):** una columna apilada: Cuadernos → Notas → Nota. La barra superior tiene volver, título y acciones; el botón atrás de Android y el gesto de iOS vuelven un nivel (evento `backButton` de `@capacitor/app` conectado a un composable `useMobileNavigation`).
- **Tablet (640 a 1024 px):** dos paneles, lista y nota, con la barra lateral como cajón.
- **Más de 1024 px:** el `AppShell` actual de tres columnas.
- Las medidas respetan `env(safe-area-inset-*)`, el teclado (`@capacitor/keyboard`, modo `resize: native`) y el tamaño de letra del sistema.
- Los menús contextuales de escritorio (`DnActionMenu`, clic derecho) se abren con pulsación larga o con un botón de tres puntos, y en teléfono se muestran como hoja inferior.
- Se reutilizan `DnDropdown`, `DnMenu`, `ModalForm`, `UiIcon` y las variables de `styles/themes.css`; los modales en teléfono ocupan toda la pantalla.
- Tema claro u oscuro según el sistema por defecto, con la misma preferencia de tema que escritorio.
- Objetivos táctiles de al menos 44 px.

## 6. Editor

CodeMirror 6 funciona en WebView móvil, con algunos cuidados:

- **Barra de formato sobre el teclado:** negrita, cursiva, título, lista, casilla, enlace, código, imagen y deshacer/rehacer. Usa los mismos comandos del editor de escritorio.
- **Comandos con barra (`/`)** se mantienen; son la forma natural de insertar en mobile.
- **Vim** desactivado (M4) y atajos de teclado solo si hay teclado físico.
- **Selección táctil:** la nativa del WebView, sin capas propias encima que la tapen.
- **Vista previa:** alternar editor y vista previa con un botón; sin vista dividida en teléfono.
- **Guardado:** mismo guardado diferido que escritorio, y además guardado inmediato en el evento `pause` de `@capacitor/app`, cuando la app pasa a segundo plano, para no perder texto si el sistema la cierra.
- **Rendimiento:** Mermaid y KaTeX se cargan bajo demanda; medir con notas de 4 MB (el máximo actual) en un Android de gama media.

## 7. Adjuntos

- `@capacitor/camera` para sacar o elegir fotos; el archivo llega como bytes al core por el método de adjuntos existente, con el límite de 10 MB y el mismo error del catálogo si se pasa.
- Las imágenes se muestran desde el core por su identificador `dotnote-asset:`; el plugin las expone con un esquema propio o como `data:` según lo que mejor funcione en cada WebView.
- Compartir hacia Dotnote (texto o imagen desde otra app) queda para después.

## 8. Sync y cuenta

- **Pantalla de sync** con dos caminos:
  - **Dotnote Cloud (por defecto):** Sign in con `auth-api-be`: Continue with Google o email y contraseña, más Create account y Forgot password. En Android e iOS, Google usa el SDK nativo (`auth/google/native`); si no está disponible, usa el mismo flujo que la app de Practiq: abre Google con `@capacitor/browser`, la página `/auth/mobile-callback` del panel de Dotnote Core manda el código a `auth-api-be` y la app espera la sesión por el poll. Después llama a `GET profile` de Dotnote Core y lo crea con `POST profile` si no existe, como `practiq-fe`. A diferencia de `practiq-fe`, los tokens no van a `localStorage` sino a Keychain o Keystore. Después muestra nombre, plan, espacio usado de los 10 GB y estado.
  - **Manage plan** abre el panel de Dotnote Core en el navegador del sistema. Sin plan activo, la pantalla explica qué incluye cada plan y ofrece abrir el panel; no hay compra dentro de la app.
  - La sesión se renueva sola con el refresh token. Si el servicio la rechaza, la app lo dice, pausa el sync y vuelve a la pantalla de Sign in sin tocar las notas.
  - **Self-host:** S3-compatible (endpoint, región, bucket, prefijo, path-style, access key, secret key) o Git (URL, rama, token). Botón Test connection.
- Si se aprueba el cifrado de extremo a extremo, un paso para crear o ingresar la frase de recuperación, con aviso claro de que sin ella no se recuperan los datos.
- **Estado visible:** un indicador en la lista (sincronizado, sincronizando, pendiente, error) y pull-to-refresh para sincronizar ya.
- **Conflictos:** las copias en conflicto aparecen con la misma marca que en escritorio y un filtro para verlas.
- **Errores** con los textos del catálogo (`sync:*`, `account:*`), y un botón para ir a la configuración cuando el error es de credenciales o de sesión.
- Sin conexión no se muestra error: solo "pendiente" hasta que vuelve la red (`@capacitor/network`).

## 9. AI

- El panel de proveedores es el mismo. Dotnote AI aparece primero cuando hay sesión de Cloud, con el uso restante del mes.
- Las claves propias se guardan en Keychain o Keystore a través del `SecretStore` del core, nunca en `localStorage` ni en Preferences del WebView.
- Reescribir y sugerencias se disparan desde la barra de formato o el menú de la nota.

## 10. Reglas que siguen valiendo

- Flujo `service → store → composable → component`, tipos compartidos en `src/types/<dominio>.ts`, `Component.types.ts` por componente, sin `any`, sin comentarios y archivos de hasta 200 líneas.
- Textos de UI en inglés.
- El código específico de mobile vive en componentes o composables con sufijo claro (`MobileNoteToolbar.vue`, `useMobileNavigation.ts`), no como ramas `if (isMobile)` repartidas por componentes de escritorio.

## 11. Pruebas

- **`test:mobile`:** scripts Playwright como los actuales, con viewport de teléfono y un stub del bridge mobile en vez de `window.go`. Cubren navegación apilada, barra de formato, guardado en `pause`, menús ocultos según capacidades y la pantalla de sync.
- **`test:services`** corre contra los dos bridges con el mismo stub de datos.
- **Plugin:** tests unitarios en Kotlin y Swift del puente `call`, `SecretStore` y eventos.
- **Manual en emulador y simulador** por versión: crear sin conexión, sincronizar, conflicto entre dos dispositivos, adjuntar foto, cerrar la app a mitad de edición.

## 12. Plan de trabajo

1. Bridge en el frontend y migración de servicios, un dominio por PR, sin cambios visibles en escritorio.
2. `usePlatform` y filtrado por capacidades.
3. Layouts de teléfono y tablet, navegación apilada, hojas inferiores.
4. Barra de formato y ajustes del editor.
5. Proyecto Capacitor, plugin `dotnote-core` y build de Android con el `.aar` del core.
6. Pantallas de sync, cuenta y AI.
7. Build de iOS en macOS (M5).
8. Pruebas en dispositivos, publicación interna (Play Console interno y TestFlight).
