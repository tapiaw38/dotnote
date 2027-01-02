# Dotnote — sincronización, servicios en la nube y app mobile

**Estado:** propuesta para revisión · **Alcance:** sincronizar la biblioteca entre dispositivos, ofrecer Dotnote Cloud (sync y AI) como servicios pagos y sumar una app mobile para iOS y Android · **Documentos relacionados:** [implementación](implementacion.md), [front mobile](front-mobile.md).

## Contexto

Dotnote es local-first: cada perfil guarda su biblioteca en `library.sqlite` (esquema 2, `modernc.org/sqlite`, sin cgo), los adjuntos en `attachments/` direccionados por SHA-256 y los secretos en el keyring del sistema. Hoy existen tres formas de llevar notas fuera del equipo, ninguna pensada para varios dispositivos:

- **Folder sync** (`usecases/foldersync`): sincroniza un cuaderno con una carpeta de `.md`, con versión común por archivo y copia en conflicto. Lee metadatos de Git (`datasources/gitrepo`) pero no hace commits ni push.
- **Backups** (`usecases/backups`): snapshots completos del perfil, validados antes de restaurar.
- **Publish** (`usecases/publish`): publica una nota como Gist.

El editor ya resuelve ediciones concurrentes con un merge de tres vías por campo (`usecases/library/note_text.go`): si título o cuerpo cambiaron de los dos lados, la nota actual queda intacta y la edición se guarda como copia en conflicto. La sincronización reutiliza esa regla.

## Objetivos

- La misma biblioteca en el escritorio (Linux, Windows) y en el teléfono, con notas, cuadernos, plantillas propias, etiquetas, estados, revisiones, papelera y adjuntos.
- Funcionar sin conexión en todos los dispositivos; sincronizar cuando hay red.
- Un solo motor de sync con transportes intercambiables: Dotnote Cloud como camino principal, y Git o almacenamiento S3-compatible para quien quiera alojarlo por su cuenta.
- Vender dos servicios separados, Cloud Sync y Dotnote AI, sin cerrar el código de la app.

## Fuera de alcance

- Edición colaborativa en tiempo real o bibliotecas compartidas entre personas.
- Una app web.
- Sincronizar estado local de un equipo: carpetas vinculadas, acceso de agentes y propuestas pendientes, terminal, enlaces de código, API local, atajos globales, preferencias de ventana.
- Reescribir la lógica en JavaScript o TypeScript.

## Decisiones tomadas

| # | Decisión | Motivo |
|---|---|---|
| D1 | La app sigue siendo open source, con los servicios en la nube como producto pago. | Diferencial frente a apps de notas con sync pago y código cerrado. |
| D2 | La app mobile reutiliza el frontend Vue actual dentro de Capacitor (iOS y Android). | Un solo frontend, mismos componentes y mismo editor. |
| D3 | La lógica queda en Go. En mobile se compila con `gomobile bind` y se expone como plugin nativo de Capacitor, no como WebAssembly. | Reusar casos de uso, validaciones y SQLite tal cual. |
| D4 | SQLite en mobile con `modernc.org/sqlite`, el mismo driver que ya usa el escritorio. | Go puro, compila cruzado sin toolchain C para Android e iOS. |
| D5 | La sincronización es un puerto de la arquitectura hexagonal con tres adaptadores: Git, S3-compatible y Dotnote Cloud. | Self-hosting sin depender del servicio pago. |
| D6 | Git queda como opción de self-hosting (GitHub, GitLab o cualquier remoto), no como camino principal. | El producto que se vende es Dotnote Cloud. Git aporta historial gratis para quien lo elija. |
| D7 | S3-compatible cubre Cloudflare R2, Backblaze B2, MinIO y AWS S3. El historial lo maneja la app, porque el almacén solo guarda objetos. | Un adaptador, muchos proveedores. |
| D8 | Dotnote Cloud guarda los datos en Cloudflare R2. | Almacenamiento barato y sin costo de egreso. |
| D9 | Dos servicios separados: Cloud Sync (cerca de USD 4 por mes) y Dotnote AI (cerca de USD 4 por mes), con un combo de ambos (cerca de USD 7). | Cada persona paga lo que usa. Los precios son orientativos; ver P5. |
| D10 | Dotnote AI usa un modelo open source barato (por ejemplo DeepSeek) con un tope de uso mensual. Traer la clave propia de Claude u OpenAI sigue siendo gratis, como hoy. | Costo predecible y AI incluida sin configurar nada. |
| D11 | El login de Dotnote Cloud y de Dotnote Core usa `auth-api-be`, el servicio de autenticación propio que ya usa Practiq: email y contraseña, SSO con Google, token de acceso corto y token de refresco rotativo. | Ya tiene SSO y funciona en producción con Practiq, así que no hace falta armar otro. Lo que le falta está en [pendientes de `auth-api-be`](#pendientes-de-auth-api-be). |
| D12 | Las cuentas, los planes, las suscripciones, el cobro y la cuota de espacio los maneja **Dotnote Core**, un sistema nuevo con backend (`dotnote-core-be`) y panel web (`dotnote-core-fe`). Se apoya en `auth-api-be` para el login y toma como referencia proyectos anteriores para la estructura, la tipografía, los componentes y el modelo de suscripciones. | Un solo lugar para cuenta, plan y espacio, con piezas que ya están probadas. Ver [Dotnote Core](#dotnote-core). |
| D13 | Cloud Sync incluye 10 GB de espacio por persona. | Número de Walter al día de hoy; se puede ajustar antes de lanzar. |
| D14 | La suscripción y las recargas de AI se compran y se administran en el panel de Dotnote Core. La app solo inicia sesión y abre el panel. | El cobro vive en un solo lugar y no pasa por las tiendas. |
| D15 | El backend de Dotnote Core sigue exactamente la arquitectura hexagonal de `auth-api-be` (no la de `auth-api`): handlers, casos de uso y repositorios con el mismo estilo. | Mismo estilo en todos los servicios propios; detalle en [implementación](implementacion.md#estructura-de-dotnote-core-be). |
| D16 | La app y Dotnote Core se conectan con `auth-api-be` igual que Practiq: la app y el panel hacen login directo contra `auth-api-be`, y el backend valida el JWT, revisa la revocación y usa el claim `user_id` (el username de `auth-api-be`) como ID de la persona. | Mismo patrón probado en `practiq-fe` y `practiq-be`; detalle en [implementación](implementacion.md#cómo-se-conecta-dotnote-core-con-auth-api-be-d16). |
| D17 | **Conflictos:** merge de tres vías por campo contra el ancestro común; si el mismo campo cambió de los dos lados, queda la versión con reloj mayor y la otra como copia en conflicto. | Walter dice que así lo maneja hoy, y el código lo confirma: el editor ya hace ese merge y guarda la copia en conflicto (`usecases/library/note_text.go`), y folder sync también deja copias. El sync extiende la misma regla entre dispositivos (R3). |
| D18 | **Cifrado en tránsito (HTTPS) y en reposo (el de R2 y el del proveedor S3).** El cifrado de extremo a extremo queda para más adelante. | El de extremo a extremo complica Dotnote AI y la búsqueda del lado del servicio, y suma la recuperación de claves; se retoma cuando el sync esté estable. |
| D19 | **Tope de Dotnote AI:** cada suscripción de AI incluye unos USD 2 por mes de costo en tokens, vendida a USD 4 por ahora. Las claves de los proveedores (DeepSeek, OpenAI o Anthropic) son de Walter y viven solo en Dotnote Core; la app llama a la AI a través de Core, que mide el costo en tokens de cada pedido por persona y corta al llegar a los USD 2 del mes. | Margen fijo y control del gasto del lado del servidor, sin exponer claves en la app. |
| D20 | **Datos:** usuarios y roles quedan en `auth-api-be`. Dotnote Core tiene sus propias tablas: `profiles` con el ID de `auth-api-be` (como Practiq) y datos de perfil como teléfono y configuración, `token_consumptions` con el costo de cada pedido de AI, relacionada con `profiles`, las recargas de AI y una copia del estado de la suscripción; planes y cobros viven en `payment-api-be` (D21). | Sin copiar usuarios entre servicios; el detalle está en [implementación](implementacion.md#modelo-de-datos-de-dotnote-core-d20). |
| D21 | **Cobro con `payment-api-be`**, el microservicio de pagos propio (Python, FastAPI). Dotnote entra como un tenant más: ya maneja planes, suscripciones con Mercado Pago, cambio de plan, pausa, cancelación, ciclos de cobro, el derecho vigente de cada persona, pagos únicos y webhooks. | Reusar un servicio que ya cobra suscripciones, en vez de escribir el cobro en Dotnote Core. |
| D22 | **Al llegar al tope de Dotnote AI, la persona compra más tokens.** Empieza con el plan de USD 4 y suma recargas de pago único, por ejemplo de USD 2, 5 y 10. Regla de precio: cada compra da en tokens la mitad de lo que se paga (margen de 50 por ciento), usando un modelo simple y barato. Plan de USD 4 da USD 2 de tokens; recarga de USD 2 da USD 1; de USD 5 da USD 2,50; de USD 10 da USD 5. Lo recargado se suma al saldo del período. | Ingreso extra por uso con el mismo margen en todo, sin cortar a quien usa mucho. |
| D23 | **Cobro en dólares con Polar** como segundo gateway de `payment-api-be`, junto a Mercado Pago: Polar para quien paga desde el exterior, en USD; Mercado Pago para quien paga desde Argentina, en pesos. | Polar actúa como merchant of record (cobra a nombre propio y se ocupa de los impuestos de cada país) y paga a residentes y empresas de Argentina; Stripe no abre cuentas a empresas de Argentina. |

## Preguntas abiertas

Cada una cambia la implementación. Donde hay una recomendación está marcada como tal, no como decisión.

| # | Pregunta | Recomendación |
|---|---|---|
| P4 | **Recargas de AI** (D22): montos finales (USD 2, 5 y 10 son ejemplos) y si lo recargado vence al fin del período o se acumula. | Que lo recargado no venza mientras la suscripción siga activa. |
| P5 | **Detalles del cobro:** comisiones de Polar, cómo se elige el gateway (por país de la tarjeta o por elección de la persona) y precio en pesos para Argentina. | Elegir por el país que indica la persona en el panel, y revisar las comisiones de Polar antes de fijar los precios. |
| P6 | **Código de Dotnote Core:** abierto o cerrado. | Repositorios separados (`dotnote-core-be`, `dotnote-core-fe`), cerrados al principio. El protocolo de sync es abierto porque los adaptadores Git y S3 lo implementan en la app. |
| P7 | **Git en mobile.** | Sí, con `go-git` (Go puro) y token HTTPS. Si suma demasiado al binario, dejar Git solo en escritorio en la primera versión. |
| P8 | **Tamaño máximo de adjuntos** (hoy 10 MB) y qué pasa al llegar a los 10 GB (D13). | Mantener 10 MB por adjunto; al llegar a la cuota, el sync deja de subir y la app lo avisa, sin borrar nada. |
| P9 | **Retención del historial** en S3 y Cloud. | Las 20 revisiones por nota que ya guarda la app viajan con la nota; los blobs sin referencia se borran a los 30 días. |
| P10 | **Cuaderno vinculado a carpeta y sincronizado a la vez.** | Permitirlo: los cambios que trae el sync son escrituras normales de la biblioteca y folder sync los lleva a la carpeta como cualquier otra edición. Probar que no genere bucles. |
| P11 | **Dónde se despliega Dotnote Core.** | Empezar con los créditos de una cuenta nueva de AWS en plan pago con alerta de gasto, y pasar a un VPS barato cuando se terminen. Detalle y precios en [implementación](implementacion.md#6b-despliegue-de-dotnote-core). |

## Pendientes de `auth-api-be`

Revisado en las ramas `main` (cd60955) y `develop` (7a019f8, igual a `staging`), junto con cómo lo usan `practiq-fe` y `practiq-be`. Cada punto es un cambio en `auth-api-be`, no en Dotnote, y algunos también afectan a Practiq.

| # | Punto | Propuesta |
|---|---|---|
| A1 | Refresh tokens, login con Google nativo y el flujo de Google para mobile están en `develop` y `staging`, no en `main`. | Publicar esa versión antes de integrar Dotnote. |
| A2 | El flujo de Google para mobile tiene la URL de retorno fija en el dominio de Practiq. | Lista de URLs de retorno permitidas por aplicación, con una página de retorno para Dotnote. |
| A3 | Las sesiones de ese flujo (callback y poll por `state`) viven en memoria: se pierden al reiniciar y no funcionan con más de una instancia. | Guardarlas en Postgres o Redis, con el mismo vencimiento de 5 minutos. |
| A4 | El poll entrega los tokens a quien conozca el `state`. | `state` aleatorio largo generado por el cliente y PKCE, o un secreto de poll que solo conoce la app que empezó el login. |
| A5 | Los JWT son HS256 con un secreto compartido y sin `aud` ni `iss`. Un token de Practiq serviría en Dotnote Cloud, y cualquier servicio con el secreto puede emitir tokens. | Agregar `aud` por aplicación y pasar a firma asimétrica (RS256 o EdDSA) con JWKS, para que Dotnote Cloud valide sin conocer el secreto. |
| A6 | El login con Google nativo valida el ID token contra un solo client ID. | Aceptar una lista de client IDs (web, Android, iOS) por aplicación. |
| A7 | No hay endpoint para cerrar sesión en un dispositivo; solo cambiar o resetear la contraseña revoca todos los refresh tokens. | `POST auth/logout` que revoca el refresh token enviado. |
| A8 | No hay límite de intentos en login, registro y reseteo de contraseña. | Límite por IP y por email antes de abrirlo a usuarios de Dotnote. |
| A9 | Las cuentas son las mismas para Practiq y Dotnote. | Decidir si una persona tiene una sola cuenta para los dos productos (simple) o si se separan por aplicación. |

## Dotnote Core

Dotnote Core es el sistema nuevo del lado del servidor: un backend y un panel web. La app lo usa para la cuenta, el plan, el espacio, el sync en la nube y Dotnote AI. El login lo resuelve `auth-api-be` (D11); Dotnote Core confía en sus tokens y no guarda contraseñas.

### Referencias

La referencia es Coren, para la estructura, la tipografía, los componentes y el modelo de suscripciones:

- **`coren-app-be` y `coren-app-fe`** (Go con Gin y Postgres; Vue con PrimeVue): perfil por persona atado al ID de `auth-api-be`, créditos con historial de movimientos (`add` y `use`), prueba gratis, bloqueo de cuentas, verificación de licencia, admin, login de dispositivo para una CLI, y en el panel los tipos y el servicio de planes, suscripciones y clientes con Stripe.

Se toman la estructura, los patrones y el modelo; el código de Dotnote Core se escribe nuevo.

### Qué tiene que tener

| # | Pieza | Nota sobre la referencia |
|---|---|---|
| C1 | Planes, suscripciones, cambio de plan, pausa y cancelación. | Los resuelve `payment-api-be` (D21); Dotnote Core solo guarda qué plan corresponde a cada derecho y consulta el derecho vigente. |
| C2 | Webhooks del proveedor de pago. | `payment-api-be` ya recibe los de Mercado Pago; falta que avise a Dotnote Core de cada cambio (alta, renovación, atraso, baja, recarga pagada). |
| C3 | Cuota de espacio por persona, 10 GB en Cloud Sync (D13), controlada al firmar cada subida. | No existe en las referencias. |
| C4 | Planes con derechos (`sync`, `ai`) y un combo con los dos, para que la app pregunte por derechos y no por nombres. | En Coren un plan es una sola cosa. |
| C5 | Consumo de AI en `token_consumptions`, medido por el costo real en tokens de cada pedido y comparado con los USD 2 del mes (D19, D20). | Coren tiene los créditos y su historial, pero sin carga mensual. |
| C6 | Login de Google de la app con el flujo de Practiq (`auth/google/mobile/callback` y `poll`) y la página de retorno en el panel de Dotnote Core. | Coren usa un login de dispositivo propio; se deja de lado para seguir el patrón de Practiq (D16). |
| C7 | Prueba gratis y bloqueo de cuentas. | Se toman de Coren. |


Fuentes del cobro en dólares, consultadas el 1 de enero de 2027: [países de Stripe](https://stripe.com/global), [países de pago de Polar](https://polar.sh/docs/merchant-of-record/supported-countries.md).

## Requisitos y criterios de aceptación

### R1. Sincronización opcional y sin cambios para quien no la usa

- El sync está apagado por defecto. Con el sync apagado, la app se comporta exactamente como hoy y no hace ninguna conexión nueva.
- Activarlo nunca borra datos locales. La primera sincronización de un dispositivo con un remoto que ya tiene datos une las dos bibliotecas; no reemplaza una por otra.
- `library.sqlite` sigue siendo la fuente canónica de cada dispositivo. El esquema sube a 3 con una migración compatible que solo agrega tablas.
- **Aceptación:** un perfil existente abre con la versión nueva, migra al esquema 3 sin tocar las notas y, con el sync apagado, pasa todos los tests actuales. Activar el sync contra un remoto con otra biblioteca deja las notas de ambas.

### R2. Qué se sincroniza

- Se sincronizan notas (con revisiones, etiquetas, estado, fijado, orden, papelera y origen de agente), cuadernos, plantillas propias, la actividad diaria y los adjuntos.
- No se sincronizan: carpetas vinculadas, configuración y propuestas de agentes, proveedores y claves de AI, preferencias de ventana, atajos, terminal, API local ni el estado del propio sync.
- Un borrado definitivo (vaciar la papelera) deja una marca de borrado sincronizable, porque hoy la fila desaparece y otro dispositivo la volvería a subir.
- Los adjuntos viajan una sola vez por contenido, identificados por su SHA-256.
- **Aceptación:** con dos perfiles de prueba, cada tipo de cambio de la lista hecho en uno aparece en el otro después de sincronizar, incluido vaciar la papelera. Ningún dato de la lista de exclusiones aparece en el remoto.

### R3. Ediciones concurrentes y conflictos

- Cada versión de una entidad guarda el hash de su contenido, la versión de la que parte y un reloj híbrido (hora más contador y dispositivo) para ordenar.
- Si una versión parte de la otra, se aplica sin preguntar.
- Si son concurrentes, se hace merge de tres vías por campo contra el ancestro común (título, cuerpo; etiquetas como conjunto; el resto de metadatos por campo, gana el reloj mayor).
- Si el título o el cuerpo cambiaron de los dos lados, queda la versión con reloj mayor y la otra se guarda como copia en conflicto, igual que en el editor hoy. La copia nunca se sube a una carpeta vinculada hasta que el usuario la mueva.
- Editar una nota en un dispositivo y borrarla en otro conserva la edición y la saca de la papelera.
- **Aceptación:** tests de dos dispositivos para: edición en uno solo, ediciones en campos distintos (se unen), misma nota editada en los dos (una copia en conflicto), edición contra borrado (gana la edición) y tres dispositivos con cambios cruzados. Ninguno pierde texto.

### R4. Puerto de sincronización y protocolo común

- Un solo motor de sync habla con un puerto de almacenamiento remoto mínimo: leer, escribir, listar por prefijo y borrar objetos.
- El formato remoto es el mismo para los tres adaptadores, versionado (`v1/`), y cada dispositivo escribe solo en su propio prefijo. Eso evita necesitar escrituras condicionales en S3 y conflictos de merge en Git.
- El formato está documentado en el repositorio, para que cualquiera pueda implementar otro adaptador o auditar lo que se guarda.
- **Aceptación:** la misma batería de tests de sync pasa contra un adaptador en memoria, contra MinIO y contra un repositorio Git local.

### R5. Adaptador S3-compatible

- Configuración: endpoint, región, bucket, prefijo, estilo de ruta (path-style), access key y secret key. La secret key va al almacén de secretos, nunca a un archivo.
- Funciona con Cloudflare R2, Backblaze B2, MinIO y AWS S3.
- Un botón Test connection escribe, lee y borra un objeto de prueba y explica el error en términos del usuario.
- Solo HTTPS, salvo que el usuario marque de forma explícita un endpoint HTTP local (por ejemplo MinIO en su red).
- **Aceptación:** sync entre dos perfiles contra MinIO en CI y una prueba manual documentada contra R2.

### R6. Adaptador Git

- Configuración: URL del remoto HTTPS, rama y token de acceso (al almacén de secretos).
- Cada sincronización hace commit de los objetos del dispositivo y push; el historial del remoto es el historial de Git.
- No usa el binario `git` del sistema en mobile.
- **Aceptación:** sync entre dos perfiles contra un repositorio bare local en CI, sin conflictos de merge de Git.

### R7. Dotnote Cloud (Cloud Sync)

- Es el camino por defecto en la pantalla de sync: iniciar sesión y listo, sin configurar almacenamiento.
- El inicio de sesión usa `auth-api-be` (D11): email y contraseña o Google, con token de acceso de 15 minutos y token de refresco rotativo de 30 días guardado en el almacén de secretos.
- El servicio autentica, controla cuota y suscripción y entrega URLs firmadas para leer y escribir en R2. Los datos no pasan por el servidor de aplicación.
- La cuota es de 10 GB por persona (D13), contando blobs y adjuntos. Al llegar, el servicio rechaza subidas con `sync:quota`, la app lo muestra y las notas locales siguen intactas.
- Con la suscripción vencida, los datos quedan disponibles para descargar durante un período de gracia y la app lo avisa; nada se borra sin avisar.
- **Aceptación:** con un servicio de prueba local, un perfil inicia sesión, sincroniza, se le vence la suscripción, ve el aviso y puede seguir leyendo y exportando sus notas locales.

### R8. Dotnote AI

- Aparece como un proveedor más en la lista de AI, junto a los actuales, y usa la sesión de la cuenta en vez de una API key.
- Dotnote Core mide cada pedido por el costo real en tokens del modelo usado y corta al llegar a unos USD 2 por persona y por mes (D19). Cada respuesta informa el uso restante del mes. Al llegar al tope, el error dice cuánto falta para que se renueve y ofrece comprar una recarga (D22).
- Traer la clave propia de Claude, OpenAI u otro proveedor sigue igual que hoy y sin costo.
- Solo se envía al servicio el texto del pedido, como con cualquier otro proveedor. Nada queda guardado del lado del servicio más allá del conteo de uso.
- **Aceptación:** con el servicio de prueba, reescribir y sugerir funcionan con Dotnote AI, el uso restante se ve en Preferences y el tope devuelve el error del catálogo con la opción de cambiar de proveedor.

### R9. App mobile

- Capacitor con el frontend Vue actual, y el core en Go vía `gomobile` como plugin nativo.
- Primera versión: cuadernos, lista de notas, editor, vista previa, búsqueda, etiquetas, estados, plantillas, adjuntos (ver y agregar fotos), papelera, revisiones, sync y AI.
- Quedan para después o solo en escritorio: folder sync, terminal, puente de agentes y MCP, enlaces de código, API local, captura rápida, atajos globales, publicar Gists y backups locales automáticos.
- Funciona sin conexión; sincroniza al abrir, al volver al primer plano y a pedido.
- Detalle de pantallas y comportamiento en [front-mobile.md](front-mobile.md).
- **Aceptación:** en un emulador Android y un simulador iOS, crear una nota sin conexión, sincronizarla al recuperar la red y verla en el escritorio; editar la misma nota en los dos sin conexión y obtener una copia en conflicto en ambos.

### R10. Seguridad y privacidad

- Secretos (claves S3, token de Git, sesión de Cloud, claves de AI) en el keyring del escritorio y en Keychain o Keystore en mobile. Nunca en archivos, `localStorage` ni logs.
- Los mensajes de error siguen la regla del catálogo: en inglés y sin rutas, claves ni texto de notas.
- El remoto nunca recibe secretos ni datos de la lista de exclusiones de R2.
- **Aceptación:** un test revisa que los objetos subidos no contienen claves ni rutas del perfil, y que los errores de los adaptadores pasan por el catálogo.

## Riesgos

- **El core no compila hoy para mobile.** Los casos de uso importan adaptadores concretos y algunos `*_linux.go` usan D-Bus; Android cumple el tag `linux` de Go, así que esos archivos entrarían al binario de Android. Es el primer trabajo del plan.
- **Reglas de las tiendas** sobre suscripciones (P5) pueden cambiar el modelo de cobro dentro de la app.
- **Builds de iOS** requieren macOS y una cuenta de Apple Developer; hoy Dotnote se construye en Linux y Windows.
- **Sin cifrado de extremo a extremo** en la primera versión (D18): el servicio y el almacenamiento podrían leer las notas. Hay que decirlo claro en la página de precios y en la política de privacidad.
- **Carga de escritura** sobre `UpdateLibrary`: el sync escribe desde otro hilo mientras la UI, los agentes, folder sync y la terminal también escriben. Tiene que pasar por el mismo camino serializado.
