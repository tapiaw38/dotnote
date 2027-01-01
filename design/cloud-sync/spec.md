# Dotnote Cloud Sync: sincronización cifrada

**Estado:** aprobado para implementar por fases · **Fecha:** 1 de enero de 2027 · **Repos:** `dotnote` (cliente) y `dotnote-core-be` (servicio) · **Parte de:** el spec de sync del PR #27 (`design/sync-mobile/spec.md`, rama `docs/spec-sync-nube-mobile`). Los números D, R y P se refieren a ese documento.

## Qué cambia respecto del PR #27

| Antes | Ahora | Motivo |
|---|---|---|
| D18: el cifrado de extremo a extremo queda para después. | Está desde la primera versión. | Agregarlo después obliga a volver a subir todo. Aprobado por Walter el 1 de enero de 2027. |
| R4: un registro por dispositivo guardado en el almacén; cada cliente lista objetos. | En Dotnote Cloud, Core guarda el registro de cambios en Postgres y R2 solo guarda contenido cifrado. | Orden único, sin límite de listado, cuota exacta y conflictos detectados al confirmar. |
| R3: relojes híbridos por dispositivo. | Número de revisión por entidad, asignado por Core. | Con un registro central no hacen falta relojes ni ID de dispositivo. |
| D17: si el cuerpo cambió de los dos lados, copia en conflicto. | Primero se fusiona por líneas; la copia aparece solo si chocan las mismas líneas. | Menos copias. |
| R2: las revisiones viajan con la nota. | Cada dispositivo conserva las suyas; el historial en la nube es la fase 5. | Hasta 20 copias del cuerpo por subida consumirían la cuota. |

Siguen iguales R1 (opcional, sin borrar nada local) y R10 (secretos). Los adaptadores S3 y Git (R5, R6) quedan fuera de este documento.

## Objetivos

1. La misma biblioteca en varios equipos, con trabajo sin conexión.
2. Ni Core ni Cloudflare pueden leer títulos, textos, etiquetas, nombres de cuadernos ni adjuntos.
3. Ninguna edición se pierde en silencio.
4. Perder un equipo no pierde las notas si la persona guarda su código de recuperación.

## Fuera de alcance

Edición simultánea en vivo, bibliotecas compartidas, sync en el teléfono, rotación de clave, actividad diaria y preferencias locales (lista de exclusiones de R2).

## Qué puede ver Core

Core ve la cuenta, cuántas entidades hay, el tamaño y la hora de cada cambio, y qué entidad opaca cambió. No ve el tipo de entidad ni su ID real. Esto se dice en la política de privacidad. Dotnote AI sigue enviando a Core el texto que la persona pide procesar; el panel de sync lo aclara.

Un servidor malicioso no puede leer, alterar ni intercambiar contenido sin que el cliente lo detecte. Sí puede ocultar cambios recientes o negar el servicio.

## Cifrado

Solo biblioteca estándar de Go: `crypto/rand`, `crypto/aes`, `crypto/cipher`, `crypto/hkdf`, `crypto/hmac`, `crypto/sha256`.

- **Clave de biblioteca (LK):** 32 bytes aleatorios creados por el primer equipo. Se guarda en el keyring, servicio `dotnote-sync`. Nunca en archivos, SQLite, logs ni respuestas de Wails.
- **Subclaves:** HKDF-SHA256 sobre LK, con `info` distinto para cada uso: `dotnote/v1/object`, `dotnote/v1/entity-id`, `dotnote/v1/key-id`.
- **Objeto:** `0x01 | salt(32) | nonce(12) | AES-256-GCM(contenido)`. La clave de cada objeto es HKDF(LK, salt, `dotnote/v1/object`), con salt y nonce nuevos en cada cifrado.
- **Datos autenticados (AAD):** `user_id`, `library_id`, `entity_id`, `object_id` y revisión resultante, cada uno precedido por su longitud. Así Core no puede entregar una versión vieja como nueva ni el contenido de otra nota.
- **ID opaco de entidad:** HMAC-SHA256(subclave, tipo + `0x00` + ID) en hexadecimal. Los adjuntos usan la variante descrita en Adjuntos.
- **`key_id`:** 16 bytes derivados de LK, para detectar una clave equivocada.

### Código de recuperación

- 16 bytes aleatorios (128 bits) más un byte de control, en Base32 de Crockford, mostrado en grupos de 4. Al leerlo se ignoran guiones, espacios y mayúsculas; `O` es `0`, e `I` y `L` son `1`.
- HKDF-SHA256(código, `recovery_salt`, `dotnote/v1/recovery`) da la clave que cifra LK con AES-256-GCM; `user_id`, `library_id` y `key_id` van en el AAD. Core guarda el resultado (`wrapped_key`). Como el código es aleatorio y no lo elige la persona, no hace falta Argon2.
- El código se guarda también en el keyring, para volver a mostrarlo en un equipo que ya sincroniza.
- Nada se sube hasta que la persona escribe el último grupo del código.
- Sin el código y sin ningún equipo activo, los datos de la nube no se recuperan. La pantalla lo dice antes de activar.

## Servicio: `dotnote-core-be`

### Tablas (migración `000002`)

- `sync_libraries`: `profile_id` PK, `library_id` UUID, `key_id`, `recovery_salt`, `wrapped_key`, `last_seq` BIGINT, `created_at`.
- `sync_entities`: PK (`profile_id`, `entity_id`), `revision`, `seq`, `object_id` nulo si está borrada, `deleted`, `updated_at`; índice único (`profile_id`, `seq`).
- `sync_objects`: PK (`profile_id`, `object_id`), `size_bytes`, `state` (`pending`, `live`, `superseded`), `created_at`, `superseded_at`.
- Se elimina `storage_objects`. `profiles.storage_used_bytes` pasa a ser la suma de `pending` y `live`, y se ajusta en la misma transacción que cambia un estado. La migración lo pone en 0.

La clave en R2 es `{user_id}/v2/{object_id}`.

### Endpoints

Todos autenticados y con cuerpos de hasta 1 MiB. Las respuestas van en `{data}`.

| Endpoint | Función |
|---|---|
| `GET sync/library` | Devuelve `library_id`, `key_id`, `recovery_salt`, `wrapped_key` y `last_seq`, o `404 sync:library:not-found`. Sin biblioteca y sin plan devuelve el error de plan, para no mostrar un código que después no sirve. |
| `POST sync/library` | La crea si no existe; si existe, `409 sync:library:exists`. El cliente propone `library_id`, porque va en el AAD. |
| `DELETE sync/library` | Pide `library_id` en el cuerpo. Borra la copia en la nube. Permitido siempre, también con el plan vencido. |
| `POST sync/uploads` | Hasta 100 `{object_id, size_bytes}`. Reserva cuota y devuelve URLs PUT firmadas por 15 minutos con `Content-Length` fijo. |
| `POST sync/commit` | Hasta 100 `{entity_id, base_revision, object_id}` o `{entity_id, base_revision, deleted: true}`. Devuelve un resultado por cambio. |
| `GET sync/changes?library_id=&after=&limit=` | Entidades con `seq > after`, en orden, hasta 500, con `next` y `has_more`. |
| `POST sync/downloads` | Hasta 100 `object_id`; devuelve URLs GET firmadas por 15 minutos. |

`sync/presign` se elimina: permitía subir sin confirmar. Ninguna versión publicada lo usa.

### Reglas

1. **Confirmación.** Antes de abrir la transacción, Core pide a R2 el tamaño real de cada objeto con HEAD y exige que coincida con el reservado. Después bloquea la fila de `sync_libraries`, compara `base_revision` con la revisión actual (0 si no existe), suma uno a la revisión y a `last_seq`, pasa el objeto a `live` y el anterior a `superseded`.
2. **Resultados independientes.** Cada cambio da `accepted` con `revision` y `seq`, o `conflict` con la revisión, el objeto y el borrado actuales. Un conflicto no frena a los demás.
3. **Reintentos.** Si se pierde la respuesta y el cliente reenvía el cambio, recibe un conflicto cuyo `object_id` es el suyo y lo toma como aceptado. Repetir `uploads` con el mismo objeto pendiente y tamaño vuelve a firmar sin reservar dos veces.
4. **Orden.** `seq` se asigna con la fila de la biblioteca bloqueada, para que un lector nunca vea un número y se pierda uno menor que se confirme después.
5. **Borrados.** La fila borrada queda como marca permanente, sin objeto.
6. **Cuota.** `pending + live` no supera la cuota del plan. `pending + live + superseded` no supera el doble, para que reescribir sin parar no dé espacio gratis. El código es `sync:quota`.
7. **Tamaño máximo.** `max_attachment_bytes` más 1024 bytes de envoltura.
8. **Plan vencido.** En el período de gracia se permiten `GET sync/library`, `changes` y `downloads`. Se conservan los códigos actuales, incluido `sync:access:free-ended`.
9. **Biblioteca distinta.** Si `library_id` no coincide, `409 sync:library:mismatch`.
10. **Limpieza.** Cada hora se borran de R2 los objetos `pending` y `superseded` con más de 24 horas, en lotes y con `FOR UPDATE SKIP LOCKED`. La fila se elimina solo si R2 confirmó. Como las URLs vencen a los 15 minutos, nadie puede volver a escribir un objeto ya borrado. Al borrar la biblioteca, sus objetos pasan a `superseded`.
11. **Logs.** Nunca incluyen `wrapped_key`, `recovery_salt` ni URLs firmadas.

La integración `r2` suma HEAD. `R2_ENDPOINT` opcional permite un servidor S3 local; `http` solo se acepta con `GIN_MODE` distinto de `release`.

## Cliente: `dotnote`

### Esquema 3 de `library.sqlite`

La migración solo agrega:

- `sync_entities`: PK (`kind`, `id`), `revision`, `base_json` (última versión común, necesaria para la fusión).
- `sync_dirty`: PK (`kind`, `id`), `stamp`.
- `sync_inflight`: PK (`kind`, `id`), `object_id`, `revision`, `content_json`. Se guarda antes de confirmar y se borra al conocer el resultado. Si la respuesta se pierde o la app se cierra, al ver su propio `object_id` en la nube el equipo toma ese contenido como base, sin crear una copia en conflicto.
- Triggers de alta, cambio y baja en `notes`, `notebooks` y `templates` que marcan la entidad con un `stamp` creciente. Cubren todas las vías de escritura, incluidas `UpdateNoteText`, agentes, folder sync y terminal.
- En `meta`: `sync_enabled`, `sync_user_id`, `sync_library_id`, `sync_cursor`, `sync_last_synced`.

La marca no prueba que haya un cambio: al sincronizar se compara la entidad con `base_json` usando la igualdad del dominio, que ignora `UpdatedAt`, `Revisions` y `AgentUnread`. Después de confirmar, la marca se quita solo si el `stamp` sigue igual.

**Contenido canónico:** JSON con `format: 1`, tipo, ID y campos de la entidad, sin `Revisions` ni `AgentUnread`. Se comprime con gzip antes de cifrar; al descomprimir hay un tope de 16 MiB. Un `format` mayor pausa el sync y pide actualizar. Todo campo nuevo obliga a subir `format`.

**Restaurar un respaldo** apaga el sync en ese equipo y borra su estado, en la misma operación. Al activarlo otra vez se unen las dos bibliotecas.

### Ciclo

1. Pedir todas las páginas de `changes` desde el cursor y descargar y descifrar los objetos, fuera de toda transacción.
2. Aplicar en una sola transacción: cuadernos primero, después plantillas y notas. La fusión usa el contenido local leído dentro de esa transacción. `base_json`, revisión y cursor se guardan en ella.
3. Cifrar lo pendiente, subirlo y confirmarlo en tandas. Orden: cuadernos con los padres primero, plantillas, notas; los borrados van al revés. Así otro equipo nunca recibe una nota antes que su cuaderno.
4. Ante un conflicto, volver al paso 1. Hasta 5 vueltas; después se espera al siguiente ciclo.

Se dispara al activar, al abrir la app, 5 segundos después de la última edición, cada 60 segundos y a pedido. Los errores de red esperan cada vez más, hasta 10 minutos. Un error de sesión, plan, cuota, clave o formato pausa el sync con su motivo. Nunca hay dos ciclos a la vez, y cerrar la app cancela el que esté en curso.

Aplicar cambios remotos no cuenta como actividad del día: se usa `UpdateLibrary` o su equivalente, no `Apply`.

### Fusión

Se compara base, local y remoto:

| Caso | Resultado |
|---|---|
| Solo cambió un lado | Gana ese lado. |
| Campos distintos | Se unen. |
| Mismo campo simple cambiado en los dos | Gana el remoto, que ya está confirmado. |
| Etiquetas | Fusión como conjunto: altas y bajas de ambos. |
| Cuerpo cambiado en los dos | Fusión por líneas. Si tocan las mismas líneas o líneas contiguas, queda la nota remota y la local se guarda como copia en conflicto. |
| Título cambiado en los dos | Igual que el cuerpo cuando choca: copia en conflicto. |
| Editada en un lado, a la papelera en el otro | Se conserva la edición y sale de la papelera. |
| Editada en un lado, borrada definitivamente en el otro | Se conserva la edición y se vuelve a subir. |
| Borrada en un lado, sin cambios en el otro o solo enviada a la papelera | Se borra. |
| En la papelera en los dos lados | Sigue en la papelera. |
| La fusión supera el tamaño máximo de una nota | Igual que un choque de líneas: copia en conflicto. |
| Nota cuyo cuaderno ya no existe | Queda sin cuaderno. |
| Cuaderno cuyo padre no existe, o ciclo entre cuadernos | Pasa a la raíz. |
| Plantilla cambiada en los dos | Gana la remota y la local queda como plantilla nueva. |

La copia en conflicto lleva cuaderno, título, cuerpo, etiquetas y estado. No hereda la publicación web, el origen de carpeta ni el fijado.

Antes de reemplazar el título o el cuerpo de una nota, su versión local entra en `Revisions`. La fusión por líneas reemplaza el rechazo actual de `mergeText`, así que el editor también gana con ella.

**Primera unión, sin base:** las entidades que están en un solo lado se agregan al otro. Si el mismo ID tiene igual contenido, se adopta. Si una nota difiere en título o cuerpo, queda la remota y la local pasa a copia en conflicto. Si solo difieren otros campos, se unen las etiquetas y en el resto gana el remoto, sin copia. Un cuaderno que difiere toma la versión remota, también sin copia. Las notas y los cuadernos iniciales que nadie tocó se quitan al unirse a una biblioteca existente; para reconocerlos, `meta` guarda sus IDs al crear el perfil.

**Otra cuenta:** si `sync_user_id` no es la sesión actual, el sync se pausa. Nunca mezcla bibliotecas de dos cuentas sin que la persona lo active.

### Adjuntos

Un adjunto es una entidad inmutable. Su ID es el que ya usa la app (`sha256.ext`), y las notas lo citan con `dotnote-asset:`.

- **ID opaco reconocible.** 24 bytes de HMAC(subclave de ID, `blob` + `0x00` + ID) más 8 bytes de HMAC(subclave de clase `dotnote/v1/blob-class`, esos 24 bytes). Quien tiene la clave distingue un adjunto de un texto sin descargarlo. Core ve los mismos 64 caracteres en los dos casos.
- **Contenido.** 4 bytes con el largo de la cabecera, cabecera JSON (`format: 1`, `kind: blob`, `id`) y los bytes originales. No se comprime. Al recibirlo se exige que la entidad, la cabecera y el SHA-256 coincidan.
- **Referencias.** Cuentan solo los cuerpos de notas, incluida la papelera, y de plantillas. Las revisiones no cuentan, porque son locales: si contaran, un equipo borraría lo que otro vuelve a subir.
- **Orden.** Primero se sincroniza el texto y después los adjuntos. Un adjunto pesado, ausente o sin cuota nunca frena las notas.
- **Tabla `sync_blobs`** (`entity_id`, `revision`, `object_id`, `deleted`, `unreferenced_since`). Al traer cambios, los de adjuntos se guardan aquí sin descargar nada, antes de avanzar el cursor.
- **Bajar.** Se descarga cada adjunto referenciado que esté vivo en la nube y falte en el disco. Un fallo no frena a los demás y se reintenta en el ciclo siguiente. Si el contenido no valida, se omite y se cuenta, sin volver a bajarlo hasta reiniciar.
- **Subir.** Se sube cada adjunto referenciado que esté en el disco y no esté vivo en la nube. Si dos equipos suben el mismo, el segundo recibe un conflicto y adopta el que ya está.
- **Borrar.** Un adjunto vivo sin referencias anota la fecha. A los 30 días se borra de la nube, nunca del disco. Si vuelve a citarse, se limpia la fecha o se sube otra vez.
- **Sin trabajo en reposo.** La comparación corre al iniciar, cuando cambió algo, cuando quedó algo sin terminar y una vez por día.
- **Respaldos.** Un adjunto que todavía no bajó no impide crear el respaldo: queda anotado como faltante, y restaurarlo lo acepta. Un archivo dañado sigue siendo un error.

### Código

- `internal/domain`: estado del sync, fusión y fusión por líneas, todo puro.
- `internal/platform/synccrypto`: claves, objetos y código de recuperación.
- `internal/adapters/integrations/synccloud`: cliente de los endpoints y de las URLs firmadas. Reemplaza `syncremote`, y `check_storage` pasa a `GET sync/library`.
- `internal/adapters/datasources/repositories/library`: esquema 3 y lectura y aplicación atómicas.
- `internal/usecases/cloudsync`: una operación por archivo (`get_status`, `start_setup`, `confirm_setup`, `join`, `sync_now`, `show_recovery_code`, `disable`, `delete_remote`) y `engine/`.

### Pantalla

Sección **Sync** en Preferences, con el diseño actual y textos en inglés:

- **Apagado:** qué se cifra, aviso sobre el código y botón Turn on.
- **Primer equipo:** muestra el código, Copy, y pide el último grupo.
- **Equipo nuevo:** pide el código.
- **Activo:** estado, última sincronización, pendientes, Sync now, Show recovery code, Turn off y Delete cloud copy con confirmación.
- **Pausado:** motivo y qué hacer.

Contrato entre la interfaz y Go (Wails), en camelCase:

- `SyncStatus`: `phase` (`off`, `syncing`, `idle`, `retrying`, `paused`), `reason` (vacío, `session`, `plan`, `free_ended`, `quota`, `key`, `format`, `library_missing`, `library_changed`, `account_changed`, `keyring`, `content`, `unknown`), `lastSyncedAt` en milisegundos o nulo, `pending`, `conflicts` y `skipped`.
- `GetSyncStatus`, `StartSyncSetup` (devuelve `mode`: `new` con `recoveryCode`, `join`, o `resume` si el llavero ya tiene la clave de la biblioteca que está en la nube), `ConfirmSyncSetup(lastGroup)`, `JoinSync(code)`, `ResumeSync`, `CancelSyncSetup`, `SyncNow`, `ShowSyncRecoveryCode`, `DisableSync` y `DeleteCloudCopy`.
- Evento `sync:status` con un `SyncStatus` en cada cambio.

Turn off conserva las notas locales y la copia en la nube.

## Fases

| Fase | Contenido | Criterio |
|---|---|---|
| 1. Core | Migración, endpoints, limpieza y retiro de `sync/presign`. | Tests de cada capa y prueba con Postgres real de dos confirmaciones simultáneas: una aceptada, otra en conflicto, sin huecos visibles en `changes`. |
| 2. Motor | Cifrado, fusión, esquema 3 y motor contra un servicio en memoria. | La batería de abajo. |
| 3. Producto | Cliente HTTP, Wails, pantalla Sync. Solo texto. | Dos perfiles temporales sincronizan contra Core y un S3 local. |
| 4. Adjuntos | La sección Adjuntos. | Un adjunto llega al otro equipo y se sube una sola vez. |
| 5. Después | Historial de 30 días, aprobar un equipo desde otro, teléfono. | Spec propio. |

Cloud Sync no se vende antes de cerrar la fase 4.

### Batería de la fase 2

Con dos y tres perfiles en `t.TempDir()`:

1. Cada fila de la tabla de fusión y de la primera unión.
2. Respuesta de `commit` perdida: no duplica ni crea copia.
3. Edición local mientras se sube: queda pendiente y llega en el ciclo siguiente.
4. Corte en cada paso del ciclo: al reintentar, los perfiles terminan iguales.
5. Secuencias aleatorias con semilla fija: todos convergen y ningún texto escrito desaparece de notas, copias y revisiones.
6. Un objeto alterado, intercambiado o con otra revisión se rechaza y no toca la biblioteca.
7. Código con un carácter cambiado: rechazado. Código correcto: recupera LK.
8. Nada de lo que recibe el servicio contiene títulos, textos, etiquetas, nombres ni IDs reales.
9. Un perfil de esquema 2 migra sin cambiar `note_json`. Con el sync apagado no hay ninguna conexión.
10. Un cuaderno vinculado a una carpeta y sincronizado no genera un bucle.

## Riesgos

- **Pérdida del código y de los equipos:** los datos de la nube se pierden. Es el costo de que nadie más pueda leerlos.
- **`base_json` duplica el texto en disco** para las notas sincronizadas. Se acepta por simplicidad y seguridad de la fusión.
- **Revisión externa:** conviene que otra persona con experiencia en criptografía revise el cifrado antes de cobrar.
