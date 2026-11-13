# Pestaña "Medidas de emergencia" — Detalle de la remisión

Pantalla: `src/frontend/html/salvia/remision-medida/remision_medida_detalle.html`
(pestañas Info Medida / Tareas / **Medidas de emergencia** / Timeline).

## Propósito

Ver, por cada medida de la remisión, su origen, estado, porcentaje de avance,
comentarios y trazabilidad, y permitir a ciertos roles registrar avance,
comentar y marcar la medida como otorgada.

## Qué medidas lista y de dónde salen

Las filas de `salvia.emergency_measure` con `referral_id` = la remisión abierta
(no todas las del caso). Incluye las creadas por la entrevista de caracterización
y las de riesgo inminente. Se excluyen las borradas lógicamente.

Origen que muestra cada tarjeta:
- **Riesgo inminente**: `riesgo_inminente = true`.
- **Caracterización**: `Notes` empieza por `Caracterización:`.
- **Origen no identificado**: cualquier otro caso.

## Estructura de datos (AutoMigrate en `src/main.go`, sin scripts)

- Columna nueva `salvia.emergency_measure.progress_percent` (entero, default 0).
- Tabla nueva `salvia.emergency_measure_event` (append-only: solo insert/select en el código):
  `id, measure_id, referral_id, type (comentario|avance|otorgada), text, percent_before, percent_after, actor_id, actor_name, created_at`.
- Relaciones: remisión (`emergency_measure_referral.id`) 1—N medida (`emergency_measure.referral_id`)
  1—N evento (`emergency_measure_event.measure_id`; `referral_id` se repite en el evento para consultar por remisión).
- La medida **no se vincula directo al formulario** de caracterización. El formulario cuelga de la remisión
  (`emergency_measure_referral.characterization_submission_id`); la medida solo se relaciona con la remisión.
  El origen "caracterización" se infiere por el prefijo de `Notes`.
- Estado "otorgada": se reutiliza `EmergencyMeasureStatusEntregada` (`ENTREGADA`).

Al reiniciar el backend aparecen la columna y la tabla.

## Endpoints (`/api/v1/emergency-measure-referrals/:id/...`)

| Método | Ruta | Uso | Permiso |
|---|---|---|---|
| GET | `/medidas` | Lista con avance, estado, origen, trazabilidad y `permisos` del rol | `get_remision_medida_detalle` |
| POST | `/medidas/:measureId/comentarios` `{text}` | Agrega comentario (1 a 2000 caracteres) | `comentar_medida_emergencia` |
| PUT | `/medidas/:measureId/avance` `{percent}` | Cambia el avance (entero 0 a 100) | `edit_avance_medida_emergencia` |
| POST | `/medidas/:measureId/otorgar` | Marca esa medida como otorgada | `otorgar_medida_emergencia` |

Errores: 400 validación (comentario vacío, avance fuera de rango o no entero), 401 sin sesión,
403 rol no permitido, 404 remisión fuera de alcance o medida que no es de la remisión,
409 otorgar sin avance 100 / ya otorgada / medida no activa.
Orden de validación en cada acción: sesión → rol → alcance de la remisión (mismo criterio que
`FindDetail`) → medida pertenece a la remisión → regla de negocio.

## Matriz de roles y permisos

| Rol | Ver pestaña | Editar avance | Marcar otorgada | Comentar |
|---|---|---|---|---|
| sm, em, sc, ro | Sí (solo lectura) | No | No | No |
| am | Sí | Sí | No | Sí |
| cr | Sí | Sí | Sí | Sí |
| sv | Sí | Sí | Sí | No |
| en | Sí, solo remisiones de su alcance (ver abajo) | Sí | No | Sí |

Cotizar y enviar a aprobación (permiso `cotizar_medida_emergencia`): solo cr y sv. Ver la sección "Cotizaciones por medida".

Ver depende del alcance que ya tenía cada rol en el detalle (am: sus remisiones; ro: las que envió; em/sc/cr:
sus estados; sm/sv: todas). Los permisos están en `Menu.go` (`PermissionsByRole`) y se validan en backend;
la UI además oculta los controles.

### Acceso del Enlace Territorial (en) — opción A

Se agregó `en` a `get_remision_medida_detalle` y la vista `enlace` (`VistaRemisionesMedidas`).
Regla de alcance (`scopeClause`, vista `enlace`): la remisión debe (1) tener una tarea `gestionar_territorio`
en cualquier estado y (2) ser de un caso cuyo municipio pertenezca al departamento del enlace
(`CommonSession.AssignedDepartmentID`, mismo criterio que las barreras: town → city.department_id).
Sin departamento asignado no ve ninguna. Fuera de alcance → 404. Resultado del hallazgo
(`medidas-pestana-en-hallazgo.md`): la tarea se asigna solo por rol `en`, por eso se acota por departamento.
`en` no tiene bandeja de remisiones (no está en `get_remisiones_medidas`); entra al detalle por URL
`/salvia/remision-medida/:id`. No hay punto pendiente en este tema.
Nota: la pestaña Tareas del detalle depende de sus propios permisos y puede no cargar para `en`.

## Reglas del avance

- Entero de 0 a 100, escrito por el usuario; validado en front y back.
- Se puede corregir hacia abajo. Cada cambio real (valor distinto) guarda un evento con actor, fecha, valor anterior y nuevo.
- Llegar a 100 **no** marca nada. Con 100 aparece "Marcar como otorgada" solo para cr y sv.
- Otorgar (backend rechaza si avance ≠ 100, rol no permitido, ya otorgada o medida no activa):
  pasa **solo esa medida** a `ENTREGADA` y guarda un evento `otorgada`. No cambia el estado de la remisión,
  no completa ni modifica `marcar_otorgadas` ni otras tareas.
- Una medida otorgada ya no muestra los controles de avance.
- Comentarios: varios por medida, fijos (sin editar ni borrar; no existe esa operación en código).

## Trazabilidad: hitos derivados y su origen

Se ordena cronológicamente mezclando eventos guardados ("registrado") y hitos derivados (marcados "dato del flujo"):

| Hito | De dónde sale |
|---|---|
| Medida creada + origen | `emergency_measure.created_at`, `RiesgoInminente`, prefijo de `Notes` |
| Valor cotizado | `form_data.cotizaciones[<etiqueta del tipo>]` de la última `cargar_cotizaciones` Done de la remisión |
| Aprobación / devolución de cotizaciones | cada `aprobar_cotizaciones` Done: `resultado = aprobado`; otro valor = devuelta (con `observaciones`) |
| Gestión en territorio | `gestionar_territorio` Done: `fechaGestion`, `acciones` |
| Otorgamiento previo (riesgo inminente) | `entregar_medida_inmediata` Done cuyo `form_data.medidas` incluye el tipo |
| Otorgamiento previo (flujo normal) | `marcar_otorgadas` Done (`fechaOtorgamiento`, `comentarios`), solo si la medida está `ENTREGADA` y no tiene evento `otorgada` propio |
| Comentarios, cambios de avance, otorgada | tabla `emergency_measure_event` |

Los hitos de tareas solo aparecen si la tarea se completó en o después de la creación de la medida.
Si el dato no existe, el hito no se muestra (no se infiere).
Limitación: el valor cotizado se busca por etiqueta del tipo; medidas "Otras" sin etiqueta coincidente no lo muestran.

## Pruebas sugeridas por rol

1. **am**: abrir una remisión asignada; ver pestaña; guardar avance 30 (barra "Alojamiento: 30 %"); corregir a 20; comentar; confirmar que no ve "Marcar como otorgada". Probar 101, -1, 2.5 y vacío (400/mensaje).
2. **cr**: avance 100 → aparece "Marcar como otorgada"; usarla; estado "Otorgada"; remisión y tareas sin cambio.
3. **sv**: editar avance y otorgar; confirmar que no ve caja de comentario (API de comentar responde 403).
4. **en**: con departamento asignado y remisión con `gestionar_territorio` de su departamento: ve, edita avance, comenta, no otorga. Remisión de otro departamento o sin esa tarea → 404. Sin departamento → 404.
5. **sm/em/sc/ro**: ven solo lectura; PUT/POST directos devuelven 403.
6. API: otorgar con avance < 100 → 409; otorgar con `measureId` de otra remisión → 404; remisión fuera de alcance → 404.
7. Medida de riesgo inminente entregada por Cruz Roja: aparece hito de entrega; medidas de caracterización muestran valor cotizado y aprobación.

## Cotizaciones por medida (reemplaza el modal de "Cargar cotizaciones")

La carga de cotizaciones ya no se hace en el modal de la tarea `cargar_cotizaciones`: se hace en esta pestaña, medida por medida, y luego se envía a aprobación. El modal viejo sigue en `case-task-modal.js` pero comentado (ver "Reactivar el modal").

### Campos por medida (sección "Cotización" de la tarjeta)

| Campo | Regla | Dónde se guarda |
|---|---|---|
| Valor cotizado (COP) | Obligatorio, número finito >= 0 (0 sí; vacío no), máximo 1e12, 2 decimales | `salvia.emergency_measure.quoted_value` (numeric 18,2) |
| Comentario de cotización | Opcional, hasta 2000 caracteres | `quote_comment` |
| Link | Opcional, UN link por medida; si viene debe ser URL `http://` o `https://` con host (máx. 2000) | `quote_link` |

Decisión: columnas en `emergency_measure` (AutoMigrate, sin scripts; aparecen al reiniciar `go run main.go`) y no solo `form_data`, porque el valor debe existir por medida mientras se edita, antes de que la tarea se cierre (el `form_data` de la tarea solo se escribe al completarla). Son el valor VIGENTE; el historial queda en los eventos.

### Quién puede cotizar y cuándo

- Permiso nuevo `cotizar_medida_emergencia` en `src/salvia/config/Menu.go`: **cr** y **sv**. Sin permiso: 403.
- Se puede cotizar solo si la remisión está en `por_cotizar` Y existe una tarea `cargar_cotizaciones` en ToDo. Si no, el backend responde 409 y la UI muestra los campos en solo lectura. La validación se repite dentro de la transacción de guardado.
- Solo se cotizan medidas **activas** (`ACTIVE`). Las otorgadas (`ENTREGADA`) o cerradas (`CLOSED`) no cuentan: guardar sobre ellas da 409.

### Trazabilidad (eventos nuevos en `emergency_measure_event`)

Se agregaron las columnas `quoted_value` y `quote_link` a la tabla de eventos (el comentario va en `text`). Tipos nuevos:

| Tipo | Cuándo | Muestra |
|---|---|---|
| `cotizacion` | Cada guardado de la cotización de una medida | "Cotización guardada": valor, comentario, link, actor y fecha |
| `cotizacion_enviada` | Al enviar a aprobación, uno por medida cotizada | "Cotización enviada a aprobación": valor, comentario, link |

Si una medida ya tiene eventos de cotización propios, se omite el hito derivado "Valor cotizado" (que viene de `form_data.cotizaciones`) para no duplicar. Remisiones cotizadas antes de este cambio siguen mostrando el hito derivado.

### Botón "Enviar cotizaciones a aprobación"

- Visible solo con el permiso `cotizar_medida_emergencia` y la ventana de cotización abierta. Endpoint: `POST /medidas/enviar-cotizaciones`.
- Habilitado cuando **todas las medidas activas** de la remisión tienen valor guardado (hay al menos una) y no hay cambios sin guardar en pantalla. Si faltan, la UI lista cuáles; el backend responde 409 con la lista.
- Reutiliza `completeCargarCotizaciones` (vía `EnviarCotizaciones` en `case_task_service.go`): remisión `por_cotizar` → `por_aprobar_cotizaciones`, crea `aprobar_cotizaciones` (rol sc), registra el timeline y cierra la tarea. Los eventos `cotizacion_enviada` se insertan en la misma transacción: si algo falla, no se marca nada y el error se ve en la pestaña.
- `form_data` de la tarea cerrada conserva la forma de siempre y agrega una llave nueva:

```json
{
  "cotizaciones": { "Alojamiento": 1500000, "Transporte": 0 },
  "cotizacionesDetalle": {
    "Alojamiento": { "valor": 1500000, "comentario": "texto", "link": "https://..." }
  }
}
```

Si dos medidas activas comparten etiqueta, la segunda se guarda como `Etiqueta (2)`.

### Redirección desde la tarea

En el panel de tareas (`case-tasks.js`), el botón "Cargar cotizaciones" de toda tarea `cargar_cotizaciones` abierta (también las existentes y las recreadas por recotizar) ya no abre el modal. Dentro del detalle de la remisión cambia a la pestaña "Medidas de emergencia" (evento `open-medidas`); desde el panel de la bandeja navega a `/salvia/remision-medida/<id>?tab=medidas`. El detalle ahora abre la pestaña indicada por `?tab=` (`medidas`, `tareas`, `timeline`, `info`). La pestaña muestra un aviso: las cotizaciones se cargan medida por medida y luego se envían a aprobación.

### Modal de aprobación (sc)

`GET /case-tasks/:id` de una `aprobar_cotizaciones` ahora trae además `cotizacionesDetalle` (de la última `cargar_cotizaciones` Done). El modal muestra bajo cada valor el comentario y el link (clicable, pestaña nueva, solo http/https). Sin `cotizacionesDetalle` (cotizaciones viejas) muestra solo valores.

### Recotizar

Si el sc devuelve ("No cumple"), la devolución automática existente retrocede a `por_cotizar` y recrea `cargar_cotizaciones`. La ventana de cotización se reabre y la pestaña precarga los valores, comentarios y links vigentes de cada medida (están en las columnas). Cada corrección genera otro evento `cotizacion`, y el siguiente envío otro `cotizacion_enviada`.

### Reactivar el modal

En `case-task-modal.js` están comentados los bloques de `formularioValido`, `_initForm`, `_buildFormData` y la plantilla de `cargar_cotizaciones`, cada uno con una nota. Para reactivarlo: descomentarlos (la plantilla de aviso se reemplaza por el bloque comentado) y quitar el desvío `esIrAMedidas` en `abrirModal` de `case-tasks.js`. `cotizacionMedidas` se dejó activo porque también lo usa el resumen del modal de aprobar. El endpoint `PUT /case-tasks/:id/complete` para `cargar_cotizaciones` sigue funcionando sin cambios.

### Endpoints nuevos

| Método | Ruta | Uso | Permiso |
|---|---|---|---|
| PUT | `/medidas/:measureId/cotizacion` `{value, comment, link}` | Guarda la cotización vigente de la medida | `cotizar_medida_emergencia` |
| POST | `/medidas/enviar-cotizaciones` | Envía a aprobación | `cotizar_medida_emergencia` |

`GET /medidas` ahora devuelve también `cotizacion` `{abierta, enviable, pendientes}`, `permisos.cotizar` y, por medida, `cotizable`, `quotedValue`, `quoteComment`, `quoteLink`. Errores: 400 valor/link/comentario inválido, 403 sin permiso, 404 fuera de alcance, 409 fuera de ventana, medida no activa o faltan valores.

### Matriz de permisos (cotizaciones)

| Rol | Ver cotización | Cotizar y guardar | Enviar a aprobación |
|---|---|---|---|
| cr | Sí | Sí | Sí |
| sv | Sí | Sí | Sí |
| sm, em, sc, ro, am, en | Sí (solo lectura) | No (403) | No (403) |

### Pruebas sugeridas (cotizaciones)

1. **cr**: abrir la tarea "Cargar cotizaciones" desde Tareas → llega a la pestaña con el aviso (no abre modal). Desde la bandeja de remisiones el botón de la tarea lleva a `?tab=medidas`.
2. Guardar valor vacío, -1 y letras → mensaje; 0 → guarda. Link `ftp://x` o `abc` → rechazo; `https://x.com` → guarda. Cada guardado aparece como "Cotización guardada" en la trazabilidad.
3. Con una medida sin valor el botón de envío está deshabilitado y lista las faltantes. Con todas guardadas, "Enviar cotizaciones a aprobación" → nace `aprobar_cotizaciones` (sc), remisión `por_aprobar_cotizaciones`, campos en solo lectura, evento "enviada" por medida.
4. **sc**: el modal de aprobar muestra valor, comentario y link (clicable) por medida y el total. Aprobar sigue el flujo; "No cumple" con observaciones devuelve.
5. Tras devolver, **cr** ve de nuevo la tarea y la pestaña editable con valores, comentarios y links anteriores; corrige, guarda y reenvía.
6. **am/en/sm/em/sc**: sin campos editables; `PUT .../cotizacion` y `POST .../enviar-cotizaciones` → 403. Fuera de `por_cotizar` → 409.
7. Medida otorgada: no pide cotización y no bloquea el envío.
