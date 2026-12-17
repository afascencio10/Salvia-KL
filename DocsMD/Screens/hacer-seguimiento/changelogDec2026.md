# Changelog — hacer seguimiento — diciembre 2026

## 2026-12-17 — Perspectiva profesional en la tarea de alerta

Al completar Identificación de entidades o Seguimiento a entidades con «Alerta por barreras» en una barrera nueva, la tarea de comité guarda el comentario de «¿Cuál es su perspectiva profesional frente a la barrera?» en `form_data.perspectivaProfesional`. La descripción sigue siendo «Alerta por barreras». El modal de la tarea y el detalle de la tarea completada muestran ese texto, solo lectura. Las alertas de una barrera que la entidad ya traía no piden el comentario y la tarea queda igual. Las tareas de alerta ya creadas no muestran el campo.

## 2026-12-04 — Entidades y barreras del seguimiento V.4

En Seguimiento a entidades y en Identificación de entidades, «Acciones institucionales pendientes» gana «Ninguna», exclusiva. El seguimiento de las barreras que la entidad ya trae se dibuja después de la actualización de la ruta y el encabezado muestra el nombre de la barrera.

«Gestión de la barrera por parte de Salvia» ofrece las tres opciones de «Gestión de la barrera» y «Orientación y enrutamiento - Llamada». Al completar, la activación crea el oficio, la alerta abre el comité y la llamada crea la tarea `gestion_llamada`. La orientación solo queda en el seguimiento.

La pregunta de motivo pasa a «¿Se realiza conclusión del seguimiento de la barrera?». Sale «La barrera fue superada de manera efectiva» y entran las dos opciones nuevas. Después va «Descripción», opcional, solo si el cierre es Sí. Ese texto queda en la respuesta y en las actuaciones del seguimiento.

En la barrera nueva, salud, justicia y protección son obligatorias y tienen «Otra». El texto de la otra barrera solo aparece al marcarla. La fecha aproximada no puede ser posterior a hoy.

«¿Salvia debe activar rutas en el marco de la debida diligencia?» se ve aunque el acuerdo sea No. Los canales y las gestiones siguen pidiendo las dos en Sí. «Ninguna» sale de los canales de Seguimiento a entidades y de Identificación de entidades.

En Valoración del riesgo, contacto indirecto abre el texto obligatorio «Con quién». En el plan de acción queda un solo «Motivo de remisión», visible para cualquier equipo. En la conclusión se quitan la entidad, «Otra ¿cuál?» y los canales, y esa sección deja de crear la entidad y las tareas de canal.

En una base que ya tiene el formulario, el cambio entra al arrancar y no borra envíos.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Textos, orden y cuándo se ve cada pregunta |
| `src/frontend/js/components/dinamic-form.js` | Ninguna, título de la barrera y fecha futura |
| `src/salvia/service/form_service_v4.go` | Oficio, alerta, llamada y descripción al completar |
| `src/internal/seed/seguimiento_v4_entidades_dic.sql` | Alta en bases que ya tienen el formulario |

## 2026-12-03 — La sede de «Otra» entra al Directorio

Al completar Identificación de entidades con Entidad = Otra, la sede que se crea o se reutiliza deja también un registro en el Directorio de entidades, con el mismo nombre, la dirección «Sin dirección registrada» y el id de la sede. El tipo queda en Otra. El municipio se llena cuando el DIVIPOLA es de un centro poblado; el departamental guarda el departamento y el nacional no guarda territorio. El formulario no cambia. Al arrancar se completan las sedes que ya existían y todavía no tenían directorio.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md) | Qué fila se crea en el directorio |
| `src/salvia/service/otra_sede.go` | Alta y relleno de las sedes que faltan |

## 2026-12-03 — Texto de los factores protectores

En Valoración del riesgo, la pregunta pasa a «Indique los factores protectores que se presentan en el caso». Las opciones no cambian. En una base que ya tiene el formulario, el texto se actualiza al arrancar.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Texto vigente de la pregunta |
| `src/internal/seed/seguimiento_v4_protectores.sql` | Renombre en bases que ya tienen el formulario |

## 2026-12-03 — Descripción y alerta en la conclusión

En Conclusión del ciclo de atención, al responder Sí a «¿Se realizó alguna acción institucional en la conclusión del caso?», aparecen el texto opcional «Describa las acciones desplegadas a partir de la conclusión del ciclo de atención:» y el aviso para registrar en Identificación de entidades cada destinataria de un oficio. El texto queda en la respuesta. El aviso no se responde y no bloquea el guardado. La entidad y los canales siguen igual.

En una base que ya tiene el formulario, las dos preguntas se agregan al arrancar. Si una ya está activa, no se mueve su orden.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Texto y aviso al marcar Sí |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#conclusión-del-ciclo-de-atención) | El texto no crea entidad ni tareas |
| `src/internal/seed/seguimiento_v4_conclusion_acciones.sql` | Alta en bases que ya tienen el formulario |

## 2026-12-02 — La barrera nueva ya no pregunta la institución

En Identificación de entidades y en Seguimiento a entidades, la tarjeta de barrera nueva deja de preguntar «¿A qué institución acudió?» en Salud, Justicia y Protección. La barrera queda ligada a la sede elegida o creada. En Seguimiento usa la sede de la entidad del caso. `specific_institutions` queda vacío en las barreras nuevas.

En una base que ya tiene el formulario, las seis preguntas se ocultan al arrancar. Las respuestas ya guardadas no se borran.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | La tarjeta ya no pregunta la institución |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md) | La sede queda en `entity_branch_id` |
| `src/salvia/service/form_service_v4.go` | Ya no escribe `specific_institutions` |
| `src/internal/seed/seguimiento_v4_sin_institucion.sql` | Oculta las preguntas en bases que ya tienen el formulario |

## 2026-12-02 — Extremos, ubicación de la barrera y llamada

En Valoración del riesgo, al marcar un factor extremo distinto de Ninguna aparece «Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.» El aviso no crea la remisión.

La barrera nueva, en Identificación de entidades y en Seguimiento a entidades, ya no pregunta Departamento, Municipio ni Vereda o zona. Al completar copia la ubicación de su entidad. Nacional queda sin territorio. Departamental guarda solo el departamento. Con municipio y vereda guarda departamento, municipio y el DIVIPOLA de la vereda o zona. En Seguimiento copia los tres datos de la entidad del caso.

Gestión de la barrera, en esas tarjetas, incluye «Gestión administrativa - Llamada». Al completar crea una tarea de Barreras, tipo `gestion_llamada`, asignada al agente, con esa descripción, y no crea oficio. El seguimiento de una barrera que ya existía sigue con activación y alerta.

En una base que ya tiene el formulario, el aviso se agrega al arrancar, las tres preguntas de ubicación se ocultan y la opción de llamada se agrega a las dos gestiones de barrera nueva. Las respuestas ya guardadas no se borran. Si el aviso ya está activo, no se mueve su orden.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Aviso, ubicación y opción de llamada |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md) | Qué se guarda y qué tarea se crea |
| `src/salvia/service/form_service_v4.go` | Copia de la ubicación y tarea `gestion_llamada` |
| `src/internal/seed/seguimiento_v4_extremo_barrera.sql` | Alta en bases que ya tienen el formulario |

## 2026-12-02 — Aviso de aptitud y motivos de remisión en el V.4

En Seguimiento al plan de acción, al elegir Atención psicosocial el aviso «Remisión:» pasa a «Remisión: SI cumple» o «Remisión: NO cumple» según los criterios. Cumple si está la opción de mujeres en todas sus diversidades y el resto suma al menos 3. Sin criterios el aviso se queda en «Remisión:». Al completar se usa esa misma cuenta. Si también está Medidas de Emergencia, se crean las medidas y la remisión psicosocial no se crea.

«Motivo de remisión a medidas de emergencia» aparece al elegir Medidas de Emergencia. «Motivo de remisión a psicosocial» aparece al elegir Atención psicosocial. Las dos son texto opcional y solo quedan en la respuesta.

En una base que ya tiene el formulario, las tres preguntas se agregan al arrancar. Si una ya está activa, no se mueve su orden.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Preguntas y cuándo se ven |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#seguimiento-al-plan-de-acción) | El aviso y los motivos no crean la remisión |
| `src/frontend/js/seguimiento-v4-state.js` | `psicoRemisionState` |
| `src/internal/seed/seguimiento_v4_remision_plan.sql` | Alta en bases que ya tienen el formulario |

## 2026-12-01 — Un seguimiento nuevo abre el formulario V.4

En el detalle del caso y en Mis seguimientos, Iniciar abre `/salvia/hacer-seguimiento-v4/:id`. Ya no pregunta si se usa el formulario vigente o el V.4. Un seguimiento que ya tiene envío del formulario vigente sigue en `/salvia/hacer-seguimiento/:id`.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| `src/frontend/js/components/follow-up-contact-modal.js` | Elige la ruta según el `form_id` ya guardado |
| `src/frontend/html/salvia/case_detail/get_case_detail_sv.html` | Iniciar envía `form_id` y el envío |
| `src/frontend/html/salvia/my_follow_ups/get_my_follow_ups.html` | Mis seguimientos conserva esos dos campos |

## 2026-12-01 — Confirmación de riesgo bajo en el V.4

En Valoración del riesgo, después de los factores extremos, el formulario muestra el aviso «El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar.» y pregunta «¿Confirmar reasignación del caso a riesgo bajo?». Aparecen si el caso está en nivel 3 o más, hay 3 o más protectores distintos de Ninguna y ningún factor extremo. Contestar Sí baja el caso a nivel 2 y al equipo Riesgo bajo: los seguimientos pendientes cambian de agente y el caso recibe «Reasignación de Caso». El calendario no se regenera.

Al completar, el servidor vuelve a contar. Un Sí que quedó guardado no baja el caso si después quitaron protectores o marcaron un extremo. «Seguimiento General» en «Equipo al que reasigna el caso» sigue bajando a nivel 2 aunque no se cumplan esas condiciones. Un extremo en nivel 1 o 2 sigue subiendo a nivel 4, y «Seguimiento de Riesgo» en nivel 1 o 2 sigue subiendo a nivel 3.

En una base que ya tiene el formulario, el aviso y la pregunta se agregan al arrancar, después de los extremos. Si la pregunta ya está activa, no se mueve el orden.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Preguntas y cuándo se ven |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#seguimiento-al-plan-de-acción) | Qué nivel y equipo quedan al completar |
| `src/frontend/js/seguimiento-v4-state.js` | `canReassignLow` según nivel, protectores y extremos |
| `src/salvia/service/form_service_v4.go` | `v4ReasignacionDestino` |
| `src/internal/seed/seguimiento_v4_confirmar_bajo.sql` | Alta en bases que ya tienen el formulario |
| `scripts/gen_seguimiento_v4_seed.js` | Las mismas preguntas en el seed de una instalación nueva |

## 2026-12-01 — El sector Otra lista las alcaldías

En Identificación de entidades del V.4, el sector Otra muestra en Entidad las alcaldías del municipio y las sedes ya escritas de la entidad genérica Otra. La opción Otra queda al final. Elegir una alcaldía asocia esa sede del catálogo. Escribir «Otra ¿cuál?» sigue creando o reutilizando la sede genérica del sector.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Desplegable de Entidad |
| `src/frontend/js/seguimiento-v4-state.js` | Catálogos `otra` y `otras_instituciones` cuando el sector es Otra |
