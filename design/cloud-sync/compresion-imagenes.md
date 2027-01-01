# Cloud Sync: compresión de imágenes y limpieza de adjuntos

**Estado:** propuesta · **Fecha:** 1 de enero de 2027 · **Repo:** `dotnote` (cliente de escritorio y core de mobile; Core no cambia) · **Parte de:** [spec.md](spec.md), sección Adjuntos (fase 4).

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
- **R2.** Se achica para que el lado más largo mida como máximo **2000 px**, manteniendo la proporción. Nunca se agranda. (Propuesta de la llamada decía 2000 px de ancho; con el lado más largo también se achican las fotos verticales.)
- **R3.** Antes de codificar se aplica la orientación EXIF, porque `image/jpeg` la ignora y las fotos de celular saldrían giradas. La copia comprimida no lleva metadatos: se van la ubicación GPS, la cámara y la fecha de la foto.
- **R4.** Si la copia comprimida no ahorra al menos un 10 % respecto del original, se sube el original.
- **R5.** Una imagen con transparencia conserva la transparencia (ver P1).

### Formato (ver P1)

En la llamada se propuso WebP. La biblioteca estándar de Go no tiene codificador WebP (`golang.org/x/image/webp` solo decodifica), así que WebP exige cgo con libwebp o una dependencia nueva. Recomiendo empezar con **JPEG calidad 80** para imágenes opacas y **PNG achicado** para las que tienen transparencia: todo con la biblioteca estándar, igual en Linux, Windows y el core de Android hecho con gomobile.

### Dónde corre

- **R6.** La compresión corre en `uploadBlob`, justo antes de `EncodeBlob`, a través de un puerto nuevo `ImageShrinker` en `internal/adapters/integrations/imageshrink`. El dominio no importa paquetes de imagen.
- **R7.** Si la compresión falla por cualquier motivo, se sube el original y se sigue. Nunca frena la sincronización.
- **R8.** Si el check está apagado, se sube el original, como hoy.

### Qué viaja a la nube

- **R9.** El ID opaco de la entidad sigue derivándose del ID del **original**. Así dos equipos que tienen la misma foto original siguen compartiendo una sola entidad, y el segundo adopta la que ya está.
- **R10.** La copia comprimida viaja con una cabecera nueva:

  ```json
  { "format": 1, "kind": "image-variant", "id": "<id del original>", "stored": "<sha256 de la copia>.<ext>" }
  ```

  Al recibirla se exige que la entidad coincida con `id`, que el SHA-256 de los bytes coincida con `stored` y que el tipo real de imagen coincida con la extensión de `stored`.
- **R11.** Un cliente viejo rechaza `kind: "image-variant"` como contenido inválido: lo cuenta como omitido y no pausa el sync, porque `format` sigue en 1. Igual conviene publicar primero una versión que sepa leer la variante y recién después activar la compresión (ver P5).

### Qué ve el otro equipo

- **R12.** Guarda la copia como un adjunto normal, con su propio nombre real (`<stored>`), así `Store.Read` y `Verify` no cambian.
- **R13.** Anota en `library.sqlite` la tabla nueva `attachment_aliases` (`source_id` PK, `stored_id`). La migración (esquema 4) solo agrega esa tabla.
- **R14.** Al resolver `dotnote-asset:<id>`, `Has` y `Read` buscan primero el archivo `<id>`. Si no está, siguen el alias. Así la nota se ve igual, nadie reescribe su texto y no aparecen conflictos.
- **R15.** `planBlobs` cuenta un adjunto con alias como presente, para no volver a bajarlo en cada ciclo.
- **R16.** Si más tarde ese equipo recibe el original (por ejemplo, alguien vuelve a adjuntar la misma foto ahí), se usa el original y el alias queda sin efecto.
- **R17.** Si ese equipo tiene que volver a subir el adjunto (vencieron los 30 días sin referencias y alguien lo volvió a citar), sube la copia que tiene, con la misma cabecera, sin recomprimir.
- **R18.** Los respaldos incluyen la tabla de alias, y restaurar la acepta. **Save as** sobre un adjunto con alias guarda la copia comprimida, con la extensión de la copia.

### Pantalla

- **R19.** En la sección Sync, en el estado Activo y en el paso que muestra el código del primer equipo, un check:
  - Texto: **Compress images before uploading**
  - Ayuda: *Photos are resized to 2000 px before they go to the cloud. The originals on this computer stay unchanged. Other devices get the smaller copy.*
- **R20.** La preferencia es de cada equipo y no se sincroniza. Se guarda en `meta` como `sync_compress_images`; si no existe, vale activado.
- **R21.** Contrato Wails: `SyncStatus` suma `compressImages` (boolean) y se agrega `SetSyncImageCompression(enabled)`. El evento `sync:status` lo lleva como el resto.

### Android

El teléfono usa el mismo core de Go, así que hereda la compresión sin código aparte. Las fotos HEIC no se reconocen como imagen hoy (se guardan como `.bin`) y quedan fuera de esta propuesta (ver P7).

## Limpieza de adjuntos

### Cómo funciona hoy

- **Nube.** `engine/blob_refs.go` junta los adjuntos citados en el cuerpo de las notas (papelera incluida) y de las plantillas. `engine/blob_retire.go` anota `unreferenced_since` en los que nadie cita y los borra del servidor a los 30 días (`blobKeep`). Si alguien los vuelve a citar, se limpia la fecha. Corre en cada escaneo de adjuntos: al cambiar algo o una vez por día. **Se deja igual (C4).**
- **Disco local.** Nada borra archivos de la carpeta de adjuntos. El único `os.Remove` está en `add_with_commit.go` y deshace un alta que falló. Un adjunto que se sacó de todas las notas queda en el disco para siempre.
- **Papelera.** Las notas en la papelera siguen en `lib.Notes` con `DeletedAt`, así que sus imágenes cuentan como usadas, local y en la nube, hasta que alguien borra la nota en forma permanente. Hoy eso es manual (**Delete permanently**).

### Propuesta

- **L1. Qué cuenta como usado en el disco.** El cuerpo de las notas, incluidas las de la papelera, el cuerpo de sus revisiones, las plantillas y el archivo guardado detrás de un alias (R13) cuando su original está citado. Las revisiones cuentan acá, aunque no cuenten en la nube, porque restaurar una revisión no debe dejar una imagen rota; es el mismo criterio que ya usa `backups/engine/snapshot_attachments.go`. Durante la implementación hay que confirmar si las propuestas de agentes pendientes citan adjuntos y, si es así, sumarlas.
- **L2. Cuándo se borra.** Un archivo que nadie usa anota la fecha en la tabla nueva `attachment_orphans` (`id` PK, `unreferenced_since`), en la misma migración del esquema 4. A los **7 días** sin uso se borra del disco (ver P8). Si vuelve a citarse antes, se quita la fila. El plazo cubre el caso de adjuntar una imagen y guardar la nota segundos después, o pegarla en otra nota tras sacarla de una.
- **L3. Cuándo corre.** Junto con el escaneo que ya existe: al abrir el perfil, cuando cambió la biblioteca y una vez por día. No depende de que Cloud Sync esté activo.
- **L4. Seguridad.** Nunca borra un archivo con nombre que no sea un ID válido, nunca sigue enlaces simbólicos y nunca borra mientras corre un respaldo o una restauración del mismo perfil. Un error al borrar se registra y se reintenta en la pasada siguiente, sin frenar nada.
- **L5. Orden con la nube.** Borrar del disco no toca la nube. Si la copia de la nube sigue viva y otra nota vuelve a citar el adjunto, se baja de nuevo; si ya pasaron los 30 días, se pierde. Con 7 días en el disco y 30 en la nube, el disco siempre se limpia antes.

### Vaciado automático de la papelera

- **L6.** Una nota con `DeletedAt` de hace más de **30 días** se borra en forma permanente, por la misma vía que **Delete permanently** (ver P9).
- **L7.** Corre al abrir el perfil y una vez por día. Como `DeletedAt` viaja con la nota, todos los equipos calculan la misma fecha. Si un equipo la borra y otro la editó mientras tanto, rige la regla del spec: se conserva la edición.
- **L8.** Al borrarse la nota, sus imágenes dejan de estar usadas y siguen el camino de L2 en el disco y de `blob_retire.go` en la nube.
- **L9.** La vista Trash avisa: *Notes in the trash are deleted after 30 days.*

## Mobile

Revisé `mobile/` y `internal/platform/bootstrap/mobile/compose.go`: el teléfono arma el mismo `attachments.Store` sobre la carpeta del perfil (`attachmentsRepo.New(profile.Dir)`) y usa los mismos casos de uso de adjuntos y de biblioteca. Tiene los mismos dos problemas: archivos huérfanos que nunca se borran y una papelera que retiene imágenes. En el teléfono importan más, porque el espacio es más chico y las fotos de la galería son las más pesadas.

- **M1.** La limpieza (L1 a L5) y el vaciado de la papelera (L6 a L8) van en los casos de uso del core, no en el escritorio, así el teléfono los hereda sin código aparte.
- **M2.** En el teléfono no se confía en una tarea de fondo diaria, porque Android suspende la app. Se corre al abrir la sesión y cuando la app vuelve al frente, con el mismo límite de una vez por día. Hace falta exponer esa llamada en `mobile/` para que la app la dispare.
- **M3.** La compresión (R1 a R18) también corre en el core, así que el teléfono comprime lo que sube con el mismo check.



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
11. Un adjunto que se saca de todas las notas sigue en el disco a los 6 días y ya no está a los 8, en un perfil temporal con reloj falso.
12. Un adjunto citado solo por una revisión, o solo por una nota en la papelera, no se borra.
13. Una nota con 31 días en la papelera se borra sola; una con 29 sigue ahí.
14. El core de mobile corre la limpieza al abrir la sesión, probado desde `mobile/`.
15. `make check-arch` pasa: sin comentarios y archivos de producción de hasta 200 líneas.

## Preguntas abiertas

- **P1. Formato.** JPEG 80 y PNG con la biblioteca estándar (recomendado), o WebP, que pesa un 25 a 35 % menos pero necesita cgo o una dependencia nueva.
- **P2. El original vive en un solo equipo.** Si se pierde el equipo donde se adjuntó la foto, la nube solo tiene la copia reducida. Esto cambia el objetivo 4 del spec ("perder un equipo no pierde las notas"): las notas se conservan, pero las fotos quedan a 2000 px. ¿Se acepta, o se ofrece un modo "originales en la nube" en planes pagos?
- **P3. Imágenes ya subidas.** Los adjuntos son inmutables, así que lo ya subido queda a tamaño completo. ¿Se deja así, o se suma un botón **Compress images already in the cloud** que las reemplaza y libera cuota?
- **P4. Calidad y tamaño.** ¿2000 px y calidad 80, o valores configurables?
- **P5. Orden de publicación.** ¿Una versión solo con la lectura de variantes y la siguiente con la compresión activada, o todo junto si todavía no hay nadie usando Cloud Sync?
- **P6. Ahorro visible.** ¿Mostrar en la sección Sync cuánto espacio se ahorró?
- **P7. HEIC.** ¿Convertir fotos HEIC de iPhone, que hoy ni siquiera se muestran como imagen?
- **P8. Plazo en el disco.** ¿7 días sin uso, o menos?
- **P9. Vaciado configurable.** ¿30 días fijos, o una opción en Preferences (30 días, 90 días, nunca)?

## Fuera de alcance

Comprimir el archivo local, video, PDF, el plazo de 30 días de la nube, y cambios en Core: la nube sigue viendo objetos cifrados de tamaño variable.
