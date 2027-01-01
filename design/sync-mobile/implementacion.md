# Implementación: sync, Dotnote Cloud y core mobile

**Estado:** propuesta para revisión · **Parte de:** [spec](spec.md) · **Front mobile:** [front-mobile.md](front-mobile.md)

Este documento baja el spec a la estructura actual del repositorio. Sigue el orden de [AGENTS.md](../../AGENTS.md) para cada feature (dominio, error en el catálogo, puerto y DTO de persistencia, caso de uso, binding, frontend, tests) y respeta sus reglas: sin comentarios en el código, archivos de producción de hasta 200 líneas, diferencias de sistema operativo en pares `*_<os>.go`, `library.sqlite` como fuente canónica y errores definidos en `internal/platform/errors/mappings`.

## 1. Punto de partida

Lo que ya existe y se reutiliza:

| Pieza | Dónde | Uso en este plan |
|---|---|---|
| SQLite en Go puro | `modernc.org/sqlite` en `datasources/repositories/library` | Mismo driver en Android e iOS, sin cgo para la base. |
| Escrituras serializadas | `Repository.UpdateLibrary` y `UpdateNoteText` (`BEGIN IMMEDIATE`) | Único camino de escritura del motor de sync. |
| Diff de notas al guardar | `save_notes.go` compara contra lo guardado dentro de la transacción | Punto único para marcar entidades cambiadas. |
| Merge de tres vías | `usecases/library/note_text.go` (`mergeText`, `keepConflictedCopy`) | Regla de conflictos del sync. |
| Adjuntos direccionados por contenido | `datasources/attachments` (SHA-256) | Blobs remotos sin duplicar. |
| Motores con estado | `usecases/<dominio>/engine` (folder sync, backups, AI) | El motor de sync sigue el mismo patrón. |
| Secretos detrás de un puerto | `integrations/keyring.Secrets` | En mobile lo implementa Keychain o Keystore. |
| Proveedores de AI | `domain.AIProvider`, `integrations/aiprovider`, `datasources/aisettings` | Dotnote AI es un proveedor más. |
| Transporte acotado | Wails solo en `internal/adapters/wails` y `main_bindings.go` | El core mobile es otro adaptador de entrada. |

Lo que falta:

- La biblioteca no guarda versión por entidad ni dispositivo de origen, y vaciar la papelera borra la fila (`save_deleted_notes.go`), así que no queda rastro para propagar el borrado.
- No hay puerto de almacenamiento remoto ni formato de intercambio.
- El core no compila para iOS y en Android compila código que no puede funcionar (sección 2).

## 2. Fase 0: que el core compile para mobile

Resultado de `CGO_ENABLED=0 go build ./internal/...` en la rama de partida:

- **`GOOS=android`:** compila todo, porque Go aplica el tag `linux` a Android. Eso incluye D-Bus (`adapters/globalshortcuts/*_linux.go`), el keyring de `zalando/go-keyring` (Secret Service por D-Bus) y el lanzador de editores de código, que compilan pero no funcionan en el teléfono.
- **`GOOS=ios`:** falla en `platform/fsutil` (`syncDirectory`), `platform/unixsocket`, `platform/config`, `adapters/integrations/codeeditor`, `adapters/globalshortcuts` y `adapters/chime`, porque no tienen archivo para `darwin`.

Trabajo:

1. **Par `darwin` para lo que el core necesita:** `fsutil` (`atomic_darwin.go`, con `fsync` del directorio como en Linux) y `config` (ruta del perfil la da el host mobile, ver sección 7).
2. **Excluir lo que es solo de escritorio en mobile:** `globalshortcuts`, `chime`, `codeeditor`, `unixsocket`, `agentunix`, `capturesocket`, `commandsocket`, `httpapi`, `desktop`. Donde hoy el archivo es `*_linux.go` y no debe entrar en Android, pasa a `//go:build linux && !android`.
3. **Composición separada.** `integrations.Integrations` y `bootstrap/context.go` importan todos los adaptadores de escritorio. Se agrega `internal/platform/bootstrap/mobile` como segunda raíz de composición que arma `appcontext.Context` solo con repositorios, AI, backups manuales y sync, y deja en `nil` o con un adaptador inerte los puertos de escritorio. Los casos de uso que dependen de ellos no se registran en mobile.
4. **Chequeo en CI.** `make check-mobile` corre `go vet` de `./mobile/...` para `android/arm64` e `ios/arm64`, y `archtest` suma una regla: nada alcanzable desde `mobile/` importa `wailsapp`, `godbus`, `go-keyring` ni los paquetes de la lista del punto 2.

**Criterio:** `make check-mobile` en verde en el job de Linux, sin cambios de comportamiento en escritorio.

## 3. Fase 1: modelo sincronizable

### Dominio (`internal/domain/sync.go`, `sync_clock.go`)

- `DeviceID` (UUID por perfil y dispositivo).
- `Clock{Wall int64; Counter uint32; Device DeviceID}` con `Next(now)`, `Observe(remote)` y `After(other)`: reloj lógico híbrido.
- `EntityKind` (`note`, `notebook`, `template`, `activity`) con `Valid()`.
- `EntityVersion{Kind, ID, Hash, Parent, Clock, Deleted}`: una versión concreta de una entidad. `Hash` es SHA-256 del contenido canónico; `Parent` el hash de la versión de la que partió.
- `SyncTarget{Kind, Endpoint, Region, Bucket, Prefix, PathStyle, AllowHTTP, Repository, Branch}` con `Validate()`; los secretos no viven acá.
- `SyncStatus{State, LastSuccessAt, LastError, Pending, Conflicts}`.
- Errores centinela del dominio (`ErrSyncTargetInvalid`, `ErrClockSkew`).

### Esquema 3 (`datasources/repositories/library`)

Migración que solo agrega objetos, siguiendo `prepareSchema`:

```sql
CREATE TABLE IF NOT EXISTS sync_heads (
 kind TEXT NOT NULL, id TEXT NOT NULL,
 hash TEXT NOT NULL, parent TEXT NOT NULL DEFAULT '',
 wall INTEGER NOT NULL, counter INTEGER NOT NULL, device TEXT NOT NULL,
 dirty INTEGER NOT NULL DEFAULT 1,
 PRIMARY KEY(kind, id)
);
CREATE TABLE IF NOT EXISTS sync_tombstones (
 kind TEXT NOT NULL, id TEXT NOT NULL,
 wall INTEGER NOT NULL, counter INTEGER NOT NULL, device TEXT NOT NULL,
 PRIMARY KEY(kind, id)
);
CREATE TABLE IF NOT EXISTS sync_cursors (device TEXT PRIMARY KEY, seq INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS sync_heads_dirty_idx ON sync_heads(dirty) WHERE dirty = 1;
```

- `meta` guarda `device_id` y el reloj local.
- El diff que ya hace `save_notes.go` (y sus equivalentes de cuadernos y plantillas) actualiza `sync_heads` en la misma transacción: nuevo hash, `parent` igual al hash anterior, reloj siguiente, `dirty = 1`. Así ninguna escritura, venga de la UI, un agente, folder sync o la terminal, se escapa del sync.
- `deleteNoteTx` escribe la marca en `sync_tombstones` antes de borrar.
- Con el sync apagado las tablas se mantienen igual, para que activarlo después no tenga que reconstruir historia; el costo es una fila por entidad.
- El contenido canónico para el hash sale de `libraryformat`, con campos ordenados y sin lo que es local del dispositivo (estado de folder sync, `AgentUnread`).
- `SchemaVersion` pasa a `"3"`; una versión vieja que abre un esquema 3 ya falla con el mensaje actual, y se agrega una nota al CHANGELOG.

**Criterio:** tests de repositorio con SQLite real en `t.TempDir()` que muestran que cada tipo de escritura marca su entidad, que vaciar la papelera deja la marca y que un perfil de esquema 2 migra sin cambiar `note_json`.

## 4. Fase 2: protocolo y motor

### Formato remoto `v1`

Todos los adaptadores guardan el mismo árbol. Cada dispositivo escribe solo bajo su `<device>`:

```text
v1/format.json                       versión del formato y parámetros de cifrado
v1/devices/<device>.json             nombre, plataforma, última actividad
v1/log/<device>/<seq>.json           lote de EntityVersion, secuencia creciente
v1/snapshots/<device>/<seq>.json     heads completos del dispositivo, para compactar
v1/blobs/<sha256>                    contenido canónico de una versión o un adjunto
```

- Un lote es inmutable; `seq` solo crece. Leer es listar `v1/log/*/` desde el cursor de cada dispositivo (`sync_cursors`).
- Los blobs se escriben antes que el lote que los referencia, así un lote visible siempre apunta a blobs existentes.
- Con cifrado activo (P2), blobs y lotes se cifran con XChaCha20-Poly1305 y una clave derivada con Argon2id; `format.json` guarda solo la sal y los parámetros. Los nombres de objeto no llevan títulos ni rutas.
- El formato se documenta en `docs/sync-format.md` cuando se implemente.

### Puerto remoto (`internal/adapters/integrations/syncremote`)

```go
//go:generate mockgen -source=store.go -destination=mocks/store_mock.go -package=mocks

type (
	Object struct {
		Key  string
		Size int64
	}

	Store interface {
		Put(ctx context.Context, key string, data []byte) error
		Get(ctx context.Context, key string) ([]byte, error)
		List(ctx context.Context, prefix string, after string) ([]Object, error)
		Delete(ctx context.Context, key string) error
		Flush(ctx context.Context, message string) error
	}
)
```

`Flush` es un no-op en S3 y Cloud, y en Git hace commit y push. Adaptadores:

| Paquete | Detalle |
|---|---|
| `syncremote/memory` | Para tests y para la batería común de contrato. |
| `syncremote/s3` | SigV4 con `minio-go` (más liviano que el SDK de AWS; decisión a confirmar en el PR). Path-style configurable, HTTPS obligatorio salvo `AllowHTTP`. |
| `syncremote/git` | `go-git` en Go puro: clon superficial en `<perfil>/sync/git`, commit de los archivos del dispositivo, push; ante rechazo, pull y reintento (no hay conflictos porque cada dispositivo toca su carpeta). |
| `syncremote/cloud` | Cliente HTTPS del servicio: pide URLs firmadas de R2 en lote y después usa PUT/GET directo. |

### Persistencia de configuración

- `internal/adapters/datasources/syncsettings`: `sync.json` en el perfil, con DTOs propios con tags `json` y mapeo a `domain.SyncTarget`, escrito con `fsutil` de forma atómica.
- Secretos en `keyring.Secrets` con un servicio nuevo, `dotnote-sync` (`keyringstore.NewNamed("dotnote-sync", profile.Dir)`).

### Motor (`internal/usecases/sync/engine`)

Como folder sync: un `Engine` con estado que vive toda la sesión, y un caso de uso por operación pública.

Ciclo de una sincronización:

1. **Pull.** Listar lotes nuevos de los otros dispositivos, bajar los blobs que falten y ordenar las versiones por reloj.
2. **Merge.** Dentro de un solo `UpdateLibrary`, para cada versión remota:
   - sin versión local o con la local como ancestro: aplicar;
   - remota ancestro de la local: ignorar;
   - concurrentes: buscar el ancestro común siguiendo `Parent` (en `sync_heads`, revisiones y blobs), hacer `mergeText` para título y cuerpo, unión para etiquetas y reloj mayor para el resto. Si título o cuerpo chocan, se aplica el de reloj mayor y el otro se crea con `keepConflictedCopy` (se extrae a un helper compartido que no dependa de la salida del editor);
   - tombstone contra edición posterior: gana la edición y la nota sale de la papelera.
   La escritura marca las entidades resultantes como limpias con el hash remoto cuando se aplicó sin cambios, o sucias si el merge produjo una versión nueva.
3. **Push.** Subir blobs de las entidades sucias, escribir el lote con `seq + 1`, hacer `Flush` y marcar limpias.
4. Actualizar cursores y `SyncStatus`, y emitir `sync:status` para la UI.

Reglas:

- El motor nunca sostiene su propio lock mientras llama a `UpdateLibrary` o al folder sync, igual que el puente de agentes.
- La red va fuera de la transacción: el pull baja todo antes de abrir `UpdateLibrary`, y el push lee lo sucio con una lectura y sube después.
- Disparadores: al activar, al abrir la app, cada 60 segundos con cambios pendientes, al guardar después de un debounce de 5 segundos y a pedido. En mobile, además al volver al primer plano.
- Reintentos con backoff exponencial ante errores de red; un error de autenticación pausa el sync hasta que el usuario lo resuelva.
- La actividad diaria se une por `(día, nota)` usando `activity_dedupe`, para no contar dos veces la misma edición.
- Compactación: cada 200 lotes el dispositivo escribe un snapshot y borra sus lotes anteriores; un dispositivo nuevo lee los snapshots y los lotes posteriores.

### Casos de uso (`internal/usecases/sync`)

Un archivo por operación, con `Input`, `Output`, constructor y `//go:generate mockgen`:

- `configure_target.go`, `test_target.go`, `enable.go`, `disable.go`, `sync_now.go`, `get_status.go`, `set_passphrase.go` (si P2 se aprueba), `output_types.go`, `usecases.go`.

### Errores (`internal/platform/errors/mappings/sync.go`)

Con `define` y el formato `{dominio}:{acción}:{tipo}`; el texto final se ajusta en el PR:

```go
var (
	SyncTargetInvalidError     = define("sync:target", KindInvalid, "Check the sync settings and try again.")
	SyncTargetUnreachableError = define("sync:connect", KindInternal, "Could not reach the sync server. Dotnote will try again.")
	SyncAccessDeniedError      = define("sync:access", KindUnauthorized, "The sync server rejected the credentials. Update them in Preferences.")
	SyncInsecureEndpointError  = define("sync:endpoint", KindForbidden, "Use an HTTPS endpoint, or allow HTTP for a server on your network.")
	SyncFormatUnsupportedError = define("sync:format", KindConflict, "This sync folder was written by a newer Dotnote. Update Dotnote to keep syncing.")
	SyncPassphraseWrongError   = define("sync:passphrase", KindInvalid, "That recovery phrase does not unlock this library.")
	SyncQuotaExceededError     = define("sync:quota", KindForbidden, "Your Dotnote Cloud storage is full.")
	SyncNotEnabledError        = define("sync:state", KindConflict, "Sync is not turned on.")
)
```

`mappings/account.go` para la cuenta de Cloud y `mappings/ai.go` suma los de Dotnote AI (sección 6). El test actual de códigos duplicados los cubre.

### Escritorio

- Wails: `internal/adapters/wails/sync_api.go` y `sync_requests.go`, con `respond` como el resto; `wails generate module`.
- Frontend: `types/sync.ts`, `services/sync/syncService.ts`, `stores/syncStore.ts`, `composables/useSync.ts`, un panel `PrefSync` en Preferences y un indicador de estado en la barra lateral. Los stubs de `window.go` de los scripts `check-*.mjs` se actualizan en el mismo commit.

**Criterio de la fase:** batería de contrato del motor contra `syncremote/memory` con dos y tres perfiles en `t.TempDir()`, cubriendo todos los casos de R3.

## 5. Fase 3 y 4: adaptadores S3 y Git

- **S3:** batería de contrato contra MinIO levantado como servicio en el job de Linux de CI. Prueba manual contra R2 descrita en `docs/sync.md`.
- **Git:** batería contra un repositorio bare en `t.TempDir()`, con dos clones empujando a la vez.
- Los dos usan el botón Test connection (`test_target.go`), que escribe, lee y borra `v1/.dotnote-test-<device>` y traduce el error al catálogo.

## 6. Fase 5 y 6: cuenta, Dotnote Cloud y Dotnote AI

### Cliente (en este repositorio)

### Login con `auth-api-be` (D11)

El login es el servicio de autenticación que ya usa Practiq (`tapiaw38/auth-api-be`), no un endpoint propio de Dotnote Cloud. Lo que ofrece hoy en `develop` y `staging`:

| Endpoint | Uso en Dotnote |
|---|---|
| `POST auth/register`, `GET auth/verify-email` | Crear cuenta con email y contraseña; la verificación llega por mail. |
| `POST auth/login` | Email y contraseña. Devuelve `token` (JWT de 15 minutos) y `refresh_token` (30 días). |
| `POST auth/google/native` | Mobile: el SDK de Google del teléfono entrega un ID token y el servicio lo cambia por la sesión (necesita A6). |
| `POST auth/google/mobile/callback`, `GET auth/google/mobile/poll/:state` | Escritorio, y mobile sin SDK: la app abre el navegador en Google con un `state`, la página de retorno manda el código al servicio y la app consulta el poll hasta recibir la sesión (necesita A2, A3 y A4). |
| `POST auth/refresh` | Rota el refresh token; si se reusa uno ya usado, revoca todas las sesiones de la persona. |
| `POST auth/request-reset-password`, `POST auth/reset-password` | Recuperar la contraseña. |
| `GET user/me` | Nombre, email y foto para la pantalla de cuenta. |

En Dotnote:

- `internal/adapters/integrations/authapi`: cliente HTTP de esos endpoints, con el mismo patrón que `practiq-be/internal/adapters/web/integrations/authapi`. La URL base es configurable para poder usar un servidor propio.
- `internal/adapters/integrations/cloudaccount`: guarda la sesión, refresca el token de acceso un minuto antes de que venza (o al recibir 401) y consulta el estado de la suscripción y el uso de AI en Dotnote Cloud. Access token en memoria; refresh token en `keyring` con el servicio `dotnote-cloud`. En mobile, el mismo puerto `Secrets` lo implementa Keychain o Keystore.
- Un refresh rechazado (vencido o reusado) cierra la sesión local, pausa el sync con `AccountSignedOutError` y pide iniciar sesión de nuevo; las notas locales no se tocan.
- **Escritorio:** login de dispositivo de Dotnote Core: la app pide un código, abre el panel de Dotnote Core en el navegador, la persona entra con `auth-api-be` y confirma, y la app consulta el poll hasta recibir la sesión (necesita C6). Email y contraseña quedan como alternativa dentro de la app.
- **Mobile:** email y contraseña o Google nativo directo contra `auth-api-be`.
- `internal/usecases/account`: `start_device_sign_in.go`, `poll_device_sign_in.go`, `sign_in_password.go`, `sign_in_google_native.go`, `sign_out.go`, `get_account.go`. Registrarse y recuperar la contraseña se hacen en el panel web.
- Errores en `internal/platform/errors/mappings/account.go`, traduciendo los códigos de `auth-api-be`:

```go
var (
	AccountCredentialsInvalidError = define("account:sign-in", KindUnauthorized, "The email or password is not correct.")
	AccountEmailUnverifiedError    = define("account:verify", KindForbidden, "Confirm your email address, then sign in.")
	AccountSignedOutError          = define("account:session", KindUnauthorized, "Your Dotnote Cloud session ended. Sign in again to keep syncing.")
	AccountSignInTimeoutError      = define("account:google", KindConflict, "The Google sign-in was not finished in time. Try again.")
	AccountServiceUnreachableError = define("account:connect", KindInternal, "Could not reach the sign-in service. Try again later.")
)
```

### Cómo valida Dotnote Cloud la sesión

- **Primera versión, igual que `practiq-be`:** valida el JWT con el `JWT_SECRET` compartido y revisa la revocación con `GET user/:id/token-version`, con caché de 60 segundos.
- **Antes de abrir a usuarios:** A5, tokens con `aud` de Dotnote y firma asimétrica con JWKS, así el servicio de Dotnote no puede emitir tokens de Practiq ni al revés.
- Los datos de cada persona en R2 van bajo su ID inmutable, no bajo el username (A9).
- Los pendientes A1 a A10 están listados en el [spec](spec.md#pendientes-de-auth-api-be).

### Resto del cliente

- `syncremote/cloud` usa la sesión para pedir URLs firmadas.
- **Dotnote AI:** se agrega como proveedor integrado en el catálogo de `aisettings`, con `Auth` de tipo cuenta. `aiprovider.Client` ya arma pedidos HTTP por proveedor; para este, la clave sale de la sesión de la cuenta en vez del keyring de AI. El endpoint es compatible con la API de OpenAI, así que no hace falta un formato nuevo. Los encabezados de respuesta `X-Dotnote-Usage-Remaining` y `X-Dotnote-Usage-Reset` llegan a la UI, y un 402 o 429 con código propio se mapea a:

```go
var (
	AIUsageLimitError    = define("ai:usage", KindForbidden, "You reached this month's Dotnote AI limit. Use your own API key or wait for the reset.")
	AIAccountNeededError = define("ai:account", KindUnauthorized, "Sign in to Dotnote Cloud to use Dotnote AI.")
)
```

### Servicio: Dotnote Core (D12)

Dos repositorios nuevos, `dotnote-core-be` y `dotnote-core-fe` (P6), con `coren-app-be`, `coren-app-fe` y el dashboard de `gillie` como referencias de estructura, tipografía, componentes y modelo de suscripciones ([spec](spec.md#dotnote-core)). El backend no maneja usuarios ni contraseñas: confía en los tokens de `auth-api-be`, igual que Coren y `practiq-be`.

**Backend `dotnote-core-be`** (Go, Gin y Postgres, como la referencia):

| Endpoint | En la referencia (Coren) | Uso |
|---|---|---|
| `POST auth/device/request`, `GET auth/device/poll`, `POST auth/device/confirm` | Existe, en memoria (C6) | Login de la app de escritorio. |
| `POST users/me/bootstrap` | Existe | Crea el perfil la primera vez que la persona entra. |
| `GET users/me/license` | Existe | Pasa a `GET users/me/account`: plan, derechos (`sync`, `ai`), estado de la suscripción, fin de la prueba, espacio usado de los 10 GB y créditos de AI. |
| `GET users/me/credits` | Existe | Uso de Dotnote AI en Preferences. |
| `GET plans`, `POST customers`, `POST subscriptions`, `GET/DELETE subscriptions/me` | Solo del lado del panel (C1) | Elegir, pagar y cancelar el plan desde el panel. |
| Webhook del proveedor de pago | No existe (C2) | Alta, renovación, atraso y baja; la renovación carga los créditos del mes (C5). |
| `POST sync/presign` | No existe | URLs firmadas de R2 bajo el ID de la persona; rechaza subidas que pasan la cuota (C3). |
| `POST ai/chat/completions` | No existe | Proxy compatible con OpenAI que descuenta créditos con un movimiento `use`. |

#### Estructura de `dotnote-core-be`

Sigue exactamente la arquitectura hexagonal de `auth-api-be` (D15). Lo que eso fija, tomado de su código:

| Capa | Dónde | Cómo |
|---|---|---|
| Entrada | `cmd/api` (`main.go`, `config.go`, `initialization.go`) | Arranca Gin, lee la configuración del entorno y arma dependencias. |
| Rutas | `internal/adapters/web/routes.go` | Un grupo público y otro detrás de `AuthorizationMiddleware`. |
| Handlers | `internal/adapters/web/handlers/<dominio>/<operación>.go` | `NewXHandler(usecase)` devuelve un `gin.HandlerFunc`; lee el usuario del contexto, llama a `Execute`, y ante error hace `appErr.Log(c)` y `c.JSON(appErr.StatusCode(), appErr)`. |
| Middlewares | `internal/adapters/web/middlewares` | Valida el JWT de `auth-api-be` y el `token_version`, y deja `userID` y roles en el contexto. |
| Integraciones | `internal/adapters/web/integrations/<nombre>` | Clientes de servicios externos: `auth-api-be`, proveedor de pago, R2, modelo de AI. |
| Casos de uso | `internal/usecases/<dominio>/<operación>.go` | Interfaz `XUsecase` con `Execute(ctx, XInput) (*XOutput, apperrors.ApplicationError)`, constructor `NewXUsecase(contextFactory)`, `output_types.go` por dominio y registro en `usecases.go`. |
| Repositorios | `internal/adapters/datasources/repositories/<dominio>` | Interfaz `Repository` con `*FilterOptions`, SQL directo sobre Postgres, mocks generados en `mocks/`. |
| Dominio | `internal/domain` | Entidades sin dependencias (`Plan`, `Subscription`, `Customer`, `StorageUsage`, `CreditTransaction`). |
| Plataforma | `internal/platform/{appcontext,config,database,errors,auth,utils}` | `appcontext.Factory` como contenedor de dependencias; errores en `errors/mappings/<dominio>.go` con su código y estado HTTP. |
| Migraciones | `migrations/00000N_<nombre>.{up,down}.sql` | Con la CLI `migrate`, igual que en `auth-api-be`. |
| Trabajos | `internal/adapters/queue`, `internal/adapters/workers` | Para el recálculo nocturno de espacio y los webhooks que conviene procesar aparte. |
| Pruebas | junto a cada handler y caso de uso | Tablas de casos con `gomock` y `testify`; `make test`, `make gen-mocks`. |

Dominios iniciales: `account`, `plan`, `subscription`, `payment`, `storage`, `sync`, `ai`, `device`.

**Panel `dotnote-core-fe`** (Vue, con la tipografía y los componentes de las referencias): login y registro con `auth-api-be`, página de dispositivo para confirmar el login de la app, precios con los tres planes (Sync, AI, combo), suscripción actual con fecha de renovación y botón para cancelar, espacio usado de los 10 GB, uso de AI y admin.

**Modelo de datos a sumar** (C1, C3, C4): `plans` (con derechos y cuota en bytes), `customers`, `subscriptions` (campos del panel: estado, período, `cancel_at_period_end`), y en el perfil `storage_quota_bytes` y `storage_used_bytes`. El uso se actualiza al confirmar cada subida firmada y se recalcula cada noche sobre R2.

Un servidor de prueba en Go dentro de este repositorio (por ejemplo `internal/adapters/integrations/cloudaccount/cloudfake`, usado solo desde tests) implementa esos endpoints, más los de `auth-api-be` que usa el cliente, contra `syncremote/memory` para los tests de integración.

## 7. Fase 7: core mobile con gomobile

### Paquete `mobile/`

`gomobile bind` solo exporta tipos simples (cadenas, `[]byte`, números, booleanos, structs con esos campos e interfaces). Para no escribir un binding por caso de uso, el core expone un único despachador con los mismos sobres JSON que ya usa `respond`:

```go
package mobile

type (
	SecretStore interface {
		Get(id string) (string, error)
		Set(id string, value string) error
		Delete(id string) error
	}

	EventSink interface {
		Emit(name string, payload string)
	}

	Core struct{}
)

func Open(profileDir string, device string, secrets SecretStore, events EventSink) (*Core, error)
func (c *Core) Call(method string, request string) string
func (c *Core) Capabilities() string
func (c *Core) Close() error
```

- `Call("library.SetNoteStatus", "{...}")` devuelve `{"data":...}` o `{"code":"...","message":"..."}`, igual que Wails. La tabla de métodos vive en `internal/adapters/mobilebridge`, con sus propios `*Request` por dominio como pide AGENTS.md, y reusa los casos de uso sin cambios.
- `SecretStore` lo implementan Swift (Keychain) y Kotlin (Keystore) en el plugin; en Go se adapta a `keyring.Secrets`.
- `EventSink` reemplaza a los eventos de Wails (`library:changed`, `sync:status`, `index:status`).
- `Capabilities()` lista los dominios disponibles, para que la UI oculte lo que no existe en mobile.
- `profileDir` lo da el host (directorio privado de la app); `platform/config` no resuelve rutas de escritorio en mobile.
- Las llamadas largas (sync, AI) no bloquean el hilo de UI: el plugin llama a `Call` en un hilo de fondo y la cancelación pasa por un método `Cancel(requestID)`.

### Build

- `make mobile-android`: `gomobile bind -target=android/arm64,android/amd64 -androidapi 24 -o mobile/android/dotnote-core.aar ./mobile`.
- `make mobile-ios`: `gomobile bind -target=ios,iossimulator -o mobile/ios/DotnoteCore.xcframework ./mobile` (requiere macOS y Xcode).
- `gomobile bind` necesita cgo para el puente JNI y Objective-C aunque SQLite sea Go puro: NDK en Linux para Android, Xcode en macOS para iOS.
- CI: job de Android en Linux con el NDK y job de iOS en `macos-latest`, los dos solo construyen el core y corren `go test ./mobile/...` en el host.

El plugin Capacitor que envuelve este core y la app se describen en [front-mobile.md](front-mobile.md).

## 8. Orden de PRs

Cada uno deja `make test`, `make check-arch`, `npm run build`, `npm run format:check` y los `test:*` tocados en verde.

1. Fase 0: pares `darwin`, tags de Android, `bootstrap/mobile` y `make check-mobile`.
2. Esquema 3 y marcado de entidades (sin UI, sin red).
3. Formato `v1`, puerto `syncremote`, adaptador en memoria y motor con la batería de contrato.
4. Casos de uso, errores, bindings Wails y panel de Preferences, con S3 como primer adaptador real y MinIO en CI.
5. Adaptador Git.
6. Cifrado de extremo a extremo (si P2 se aprueba).
7. Cliente de `auth-api-be` y de Dotnote Core, cuenta, adaptador Cloud y Dotnote AI contra el servidor de prueba. Antes, publicar en `main` de `auth-api-be` lo que está en `develop` (A1) y tener C1 a C6 en Dotnote Core.
8. Paquete `mobile/` y su build.
9. App Capacitor (plan en [front-mobile.md](front-mobile.md)).

## 9. Pruebas

- Tablas de casos con `map[string]struct{...}` y `testify`, como el resto del repositorio.
- **Contrato de `syncremote.Store`:** una sola batería que corre contra memoria, MinIO y Git.
- **Dos y tres dispositivos:** perfiles en `t.TempDir()` con reloj inyectado (`appcontext.Config.Now`) para forzar ediciones concurrentes y relojes desfasados.
- **Sync y folder sync juntos:** un cuaderno vinculado que recibe cambios del sync escribe su carpeta una sola vez y no vuelve a subir el mismo cambio.
- **Privacidad:** los objetos subidos no contienen claves, rutas del perfil ni, con cifrado activo, texto plano de notas.
- **Procesos reales:** sumar el sync a la tabla de `TestWritesSurviveAnExternalConnection`, porque escribe desde otro hilo mientras la app tiene la base abierta.

## 10. Riesgos técnicos

- **Tamaño del binario mobile:** `modernc.org/sqlite` más `go-git` puede sumar varias decenas de MB por arquitectura. Medir después de la fase 8; si es mucho, Git queda solo en escritorio (P7).
- **Relojes desfasados:** el reloj híbrido tolera desfase, pero un dispositivo con la hora muy adelantada ganaría todos los choques. `Observe` rechaza relojes remotos con más de 24 horas de adelanto (`ErrClockSkew`) y el estado lo muestra.
- **Bibliotecas grandes:** el primer pull de una biblioteca de miles de notas; se mide con `design/index-benchmark.md` como referencia y se baja en paralelo con límite.
- **Dependencias nuevas:** `minio-go`, `go-git` y una librería de cifrado. Cada una se justifica en su PR y se fija por versión.
