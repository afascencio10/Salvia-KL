# `remisiones-medidas-component` — Interfaz del Componente

Tabla reutilizable de remisiones de Medidas de Emergencia. La prop `vista` decide el recorte, las cards o el banner, los filtros y el botón de cada fila. El padre escucha `ver-caso` y `ver-detalle`.

La pantalla ya renderiza con data quemada en el componente. El listado, los catálogos y los dos guardados que describen estos documentos son el contrato al que se va a cablear. Ese contrato todavía no está implementado.

**Prerequisito:** [M-01 — Cabecera de remisión y `referral_id`](./Flujos/flow-M01-migracion-emergency-measure-referral.md)

Eventos: [remisiones-medidas-component-events.md](./remisiones-medidas-component-events.md)

---

## Archivos relevantes

| Archivo | Rol |
|---|---|
| `src/frontend/js/components/remisiones-medidas-component.js` | Componente. Hoy clona un seed de 15 remisiones |
| `src/frontend/html/salvia/remisiones-medidas/remisiones_medidas_component.html` | Template Vue (`#tpl-remisiones-medidas-component`) |
| `src/frontend/css/remisiones-medidas-component.css` | Estilos, prefijo `rme-` |
| `src/internal/models/emergency_measure.go` | Medida por tipo. M-01 le agrega `referral_id` |
| `src/salvia/facades/RemisionesMedidasFacade.go` | Pantalla general, `vista="supervisor"` |
| `src/salvia/facades/MisRemisionesMedidasFacade.go` | Pantalla del agente, `vista="agente"` |

Los dos modales (reasignar y revisión técnica) viven en este mismo componente. No hay un segundo componente de modal.

---

## Props

| Prop | Tipo | Requerido | Default | Descripción |
|---|---|---|---|---|
| `vista` | `String` | No | `supervisor` | Recorte y presentación. Valores: `supervisor`, `equipo-tecnico`, `supervision-convenio`, `cruz-roja`, `agente` |
| `agenteId` | `String` | No | `""` | Solo lo usa `vista="agente"`. Es el `general_user_i_code` de la sesión |
| `puedeReasignar` | `Boolean` | No | `false` | Enciende checkbox, barra de reasignar y "Asignar agente". Roles `sm` y `sv` |
| `userId` | `String` | No | `""` | Icode de la sesión. Lo usa el panel de tareas |
| `userRole` | `String` | No | `""` | `role_code` de la sesión. Lo usa el panel de tareas |

El padre fija `vista` según el rol. Estas son las cinco vistas del componente y quién las monta:

| Rol | `role_name` | `vista` | Pantalla |
|---|---|---|---|
| `sm` | Supervisor de Medidas | `supervisor` | `/salvia/remisiones-medidas`, con `puedeReasignar` |
| `em` | Equipo Técnico de Medidas | `equipo-tecnico` | `/salvia/remisiones-medidas` |
| `te` | Equipo Técnico | `equipo-tecnico` | `/salvia/remisiones-medidas`. Sigue en el comité y hace lo mismo que `em` en esta bandeja |
| `sc` | Supervisión del Convenio | `supervision-convenio` | `/salvia/remisiones-medidas` |
| `cr` | Cruz Roja | `cruz-roja` | `/salvia/remisiones-medidas` |
| `am` | Agente de Medidas | `agente` | `/salvia/mis-remisiones-medidas`, `agenteId` de la sesión |
| `ro` | Agente de Seguimiento | `agente` | `/salvia/mis-remisiones-medidas`. El API usa la vista `remitente`: `submitted_by` de la sesión, cualquier estado |
| `sv` | Supervisor | `supervisor` | `/salvia/remisiones-medidas`, con `puedeReasignar`. Puede revisar |

`te` sigue siendo el Equipo Técnico de las decisiones del comité. En esta bandeja hace lo mismo que `em`: entra a `/salvia/remisiones-medidas` con vista `equipo-tecnico` y gestiona las tareas de revisión, que siguen guardadas con `assigned_role = em`.

```html
<!-- sm -->
<remisiones-medidas-component
  vista="supervisor"
  :puede-reasignar="true"
  @ver-caso="onVerCaso"
  @ver-detalle="onVerDetalle"
></remisiones-medidas-component>

<!-- sv: misma vista y también reasigna -->
<remisiones-medidas-component
  vista="supervisor"
  :puede-reasignar="true"
  @ver-caso="onVerCaso"
  @ver-detalle="onVerDetalle"
></remisiones-medidas-component>

<!-- am -->
<remisiones-medidas-component
  vista="agente"
  :agente-id="sessionUserICode"
  @ver-caso="onVerCaso"
  @ver-detalle="onVerDetalle"
></remisiones-medidas-component>
```

`agenteId` no se limpia con "Limpiar". Forma parte del recorte de la vista, igual que `defaultFilter` en el componente de Atención Psicosocial.

---

## Emits

| Emit | Payload | Cuándo |
|---|---|---|
| `ver-caso` | `{ caseICode, remisionId }` | Clic en "Ver caso →" (E-14) |
| `ver-detalle` | `{ remisionId, caseICode }` | Clic en "Ver detalle →" o en un botón de fila cuyo tipo es detalle (E-15) |

El componente no navega. `onVerDetalle` de los dos padres abre `/salvia/remision-medida/{remisionId}`. `onVerCaso` sigue vacío.

Reasignar y guardar la revisión no se emiten. El componente llama al API y vuelve a cargar el listado (E-10, E-13).

---

## Qué muestra cada vista

| `vista` | Encabezado | Filtro estado | Filtro agente | Checkbox |
|---|---|---|---|---|
| `supervisor` (`sm` y `sv`) | 8 cards | Los 16 estados | Sí, incluye "Sin asignar" | Sí |
| `agente` | 6 cards | Los 5 estados de su bandeja | No | No |
| `equipo-tecnico` | Banner violeta | No | No | No |
| `supervision-convenio` | Banner fucsia | No | No | No |
| `cruz-roja` | Banner verde | No | No | No |

Búsqueda, urgencia y el botón de limpiar están en las cinco vistas.

Placeholder de búsqueda: "Nombre o número de identidad" en agente; "Nombre o doc. identidad" en el resto. Texto del botón: "Limpiar" en agente; "Limpiar filtros" en el resto.

---

## Cards

Se pintan encima de los filtros solo en `supervisor` y `agente`. El valor sale del recorte de la vista (`alcance`), antes de búsqueda, estado, agente y urgencia. Filtrar la tabla no mueve las cards.

### Supervisor (8)

| Key | Label | Cuenta en el alcance |
|---|---|---|
| `total` | Total | Todas |
| `riesgo` | Riesgo inminente | Los cuatro estados `riesgo_inminente_*` |
| `revision` | Pendiente de Revisión | `pendiente_de_revision` |
| `porAsignar` | Por asignar | `por_asignar` |
| `asignadas` | Asignadas | `asignada` |
| `gestion` | En gestión documental | `en_gestion_documental` |
| `caracterizado` | Caracterizado | `caracterizado` |
| `aprobadas` | Aprobadas | `aprobadas` |

### Agente (6)

| Key | Label | Cuenta en el alcance |
|---|---|---|
| `total` | Mis remisiones | Todas las de su recorte |
| `riesgo` | Riesgo inminente | Solo `riesgo_inminente_por_confirmar_seguridad` |
| `asignadas` | Asignadas | `asignada` |
| `gestion` | En gestión documental | `en_gestion_documental` |
| `aprobadas` | Aprobadas | `aprobadas` |
| `seguimiento` | En Seguimiento | `en_seguimiento` |

Para `ro` se pintan estas mismas seis cards. «Mis remisiones» cuenta todo lo que envió. Las otras cinco solo cuentan su estado, así que no suman el total. El filtro de estado de `ro` lista los 16 estados; el de `am` sigue con estos cinco.

Las otras tres vistas no llevan cards. Llevan un banner:

| Vista | Tono | Texto |
|---|---|---|
| `equipo-tecnico` | `equipo` | Bandeja "Pendiente de Revisión": casos remitidos a Medidas de Emergencia a la espera del concepto cualificado del Equipo Técnico. |
| `supervision-convenio` | `convenio` | Mostrando casos "Por revisar trazabilidad", "Por aprobar cotizaciones" y "Riesgo inminente: por escalar a Cruz Roja" (prioritario) a cargo de Supervisión del Convenio. |
| `cruz-roja` | `cruz-roja` | Mostrando casos "Por cotizar", "Riesgo inminente: por entregar medida" (prioritario) y "Aprobadas" pendientes de otorgamiento. |

---

## Árbol de interfaz

```
RemisionesMedidasComponent  (.rme-wrapper)
├── ReassignBar                         v-if puedeReasignar y hay selección
│   └── Button  "↺ Reasignar N seleccionada(s)"     → E-08
├── Cards                               v-if supervisor o agente
│   └── Card × 8 o × 6                  label + valor
├── Banner                              v-if equipo-tecnico, convenio o cruz-roja
├── Filters
│   ├── Input búsqueda                  → E-02
│   ├── Select estado                   → E-03, solo supervisor y agente
│   ├── Select agente                   → E-04, solo supervisor
│   ├── Select urgencia                 → E-05
│   └── Button limpiar                  → E-06
├── Table
│   ├── Head                            checkbox solo si puedeReasignar
│   ├── Empty                           ver mensaje vacío
│   └── Row × N
│       ├── Checkbox                    → E-07, solo si puedeReasignar
│       ├── Columna Caso                "Ver caso →" → E-14
│       ├── Columna Remisión o Medidas  "Ver detalle →" → E-15, "Tareas" → E-16
│       └── Columna Estado              botón de acción, agente o concepto
├── Paginación                          Anterior / Página / Siguiente. Cada clic pide la página
└── Panel Tareas                        v-if hay fila elegida en E-16
    └── <case-tasks :case-id :referral-id :user-id :user-role>

Modal Reasignar                         E-08 abre, E-09 cancela, E-10 confirma
Modal Revisión Equipo Técnico          E-11 abre, E-12 cancela, E-13 confirma
```

La paginación es de 10 filas y la resuelve el backend. `page` menor a 1 se trata como 1. Un `page_size` del cliente no cambia el tamaño. `total` cuenta después de búsqueda, estado, agente y urgencia. `alcance` y las cards siguen siendo el recorte del rol antes de esos filtros. Buscar, filtrar o limpiar vuelve a la página 1 y limpia la selección. El orden de las filas es `created_at` descendente en todas las vistas.

---

## Columnas

La grilla del agente tiene tres columnas: Caso, Medidas, Estado. La del resto: Caso, Remisión, Estado y asignación. Si `puedeReasignar` es true, se suma la columna del checkbox.

### Caso

| Vista agente | Resto de vistas |
|---|---|
| Avatar con la inicial, nombre | Nombre y badge de riesgo en la misma línea |
| `Doc: {documento} · Tel: {celular}`, o `—` si falta | `Doc: {documento} · Tel: {celular}`, o `—` si falta |
| Riesgo y municipio en la misma línea | Municipio debajo |
| "Ver caso →" | "Ver caso →" |

El id del caso no se pinta en la tabla. Sigue en «Ver caso», «Tareas» y el modal de revisión. El celular es el teléfono del form 2 del caso y, si no hay, el del contacto.

El badge de riesgo usa el texto ya resuelto del caso: `victim_case_form2_risk_level` con el mismo mapa que el detalle del caso (`1` Bajo, `2` Moderado, `3` Alto, `4` Extremo; si no hay form 2 y el form 1 marca riesgo de feminicidio, "Alto (feminicidio)"). El seed pinta "Crítico" y "Medio"; al cablear el API se muestran las etiquetas reales. Municipio: `town_name` del municipio de la víctima, el mismo join del listado de Atención Psicosocial.

### Remisión (gestión) o Medidas (agente)

Chips con cada `emergency_measure.type` de la remisión, badge de urgencia ("Riesgo inminente" o "Normal") y "Ver detalle →".

En gestión, debajo de los chips: "Por: {nombre del remitente}" y la fecha `referred_at`. En agente: "desde {fecha}" y no se muestra el remitente.

### Estado y asignación (gestión) o Estado (agente)

Badge del estado. Si `accionDe` devuelve un botón, se pinta ese botón y no el agente. Si no hay botón y la vista no es agente: avatar y nombre del agente, o el texto "Sin agente asignado". Si hay revisión técnica, debajo se muestra "Concepto técnico ( {fecha} ): {resultado}" y "Por: {profesional}". El texto del concepto no se pinta en la fila.

La columna del agente no muestra agente, "Sin agente asignado" ni concepto.

---

## Botón de acción de la fila

Una fila tiene como máximo un botón. La regla está en `accionDe` y queda partida en cuatro eventos:

| Tipo | Evento | Qué hace |
|---|---|---|
| `asignar` | — | Abre la tarea ToDo `asignar_agente_medidas` |
| `revisar` | E-11 | Abre el modal de revisión técnica |
| `tareas` | E-16 | Abre el panel de tareas de la fila |
| `detalle` | E-15 | Emite `ver-detalle` |

«Decidir vía de atención» es tipo `tareas`. El resto de estas etiquetas son tipo `detalle` (el negocio de cada una queda en la pantalla de detalle):

| Vista | Estado | Etiqueta |
|---|---|---|
| `supervision-convenio` | `riesgo_inminente_por_escalar_cruz_roja` | Escalar a Cruz Roja |
| `cruz-roja` | `riesgo_inminente_por_entregar_medida` | Entregar medida inmediata |
| `supervisor` | `caracterizado` | Revisar caracterización |
| `supervision-convenio` | `por_revisar_trazabilidad` | Revisar trazabilidad |
| `supervision-convenio` | `por_aprobar_cotizaciones` | Aprobar cotizaciones |
| `cruz-roja` | `por_cotizar` | Cargar cotizaciones |
| `agente` | `riesgo_inminente_por_confirmar_seguridad` | Confirmar seguridad |

"Revisar (Equipo Técnico)" aparece en `supervisor` y `equipo-tecnico` cuando el estado es `pendiente_de_revision`. En `equipo-tecnico` abre el modal de la tarea `revision_equipo_tecnico`. En `supervisor` abre la revisión de la bandeja. Lo usan `sm`, `em`, `te` y `sv` (`review_remisiones_medidas`). "Asignar agente" aparece con `puedeReasignar` (`sm` y `sv`, `reassign_remisiones_medidas`) cuando el estado es `por_asignar` y abre la tarea `asignar_agente_medidas`.

---

## Modal Reasignar remisiones

Título "Reasignar remisiones". Texto con la cantidad seleccionada. El cuerpo hace scroll. Por cada remisión seleccionada, en solo lectura: nombre del caso, medidas, motivo y concepto técnico (texto, resultado, profesional y fecha). Sin motivo se lee "Sin motivo". Sin revisión, "Sin concepto técnico." Debajo, un textarea opcional "Recomendación o comentario". El select "Agente de Medidas" es uno solo y se carga con `GET .../agentes`. "Reasignar" queda deshabilitado hasta elegir un agente. El comentario no lo bloquea. Cancelar, o confirmar (E-10).

Abrirlo desde la barra usa la selección que ya había. "Asignar agente" no abre este modal: abre la tarea `asignar_agente_medidas`, que muestra el mismo contexto de una sola remisión.

---

## Modal Revisión Equipo Técnico

Muestra el nombre y el `i_code` del caso. Select de profesional (`GET .../profesionales-revision`), textarea de concepto y dos resultados:

| Valor que viaja | Label |
|---|---|
| `aprobado_para_caracterizacion_me` | Aprobado para caracterización ME |
| `devuelto_para_ajuste` | Devuelto para ajuste |

"Guardar revisión" se habilita con profesional, concepto con texto y un resultado. Al guardar, el estado de la remisión pasa a `por_asignar` o `devuelta_para_justificacion`, en ese mismo orden. `devuelto_para_acompanamiento` ya no se ofrece. Las remisiones que ya quedaron en `devuelta_a_seguimiento` siguen viéndose con esa etiqueta.

---

## Vacío y pie

| Condición | Mensaje |
|---|---|
| Vista agente y el alcance está vacío | No tienes remisiones asignadas. |
| El alcance tiene filas y los filtros no dejan ninguna | No hay remisiones que coincidan con los filtros. |

Pie: `{cantidad visible} de {alcance} remisiones`. `alcance` es el recorte de la vista, no el total filtrado.

---

## Orden

Riesgo inminente primero (`urgency = riesgo_inminente`). Empate: `referred_at` descendente.

---

## Modelo (resumen)

La fila de la tabla es una remisión, no una medida. M-01 crea `salvia.emergency_measure_referral` y agrega `referral_id` a `salvia.emergency_measure`. El `status` de la medida sigue siendo el de hoy (`ACTIVE` al crearla) y no alimenta esta bandeja.

Estados de la remisión, urgencia y el mapa de la revisión están en [M-01](./Flujos/flow-M01-migracion-emergency-measure-referral.md). El catálogo de agentes filtra `role_code = 'am'`. El de profesionales de revisión incluye usuarios activos con `role_code` `em` o `te`.
