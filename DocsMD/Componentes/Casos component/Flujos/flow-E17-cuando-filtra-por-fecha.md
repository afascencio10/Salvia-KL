━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🟢 EVENTO: Cuando filtra por fecha
   Tipo: User Interaction
   Código: E-17
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Disparado por: cambio de valor en un DateFilter
               (`filter.type === 'date'`)
               Handler: `setDateFilter(filter.key, value)`

Solo Lista de casos declara estos filtros. Mis casos y las pantallas de
reportes no los incluyen en `availableFilters`, así que el control no se pinta
y el cliente no envía los query params.

> **Definición de negocio:** cada filtro compara **un día calendario** en
> `America/Bogota`. Valor vacío `""` quita ese filtro. Son combinables entre
> sí y con chip, dropdowns, persona asignada, búsqueda y orden.

INPUT: {
  filterKey:     'fecha_registro' | 'fecha_ultimo_seguimiento'
  filterValue:   'YYYY-MM-DD' del <input type="date">
                 valor vacío "" → quitar filtro de activeDates[filterKey]
}


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  MAPEO FILTRO → DÍA
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

| `key` | Query param | Día que compara |
|---|---|---|
| `fecha_registro` | `filter_fecha_registro` | `(victim_case_creation_date AT TIME ZONE 'America/Bogota')::date`. Es el mismo día de la columna `registration_date` (`creationDateCO`). |
| `fecha_ultimo_seguimiento` | `filter_fecha_ultimo_seguimiento` | Día en Colombia de `completed_at` del `follow_up_v2` más reciente con `status = 'REALIZADO'`, `deleted_at IS NULL` y `completed_at` no nulo. Es el mismo valor de la columna `last_executed_follow_up` (`lastExecutedFollowUpDateCO`). No usa `scheduled_date`. |


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FRONTEND — casos-component.js
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━


PASO 1 — Verificar si el filtro ya está activo

  SI value no está vacío Y no coincide con YYYY-MM-DD:
    → No hacer nada
    → TERMINAR ejecución

  SI activeDates[filterKey] === filterValue:
    → No hacer nada
    → TERMINAR ejecución

  SI filterValue === "":
    → delete activeDates[filterKey]
    → CONTINÚA PASO 2

  SI NO:
    → activeDates[filterKey] = filterValue
    → CONTINÚA PASO 2


PASO 2 — Resetear búsqueda y paginación

  searchText   = ""
  currentPage  = 1
  loading      = true
  loadError    = null
  cases        = []


PASO 3 — Consultar backend

  GET /api/v1/cases/list
    ?filter_fecha_registro=YYYY-MM-DD            // si ese date está activo
    &filter_fecha_ultimo_seguimiento=YYYY-MM-DD  // si ese date está activo
    &filter_key=persona_asignada                 // si prop agentId (Mis casos)
    &filter_value={agentId}
    &chip_filter=casos_nuevos                    // si chip activo (E-09)
    &filter_riesgo=...                           // otros dropdowns activos
    &filter_estado_caso=...
    &filter_barreras_activas=...
    &search=...
    &sort={sortBy}
    &order={sortOrder}
    &page=1
    &page_size={pageSize}

  SI respuesta no ok:
    → loadError = data.error || 'Error al aplicar el filtro'
    → TERMINAR ejecución

  SI respuesta ok:
    → cases, totalCases, loading = false
    → CONTINÚA PASO 4


PASO 4 — Actualizar vista

  filteredCases = cases
  → Columna `last_executed_follow_up` (si el padre la declara):
       formatFechaCO(case.lastExecutedFollowUpDateCO) → DD/MM/YYYY
       sin fecha → "—"
  → EmptyState si no hay resultados

  → FIN EJECUCIÓN ✓


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  BACKEND — GET /api/v1/cases/list
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Un valor que no sea un día `YYYY-MM-DD` real (p. ej. `04/11/2026` o `2026-02-31`)
se ignora: no se agrega la cláusula y no se bindea el argumento.

PASO 5 — Fecha de registro

  CASO filter_fecha_registro válido:

    (vc.victim_case_creation_date AT TIME ZONE 'America/Bogota')::date = ?::date

PASO 6 — Fecha del último seguimiento ejecutado

  La columna y el filtro usan la misma subconsulta:

    SELECT TO_CHAR(fu.completed_at AT TIME ZONE 'America/Bogota', 'YYYY-MM-DD')
    FROM salvia.follow_up_v2 fu
    WHERE fu.case_id = vc.victim_case_i_code
      AND fu.status = 'REALIZADO'
      AND fu.deleted_at IS NULL
      AND fu.completed_at IS NOT NULL
    ORDER BY fu.completed_at DESC
    LIMIT 1

  CASO filter_fecha_ultimo_seguimiento válido:

    (subconsulta) = ?

  Sin seguimiento REALIZADO, o con `completed_at` nulo:
    → la subconsulta es NULL
    → la celda muestra "—"
    → el caso no entra en el filtro


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  EXTENSIÓN FUTURA — rango desde / hasta
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Hoy cada filtro es un solo `<input type="date">` y una igualdad de día.
Si más adelante se pide un rango, no cambia la columna ni la subconsulta.
Cada filtro pasaría de un param a dos:

| Filtro | Desde | Hasta |
|---|---|---|
| Fecha de registro | `filter_fecha_registro_desde` | `filter_fecha_registro_hasta` |
| Fecha último seguimiento | `filter_fecha_ultimo_seguimiento_desde` | `filter_fecha_ultimo_seguimiento_hasta` |

La UI sería dos inputs por filtro. Un valor vacío quita ese extremo.

| Extremos con valor | Cláusula sobre el mismo día que ya compara E-17 |
|---|---|
| desde y hasta | `BETWEEN ?::date AND ?::date` |
| solo desde | `>= ?::date` |
| solo hasta | `<= ?::date` |
| ninguno | no se agrega cláusula |

El día del último seguimiento seguiría siendo el resultado de la subconsulta
de PASO 6 (texto `YYYY-MM-DD`), comparado con `>=`, `<=` o `BETWEEN` en vez de `=`.
Un día inválido se seguiría ignorando.
