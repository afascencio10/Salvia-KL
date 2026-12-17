# Formulario de seguimiento V.4 — lectura del Excel

Fuente: `3. Formulario seguimiento - V.4. .xlsx`, compartido en Drive el 14 de octubre de 2026.
Título interno de la hoja de orden: **Formulario seguimiento V4. (integrando Salvia Dignidad)**.

Cada hoja visible es un módulo del formulario nuevo. La hoja `Final` está oculta y conserva una compilación anterior (rutas diferenciales, empalme, cierre). No reemplaza a las hojas visibles. Sus comentarios útiles están al final de este documento.

Las columnas del Excel no siempre coinciden con el encabezado: en varias filas “Si”, el tipo y las opciones están corridos. Aquí se lee por el contenido de la fila, no por la letra de la columna.

La lectura del Excel queda debajo. Donde choque con el formulario sembrado, manda la nota del 23 de octubre: esa versión ya está en la base. Donde la nota no hable, manda la tercera revisión, luego la segunda y, si tampoco, la primera. Los ajustes de diciembre de 2026 están en el formulario que se usa hoy.

---

## Ajustes de diciembre de 2026

**Entidades y barreras, 4 de diciembre.** En Seguimiento a entidades y en Identificación de entidades, «Acciones institucionales pendientes» incluye «Ninguna». Esa opción es exclusiva y no aparece en las acciones completadas.

En Seguimiento a entidades, el aviso y las fichas de «Seguimiento a barreras de esta entidad» quedan después de «Describa cualquier actualización de la ruta desde el último seguimiento». Cada ficha muestra el nombre de la barrera que ya trae el caso.

«Gestión de la barrera» y «Gestión de la barrera por parte de Salvia» ofrecen las mismas cuatro opciones, en este orden: Orientación y enrutamiento - Llamada, Gestión administrativa - Llamada, Activación de ruta interinstitucional (Generar oficio) y Alerta por barreras. Al completar, las tres últimas crean oficio, tarea de llamada o alerta al comité. La orientación solo queda registrada en el seguimiento. «Alerta por barreras» sigue abriendo «¿Cuál es su perspectiva profesional frente a la barrera?»

«Motivo del cierre» pasa a llamarse «¿Se realiza conclusión del seguimiento de la barrera?». Se quita «La barrera fue superada de manera efectiva» y se agregan «Barrera identificada que no requiere acciones adicionales inmediatas» y «Barrera institucional identificada y gestionada por el equipo Salvia». Sigue apareciendo solo si el cierre es Sí. Después va el texto opcional «Descripción», con la misma condición. Al completar, ese texto queda en la respuesta y en las actuaciones del seguimiento de la barrera.

En las barreras nuevas de las dos secciones, «Barreras en salud», «Barreras en justicia» y «Barreras en protección» son obligatorias e incluyen «Otra». «Otra barrera en sector Salud», «Otra barrera en sector Justicia» y «Otra barrera en el marco del sector Protección» solo se ven al marcar «Otra». «Fecha en la que se presentó la barrera (aproximada)» no acepta un día posterior a hoy: el campo lo impide y, si igual llega una fecha futura, la sección no se guarda.

«¿Salvia debe realizar nuevas gestiones institucionales en el marco de la debida diligencia?» se ve en Seguimiento a entidades y en cada entidad de «Entidades a las que ya acudió», también si el acuerdo es No. Sigue siendo obligatoria. Los canales y las gestiones aparecen solo si la debida diligencia es Sí: el acuerdo no los oculta. En Seguimiento, el acuerdo, la debida diligencia, los canales y las gestiones quedan ocultos si la entidad ya tiene barreras. En esas dos secciones, «Seleccione los canales utilizados para la activación o gestión de la Ruta de Atención» no incluye «Ninguna». Al completar, la ruta se activa cuando la debida diligencia es Sí, aunque el acuerdo sea No. Si la entidad de seguimiento ya tiene barreras, no se activa.

Al final de Identificación de entidades, siempre visible, va el recuadro «Activación de ruta realizada por Salvia» con el acuerdo y la misma pregunta de debida diligencia. Si esa debida diligencia es Sí, se abre «Entidades a las que se realiza activación de ruta y/o articulación interinstitucional.» También si la persona respondió No a si ya puso los hechos en conocimiento de alguna entidad. Esa ficha pide sector, territorio, entidad, radicado, fecha, pendientes (con Ninguna exclusiva), información de la ruta, canales y gestiones. No pide acciones completadas, barrera, acuerdo ni debida diligencia. Al completar, cada ficha crea o reutiliza la entidad, guarda pendientes y procesa canales. No crea obligaciones completadas ni barreras, y no depende del acuerdo del recuadro.

En Valoración del riesgo, si «Indique quién brindó la información durante este seguimiento» es contacto indirecto o contacto con institución, aparece el texto obligatorio «Con quién». El contacto directo con la víctima lo oculta.

En Seguimiento al plan de acción, «Describa las acciones realizadas en el seguimiento» es la primera pregunta. Hay un solo «Motivo de remisión», obligatorio. Se ve si hay remisión, sea cual sea el equipo, y solo queda en la respuesta.

En Conclusión del ciclo de atención ya no están la entidad, «Otra ¿cuál?» ni los canales. La acción institucional, su descripción y el aviso de oficio siguen. Al completar no se crea entidad ni tarea de canal desde esa sección.

En una base que ya tiene el formulario, el arranque aplica estos cambios sin borrar envíos. `seed.EnsureSeguimientoV4EntidadesDic` y `seed.EnsureSeguimientoV4Aprobacion` no escriben si el formulario todavía no existe.

**Un seguimiento nuevo abre este formulario.** Desde el detalle del caso y desde Mis seguimientos, Iniciar abre `/salvia/hacer-seguimiento-v4/:id`. Si el seguimiento ya tiene un envío del formulario vigente, sigue en `/salvia/hacer-seguimiento/:id`.

**Confirmación de riesgo bajo.** En Valoración del riesgo, después de los factores extremos, aparecen el aviso «El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar.» y la pregunta «¿Confirmar reasignación del caso a riesgo bajo?». Solo se ven si el caso está en nivel 3 o más, hay 3 o más protectores distintos de Ninguna y ningún factor extremo. Contestar Sí baja el caso a nivel 2 y al equipo Riesgo bajo. El efecto al completar está en [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#seguimiento-al-plan-de-acción). «Seguimiento General» en el plan sigue bajando el caso aunque esa pregunta no aparezca.

**Sector Otra.** En Identificación de entidades, si el sector es Otra, Entidad lista las alcaldías del municipio junto con las sedes ya escritas de la entidad genérica Otra, y al final la opción Otra. Elegir una alcaldía es una sede del catálogo. Elegir Otra y escribir el nombre sigue creando o reutilizando la sede genérica del sector.

**Aptitud de la remisión a psicosocial.** Al elegir Atención psicosocial, después de los criterios aparece el mismo aviso del formulario vigente: «Para que la remisión sea válida se debe marcar el criterio obligatorio y sumar mínimo 3 puntos con los otros criterios. Estado de la Remisión:». Con criterios, el final pasa a «Estado de la Remisión: SI cumple» o «Estado de la Remisión: NO cumple». Cumple si está «Mujeres en todas sus diversidades…» y el resto suma al menos 3. Conducta suicida vale 3, interseccionalidad 2, y temor, territorio, sin acceso y naturalización valen 1. Al completar se usa la misma cuenta. Si también está Medidas de Emergencia, se crean las medidas y la remisión psicosocial no se crea, aunque el aviso diga que cumple.

**Motivo de remisión.** En Seguimiento al plan de acción, «Motivo de remisión» es un texto obligatorio. Se ve si hay remisión, sin importar el equipo, y solo queda en la respuesta.

**Aviso de factor extremo.** En Valoración del riesgo, justo después de los factores extremos, aparece «Se identificó un factor de riesgo extremo. Considere remitir a medidas de emergencia.» Solo se ve si hay al menos un extremo distinto de Ninguna. El aviso no crea la remisión: el agente la marca en Seguimiento al plan de acción.

**Ubicación de la barrera nueva.** En Identificación de entidades y en Seguimiento a entidades, la tarjeta de la barrera nueva no pregunta Departamento, Municipio ni Vereda o zona. Al completar, la barrera guarda la ubicación de su entidad. Nacional deja el territorio vacío. Departamental guarda solo el departamento. Si hay municipio y vereda, guarda departamento, municipio y el DIVIPOLA de la vereda o zona. En Seguimiento copia departamento, municipio y vereda de la entidad que el caso ya tiene.

**Gestión administrativa - Llamada.** En esas mismas tarjetas, Gestión de la barrera incluye «Gestión administrativa - Llamada» junto a orientación, activación y alerta, en ese orden. Al completar crea una tarea de Barreras, tipo `gestion_llamada`, asignada al agente que completa el seguimiento, con la descripción «Gestión administrativa - Llamada». No crea oficio. El seguimiento de una barrera que la entidad ya trae usa las mismas cuatro opciones y crea el mismo oficio, la misma alerta o la misma tarea de llamada. «Orientación y enrutamiento - Llamada» no crea tarea ni oficio.

**Institución de la barrera nueva.** En Identificación de entidades y en Seguimiento a entidades, la tarjeta ya no pregunta «¿A qué institución acudió?». La barrera queda ligada a la sede elegida o a la que se crea con «Otra». En Seguimiento, a la sede de la entidad del caso.

**Acciones de la conclusión.** Si «¿Se realizó alguna acción institucional en la conclusión del caso?» es Sí, aparecen el texto opcional «Describa las acciones desplegadas a partir de la conclusión del ciclo de atención:» y el aviso «ALERTA: Si durante la gestión se elaboró y remitió un oficio a alguna entidad, recuerde registrar cada entidad destinataria en el apartado «Identificación de entidades».» El texto queda en la respuesta. El aviso no se responde. La sección ya no pide entidad ni canales, y al completar no crea esas tareas.

**Factores protectores.** En Valoración del riesgo, la pregunta queda «Indique los factores protectores que se presentan en el caso». Las opciones y la confirmación de riesgo bajo siguen igual.

---

---

## Ajustes del 23 de octubre, ya en la base

Reemplazan la definición sembrada el 21 de octubre. El id sigue siendo `c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f`. No había envíos, así que se borró solo la definición de ese formulario y se volvió a crear. El formulario vigente no se tocó.

**Seguimiento a barreras de esta entidad.** Un repetidor hijo, una entrada por barrera que la entidad ya trae. Se quita «¿Cuáles barreras se cerraron?». En cada entrada: ¿Las barreras persisten?, ¿Se realiza cierre de la barrera?, el motivo del cierre solo si el cierre es Sí, y Gestión de la barrera por parte de Salvia.

**Registro de la barrera nueva**, en Identificación y en Seguimiento. La fecha aproximada es un campo de fecha. Se quita la pregunta de otra institución interna o externa. La opción de gestión queda «Activación de ruta interinstitucional (Generar oficio)».

**Activación de ruta**, en Seguimiento a entidades y en Identificación de entidades. El acuerdo y la debida diligencia se ven siempre, salvo en Seguimiento cuando la entidad ya tiene barreras. Canales y gestiones aparecen solo si la debida diligencia es Sí. En esas dos secciones los canales no incluyen «Ninguna». En Identificación la barrera nueva va antes y no depende del acuerdo. Las gestiones de Identificación siguen obligatorias y las de Seguimiento, opcionales.

**Seguimiento al plan de acción.** «Equipo al que reasigna el caso» es la última pregunta de la sección. Es un desplegable obligatorio: Seguimiento de Riesgo, Seguimiento General, Abordaje Integral del Feminicidio, Ninguno.

**Seguimiento a medidas de emergencia.** El 23 de octubre no entró: la hoja todavía traía los tres momentos y esa lógica no se usa. El 26 de octubre la hoja quedó en seis textos. Esa versión sí está en el formulario. Ver el apartado 5.

La pantalla real todavía no dibuja el repetidor hijo dentro de la entidad, Ninguna no es exclusiva y hacer seguimiento sigue abriendo el formulario vigente. Eso queda para otra pasada.

---

## Formulario sembrado en la base

Reemplazado el 23 de octubre de 2026. El prototipo no cambia. El formulario que ya usan los seguimientos tampoco: sigue siendo `2d0aeb46-1af3-4c47-a0d5-c5bfc4d549ff` y sigue siendo el que abre hacer seguimiento.

El formulario nuevo es otro registro.

| | |
|---|---|
| Id | `c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f` |
| Nombre | Seguimiento V.4 |
| Seed | `src/internal/seed/seguimiento_v4_form.sql`, generado por `scripts/gen_seguimiento_v4_seed.js` |
| Arranque | `seed.EnsureSeguimientoV4Form` lo crea si falta. Si la descripción no es la de esta versión, reemplaza la definición. Si ya coincide, no lo reescribe. Si el formulario tiene envíos, el reemplazo aborta. `seed.EnsureSeguimientoV4Medidas` agrega la sección de medidas cuando el formulario ya existe y la sección todavía no está, sin borrar envíos. `seed.EnsureSeguimientoV4RiesgoInminente` agrega la pregunta de riesgo inminente si falta. `seed.EnsureSeguimientoV4ConfirmarBajo` agrega el aviso y la confirmación de riesgo bajo si faltan, sin mover una pregunta que ya está activa. `seed.EnsureSeguimientoV4RemisionPlan` agrega el motivo de medidas, el aviso de aptitud psicosocial y el motivo de psicosocial si faltan. `seed.EnsureSeguimientoV4ExtremoBarrera` agrega el aviso de factor extremo, oculta departamento, municipio y vereda de la barrera nueva, y agrega Gestión administrativa - Llamada. Si el aviso ya está activo, no mueve el orden. `seed.EnsureSeguimientoV4SinInstitucion` oculta «¿A qué institución acudió?» de la barrera nueva. `seed.EnsureSeguimientoV4ConclusionAcciones` agrega el texto de las acciones desplegadas y el aviso de registrar las entidades destinatarias. Si una ya está activa, no mueve su orden. `seed.EnsureSeguimientoV4Protectores` deja la pregunta de factores protectores como «Indique los factores protectores que se presentan en el caso». `seed.EnsureSeguimientoV4EntidadesDic` aplica los ajustes de entidades y barreras del 4 de diciembre. |

Al completar todas las secciones visibles, `OnEndFormSubmission` llama a `completeFollowUpV4`. Qué pregunta crea qué registro está en [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md). Guardar una sección intermedia solo persiste respuestas.

Son seis secciones: Valoración del riesgo, Seguimiento a medidas de emergencia, Seguimiento a entidades, Identificación de entidades, Seguimiento al plan de acción y Conclusión del ciclo de atención. Las listas cerradas están en `salvia.option`. Departamento, municipio, ciudad, entidad, obligaciones, entidades del caso y barreras de la entidad no tienen opciones fijas: la pantalla las entrega por `state_options_path` o por `state_items`.

Las barreras nuevas y el seguimiento de las barreras que la entidad ya trae quedan como repetidores hijos (`parent_repeater_group_id`). Esas columnas ya existen. El componente todavía no las lee: hasta la próxima pasada, ese repetidor se ve como otro repetidor de la sección y la condición entre grupos distintos está guardada pero el motor no la aplica.

Tampoco entra todavía en el dibujo, aunque la pregunta ya está sembrada:

- El select de varias opciones. Hoy el tipo `multiple` sigue saliendo en botones, salvo el repetidor de barreras del formulario viejo.
- Ninguna exclusiva.
- La exclusión entre medidas de emergencia y psicosocial.
- El puntaje de los criterios y las sugerencias de factores de riesgo. No hay pregunta de aviso para eso, porque el motor no cuenta opciones marcadas.
- Vereda solo cuando ya hay departamento y municipio. La pregunta está siempre en la tarjeta.

---

## Tercera revisión del prototipo

Registrada el 20 de octubre de 2026. Sustituye lo de la segunda revisión en estos puntos.

**Debida diligencia**

En cada entidad de Identificación de entidades y de Seguimiento a entidades, justo debajo del acuerdo, va «¿Salvia debe realizar nuevas gestiones institucionales en el marco de la debida diligencia?» (Sí / No, obligatoria). La respuesta del acuerdo no la oculta. En Seguimiento queda oculta si la entidad ya tiene barreras.

**Gestiones**

En Identificación de entidades, si la debida diligencia es Sí van los canales y luego «¿Qué gestiones se realizaron desde Salvia para la activación de ruta?», que sigue obligatoria. El acuerdo no decide si se ven.

En Seguimiento a entidades se quita «Describa la gestión de las rutas y barreras». La pregunta de gestiones pasa al final de la entidad, después de los canales, y queda opcional con el texto «Describa las gestiones realizadas para la activación de rutas y gestión de barreras en esta entidad».

Orden de cada entidad en Seguimiento:

1. Acciones institucionales que ya se completaron
2. Seguimiento a las barreras que la entidad ya trae (solo si tiene)
3. Acciones institucionales pendientes
4. Describa cualquier actualización de la ruta desde el último seguimiento
5. Registro de barrera nueva: la pregunta (si es Sí, la tarjeta), el acuerdo y la debida diligencia
6. Canales, con la opción Ninguna
7. Gestiones de activación y barreras, opcionales

**Seguimiento a barreras de esta entidad**

Si la entidad ya trae barreras, el orden es: ¿Las barreras persisten?, ¿Cuáles barreras se cerraron?, motivo del cierre si marcó alguna, Gestión de la barrera por parte de Salvia, y el aviso de alerta si eligió Alerta por barreras.

Se quita «Describa la gestión de SALVIA frente a esta barrera».

En la tarjeta de barrera nueva, «Descripción de la gestión realizada con relación a las barreras» sigue al final y sigue siendo obligatoria.

---

## Segunda revisión del prototipo

Registrada el 20 de octubre de 2026. Sustituye lo de la primera revisión en estos puntos.

**Menú**

Se quita Barreras transversales. El menú queda así:

1. Valoración del riesgo
2. Seguimiento a medidas de emergencia, solo si el caso tiene medidas
3. Seguimiento a entidades, solo si el caso ya tiene entidades
4. Identificación de entidades
5. Seguimiento al plan de acción
6. Conclusión del ciclo de atención

**Activación de ruta, dentro de cada entidad**

No vuelve la sección Activación de rutas y no bloquea el cierre. Sí se recuperan las dos preguntas que no estaban en Identificación ni en Seguimiento:

- ¿La persona está de acuerdo con que SALVIA active la Ruta de Atención y las gestiones institucionales correspondientes? (Sí / No, obligatoria)
- ¿Qué gestiones se realizaron desde Salvia para la activación de ruta? (texto, obligatoria)

Van en cada entidad. En Identificación de entidades, después de los canales y antes de la barrera nueva. En Seguimiento a entidades, en el bloque de registro de barrera nueva y activación de ruta.

**Orden en Seguimiento a entidades**

1. Acciones institucionales que ya se completaron
2. Seguimiento a las barreras que la entidad ya trae (solo si tiene)
3. Acciones institucionales pendientes
4. Describa cualquier actualización de la ruta desde el último seguimiento
5. Registro de barrera nueva y activación de ruta: la pregunta de barrera nueva (si es Sí, la tarjeta), el acuerdo y qué gestiones se realizaron
6. Canales, con la opción Ninguna
7. Describa la gestión de las rutas y barreras (texto obligatorio)

**Canales**

La lista de canales incluye Ninguna. Si se marca, se quitan los demás. Aplica en Identificación de entidades, Seguimiento a entidades y en la conclusión.

**Barreras transversales dentro de la entidad**

En la tarjeta de barrera nueva, «Sector en el que se presentó la barrera» incluye Transversales. Si se elige, se muestran talento humano, económicas, territoriales y enfoque diferencial, más fecha, funcionario, territorio, descripción y gestión. No se muestran las listas de salud, justicia o protección, ni la institución. Salud, justicia y protección siguen como en la primera revisión.

**Puntaje psicosocial**

«Sin acceso a la atención psicosocial o psicológica» vale 1 punto. El aviso de puntaje sigue sumando lo marcado.

---

## Primera revisión del prototipo

Registrada el 16 de octubre de 2026, a partir de la revisión del prototipo en `/salvia/prototipo-seguimiento-v4`. El prototipo no guarda respuestas.

Estas decisiones sustituyen, en el formulario que se va a construir, las partes del Excel que se indican.

**Menú**

1. Valoración del riesgo
2. Seguimiento a medidas de emergencia, solo si el caso tiene medidas
3. Seguimiento a entidades, solo si el caso ya tiene entidades
4. Identificación de entidades
5. Barreras transversales
6. Seguimiento al plan de acción
7. Conclusión del ciclo de atención

Se puede abrir cualquier sección del menú sin haber completado las anteriores.

**Barrera asociada a una entidad**

No hay sección propia de identificación de barreras de entidad. Tampoco se usa un modal: al marcar Sí, el registro se abre en una tarjeta dentro de esa entidad. Pueden agregarse varias.

La tarjeta pide sector (salud, justicia o protección), tipos de ese sector, institución, otra institución, fecha, funcionario, territorio, descripción y gestión. No incluye las cuatro listas transversales.

La gestión «Activación de ruta» se registra ahí y no abre otro módulo ni impide cerrar. «Alerta por barreras» pide la perspectiva profesional y, en la versión definitiva, notificaría al equipo técnico.

En Seguimiento a entidades, el orden de cada entidad es:

1. Acciones institucionales que ya se completaron
2. Seguimiento a las barreras que la entidad ya trae (solo si tiene)
3. Acciones institucionales pendientes
4. ¿Se identifica alguna nueva barrera con esta entidad? Si es Sí, la tarjeta anterior
5. Canales de la ruta
6. Actualización de la ruta desde el último seguimiento

**Identificación de entidades**

Se quita de Valoración del riesgo la pregunta sobre barreras institucionales.

Al final de cada entidad de esta sección va la misma pregunta. Si es Sí, se abre la misma tarjeta, ligada a esa entidad.

**Barreras transversales**

La antigua sección «Identificación de barreras» pasa a llamarse «Barreras transversales». Siempre está en el menú y no se asocia a una entidad. Equivale a `barrera_transversal` del formulario actual: no despliega salud, justicia ni protección.

La pregunta «¿Se identifican barreras transversales en este seguimiento?» habilita el resto: talento humano, económicas, territoriales, enfoque diferencial, fecha, funcionario, territorio, descripción y gestión.

**Activación de rutas**

Se elimina la sección y la regla de no cerrar el formulario sin diligenciarla. Acuerdo, sector, lugar, entidad y acciones pendientes de ese módulo ya se cubren en Identificación de entidades.

En Conclusión, si «¿Se realizó alguna acción institucional en la conclusión del caso?» es Sí, además de la entidad se preguntan los canales de la ruta. No bloquea el cierre.

**Descripción de la conclusión**

El enunciado visible es el del Excel, completo:

Registrar de forma clara la descripción del criterio y la orientación brindada sobre continuidad de derechos y rutas disponibles:

- Intentos de contacto (fechas, medios, número de intentos y tiempo transcurrido sin respuesta)
- Solicitud de la persona (qué solicita, razones expresadas)
- Avances y acciones completadas con evidencia y los criterios que permiten concluir que el plan de atención se cumplió
- No corresponsabilidad (explique la ausencia de gestiones o de compromiso con el acompañamiento)
- No clasificación como VBG/VpP (explicar por qué no se clasifica)

---

## Orden de los módulos

La hoja `Orden` define qué se muestra y cuándo. No es una sección que el agente diligencie.

| Bloque | Componente | Qué es | Cuándo aparece |
|---|---|---|---|
| 1.0 Seguimiento al riesgo de feminicidio, homicidio abyecto o fútil | Nuevos hechos | | Obligatorio |
| | Identificación de factores protectores | | |
| | Identificación de factores de riesgo | | |
| | Identificación de factores de riesgo extremo | | |
| | Descripción | | |
| Seguimiento a medidas de emergencia | Seis textos sobre la medida ya recibida | | Solo cuando el caso ya tiene al menos una medida, en cualquier estado |
| 2.0 Seguimiento a la ruta de atención integral | A. Seguimiento a entidades | Seguimiento a las entidades ya creadas, incluidas las acciones de las entidades que tienen barreras | Solo si hay entidades registradas antes |
| | B. Identificación de entidades | Entidades a las que acudió la persona, o a las que otras entidades activaron ruta. ¿A dónde ha ido? | Obligatorio |
| | C. Identificación de barreras | Registro de barreras nuevas | Solo si en valoración del riesgo, o en identificación o seguimiento de entidades, refiere tener barreras |
| | D. Activación de rutas | Acciones institucionales que hará Salvia en la ruta y en las barreras | |
| Seguimiento al plan de acción | B. Remisiones Salvia | Equipos Salvia con los que pedirá articulación según lo identificado | |
| | C. Elementos de acompañamiento psicosocial | Elementos de acompañamiento a víctimas de VBG usados en el seguimiento | |
| | D. Descripción del seguimiento | Integración de lo realizado. Campo de texto | |
| Conclusión del ciclo de atención | A. Criterio y motivo | | |
| 6.0 | B. Realiza alguna acción | Si marca sí, el formulario no se puede cerrar sin diligenciar activación de rutas | Obligatorio |

**Comentario de Laura Daniela González (23 sep 2026), celda D11:** el seguimiento a entidades integra el formulario de seguimiento a barreras y el de entidades.

---

## 1. Análisis del riesgo

Hoja: `1. Analisis del riesgo`. Sección: Valoración del riesgo. Siempre visible.

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| Indique quién brindó la información durante este seguimiento | Única | Sí | Siempre | Contacto directo con la víctima. Contacto con institución. Contacto indirecto (familiar o persona de confianza) |
| Texto de instrucción | Recordatorio del módulo | No | Siempre | Los factores son indicadores técnicos de riesgo de feminicidio, homicidio abyecto o fútil y otras violencias graves. No son preguntas directas a la víctima. Solo hechos desde el último contacto (registro o seguimiento) hasta la fecha |
| ¿Se registraron nuevos hechos de violencia desde el último seguimiento? | Única | Sí | Siempre | Sí / No |
| Registre los nuevos hechos: tiempo, modo, lugar y relación de la víctima con la persona agresora | Abierta | Sí | Solo si la anterior es Sí | Campo de texto |
| Fecha en la que se presentaron los hechos | Fecha | Sí | Solo si la anterior es Sí | Campo de fecha |
| Indique si estos factores protectores se presentan en el caso | Múltiple | Sí | Siempre | Ver lista. La propia celda de tipo trae la regla: con 3 factores protectores y ningún riesgo extremo, considerar remisión a seguimiento general; con 4 factores de riesgo, considerar remisión a riesgo |
| Indique si estos factores de riesgo se presentan en el caso | Múltiple | Sí | Siempre | Ver lista |
| Si identifica algún factor de riesgo extremo, remita al equipo de riesgo. Verifique si ya hay articulación interinstitucional y priorice la protección inmediata | Múltiple | Sí | Siempre | Ver lista. En el formulario sembrado, Ninguna es una opción y no cuenta como extremo |
| El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar. | Info | No | `formState.canReassignLow` = `true` | Aviso del formulario sembrado, después de los extremos. Nivel 3 o más, 3 o más protectores distintos de Ninguna y ningún extremo |
| ¿Confirmar reasignación del caso a riesgo bajo? | Única Sí / No | Sí | La misma condición del aviso | Si es Sí y al completar siguen esas condiciones, el caso baja a nivel 2. Ver [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#seguimiento-al-plan-de-acción) |
| ¿Desde la atención anterior se han identificado barreras institucionales que hayan contribuido a mantener o incrementar el riesgo? | Única | No | Siempre | Sí / No. Recordatorio si es Sí: “Registre estas en el módulo de barreras” |
| Describa la situación de riesgo actual y cómo los factores de riesgo y protectores influyen en que este se mantenga o modifique | Abierta | Sí | Siempre | Campo de texto |

**Protectores** (columna de recordatorio: Protector)

- Medidas de protección vigentes, monitoreadas, efectivas y adecuadas a las condiciones diferenciales de la persona
- Permanencia en un lugar seguro o traslado reciente a un entorno protegido y respetuoso de las condiciones diferenciales de la persona
- Separación física y sostenida de la persona agresora
- Redes de apoyo activas, seguras y respetuosas de las condiciones diferenciales de la persona (familiares, afectivas, comunitarias, institucionales u organizaciones sociales)
- Acompañamiento psicosocial o psicoterapéutico
- Cuenta con autonomía económica
- Acciones institucionales con efecto protector tangible en la percepción de seguridad de la persona
- Ninguna

Nota en la primera opción protectora: **“NECESARIO ADAPTAR REDACCIÓN PARA INCLUIR SITUACIONES PERSONAS OSIG”**.

**Riesgo**

- Condiciones habitacionales inseguras o inestables (incluye mudanzas forzadas o frecuentes asociadas a la violencia)
- Agresor pertenece a un grupo organizado al margen de la ley
- Agresor con consumo problemático de sustancias psicoactivas ilegales y legales
- Miedo a denunciar o separarse por represalias
- Bajo reconocimiento del riesgo que implica ausencia de implementación de esquema de autoprotección
- Embarazo con riesgo o gestación vulnerable
- Discapacidad física, cognitiva y/o psicosocial
- Residencia rural aislada o instituciones distantes
- Persona agresora con poder institucional o territorial
- Agresor pertenece a la fuerza pública
- Dependencia respecto de personas o entornos que rechazan, sancionan o buscan ocultar la OSIGD
- Aislamiento o debilitamiento de redes por rechazo relacionado con la OSIGD
- Permanencia en un territorio o entorno que controla, sanciona o reprime las OSIGD
- Ninguna

**Riesgo extremo**

- Amenazas de muerte explícitas
- Escalamiento en frecuencia o gravedad de la violencia
- Contacto sexual no consentido (último mes)
- Aislamiento, retención o privación de la libertad
- Acceso reciente del agresor a armas
- Destrucción o control de bienes
- Aumento de vigilancia, control o monitoreo
- Tentativa de feminicidio u homicidio abyecto o fútil (daño corporal grave, intento de asfixia, ataque con agente químico u otros líquidos hirvientes)

---

## 2. Seguimiento a entidades

Hoja: `2. Seguimiento a entidades`. Solo si el caso ya tiene entidades (hoja Orden).

**Comentario de Laura (23 sep 2026), celda F1.** Este apartado debe integrar tres escenarios, y la barrera queda asociada a la entidad para no repetir el formulario:

1. Nuevas acciones de la entidad
2. Identificación de barreras
3. Seguimiento a barreras

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| Listado de las entidades y barreras ya creadas | Lo trae el sistema | | Siempre en la sección | Comentario en B2: “Esto lo trae el sistema” |
| Selección de la entidad a actualizar | Múltiple | Sí | Siempre | Entidad creada previamente |
| Acciones institucionales que ya se completaron | Múltiple | | | Competencias del Excel de Rutas |
| Acciones institucionales pendientes | Múltiple + texto | | | Competencias del Excel de Rutas, más “Otro” y un campo de texto |
| ¿Se identifica alguna nueva barrera en este seguimiento con relación a esta entidad? | Única | Sí | Siempre | Sí. Comentario en D6 y nota de la hoja: si es Sí, despliega el formulario de Identificación de barreras. En la hoja no aparece la opción No |
| Seleccione los canales utilizados para la activación o gestión de la Ruta de Atención | Múltiple | Sí | | Notificación SALVIA. Articulación institucional telefónica o por mensajería. Denuncia fácil. Mi Salvia |
| Describa cualquier actualización de la ruta desde el último seguimiento | Abierta | Sí | | Campo de texto. Nota: el agente podría escribir “No” o “no aplica” y así se quita una pregunta |
| Texto informativo de las barreras de la entidad a la que se hace seguimiento | Info | | | |
| ¿Las barreras persisten? | Única | | Solo si hay barreras asociadas a la entidad | Sí / No. Comentario en B13: “Arrastre la barrera en este punto que se haya creado previamente” |
| Gestión de la barrera por parte de Salvia | | | | Activación de ruta: despliega y obliga a diligenciar la activación de ruta en Seguimiento al plan de acción. Alerta por barreras: notifica al rol de equipo técnico |
| ¿Cuáles barreras se cerraron? | Múltiple | | | Por barrera |
| Motivo del cierre | Única | | | La persona no desea que Salvia gestione la barrera. Barrera no gestionable desde la competencia institucional. Se clasificó incorrectamente la barrera. La barrera fue superada de manera efectiva |
| Describa la gestión de SALVIA frente a esta barrera. Si elige “Alerta por barreras”, incluya los elementos para el análisis. Si cierra, mencione qué permite concluir el cierre y que no quedan gestiones pendientes | Abierta | | | Campo de texto |

En la fila 24 de la hoja queda un “No” suelto, sin pregunta ancla.

---

## 3. Identificación de entidades

Hoja: `2. Identificación de entidades`. Obligatorio según la hoja Orden. Es el registro de entidades a las que la persona ya acudió.

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| ¿Ha puesto en conocimiento de alguna entidad/institución los hechos de violencia reportados? | Única | Sí | Siempre | Sí / No |
| Entidades a las que ya acudió | Repeater | | Solo si la anterior es Sí | El bloque siguiente es una entidad |
| Sector de la entidad | Única | | Dentro del repeater | Salud. Justicia. Protección. Educación. Ministerio Público. Entidad territorial. Organización de la sociedad civil, comunitaria o internacional de Naciones Unidas. Entidades clave con acciones complementarias y/o especializadas frente a VBG/VPP. Otra |
| Departamento | Única | Sí | | |
| Municipio | Única | Sí | | |
| Ciudad | Única | Sí | | |
| Entidad | Única | Sí | | Las del mapeo del sector, más Otra. Si el sector es Otra, también las alcaldías del municipio y las sedes ya escritas de la entidad genérica Otra |
| Otra ¿Cuál? | Texto | | Solo si en Entidad marcó Otra | |
| Número de radicado (NUNC, medida de protección). Escriba tipo y número. Ejemplo: NUNC 2026120956789 | Texto | Sí | | |
| Fecha en la que reportó a la entidad | Fecha | Sí | | |
| Acciones institucionales completadas | Múltiple | Sí | | Lista del Excel de Rutas, según la entidad |
| Acciones institucionales pendientes | Múltiple | Sí | | Lista del Excel de Rutas, según la entidad |
| Otra información asociada a la Ruta | Texto | Sí | | |
| Seleccione los canales utilizados para la activación o gestión de la Ruta de Atención | Múltiple | Sí | | Notificación SALVIA. Articulación institucional telefónica o por mensajería. Denuncia fácil. Mi Salvia |

En el formulario sembrado, la pregunta Ciudad de esta sección se llama Vereda o zona y sigue guardando el centro poblado DIVIPOLA.

Si el sector es Otra, Entidad muestra las alcaldías del municipio y las sedes de la entidad genérica Otra. Una alcaldía es una sede del catálogo. Al completar, si Entidad es «Otra», el nombre escrito no busca una sede del catálogo. Crea o reutiliza una sede de la entidad genérica de ese sector y con ella asocia la entidad al caso. El detalle, el territorio y lo que no crea está en [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#entidad-que-no-está-registrada).

---

## 4. Identificación de barreras

Hoja: `3. Identificación de barreras`. Sección: Registro de barreras.

Visible solo si en valoración del riesgo, o en identificación o seguimiento de entidades, la persona refiere barreras (hoja Orden). Desde seguimiento a entidades, la pregunta “¿Se identifica alguna nueva barrera…?” = Sí también abre este formulario.

Instrucción fija: “Registre a continuación las barreras identificadas en el acceso a la ruta de atención integral por parte de la persona.”

La columna F trae, para Salud, Justicia, Protección y barreras estructurales, un texto largo de definición del sector (ámbito, instituciones y marco normativo). Es recordatorio del módulo, no una pregunta.

Notas sueltas en el margen derecho de la hoja, sin pregunta dueña:

- Diferenciar visualmente las preguntas
- Funcionario/a o dependencia donde se presentó la barrera: “Dependencia y/o funcionario con el que se presentó la barrera”. “Opciones de despliegue todas”. “Opción cuál - entidad”. “Entidades - lista”
- Alerta por barreras (barreras sistemáticas): “Resuma las actuaciones realizadas por Salvia” y “¿Cuál es su perspectiva profesional frente a la barrera?”
- Tipología: quitar la transversal

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| Salud | Múltiple | | Solo si marcó barrera en el sector | 13 opciones, abajo |
| ¿A qué institución acudió? (salud) | | | | Hospital Público. Hospital Privado. IPS. EPS. Puesto de Salud. Consultorio médico. No sabe / No responde |
| Justicia | Múltiple | | Solo si marcó barrera en el sector | 14 opciones, abajo |
| Otra barrera en sector Salud | Texto | | | En la hoja esta fila está debajo del bloque de justicia. Parece un desorden de filas: el texto corresponde a Salud |
| ¿A qué institución acudió? (justicia) | | | | CAI-Policía. CAIVAS. Casas de Justicia. CAVIV. Comisaría de Familia. Estación de Policía (carácter administrativo y de convivencia). Fiscalía General de la Nación. Inspección de Policía. Instituto Nacional de Medicina Legal. Jueces Civiles o Promiscuos Municipales. Jueces de Control de Garantías o Jueces Penales. Policía Judicial. Unidad de reacción inmediata. No sabe / No responde |
| Otra barrera en sector Justicia | Texto | No | | |
| Protección | Múltiple | | | 8 opciones, abajo. La hoja no repite la condición “solo si marcó el sector”, a diferencia de Salud y Justicia |
| Otra barrera en el marco del sector Protección | Texto | No | | |
| ¿A qué institución acudió? (protección) | | | | Comisarías de familia. Fiscalía (funciones de protección). ICBF. Unidad Nacional de Protección. Jueces Civiles o Promiscuos Municipales. Inspección de Policía. Defensoría de Familia. No sabe / No responde. Ejército Nacional. Armada Colombiana |
| ¿La barrera se presentó en otra institución interna (empleador o empleadora) o externa? | Texto | Sí | | |
| Barreras estructurales y/o transversales | Grupo | | | Los cuatro bloques siguientes |
| Barreras institucionales y de talento humano | Múltiple | No | | 5 opciones |
| Barreras económicas y socioeconómicas | Múltiple | No | | 2 opciones |
| Barreras territoriales y geográficas | Múltiple | No | | 1 opción |
| Barreras por ausencia de enfoque diferencial | Múltiple | No | | 12 opciones |
| Fecha en la que se presentó la barrera (aproximada) | Texto | Sí | | La hoja dice “campo de texto”, no fecha |
| Funcionario/a o dependencia donde se presentó la barrera | Texto | Sí | | |
| Departamento / municipio / vereda en la que se presentó la barrera | Texto | Sí | | Nota: desplegar las opciones por territorio |
| Descripción de la barrera (tiempo / modo / lugar) | Texto | Sí | | |
| Gestión de la barrera | Múltiple | Sí | | Activación de ruta interinstitucional: despliega el módulo de activación de rutas. Alerta por barreras: informa al equipo técnico |
| Descripción de la gestión realizada con relación a las barreras | Texto | Sí | | |

**Salud**

- Dificultades de aseguramiento o afiliación en salud
- Negaciones en los servicios de urgencias
- Fallas en la calidad del servicio de urgencias
- Demoras en la asignación de citas y continuidad de tratamientos
- Faltas de activación de protocolos para violencia sexual
- Faltas de activación de protocolos para ataques con agentes químicos
- Demoras y dificultades en la valoración medicolegal
- Negaciones en el acceso a la Interrupción Voluntaria del Embarazo (IVE)
- Exigencias indebidas de autorización para procedimientos en personas con discapacidad cognitiva y/o psicosocial
- Atenciones en salud no centradas en cosmovisiones y prácticas culturales propias
- Negaciones o imposiciones de procedimientos a personas con diversidad sexual o identidad de género diversa
- Negación, restricción o condicionamiento de servicios y procedimientos por falta de adecuación a las necesidades diferenciales de la persona

**Justicia**

- Negativa institucional para recibir la denuncia
- Denegación al derecho a la no confrontación
- Deficiencias en la notificación y recolección de datos del agresor
- Falta de entrega de información y documentación procesal
- Imposición de cargas probatorias injustificadas
- Falta de celeridad en la investigación judicial
- Tipificación errónea del delito
- Traslado inadecuado o incompleto del caso / expediente judicial
- Ausencia o dificultad de acceso a representación judicial
- Riesgo de vencimiento de términos
- Medidas preventivas de libertad dirigidas al presunto perpetrador o condenado que ponen en riesgo la vida de la mujer y su núcleo familiar
- Divulgación de información confidencial del proceso
- Omisión o minimización del posible móvil de prejuicio en la investigación

**Protección**

- Ausencia o demoras en la adopción de medidas de protección urgentes o definitivas en Comisaría de Familia
- Ausencia o dilación en adopción de medidas de protección físicas
- Demora o ausencia en la activación de medidas de atención integral
- Incumplimiento de medidas de protección sin respuesta institucional
- Medidas de protección ineficaces o mal implementadas
- Fallas en la valoración y actualización del riesgo
- Omisión de restricción de visitas ante riesgo de feminicidio
- Omisión de apoyo policial en residencia o lugar de trabajo

**Institucionales y de talento humano:** falta de aplicación del enfoque o perspectiva de género / revictimización o violencia institucional. Falta de aplicación o desactualización de protocolos de atención en VBG. Capacidad institucional limitada. Desarticulación institucional y ausencia de gestión integral de casos. Insuficiencia en la orientación en derechos a las víctimas.

**Económicas:** falta de autonomía económica. Pobreza y desigualdad estructural.

**Territoriales:** ausencia institucional, infraestructura y conectividad insuficiente o instalaciones distantes.

**Enfoque diferencial:** OSIGD. Salud mental. Origen étnico (indígena, afrodescendiente, raizal, palenquera). Ciclo de vida (niñez, adolescencia, adultez mayor). Discapacidad física o cognitiva. Personas migrantes y refugiadas. Personas privadas de la libertad. Situación de calle. Víctimas de trata. Actividades sexuales pagas. Lideresas y defensoras de derechos humanos. Víctimas del conflicto armado.

---

## 5. Seguimiento a medidas de emergencia

Hoja: `Seguimiento a medidas de emerge`, leída el 26 de octubre de 2026. Los tres momentos y la periodicidad ya no están en la hoja. La sección va después de Valoración del riesgo.

Aparece solo si el caso ya tiene al menos una fila en `salvia.emergency_measure`, en cualquier estado. Crear una remisión escribe esas filas, así que una remisión pendiente también abre la sección. La carga del seguimiento y el detalle exponen `hasEmergencyMeasures`, y la pantalla lo copia a `formState.hasMedidas`. Si no hay medidas, la sección no se muestra y sus obligatorios no bloquean el guardado.

Las respuestas quedan en el envío del formulario. Guardar no abre otra remisión, no cambia el estado de la que ya existe y no crea tareas.

| Pregunta | Tipo | Obligatorio |
|---|---|---|
| ¿De qué manera la medida ha contribuido a la gestión de su seguridad y la reducción del riesgo desde el último seguimiento? | Texto | Sí |
| ¿Cómo se ha sentido con las medidas de emergencia recibidas y qué cambios han generado en su situación actual? | Texto | Sí |
| ¿Cómo perciben las personas beneficiarias las medidas otorgadas y de qué manera estas han impactado su bienestar o seguridad? (Si las personas beneficiarias son menores de edad u otras personas dependientes, la valoración puede realizarse a partir del reporte de la participante). | Texto | Sí |
| Además de las medidas de emergencia, ¿qué alternativas o estrategias está construyendo para fortalecer su protección y bienestar a mediano plazo? | Texto | Sí |
| Registre los acuerdos, acciones o gestiones que realizará la persona o los beneficiarios | Aviso | |
| Compromisos | Texto | Sí |
| Registre información relevante identificada durante el seguimiento que no haya sido consignada en otros campos y que aporte a la comprensión del caso. | Aviso | |
| Observaciones | Texto | Sí |

---

## 6. Seguimiento al plan de acción

Hoja: `Seguimiento al plan de acción`. Agrupa activación de ruta, remisiones, acompañamiento psicosocial y la descripción.

### Activación de ruta

| Pregunta | Tipo | Obligatorio | Opciones y notas |
|---|---|---|---|
| ¿La persona está de acuerdo con que SALVIA active la Ruta de Atención y las gestiones institucionales correspondientes? | Única | Sí | Sí / No |
| ¿Qué gestiones se realizaron desde Salvia para la activación de ruta? | | Sí | Sin opciones en la hoja |
| Sector de la entidad | | Sí | Comentario de Laura (23 sep 2026), celda A6: si aquí se diligencian sector, entidad y lugar, no se debe volver a pedir lo mismo en Notificaciones; hay que arrastrarlo |
| Departamento | | Sí | |
| Municipio | | Sí | |
| Ciudad | | Sí | |
| Entidad | | Sí | Mapeo, más Otro |
| Acciones institucionales pendientes | | Sí | Link al catálogo de competencias de Rutas |
| Seleccione los canales utilizados para la activación o gestión de la Ruta de Atención | Múltiple | Sí | Notificación SALVIA. Articulación institucional telefónica o por mensajería. Denuncia fácil. Mi Salvia |

La hoja Orden dice que, si en la conclusión se marca que sí se realizó una acción institucional, el formulario no se cierra sin diligenciar esta activación.

### Remisiones Salvia

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| Durante la atención se han generado necesidades que requieran remisión a los equipos SALVIA | Única | Sí | | Sí / No |
| Equipos | Múltiple | | Si la anterior es Sí | Medidas de Emergencia. Atención psicosocial. Psicosocial Personas OSIGNH. Atención Hombres. Equipo Discapacidad. Estabilización. Regla de la hoja: si remite a medidas, no puede remitir a psicosocial |
| Medidas de emergencia | Múltiple | | Si eligió Medidas de Emergencia | Alojamiento. Transporte. Alimentación. Vestuario. Apoyo psicosocial. Otras ME |
| ¿La remisión a medidas de emergencia es de riesgo inminente? | Booleana | Sí | Si hay remisión a equipos y Equipos incluye Medidas de Emergencia | Sí / No. Id `10164e84-0e54-4ebc-80f2-8143c90820e1` (`q:plan.riesgoInminente`) |
| Motivo de remisión a medidas de emergencia | Texto | No | Si hay remisión y Equipos incluye Medidas de Emergencia | Solo queda en la respuesta |
| Criterios de remisión a psicosocial | Múltiple | | Si eligió Atención psicosocial | Ver lista y puntajes |
| Para que la remisión sea válida se debe marcar el criterio obligatorio y sumar mínimo 3 puntos con los otros criterios. Estado de la Remisión: | Info | No | La misma condición de los criterios | El final pasa a «Estado de la Remisión: SI cumple» o «Estado de la Remisión: NO cumple». Sin criterios se queda en «Estado de la Remisión:» |
| Motivo de remisión a psicosocial | Texto | No | Si hay remisión y Equipos incluye Atención psicosocial | Solo queda en la respuesta |
| Criterios OSIGNH | | | Si eligió Psicosocial Personas OSIGNH | Dos ítems, abajo |
| Atención Hombres | | | Si eligió ese equipo | Hombres diversos victimarios o posibles victimarios |
| Equipo Discapacidad | Múltiple | | Si eligió ese equipo | Apoyo comunicativo en LSC. Apoyo con enfoque de discapacidad (ley de capacidad legal) |
| Estabilización | Múltiple | | Si eligió ese equipo | Ver lista |

Si esa pregunta booleana queda en Sí, al completar el V.4 la cabecera nace con urgencia `riesgo_inminente` y estado `riesgo_inminente_por_decidir_via`. Cada medida elegida en esa remisión se guarda con `riesgo_inminente = true`. Se crea una `case_task` `decidir_via_riesgo_inminente` con `assigned_role = sm` y el caso recibe el evento «Remisión de riesgo inminente». Si es No, la cabecera sigue en urgencia normal y pendiente de revisión, las medidas quedan en false y no hay tarea ni ese evento.

**Criterios psicosociales**

- Mujeres en todas sus diversidades, mayores de 18 años, víctimas de VBG o VpP, con voluntariedad y en post-emergencia (no riesgo inminente, no desborde emocional)
- Conducta suicida derivada de VBG o VpP (riesgo suicida, último mes, sin atención) — 3 puntos
- Factores relacionados con el temor frente a la activación de la ruta (miedo, represalias, desconfianza institucional) — 1 punto
- Interseccionalidad (gestación, étnico, recursos limitados, etc.) — 2 puntos
- Condiciones territoriales y de orden público (zona apartada, sin acceso a ruta) — 1 punto
- Sin acceso a la atención psicosocial o psicológica (barreras EPS, falta de tiempo o recursos). La hoja no le asigna puntos en esta fila
- Naturalización de la VBG y roles de género (minimización, dependencia, múltiples agresores) — 1 punto

**Psicosocial Personas OSIGNH**

- Ser OSIGNH, mayor de 18 años, víctima de VpP, en post-emergencia, con voluntariedad y disponibilidad. Obligatorio
- No aplica si ya recibe atención psicosocial por EPS, salvo que existan barreras por orientación sexual o identidad de género

**Estabilización**

- No tiene ninguna forma de ingresos o tiene ingresos de forma inestable
- La persona reside actualmente en vivienda temporal o familiar
- La persona tiene personas a cargo que limitan su tiempo para trabajar o estudiar
- Depende económicamente de la persona agresora

### Elementos de acompañamiento psicosocial

Pregunta: “Seleccione los elementos psicosociales aplicados en este seguimiento.” Múltiple, obligatoria. Lista desplegable.

- Escucha activa y contención emocional en crisis
- Psicoeducación del ciclo de la violencia, telaraña del abuso y/o impactos de la violencia
- Apoyo en identificación de necesidades específicas y riesgo
- Despatologización de experiencias y reacciones asociadas a la violencia
- Reconocimiento y comprensión de derechos de víctimas
- Orientación sobre acciones disponibles y responsabilidad del Estado
- Sensibilización y orientación sobre servicios de salud mental
- Co-construcción del Plan de Seguridad
- Identificación de señales tempranas de riesgo y estrategias de respuesta
- Fortalecimiento de la corresponsabilidad de la persona en su seguridad
- Orientación para acceso a servicios, programas o apoyos institucionales
- Identificación de redes seguras y afirmativas (familia, comunidad, instituciones)
- Identificación y fortalecimiento de recursos personales
- Fortalecimiento de la autonomía económica y vinculación a proyecto de vida
- Cuestionamiento de mandatos culturales que sostienen la violencia
- Seguimiento a la ruta, actualización de riesgo y revisión de barreras
- Acompañamiento en la toma de decisiones informadas respetando la autonomía
- Promoción de autocuidado y estrategias de protección digital y física
- Promoción de reflexión crítica sobre creencias que justifican control y dependencia
- Identificación de creencias que sostienen la violencia y proponer narrativas alternativas

### Descripción

| Pregunta | Tipo | Obligatorio | Nota |
|---|---|---|---|
| Describa las acciones realizadas en el seguimiento | Texto | Sí | |
| Describa los ajustes que realiza al plan de acción de Salvia | Texto | Sí | La hoja la describe como el acumulado: se va sumando al plan de acción desde el registro, de forma similar a los nuevos hechos |

---

## 7. Conclusión del ciclo de atención

Hoja: `Conclusión del ciclo de atenció`.

| Pregunta | Tipo | Obligatorio | Visibilidad | Opciones y notas |
|---|---|---|---|---|
| ¿Se concluye el ciclo de atención? | Única | Sí | Siempre | Sí despliega el resto. No |
| Recordatorio | Info | | Si concluyó | Registrar de forma clara y sustentada las razones. Si hubo acción institucional asociada al cierre, registrarla en el módulo de rutas |
| Motivo de la conclusión del ciclo de atención | Única | Sí, si concluyó | Si la primera es Sí | Pérdida de contacto. Solicitud expresa de la persona para finalizar el proceso. Cumplimiento del plan de acción Salvia. No corresponsabilidad por parte de la persona. La información disponible no permite clasificar el caso como VBG o VpP |
| Descripción del criterio y de la orientación brindada sobre continuidad de derechos y rutas disponibles | Texto | Sí | Si concluyó | La hoja lista qué debe cubrir el texto: intentos de contacto (fechas, medios, número de intentos y tiempo sin respuesta); qué solicita la persona y por qué; avances y acciones completadas con evidencia; no corresponsabilidad; por qué no se clasifica como VBG/VpP. En la misma fila aparece “Otro ¿cuál?” como opción, sin motivo “Otro” en la lista de arriba |
| ¿Se realizó alguna acción institucional en la conclusión del caso? | Única | | | Sí / No |
| Seleccione la entidad con la que realizará acción institucional | | | | Sin opciones. La hoja Orden dice que, si marca sí, no se puede cerrar el formulario sin diligenciar activación de rutas |

---

## Hoja oculta `Final`

Está oculta. Es una compilación anterior del formulario completo: valoración del riesgo, rutas diferenciales, registro de barreras, seguimiento a barreras, seguimiento del caso, remisiones, empalme y cierre. Las hojas visibles de V.4 la sustituyen en esos temas. Tres comentarios de esa hoja siguen siendo indicaciones de diseño:

| Celda | Autor y fecha | Comentario | A qué apunta en esa hoja |
|---|---|---|---|
| D4 | Grupo fortalecimiento Salvia, 13 may 2026 | “¿Esta regla o indicación la podría implementar el sistema?” | La regla de 3 protectores / 4 riesgos para sugerir el equipo |
| B44 | Grupo fortalecimiento Salvia, 13 may 2026 | “No sé si exista forma de que sea solo desplegable, pues para quitar preguntas” | “¿A qué institución acudió?” dentro de rutas diferenciales |
| B247 | Grupo fortalecimiento Salvia, 14 may 2026 | “Esta pregunta se omitiría si el sistema lo hace de forma automática” | Está en el bloque de seguimiento a barreras de esa hoja oculta |

En la misma hoja oculta, la celda B40 pide que las sugerencias de remisión a riesgo o a seguimiento general salgan como alertas según lo seleccionado, o que el sistema sugiera el empalme de equipo. La celda B41 anota que rutas diferenciales estaba ahí porque aún no se integraba el módulo de agente integral, y que lo importante es que el sistema muestre en qué ruta está la víctima, a qué instituciones accedió y si la ruta la activó Salvia o la víctima.
