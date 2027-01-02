# Cloud Sync: compresión de imágenes y limpieza de adjuntos

**Estado:** en desarrollo, revisado contra el código · **Plan:** [imagenes-plan.md](imagenes-plan.md) · **Fecha:** 1 de enero de 2027 · **Repos:** `dotnote` (escritorio y core de mobile); la sección Dotnote Core toca `dotnote-core-be` y `dotnote-core-fe` · **Parte de:** [spec.md](spec.md), sección Adjuntos (fase 4).

## Por qué

Con el plan gratis de Dotnote Cloud (unos 250 MB, según Walter) unas pocas fotos de celular llenan la cuota. Una foto de 4000 × 3000 px pesa entre 3 y 8 MB; achicada a 2000 px y recomprimida queda en unos 300 a 600 KB, sin diferencia visible dentro de una nota.

## Decidido

| # | Decisión | Fuente |
|---|---|---|
| C1 | Un check en la sección **Sync** de Preferences activa la compresión. | Walter, llamada del 1 de enero de 2027. |
| C2 | Viene activado por defecto. | Walter asintió en la llamada ("Claro, exactamente"). |
| C3 | Se comprime solo la copia que sube a la nube. El archivo original queda intacto en el equipo donde se adjuntó. | Walter respondió que sí a la propuesta que lo incluía. |
| C4 | La limpieza de adjuntos en la nube queda como está. | Walter, llamada del 1 de enero de 2027. |
| C5 | Cada equipo borra de su disco los adjuntos que ninguna nota usa desde hace unos días. | Walter aprobó sumarlo al spec. |
| C6 | La papelera se vacía sola a los 30 días, para que sus imágenes no queden retenidas para siempre. | Walter aprobó sumarlo al spec. |
| C7 | Revisar si mobile necesita lo mismo. | Walter. Resultado en la sección Mobile. |
| C8 | En el panel web, un botón que busca las imágenes sin usar y permite borrarlas, con confirmación. | Walter, llamada del 1 de enero de 2027. |
| C9 | En el panel web, un control para activar y desactivar la compresión. | Walter, misma llamada. |
| C10 | La copia comprimida se codifica en JPEG (PNG si tiene transparencia), no en WebP. | Walter aceptó la recomendación (ex P1). |
| C11 | En la nube va solo la copia de 2000 px, aunque el original quede en un solo equipo. | Walter aceptó la recomendación (ex P2). |
| C12 | Las imágenes ya subidas a tamaño completo quedan como están; no hay botón para recomprimirlas. | Walter aceptó la recomendación (ex P3). |
| C13 | Todo queda en este spec, incluida la parte de Core; no hay specs aparte en `dotnote-core-be` ni `dotnote-core-fe`. | Walter, misma llamada. |
| C14 | La app le pasa a Core los IDs opacos de los adjuntos que sobran y su peso, sin nombre ni contenido. La web muestra cuántas imágenes sobran y cuánto ocupan, sin miniaturas, y el borrado sigue el mismo camino que la limpieza automática de `blob_retire.go`. | Walter eligió esta opción (ex P10 y P11). |
| C15 | La compresión se hace antes del cifrado. | Walter, misma llamada. |
| C16 | Compresión y lectura de variantes salen juntas en una sola versión, sin versión de transición, porque todavía no hay usuarios de Cloud Sync. | Walter, misma llamada (ex P5). |

Lo demás de este documento es propuesta y está marcado así.

## Cómo funciona hoy

- `attachments.Store.add` guarda el archivo en la carpeta de adjuntos con nombre `sha256(bytes).ext`. Las notas lo citan con `dotnote-asset:<id>`.
- `Store.Read` y `Store.Verify` exigen que el SHA-256 del contenido coincida con el nombre. `synccodec.EncodeBlob` y `DecodeBlob` exigen lo mismo.
- `engine.uploadBlob` lee el archivo, lo envuelve con la cabecera `{format, kind: "blob", id}`, lo cifra y lo sube. El ID opaco de la entidad se deriva del ID real (`key.BlobEntityID(id)`).
- `planBlobs` sube lo que está en disco y no vive en la nube, y baja lo que vive en la nube y falta en disco, según `files.Has(id)`.
- El tope por adjunto es `domain.MaxAttachmentBytes` (10 MiB).

**La consecuencia importante:** si el otro equipo guardara la versión comprimida con el nombre original, `Store.Read` la daría por dañada. La propuesta de abajo resuelve eso sin tocar el texto de las notas.

## Propuesta

### Qué se comprime

- **R1.** Solo JPEG, PNG y WebP estáticos. GIF queda igual, para no romper animaciones. Lo que no es imagen no se toca.
- **R2.** Se achica para que el lado más largo mida como máximo **2000 px**, manteniendo la proporción. Nunca se agranda. (En la llamada se habló de 2000 px de ancho; con el lado más largo también se achican las fotos verticales.)
- **R3.** Antes de codificar se aplica la orientación EXIF, porque `image/jpeg` la ignora y las fotos de celular saldrían giradas. La copia comprimida no lleva metadatos: se van la ubicación GPS, la cámara y la fecha de la foto.
- **R4.** Si la copia comprimida no ahorra al menos un 10 % respecto del original, se sube el original.
- **R4b.** Antes de decodificar se leen las medidas con `image.DecodeConfig`. Con más de **40 megapíxeles** se sube el original. Un PNG de 27 KB puede medir 9000 × 9000 px y ocupar 324 MB al decodificarse, y quedarse sin memoria no es un error que R7 pueda atrapar.
- **R4c.** El perfil de color ICC de un JPEG se copia a la copia, porque sin él las fotos Display P3 se ven apagadas. Un PNG con perfil ICC o animado (`acTL`) y un WebP con perfil ICC se suben sin tocar. El ICC no lleva datos personales.
- **R5.** Una imagen con transparencia conserva la transparencia (C10).

### Formato (C10)

**JPEG calidad 80** para imágenes opacas y **PNG achicado** para las que tienen transparencia. Codifica la biblioteca estándar y achica `golang.org/x/image/draw`, módulo que ya es dependencia; igual en Linux, Windows y el core de Android hecho con gomobile. Se descartó WebP porque Go no trae codificador (`golang.org/x/image/webp` solo decodifica) y exigiría cgo con libwebp o una dependencia nueva.

### Dónde corre

- **R6.** La compresión corre en `uploadBlob`, justo antes de `EncodeBlob`, a través de un puerto nuevo `ImageShrinker` en `internal/adapters/integrations/imageshrink`. El dominio no importa paquetes de imagen.
- **R6b.** La compresión ocurre antes de `EncodeBlob` y de `synccrypto.Seal` (C15). Un objeto cifrado no se puede achicar: sus bytes no se distinguen de datos al azar. Un test verifica que lo que se sella ya es la copia comprimida.
- **R7.** Si la compresión falla por cualquier motivo, se sube el original y se sigue. Nunca frena la sincronización.
- **R8.** Si el check está apagado, se sube el original, como hoy.

### Qué viaja a la nube

- **R9.** El ID opaco de la entidad sigue derivándose del ID del **original**. Así dos equipos que tienen la misma foto original siguen compartiendo una sola entidad, y el segundo adopta la que ya está.
- **R10.** La copia comprimida viaja con una cabecera nueva:

  ```json
  { "format": 1, "kind": "image-variant", "id": "<id del original>", "stored": "<sha256 de la copia>.<ext>" }
  ```

  Al recibirla se exige que la entidad coincida con `id`, que el SHA-256 de los bytes coincida con `stored` y que el tipo real de imagen coincida con la extensión de `stored`.
- **R11.** Un cliente viejo rechaza `kind: "image-variant"` como contenido inválido: lo cuenta como omitido y no pausa el sync, porque `format` sigue en 1. Como todavía no hay usuarios, la lectura de variantes y la compresión salen juntas (C16).

### Qué ve el otro equipo

- **R12.** Guarda la copia como un adjunto normal, con su propio nombre real (`<stored>`), así `Store.Read` y `Verify` no cambian: siguen exigiendo que el contenido coincida con el nombre.
- **R13.** Anota en `library.sqlite` la tabla nueva `attachment_aliases` (`source_id` PK, `stored_id`). La migración (esquema 4) solo agrega esa tabla.
- **R14.** Los alias se resuelven con una operación nueva, `Resolve(id)`, que devuelve el ID del archivo real: `<id>` si está en disco y, si no, el del alias. `Has`, `Read`, `Put` y `Verify` no siguen alias: `Put` compara con `Read`, y fallaría por choque de hash al recibir el original (R16); los respaldos hacen `Read` y luego `Verify` con el mismo ID, y fallarían enteros. Así la nota se ve igual, nadie reescribe su texto y no aparecen conflictos.
- **R14b.** Todo el que lee un adjunto citado usa primero `Resolve` y toma tipo y extensión del ID real, porque un `.png` puede tener detrás un `.jpg`: `/media/`, exportar a HTML, exportar a Markdown, **Save as**, la lectura de adjuntos por agentes (MCP) y los respaldos. `/media/` responde `no-store` cuando usó un alias, para que R16 se vea sin esperar un año de caché.
- **R15.** `planBlobs` cuenta un adjunto con alias como presente, para no volver a bajarlo en cada ciclo.
- **R16.** Si más tarde ese equipo recibe el original (por ejemplo, alguien vuelve a adjuntar la misma foto ahí), se usa el original y el alias queda sin efecto.
- **R17.** Si ese equipo tiene que volver a subir el adjunto (vencieron los 30 días sin referencias y alguien lo volvió a citar), sube la copia que tiene, con la misma cabecera, sin recomprimir.
- **R18.** Los respaldos guardan el archivo real detrás del alias, con su propio ID, además de la tabla. Al restaurar, lo esperado se calcula con los alias del respaldo. Un respaldo sin alias se restaura igual que hoy. **Save as** sobre un adjunto con alias guarda la copia comprimida, con la extensión de la copia.

### Pantalla

- **R19.** En la sección Sync, en el estado Activo y en el paso que muestra el código del primer equipo, un check:
  - Texto: **Compress images before uploading**
  - Ayuda: *Photos are resized to 2000 px before they go to the cloud. The originals on this computer stay unchanged. Other devices get the smaller copy.*
- **R20.** La preferencia es de la cuenta y se guarda en Core (W7), así el check de la app y el del panel web muestran lo mismo. Cada equipo guarda la última que leyó en `meta` como `sync_compress_images`, para trabajar sin conexión; si nunca leyó ninguna, vale activado.
- **R21.** Contrato Wails: `SyncStatus` suma `compressImages` (boolean) y se agrega `SetSyncImageCompression(enabled)`. El evento `sync:status` lo lleva como el resto.

### Android

El teléfono usa el mismo core de Go, así que hereda la compresión sin código aparte. Las fotos HEIC no se reconocen como imagen hoy (se guardan como `.bin`) y quedan fuera de esta propuesta (ver P7).

## Limpieza de adjuntos

### Cómo funciona hoy

- **Nube.** `engine/blob_refs.go` junta los adjuntos citados en el cuerpo de las notas (papelera incluida) y de las plantillas. `engine/blob_retire.go` anota `unreferenced_since` en los que nadie cita y los borra del servidor a los 30 días (`blobKeep`). Si alguien los vuelve a citar, se limpia la fecha. Corre en cada escaneo de adjuntos: al cambiar algo o una vez por día. **Se deja igual (C4).**
- **Disco local.** Nada borra archivos de la carpeta de adjuntos. El único `os.Remove` está en `add_with_commit.go` y deshace un alta que falló. Un adjunto que se sacó de todas las notas queda en el disco para siempre.
- **Papelera.** Las notas en la papelera siguen en `lib.Notes` con `DeletedAt`, así que sus imágenes cuentan como usadas, local y en la nube, hasta que alguien borra la nota en forma permanente. Hoy eso es manual (**Delete permanently**).

### Propuesta

- **L1. Qué cuenta como usado en el disco.** El cuerpo de las notas, incluidas las de la papelera, el cuerpo de sus revisiones, las plantillas y el archivo guardado detrás de un alias (R13) cuando su original está citado. Las revisiones cuentan acá, aunque no cuenten en la nube, porque restaurar una revisión no debe dejar una imagen rota; es el mismo criterio que ya usa `backups/engine/snapshot_attachments.go`. Las propuestas de agentes pendientes también cuentan: `agent-proposals.json` guarda el cuerpo nuevo completo (`After`) y puede citar adjuntos. Si no se puede leer alguna de estas fuentes, esa pasada no borra nada.
- **L2. Cuándo se borra.** Un archivo que nadie usa anota la fecha en la tabla nueva `attachment_orphans` (`id` PK, `unreferenced_since`), en la misma migración del esquema 4. A los **30 días** sin uso se borra del disco (ex P8). Con Cloud Sync apagado, el disco tiene la única copia; con Cloud Sync activo, tiene la única copia en tamaño completo (C3), y bajarla de la nube no la recupera. Si vuelve a citarse antes, se quita la fila. El plazo cubre el caso de adjuntar una imagen y guardar la nota segundos después, o pegarla en otra nota tras sacarla de una.
- **L3. Cuándo corre.** Junto con el escaneo que ya existe: al abrir el perfil, cuando cambió la biblioteca y una vez por día. No depende de que Cloud Sync esté activo.
- **L4. Seguridad.** Nunca borra un archivo con nombre que no sea un ID válido, nunca sigue enlaces simbólicos y nunca borra mientras corre un respaldo o una restauración del mismo perfil. Un error al borrar se registra y se reintenta en la pasada siguiente, sin frenar nada.
- **L5. Orden con la nube.** Borrar del disco no toca la nube. Si la copia de la nube sigue viva y otra nota vuelve a citar el adjunto, se baja de nuevo; si ya pasaron los 30 días, se pierde. Los dos plazos son de 30 días.

### Vaciado automático de la papelera

- **L6.** Una nota con `DeletedAt` de hace más de **30 días** se borra en forma permanente, por la misma vía que **Delete permanently** (ver P9).
- **L6b.** El plazo se cuenta desde lo último entre `DeletedAt` y `trash_purge_from`, una fecha en `meta` que se fija la primera vez que corre esta versión y cada vez que se restaura un respaldo. Sin eso, la actualización borraría en el primer arranque las notas que ya llevaban más de 30 días en la papelera, y restaurar un respaldo viejo para recuperar una nota la borraría enseguida.
- **L7.** Corre al abrir el perfil y una vez por día. `trash_purge_from` es de cada equipo; el primero que llega al plazo borra para todos. Si un equipo la borra y otro la editó mientras tanto, rige la regla del spec: se conserva la edición.
- **L8.** Al borrarse la nota, sus imágenes dejan de estar usadas y siguen el camino de L2 en el disco y de `blob_retire.go` en la nube.
- **L9.** La vista Trash avisa: *Notes in the trash are deleted after 30 days.*

## Mobile

Revisé `mobile/` y `internal/platform/bootstrap/mobile/compose.go`: el teléfono arma el mismo `attachments.Store` sobre la carpeta del perfil (`attachmentsRepo.New(profile.Dir)`) y usa los mismos casos de uso de adjuntos y de biblioteca. Tiene los mismos dos problemas: archivos huérfanos que nunca se borran y una papelera que retiene imágenes. En el teléfono importan más, porque el espacio es más chico y las fotos de la galería son las más pesadas.

- **M1.** La limpieza (L1 a L5) y el vaciado de la papelera (L6 a L8) van en los casos de uso del core, no en el escritorio, así el teléfono los hereda sin código aparte.
- **M2.** En el teléfono no se confía en una tarea de fondo diaria, porque Android suspende la app. Se corre al abrir la sesión y cuando la app vuelve al frente, con el mismo límite de una vez por día. Hace falta exponer esa llamada en `mobile/` para que la app la dispare.
- **M3.** La compresión (R1 a R18) también corre en el core, así que el teléfono comprime lo que sube con el mismo check.

## Dotnote Core: panel web

El panel de la cuenta es `dotnote-core-fe` (hoy en la rama `feat/dotnote-cloud`), con endpoints en `dotnote-core-be`, porque ahí vive la cuota. Por C13, esta sección es el spec de esa parte para los dos repos de Core.

### La restricción

Por el cifrado de extremo a extremo (spec.md, Cifrado; reemplaza a D18 del PR #27), Core no sabe qué entidad es un adjunto ni qué nota lo cita: solo ve IDs opacos, tamaños y fechas. Por eso Core no puede calcular por su cuenta qué imágenes sobran. Quien lo sabe es la app, que ya anota `unreferenced_since` en `sync_blobs` (`blob_retire.go`).

### Propuesta

- **W1. La app avisa qué sobra.** En cada escaneo de adjuntos, la app envía `PUT sync/unused` con hasta 1000 `{entity_id, revision, since}`, los más viejos primero, de adjuntos vivos que nadie cita. Reemplaza la lista anterior completa, así un adjunto que vuelve a citarse sale solo.
- **W2. Tabla en Core** (migración `000004` de `dotnote-core-be`, junto a `sync_entities` y `sync_objects` de la `000002`): `sync_unused` (`profile_id`, `entity_id`, `revision`, `since`, `reported_at`), PK (`profile_id`, `entity_id`). Core solo guarda IDs que existen y están vivos en `sync_entities`.
- **W3. Qué muestra el panel.** En el Dashboard, debajo de la barra **Cloud Sync storage**, una tarjeta **Unused images** con la cantidad y lo que libera, sumando `size_bytes` de `sync_objects`. Sin nombres ni miniaturas, porque Core no puede descifrarlas y verlas en la web obligaría a descifrar en el navegador con el código de recuperación.
- **W4. Borrar ya.** El botón **Delete unused images** abre una confirmación: *This permanently deletes N images (X MB) from the cloud. This can't be undone.* Al confirmar, `POST sync/unused/delete` con los `{entity_id, revision}` que mostró. Si la revisión cambió desde el informe, el adjunto volvió a subirse y se saltea. Core, en una transacción con la fila de `sync_libraries` bloqueada, confirma un borrado por cada uno que siga en `sync_unused` y vivo, igual que `POST sync/commit` con `deleted: true`, y libera la cuota. Los que ya no están en la lista se saltean. Se permite también con el plan vencido, como `DELETE sync/library`.
- **W5. La app se entera sola.** El borrado llega como un cambio más de `GET sync/changes`, y la app lo trata como un borrado de `blob_retire.go`. Si un equipo vuelve a citar ese adjunto y todavía tiene el archivo, lo vuelve a subir.
- **W6. El mismo botón en la app.** La sección Sync de escritorio muestra la misma lista, con miniatura y la nota donde estuvo por última vez, porque la app sí tiene la clave. Borra con el mismo endpoint. El ID opaco no se puede invertir: la app lo calcula para los archivos del disco y los citados por revisiones. Si no encuentra el archivo, muestra *Not on this device*.
- **W7. Compresión desde la web.** Un interruptor **Compress images before uploading** en el Dashboard. Core guarda `compress_images` (boolean, por defecto `true`) en `profiles`. `GET sync/library` lo devuelve. `GET` y `PUT sync/preferences` lo leen y cambian, también antes de crear la biblioteca. Gana el último que escribe. La app lo lee en cada ciclo y lo aplica en la próxima subida.

### Qué puede ver Core (cambio respecto de spec.md)

Con W1 (C14), Core pasa a saber que ciertas entidades opacas son adjuntos sin usar, y desde cuándo. No ve su contenido, su nombre ni qué nota los citaba. Hay que decirlo en la política de privacidad y en la sección Sync.

**Alternativa descartada:** que la app informe solo el total (cantidad y peso) y que la web deje un pedido de borrado que ejecuta la próxima app abierta. Core no sabría cuáles son adjuntos, pero el espacio se liberaría recién al abrir una app.

## Criterios de aceptación

1. Una foto JPEG de 4000 × 3000 px y unos 5 MB llega a la nube con el lado largo en 2000 px y menos de 1 MB. El archivo local sigue con su SHA-256 original.
2. Una foto de celular con orientación EXIF llega derecha y sin GPS.
3. Un PNG con transparencia conserva la transparencia. Un GIF animado llega igual que el original.
4. Una imagen de 800 px ya comprimida se sube tal cual (regla del 10 %).
5. El segundo equipo muestra la imagen en la nota y en la vista previa, `Has` da verdadero y no la vuelve a bajar en el ciclo siguiente.
6. Con el check apagado, el adjunto sube idéntico al original.
7. Dos equipos con la misma foto original crean una sola entidad en la nube.
8. Un respaldo del segundo equipo, restaurado en un perfil temporal, muestra la imagen.
9. Un cliente sin soporte de variantes cuenta la imagen como omitida y sigue sincronizando el texto.
10. Si la compresión falla (imagen dañada), se sube el original y el sync no se pausa.
11. El panel muestra la cantidad y el peso de las imágenes sin usar que informó la app; al confirmar el borrado, la cuota baja y el otro equipo recibe el borrado en el ciclo siguiente.
12. Cambiar el interruptor en la web cambia el check de la app en el ciclo siguiente, y al revés.
13. Un adjunto que se saca de todas las notas sigue en el disco a los 29 días y ya no está a los 31, en un perfil temporal con reloj falso.
14. Un adjunto citado solo por una revisión, o solo por una nota en la papelera, no se borra.
15. Una nota con 31 días en la papelera se borra sola; una con 29 sigue ahí.
16. El core de mobile corre la limpieza al abrir la sesión, probado desde `mobile/`.
17. Con un PNG original que llegó como copia JPEG: la vista previa, exportar a HTML y a Markdown, **Save as** y la lectura por MCP entregan el tipo JPEG; y adjuntar después el original funciona.
18. Una imagen de más de 40 megapíxeles se sube sin decodificarla.
19. Al actualizar con una nota de 90 días en la papelera, la nota sigue ahí y se borra 30 días después. Lo mismo al restaurar un respaldo.
20. Un adjunto citado solo por una propuesta de agente pendiente no se borra.
21. `make check-arch` pasa: sin comentarios y archivos de producción de hasta 200 líneas.

## Valores elegidos para empezar

Walter puede cambiarlos; ninguno obliga a rehacer trabajo.

- **P4.** 2000 px y calidad 80, fijos.
- **P6.** No se muestra el ahorro en esta versión.
- **P7.** HEIC queda fuera.
- **P8.** 30 días en el disco, no 7 (ver L2).
- **P9.** 30 días fijos en la papelera.
- **P12.** Gana el último que escribe, sin aviso.

**Límite conocido:** el tope de 10 MiB se aplica al adjuntar, antes de comprimir. Una foto de 12 MB se sigue rechazando.

## Fuera de alcance

Comprimir el archivo local, video, PDF, el plazo de 30 días de la nube, recomprimir lo ya subido (C12) y miniaturas en la web: la nube sigue viendo objetos cifrados de tamaño variable.
