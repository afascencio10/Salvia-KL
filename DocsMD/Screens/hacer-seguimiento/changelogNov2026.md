# Changelog — hacer seguimiento — noviembre 2026

## 2026-11-26 — El formulario deja de cargar por una URL demasiado larga

Al abrir un seguimiento V.4, el navegador pedía la estructura con un GET y metía el `formState` (departamentos, entidades y obligaciones) en la query. En el caso de Georgina Andrea esa URL medía 10.423 caracteres. El proxy de pruebas corta cerca de 8 KB y responde 414; en local el servidor de Go la acepta, por eso el mismo caso sí abría. La carga ahora es un POST con ese estado en el cuerpo. El GET se conserva para quien solo envía el id del envío.

## 2026-11-26 — Sin aviso al remitir a medidas de emergencia

En Seguimiento al plan de acción, marcar Medidas de Emergencia ya no muestra el aviso «Remitió a medidas de emergencia. Atención psicosocial y psicosocial OSIGNH quedan deshabilitadas.» La regla al completar sigue igual: si Equipos incluye medidas, no se crean las remisiones de psicosocial ni de OSIGNH. Los avisos de EPS y de Atención Hombres no cambian.

En una base que ya tiene el formulario, el aviso se oculta al arrancar. No se reescribe el resto de la definición ni se borran envíos.

## 2026-11-17 — Mi Salvia pasa por aprobación de notificaciones

En el seguimiento V.4, el canal Mi Salvia sigue creando la tarea `solicitud_entidad` para el agente que cerró el formulario. Esa tarea queda marcada para aprobación. Al gestionarla, el agente no remite a la entidad: abre una tarea del rol `an`. Notificaciones aprueba o devuelve. Si devuelve, el agente corrige el checklist y reenvía; el historial guarda cada comentario. Si aprueba, la tarea vuelve al mismo agente y, al confirmar, se crean las obligaciones pendientes y las `respuesta_entidad`. El formulario vigente y el registro no llevan esa marca.

## 2026-11-13 — Riesgo inminente en el plan del seguimiento V.4

En Seguimiento al plan de acción, después de «Medidas de emergencia a las que remite», el formulario pregunta «¿La remisión a medidas de emergencia es de riesgo inminente?». Es obligatoria y solo se ve si hay remisión a equipos y Equipos incluye Medidas de Emergencia. Sí y No se guardan igual que en el formulario vigente: Sí marca la remisión y cada medida como riesgo inminente; No deja la remisión en urgencia normal.

La pregunta entra en la definición generada del formulario. En una base que ya tiene envíos no se reescribe el formulario: al arrancar, el parche la inserta justo después de las medidas, o la restaura si estaba borrada.

## 2026-11-12 — Mi Salvia exige un usuario en la sede

En Identificación de entidades, Seguimiento a entidades y Conclusión, «Mi Salvia» solo se puede marcar si esa sede tiene exactamente un usuario. Si no, el formulario muestra el aviso y no agrega la opción. «Otra» no se puede marcar porque la sede aún no existe. Al completar, un borrador que ya traiga `misalvia` sin ese usuario no crea `solicitud_entidad`: las pendientes quedan como pendientes y los demás canales siguen.

## 2026-11-12 — Entidad que no está registrada en el seguimiento V.4

En Identificación de entidades, elegir «Otra» y escribir el nombre ya no deja esa fila sin sede. Al completar el seguimiento por primera vez se crea, o se reutiliza, una `entity_branch` de la entidad genérica del sector. Nacional guarda el territorio vacío, departamental el código DANE y seis ceros, y municipal el DIVIPOLA de la vereda o zona. El mismo nombre, sector y territorio no duplica la sede. Con esa sede siguen `entity_case`, las obligaciones y los canales. Si la sede no se puede crear, esa fila no crea nada de eso.

Seguimiento a entidades no crea sedes: ahí «Otra» es el texto de una acción. En la conclusión, «Otra» sigue sin crear entidad ni tareas.

La pregunta Ciudad de Identificación quedó como Vereda o zona. Sigue siendo el centro poblado.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#entidad-que-no-está-registrada) | Qué crea y qué no, para QA |
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Pregunta «Otra ¿Cuál?» y el efecto al completar |
| `src/salvia/service/otra_sede.go` | Búsqueda o creación de la sede |
| `src/salvia/service/form_service_v4.go` | `v4ResolverOtra`, al procesar Identificación |
| `src/internal/models/entidad_generica.go` | Una entidad genérica por sector |
