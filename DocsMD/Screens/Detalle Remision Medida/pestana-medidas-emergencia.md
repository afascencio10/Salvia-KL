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
