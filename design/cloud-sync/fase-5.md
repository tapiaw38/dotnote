# Cloud Sync, fase 5: borrador

Estado: borrador. No se implementa nada hasta que Walter decida los puntos marcados **Decidir**. Las fases 1 a 4 están en [spec.md](spec.md).

## Orden propuesto

1. Historial de 30 días.
2. Aprobar un equipo desde otro.
3. Teléfono.

El historial va primero: es lo que protege de un borrado o de una mala edición que el sync ya llevó a todos los equipos.

## 1. Historial de 30 días

Hoy una versión reemplazada se borra de R2 a las 24 horas.

- Core conserva 30 días las versiones reemplazadas y los borrados de texto. Los adjuntos no cambian nunca, así que no tienen versiones.
- Tabla `sync_versions`: biblioteca, entidad, revisión, objeto, tamaño y fecha. `GET sync/versions?entity_id=` las lista. `POST sync/downloads` las acepta.
- El AAD ya incluye la revisión, así que una versión vieja se descifra sin cambiar el formato.
- Restaurar crea una revisión nueva con el contenido viejo. Nunca reescribe el historial.
- En la app: pestaña **Cloud** junto a las revisiones locales, y **Deleted notes** en Sync.
- Para no guardar una versión cada 5 segundos mientras se escribe, se conserva la primera de cada 10 minutos y la última de cada día.

**Decidir:** si el historial ocupa la cuota del usuario. Recomiendo que no: el texto pesa poco y es difícil explicar un espacio que no se ve. Haría falta un tope interno, por ejemplo igual a la cuota.

**Decidir:** si el plan Free tiene historial. Recomiendo que sí, porque dura un solo mes.

## 2. Aprobar un equipo desde otro

Evita escribir el código de recuperación. El código sigue siendo la única salida si se pierden todos los equipos.

1. El equipo nuevo crea un par X25519 de un solo uso y envía a Core la clave pública y su nombre.
2. El equipo activo muestra la solicitud. Los dos muestran el mismo número de 6 dígitos, calculado con las dos claves públicas.
3. La persona compara y aprueba. El equipo activo cifra la clave de la biblioteca para esa clave pública.
4. El equipo nuevo la recibe y la guarda en el llavero. La solicitud vence a los 10 minutos.

La comparación es obligatoria: sin ella, Core podría cambiar la clave pública y quedarse con la biblioteca. Para que 6 dígitos alcancen, el equipo nuevo debe comprometerse con su clave (enviar primero su hash) antes de ver la del otro.

**Decidir:** si se agrega una lista de equipos con opción de quitar uno. Quitarlo de verdad exige crear otra clave y volver a subir toda la biblioteca. Recomiendo mostrar la lista ahora y dejar el cambio de clave para después, diciéndolo con claridad.

## 3. Teléfono

`dotnote-app` solo tiene un README.

- El cifrado, el formato y la fusión deben ser los mismos que en el escritorio. Una segunda implementación de la fusión es el mayor riesgo de perder texto.
- **Recomendación:** compilar con `gomobile` los paquetes Go puros (`domain`, `synccodec`, `synccrypto` y el motor) y escribir solo la interfaz con la tecnología que se elija.
- Primera versión: leer, buscar, crear y editar notas de texto. Sin agentes, carpetas vinculadas ni terminal.
- Sincroniza al abrir, al volver y después de editar. iOS no garantiza ejecución en segundo plano.

**Decidir:** tecnología de la interfaz, plataforma inicial y si la primera versión edita o solo lee.

## Antes de vender

- Revisión externa del cifrado.
- Prueba con un bucket real de R2. Hasta ahora se probó con un servidor local que verifica las firmas.
