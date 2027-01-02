# Diseño: limpieza de adjuntos sin carreras

Completa las reglas L1 a L9 de [compresion-imagenes.md](compresion-imagenes.md). Tarea C del [plan](imagenes-plan.md).

## Borrado

1. **Orden de bloqueos: primero `attachments.Store.mu`, después la escritura de la biblioteca (`writeMu`).** Es el orden que ya usa `AddWithCommit`. Nunca al revés.
2. `attachments.Repository` suma una operación que toma `s.mu` y ejecuta una función con acceso a listar y borrar. Dentro de ella, el caso de uso abre una escritura de la biblioteca, **vuelve a leer** notas, revisiones, plantillas y alias, decide y borra antes de soltar los dos bloqueos. El escaneo previo solo propone candidatos; decide esta segunda lectura.
3. **Adjuntar sin nota todavía.** `Add` guarda el archivo segundos antes que la nota. Si el archivo ya existía, `Add` y `Put` actualizan su fecha de modificación. Solo se borra si `unreferenced_since` **y** la fecha del archivo tienen más de 30 días. Esto también protege los archivos que `Restore` escribe antes de cambiar la biblioteca.
4. **Propuestas de agentes.** Se leen de `agent-proposals.json` dentro de la misma operación, sin tomar el mutex del bridge, para no invertir bloqueos. Archivo ausente es lista vacía; cualquier otro error cancela la pasada. Comprobar que toda propuesta pendiente está en ese archivo; si alguna vive solo en memoria, pedirla al bridge antes de tomar los bloqueos.
5. **Respaldos.** El servicio de respaldos expone un candado que `Create`, `Restore` y el respaldo automático toman. La limpieza usa `TryLock` y, si está ocupado, deja la pasada para después.
6. **Archivos.** Solo nombres que cumplen `idPattern`, archivos regulares vistos con `Lstat`. Un fallo al borrar uno se registra, conserva su fila y sigue con el resto.
7. **Alias.** El archivo detrás de un alias está en uso si su original está citado. Si el original no está citado y vence, se borran el archivo y la fila del alias, salvo que el archivo también se cite con su propio ID.
8. Reloj atrasado: si `unreferenced_since` queda en el futuro, se vuelve a fijar en el momento actual.

## Papelera

Una sola `UpdateLibrary` decide y borra: `ahora - max(DeletedAt, trash_purge_from) > 30 días`. Si `trash_purge_from` no existe, esa pasada lo fija y no borra nada. `RestoreSnapshotBytes`, junto a `clearRestoredSync`, fija `trash_purge_from` en el momento actual y vacía `attachment_orphans`; conserva los alias.

## Orden de trabajo

1. Papelera: repositorio, caso de uso y tests.
2. Huérfanos: repositorio, operación de `attachments`, caso de uso y tests.
3. Tests de carrera: adjuntar, volver a citar y restaurar mientras corre la limpieza.
4. Arranque en escritorio y móvil, límite de una vez por día y `Core.Resume()` en `mobile/`.
5. Llamada a `Resume` desde el plugin de `dotnote-app` al volver al frente.
6. Aviso de Trash en escritorio y móvil.

## Precisiones tras la primera entrega

- **Propuestas.** Reemplaza el punto 4. Las propuestas con `Link` y las que fallaron al guardarse viven solo en memoria. El bridge suma `WithPendingBodies(fn func(bodies []string) error) error`, que ejecuta `fn` con su mutex tomado. El orden completo es: candado de respaldos (`TryLock`), mutex del bridge, `attachments.Store.mu`, `writeMu`. El bridge ya llama a adjuntos y biblioteca en ese sentido, así que no se invierte. Comprobar que nada llama al bridge con esos bloqueos tomados. En móvil no hay bridge: la lista es vacía.
- **Operación de biblioteca.** `CleanAttachments(ctx, decide)` corre dentro de una escritura con `writeMu`: en la misma transacción lee biblioteca, alias y huérfanos, llama a `decide` y aplica los cambios que devuelve (huérfanos a fijar o quitar, alias a quitar). `decide` borra los archivos. Reemplaza los métodos sueltos de listar y borrar alias y huérfanos, que se eliminan junto con sus tests.
- **Fallo después de borrar el archivo.** Si la transacción no confirma, queda una fila de un archivo que ya no existe. La pasada siguiente la quita. No hace falta más.
- **Reloj.** El de `clearRestoredSync` puede seguir siendo el real: el test avanza el reloj que se pasa a la limpieza.
