# Acciones al completar — formulario vigente y V.4

Para QA: qué respuesta crea, actualiza o no toca un registro. Fuente: `processFollowUpSubmission` y `processFollowUpV4` en `src/salvia/service/`.

| | Vigente | V.4 |
|---|---|---|
| Form ID | `2d0aeb46-1af3-4c47-a0d5-c5bfc4d549ff` | `c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f` |
| Pantalla | `/salvia/hacer-seguimiento/:id` | `/salvia/hacer-seguimiento-v4/:id` |
| Al pasar de sección | Solo `answer` y, si hay repeater, `repeater_entry` | Igual |
| Al completar por primera vez | Efectos de abajo | Efectos de abajo |
| Si el seguimiento ya está `REALIZADO` | Solo timeline «Seguimiento Editado». No vuelve a crear barreras, entidades, remisiones, cierre ni reasignación | Igual |

Siempre, la primera vez que queda completo:

1. `follow_up_v2.status` = `REALIZADO` y `completed_at`.
2. `follow_up_attempt` con `was_answered = true` y motivo «Sí contestó».
3. Timeline «Seguimiento Ejecutado». El texto cuenta barreras nuevas y remisiones a equipos SALVIA. Las medidas cuentan dentro de ese número. Las entidades no.

La reasignación corre después de marcar `REALIZADO`, porque regenerar el calendario borra seguimientos `PENDIENTE`.

---

## Formulario vigente

```mermaid
flowchart TD
  done["Completa todas las secciones visibles"] --> ya{"Ya está REALIZADO"}
  ya -->|Sí| edit["Timeline: Seguimiento Editado"]
  ya -->|No| base["REALIZADO + intento Sí contestó + Seguimiento Ejecutado"]
  base --> s1["Valoración del riesgo"]
  base --> s2["Identificación de entidades"]
  base --> s3["Seguimiento a entidades"]
  base --> s4["Identificación de barreras"]
  base --> s5["Seguimiento a barreras"]
  base --> s6["Seguimiento de caso"]
  base --> s7["Conclusión"]
  s1 --> h{"Nuevos hechos = Sí"}
  h -->|Sí| ht["Timeline: Hechos del caso"]
  h -->|No| hn["Nada"]
  s1 --> r{"Nivel 1-2 y hay extremo"}
  r -->|Sí| r4["Riesgo 4, calendario, equipo Riesgo alto"]
  r -->|No| r2{"Nivel 1-2, 4 o más riesgos y confirma alto"}
  r2 -->|Sí| r3["Riesgo 3, calendario, equipo Riesgo alto"]
  r2 -->|No| r5{"Nivel 3 o más, 3 o más protectores, sin extremo y confirma bajo"}
  r5 -->|Sí| r6["Riesgo 2, calendario, equipo Riesgo bajo"]
  r5 -->|No| rn["El nivel no cambia"]
  s4 --> b["1 barrier_v2 OPEN por fila"]
  b --> bg{"Gestión de la barrera"}
  s6 --> eq{"Remite a equipos = Sí"}
  eq -->|No| eqn["Sin remisiones"]
  s7 --> c{"Concluye = Sí"}
  c -->|Sí| cc["Caso en cd + Cierre de Caso"]
  c -->|No| cn["El caso sigue abierto"]
```

`ninguno` no cuenta como factor. La pregunta «¿Se realiza reasignación con otro equipo?» de Seguimiento de caso no reasigna: la reasignación real es la de los factores.

### Valoración del riesgo

| Pregunta y respuesta | Qué crea o actualiza |
|---|---|
| ¿Se registraron nuevos hechos? = Sí | Timeline categoría General, tipo «Hechos del caso», con la descripción y la fecha. Si la fecha no parsea, usa ahora |
| Caso en nivel 1 o 2 y al menos un factor extremo distinto de `ninguno` | `risk_level` = 4. Regenera seguimientos pendientes del equipo Riesgo alto, actualiza equipo y agente, timeline «Reasignación de Caso». No pide confirmación |
| Caso en nivel 1 o 2, sin extremos, 4 o más riesgos y «Confirmar reasignación a riesgo alto» = Sí | Igual, con nivel 3 |
| Caso en nivel 3 o más, sin extremos, 3 o más protectores y «Confirmar reasignación a riesgo bajo» = Sí | Nivel 2, regenera calendario del equipo Riesgo bajo, actualiza equipo y agente, timeline «Reasignación de Caso» |
| Respondiente, efecto protector, texto de la situación de riesgo | Solo `answer` |

### Identificación de entidades

La pregunta de acuerdo no crea un registro y no condiciona a la de debida diligencia.

| Repeater y respuesta | Qué crea |
|---|---|
| «Entidades a las que ya acudió», una fila por sede elegida | `entity_case`. Si esa sede ya está en el caso, reutiliza el existente. Objetivo = «Otra información asociada a la Ruta». Radicado si lo escribió. Cada acción completada: `entity_case_obligation` completada. Cada pendiente: la misma tabla en pendiente. Si el valor es `otra`, el texto libre va en `custom_label`. La fecha de reporte solo queda en `answer` |
| «Entidades para activación de ruta» | Igual, sin radicado ni objetivo, y solo obligaciones pendientes. Además, un canal por valor marcado |
| Canal `notificacion` | `entity_letter` en `por_proyectar` y `case_task` Entidades · `proyectar_oficio` · «Proyectar oficio de activación de ruta», asignada al agente |
| Canal `llamada` | `case_task` Entidades · `gestion_llamada` · «Llamar a la entidad para gestionar la activación» |
| Canal `mi_salvia` | `case_task` Entidades · `solicitud_entidad` · «Hacer solicitudes a la entidad sobre obligaciones pendientes». Las pendientes de esa fila no se escriben en `entity_case_obligation`: quedan en el checklist de la tarea y se crean cuando el agente confirma la tarea |
| Sede que no es un id numérico | Esa fila no crea entidad ni tareas |

### Seguimiento a entidades

La sección solo aparece si el caso ya tiene entidades. La fila N se empareja con la entidad N del caso.

| Respuesta | Efecto |
|---|---|
| Cualquier fila | `entity_case_follow_up` y `entity_case.last_action`. Si «¿La Ruta se actualizó?» = Sí y hay motivo: «Ruta actualizada: {motivo}». Si no: «Seguimiento registrado sin cambios en la ruta» |
| Acciones marcadas como completadas | Esas filas de `entity_case_obligation` pasan a completada. No crea filas nuevas |
| «¿Se requiere nueva activación?» = Sí | Un canal por valor, con la misma tabla de arriba. Aquí el checklist de Mi Salvia va vacío: las pendientes no se difieren |

### Identificación de barreras

Visible solo si en valoración «¿Se identificaron barreras institucionales?» = Sí. Una fila crea siempre un `barrier_v2` en `OPEN`, con sector, barreras del sector, «otra barrera», las cuatro estructurales, fecha, funcionario, descripción, gestión y, si eligió entidad, `entity_branch_id`. Las entidades recién escritas en esta misma sesión no aparecen en ese desplegable.

| Gestión | Qué crea además de la barrera |
|---|---|
| `orientacion_llamada` Orientación y enrutamiento - Llamada | Nada |
| `gestion_llamada` Gestión administrativa - Llamada | `case_task` Barreras · `gestion_llamada`, asignada al agente |
| `alerta_barreras` Alerta por barreras | `case_task` Barreras · `comite_caso`, sin agente |
| `activacion_ruta_interinstitucional`, `articulacion_institucional`, `escalamiento_organismo_control` | `entity_letter` `por_proyectar` ligado a la barrera y `case_task` Barreras · `proyectar_oficio` |

### Seguimiento a barreras

Una fila por barrera activa del caso, en el orden de `follow_up_v2.active_barrier_ids`. Si el caso no tiene, la sección se ve vacía.

| Respuesta | Efecto |
|---|---|
| Cada fila emparejada | `barrier_follow_up` y timeline Barreras · «Seguimiento a Barrera» |
| «¿Se realiza cierre de la barrera?» = Sí | Esa `barrier_v2` pasa a `MANAGED` |
| Gestión de esta sección | No crea tareas ni oficios |

### Seguimiento de caso

«¿Hay necesidades que requieran remisión?» tiene que ser Sí. Gestiones interinstitucionales y su descripción solo quedan en `answer`.

| Equipo marcado | Condición extra | Registro |
|---|---|---|
| `atencion_psico` | No puede ir junto con `medidas_emergencia`. Tiene que estar `criterio_obligatorio` y sumar al menos 3. Puntos: conducta suicida 3, interseccionalidad 2, sin ruta / condiciones territoriales / sin acceso / naturalización 1 | `psychosocial_support` tipo `derivacion`, estado `abierto`, con remitente, equipo, criterios y evidencia. Más `case_task` Psicosocial · `validar_remision`, sin agente |
| `atencion_hombres` | Tiene que estar `criterio_hombres` | `men_team_remision` tipo `derivacion`, estado `ACTIVE` |
| `discapacidad` | Al menos un servicio | Un `discapacidad_remision` por servicio, estado `ACTIVE` |
| `estabilizacion` | Al menos un criterio | `economic_stabilization` tipo `derivacion`, estado `ACTIVE` |
| `salvia_dignidad` | — | Nada. La opción se guarda y no tiene caso en el backend |
| `medidas_emergencia` | — | Una cabecera `emergency_measure_referral` y una `emergency_measure` por medida |

Riesgo inminente, en esa remisión a medidas:

| Respuesta | Cabecera | Medidas | Tarea | Timeline |
|---|---|---|---|---|
| Sí | Urgencia `riesgo_inminente`, estado `riesgo_inminente_por_decidir_via` | `riesgo_inminente = true` | `decidir_via_riesgo_inminente`, rol `sm`, «Decidir vía de atención — Riesgo inminente» | «Remisión de riesgo inminente» |
| No, o sin respuesta | Urgencia normal, pendiente de revisión | `riesgo_inminente = false` | `revision_equipo_tecnico`, rol `em`, «Revisión Equipo Técnico» | «Medidas enviadas a revisión» |

Si se marcan medidas y psicosocial a la vez, se crean las medidas y se omite la remisión psicosocial. Hombres, discapacidad y estabilización no se omiten por ir junto con medidas.

### Conclusión del ciclo de atención

| Respuesta | Efecto |
|---|---|
| «¿Realiza conclusión del ciclo de atención?» = Sí | El caso pasa a `cd`. Timeline «Cierre de Caso» con motivo (si es `otro`, usa el texto libre) y la descripción. Si el caso ya estaba cerrado, no hace nada. Un fallo aquí no deshace el seguimiento ya marcado `REALIZADO` |
| «¿Realizó acciones institucionales a partir de la conclusión?» | Solo `answer`. No crea tareas ni oficios |

---

## Formulario V.4

```mermaid
flowchart TD
  done["Completa todas las secciones visibles"] --> ya{"Ya está REALIZADO"}
  ya -->|Sí| edit["Timeline: Seguimiento Editado"]
  ya -->|No| base["REALIZADO + intento Sí contestó + Seguimiento Ejecutado"]
  base --> risk["Valoración del riesgo"]
  base --> med["Seguimiento a medidas"]
  base --> seg["Seguimiento a entidades"]
  base --> ident["Identificación de entidades"]
  base --> plan["Plan de acción"]
  base --> fin["Conclusión"]
  risk --> h{"Nuevos hechos = Sí"}
  h -->|Sí| ht["Timeline: Hechos del caso"]
  med --> medn["Solo respuestas"]
  ident --> con{"Puso los hechos en conocimiento = Sí"}
  con -->|No| idn["No crea entidades ni barreras de esta sección"]
  con -->|Sí| fila["Por cada entidad elegida"]
  seg --> ec["Por cada entidad que el caso ya tenía"]
  plan --> rem{"Hay necesidades de remisión = Sí"}
  rem -->|No| remn["Sin remisiones de equipo"]
  fin --> cie{"Concluye el ciclo = Sí"}
  cie -->|Sí| cd["Caso en cd + Cierre de Caso"]
  fin --> acc{"Acción institucional = Sí y entidad real"}
  acc -->|Sí| act["entity_case + canales"]
```

Canales del V.4, en identificación y en seguimiento. No está `ninguna` y hacen falta acuerdo = Sí y debida diligencia = Sí. La conclusión ya no pregunta canales.

| Canal | Qué crea |
|---|---|
| `notificacion` Notificación SALVIA | `entity_letter` `por_proyectar` y `case_task` Entidades · `proyectar_oficio` · «Proyectar oficio de activación de ruta» |
| `articulacion` Articulación institucional telefónica o por mensajería | `case_task` Entidades · `gestion_llamada` · «Articulación institucional telefónica o por mensajería» |
| `denuncia` Denuncia fácil | `case_task` Entidades · `gestion_llamada` · «Denuncia fácil» |
| `misalvia` Mi Salvia | Solo si esa sede tiene exactamente un usuario. Entonces `case_task` Entidades · `solicitud_entidad`, con el checklist y la marca de aprobación de notificaciones. Al completar el formulario no se crean `respuesta_entidad` ni las obligaciones de ese checklist: nacen cuando el agente confirma la remisión ya aprobada. Con cero o con más de uno no se crea la tarea: las pendientes se escriben como pendientes y el resto de canales de la fila sí corre |
| `ninguna` | Nada |

Mi Salvia cuenta los usuarios de `security.general_user` con `entity_branch_id` de esa sede. En el formulario, la opción no se agrega y aparece el aviso «Mi Salvia requiere que la sede tenga exactamente un usuario. Esta entidad no lo tiene.» «Otra» todavía no tiene sede, así que tampoco se puede marcar. Si un borrador ya trae `misalvia` y al completar el conteo no es uno, esa tarea no se crea y las pendientes no se pierden.

La tarea de Mi Salvia del V.4 lleva `requiereAprobacionNotificaciones`. El agente arma el checklist y lo envía a notificaciones. Si la devuelven, corrige los ítems y reenvía; cada comentario queda en el historial de la solicitud. Cuando notificaciones aprueba, el mismo agente confirma el envío sin volver a editar el checklist. En esa confirmación se crean las obligaciones pendientes y una `respuesta_entidad` por ítem, para el único usuario de la sede. Una tarea de Mi Salvia sin esa marca, como las del formulario vigente, sigue remitiendo al confirmarla.

### Entidad que no está registrada

Solo en Identificación de entidades, y solo al completar por primera vez. Si en Entidad eligió «Otra», ese valor no es un id de sede: el texto de «Otra ¿cuál?» crea o reutiliza una `entity_branch` colgada de la entidad genérica del sector. Con esa sede sigue el mismo camino de `entity_case`, obligaciones y canales. Si la sede no se puede crear, esa fila no crea `entity_case`, obligaciones ni canales.

La genérica ya existe al arrancar (`generica-salud`, `generica-justicia`, `generica-proteccion`, `generica-educacion`, `generica-ministerio`, `generica-territorial`, `generica-osc`, `generica-clave`, `generica-otra`). No se crea otra organización. La sede queda con dirección «Sin dirección registrada».

Con esa misma sede se crea, si todavía no existe, una fila en `salvia.directories` enlazada por `entity_branch_id`. El nombre y la dirección son los de la sede, el tipo es Otra y el sector del directorio solo se llena cuando hay equivalente (Salud, Justicia, Protección, Educación, Ministerio Público). El municipio se resuelve si el DIVIPOLA es de un centro poblado. Una sede departamental guarda solo el departamento. Una nacional no guarda territorio. Si el directorio no se puede crear, la sede y el caso siguen. Un directorio que ya está no se vuelve a escribir.

| Lo que eligió | Territorio que se guarda |
|---|---|
| Entidad nacional | Vacío |
| Entidad departamental | Código DANE del departamento y seis ceros |
| Municipio y Vereda o zona | DIVIPOLA de esa vereda o zona |

El mismo nombre, sector y territorio devuelve la sede que ya está. Seguimiento a entidades no ofrece esta vía: ahí «Otra» es el texto de una acción, no una sede nueva. En la conclusión, elegir «Otra» no crea entidad ni tareas.

### Valoración del riesgo

| Pregunta y respuesta | Qué crea o actualiza |
|---|---|
| ¿Se registraron nuevos hechos de violencia desde el último seguimiento? = Sí | Timeline «Hechos del caso», con el texto y la fecha |
| Respondiente, factores protectores, factores de riesgo, descripción de la situación | Solo `answer`. Protectores y extremos se vuelven a contar en la reasignación del plan |
| Aviso «Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.» | Solo `answer`. Se ve si hay al menos un extremo distinto de `ninguna`. No crea la remisión a medidas |
| Aviso y «¿Confirmar reasignación del caso a riesgo bajo?» | Solo `answer`. Se ven con el caso en nivel 3 o más, 3 o más protectores distintos de `ninguna` y ningún extremo. El efecto está en la reasignación del plan |

### Seguimiento a medidas de emergencia

Aparece solo si el caso ya tiene al menos una `emergency_measure`. Las seis respuestas quedan en el envío. No abre otra remisión, no cambia el estado de la que ya existe y no crea tareas.

### Seguimiento a entidades

Una fila por entidad marcada en «Selección de la entidad a actualizar», en el orden en que se marcó. Sin marcas, esta sección no actualiza entidades. Si el caso no tiene entidades, la sección no se muestra.

| Pregunta y respuesta | Efecto |
|---|---|
| Cualquier fila | `entity_case_follow_up` y `last_action`. Si «Describa cualquier actualización de la ruta» tiene texto: ruta actualizada con ese texto. Si está vacío: «Seguimiento registrado sin cambios en la ruta» |
| Acciones que ya se completaron | Esas `entity_case_obligation` pasan a completada. `otra` no actualiza un id: crea una fila completada con `custom_label` = el texto de «Cuál acción completada» |
| Acciones pendientes con la opción Otra, y Mi Salvia no está marcado | Una `entity_case_obligation` pendiente con `custom_label` = el texto de «Otra acción pendiente». El resto de pendientes del catálogo no crea filas nuevas |
| Acuerdo = Sí y debida diligencia = Sí | Canales de la tabla de arriba. Si Mi Salvia está marcado, las pendientes van al checklist y no se crea la obligación «Otra». Esas pendientes se crean al confirmar la remisión aprobada |
| Acuerdo = No, o debida diligencia = No | No hay tareas de canal |
| ¿Se identifica alguna nueva barrera? = Sí | Una `barrier_v2` `OPEN` por tarjeta, ligada a la sede de esa entidad. Guarda departamento, municipio y vereda de la entidad del caso. Ver gestión abajo |
| ¿Las barreras persisten? / cierre / motivo / Descripción, en cada barrera que esa sede ya trae | `barrier_follow_up` y timeline «Seguimiento a Barrera» («Persiste» o «No persiste», más la gestión). Descripción queda en `actions`. La fila N de la entidad se empareja con la barrera activa N de esa sede |
| ¿Se realiza cierre de la barrera? = Sí | Esa `barrier_v2` pasa a `MANAGED`. El motivo y la descripción solo se guardan; no crean otra tarea |
| Gestión de la barrera ya existente = `activacion`, `alerta` o `gestion_llamada` | El mismo efecto que la gestión de una barrera nueva: oficio, comité o tarea de llamada |
| Gestión de la barrera ya existente = `orientacion_llamada` | Nada más. El valor queda en `barrier_follow_up.management_actions` |
| Texto de gestiones de activación | Solo `answer` |

Gestión de una barrera **nueva**, en esta sección y en Identificación:

| Gestión | Qué crea además de `barrier_v2` |
|---|---|
| `activacion` Activación de ruta interinstitucional (Generar oficio) | `entity_letter` `por_proyectar` ligado a la barrera y `case_task` Barreras · `proyectar_oficio` · «Activación de ruta interinstitucional (Generar oficio)» |
| `alerta` Alerta por barreras | `case_task` Barreras · `comite_caso` · «Alerta por barreras», sin agente. Si escribió la perspectiva profesional, queda en `form_data.perspectivaProfesional` y el modal de la tarea la muestra |
| `gestion_llamada` Gestión administrativa - Llamada | `case_task` Barreras · `gestion_llamada` · «Gestión administrativa - Llamada», asignada al agente que completa el seguimiento. No crea oficio |

Sector, tipos, otra barrera, estructurales, fecha, funcionario y descripción se guardan en la barrera. «¿A qué institución acudió?» ya no se pregunta: la sede queda en `entity_branch_id`. El departamento, el municipio y la vereda salen de la entidad, no de la tarjeta. La perspectiva profesional sigue en `answer` y, si la gestión incluye alerta, también en `form_data.perspectivaProfesional` de la tarea de comité. «Descripción de la gestión realizada» solo queda en `answer`.

### Identificación de entidades

| Pregunta y respuesta | Qué crea |
|---|---|
| ¿Ha puesto en conocimiento? = No | Esta sección no crea entidades, obligaciones, canales ni barreras, aunque hubiera filas guardadas antes |
| ¿Ha puesto en conocimiento? = Sí y eligió una sede real | `entity_case`. Si la sede ya está, reutiliza ese registro. Objetivo = «Otra información asociada a la Ruta». Radicado si lo escribió. Una alcaldía elegida en el sector Otra es una sede real |
| ¿Ha puesto en conocimiento? = Sí y eligió «Otra» | La sede de [Entidad que no está registrada](#entidad-que-no-está-registrada), y con ella el mismo `entity_case`, las obligaciones y los canales |
| Acciones completadas | `entity_case_obligation` completada. Si el valor es `otra`, `entity_obligation_id` queda nulo y `custom_label` es el texto de «Cuál acción completada» |
| Acciones pendientes | Igual, en pendiente, con el texto de «Cuál acción pendiente». Si acuerdo, debida diligencia y Mi Salvia están los tres en sí, las pendientes van al checklist de la tarea y ese checklist usa el texto escrito. Esas filas se crean al confirmar la remisión aprobada por notificaciones |
| Acuerdo = Sí y debida diligencia = Sí | Canales de la tabla de canales |
| ¿Se identifica alguna nueva barrera? = Sí | `barrier_v2` por tarjeta. Si la entidad era «Otra» y la sede se creó, la barrera queda ligada a esa sede. Nacional deja el territorio vacío. Departamental guarda solo el departamento. Con municipio y vereda guarda departamento, municipio y el DIVIPOLA de la vereda o zona |
| Fecha de reporte, sector, lugar, texto de gestiones | Solo `answer` |

### Seguimiento al plan de acción

| Pregunta y respuesta | Efecto |
|---|---|
| Durante la atención se han generado necesidades de remisión = No | No hay remisiones de equipo ni de medidas |
| Equipos incluye `medidas` y hay tipos marcados | La misma cabecera, medidas, tarea y timeline del formulario vigente. El Sí o No de «¿La remisión a medidas de emergencia es de riesgo inminente?» decide la fila de riesgo inminente de esa tabla |
| Motivo de remisión, aviso de aptitud | El motivo es un texto obligatorio si hay remisión, sea cual sea el equipo, y solo queda en `answer`. El aviso explica la regla y cierra en «Estado de la Remisión: SI cumple» o «NO cumple» con la misma cuenta de la fila de `psico`. No cambia lo que se crea |
| Equipos incluye `psico`, no incluye `medidas`, está «Mujeres en todas sus diversidades…» (`poblacion`) y el resto suma al menos 3 | `psychosocial_support` tipo `derivacion`, estado `abierto`, más `case_task` `validar_remision` · «Validar que remision a psicosocial es valida». Puntos: conducta suicida 3, interseccionalidad 2, temor / territorio / sin acceso / naturalización 1. `poblacion` vale 0 y es obligatorio |
| Equipos incluye `psico` y también `medidas` | Se crean las medidas y se omite psicosocial |
| Equipos incluye `osignh` y no incluye `medidas` | `psychosocial_support` tipo `osignh` y `case_task` `validar_remision` · «Validar que remision a psicosocial OSIGNH es valida». No exige puntaje. El aviso de EPS no bloquea la creación |
| Equipos incluye `osignh` y también `medidas` | Se omite OSIGNH |
| Equipos incluye `hombres` | `men_team_remision` `ACTIVE`. El criterio es un aviso, no una pregunta: marcar el equipo basta |
| Equipos incluye `discapacidad` | Un `discapacidad_remision` por servicio marcado (`lsc`, `enfoque`) |
| Equipos incluye `estabilizacion` y hay al menos un criterio | `economic_stabilization` tipo `derivacion`, estado `ACTIVE` |
| Elementos psicosociales, acciones realizadas, ajustes al plan | Solo `answer` |

Reasignación, al final de esta sección. Un extremo en un caso de nivel 1 o 2 gana sobre el desplegable y sobre la confirmación de riesgo bajo. `ninguna` no cuenta como extremo ni como protector. El servidor vuelve a contar al completar: un Sí guardado no baja el caso si después cambiaron los factores.

Nivel 3 o 4 borra los seguimientos `PENDIENTE` y crea un calendario nuevo del equipo Riesgo alto. Nivel 2 deja esas fechas y pasa esos seguimientos a un agente de Riesgo bajo. En los dos casos actualiza el equipo y el agente del caso y deja el evento «Reasignación de Caso».

| Situación | Destino |
|---|---|
| Nivel actual 1 o 2 y al menos un extremo distinto de `ninguna` | Nivel 4, calendario nuevo, equipo «Riesgo alto» |
| Desplegable «Seguimiento de Riesgo» y el nivel actual es 1 o 2 | Nivel 3, calendario nuevo, equipo «Riesgo alto» |
| Desplegable «Seguimiento de Riesgo» y el nivel ya es 3 o más | No mueve el caso |
| Desplegable «Seguimiento General» y el nivel actual es 3 o más | Nivel 2 y equipo «Riesgo bajo», aunque haya extremos o no haya confirmación |
| Desplegable «Seguimiento General» y el nivel ya es 1 o 2 | No mueve el caso |
| Confirmación de riesgo bajo = Sí, nivel 3 o más, 3 o más protectores y ningún extremo | Nivel 2 y equipo «Riesgo bajo» |
| Confirmación = Sí con menos de 3 protectores, con un extremo, o con el caso ya en nivel 1 o 2 | No mueve el caso por esta vía |
| «Abordaje Integral del Feminicidio» o «Ninguno», sin la confirmación anterior | No mueve el caso |

### Conclusión del ciclo de atención

| Pregunta y respuesta | Efecto |
|---|---|
| ¿Se concluye el ciclo de atención? = Sí | Caso en `cd` y timeline «Cierre de Caso», con motivo, «Otro ¿cuál?» y la descripción. Un fallo no deshace el `REALIZADO` |
| ¿Se realizó alguna acción institucional? = No | Nada más |
| Descripción de las acciones desplegadas y aviso de oficio | Solo `answer` el texto. El aviso no se responde. No crean entidad ni tareas |
| Acción institucional = Sí | Queda marcado en el cierre. Ya no se elige entidad ni canal, y no se crea `entity_case` ni tarea de canal |

---

## Diferencias que cambian el caso de prueba

| Si QA marca… | Vigente | V.4 |
|---|---|---|
| Canal de activación | `notificacion`, `llamada`, `mi_salvia` | En entidades: `notificacion`, `articulacion`, `denuncia`, `misalvia`. La conclusión no pregunta canales |
| Acuerdo y debida diligencia | El acuerdo no abre ni cierra la creación. La activación es un repeater propio, visible si debida diligencia = Sí | Canales solo si las dos son Sí, dentro de cada entidad |
| Barrera nueva | Sección propia, si en valoración dijo que hay barreras | Tarjeta dentro de la entidad, si «¿nueva barrera?» = Sí |
| Seguimiento de una barrera que ya existe | Sección propia, una fila por barrera activa del caso. La gestión no crea tareas | Dentro de la entidad, solo las barreras de esa sede. `activacion`, `alerta` y `gestion_llamada` crean el mismo oficio, comité o tarea que una barrera nueva. `orientacion_llamada` no crea tarea ni oficio |
| Reasignar de equipo | La pregunta manual no reasigna. Mandan extremos, cantidad de riesgos o protectores, y la confirmación | Un extremo en nivel 1 o 2 sube a 4. «Seguimiento de Riesgo» en nivel 1 o 2 sube a 3. «Seguimiento General» en nivel 3 o más baja a 2. La confirmación de riesgo bajo también baja a 2 si hay 3 protectores y ningún extremo |
| Salvia Dignidad | La opción existe y no crea remisión | No está en Equipos |
| OSIGNH | No existe | Crea remisión psicosocial tipo `osignh` y tarea de validación |
| Criterio de Hombres | Sin `criterio_hombres` no hay remisión | Marcar el equipo basta |
| Acción institucional en la conclusión | Solo se guarda | Solo se guarda. No crea entidad ni canales |
| Entidad que no está en el catálogo | No crea sede | En Identificación, «Otra» crea o reutiliza la sede de la entidad genérica del sector |
| Seguimiento a medidas ya otorgadas | No hay sección | Hay sección y no crea registros |
