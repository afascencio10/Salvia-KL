━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🟢 EVENTO: Cuando filtra por fecha
   Tipo: User Interaction
   Código: E-17
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Disparado por: cambio de un extremo en un DateFilter
               (`filter.type === 'date'`, inputs Desde y Hasta)
               Handler: `setDateFilter(filter.key, 'desde' | 'hasta', value)`

Solo Lista de casos declara estos filtros. Mis casos y las pantallas de
reportes no los incluyen en `availableFilters`, así que el control no se pinta
y el cliente no envía los query params.

> **Definición de negocio:** cada filtro es un rango de días calendario en
> `America/Bogota`. Vaciar un extremo lo quita. Son combinables entre sí y
> con chip, dropdowns, persona asignada, búsqueda y orden.
>
> | Extremos con valor | Cláusula |
> |---|---|
> | desde y hasta | `BETWEEN` |
> | solo desde | `>=` |
> | solo hasta | `<=` |
> | ninguno | no se agrega cláusula |
>
> Si desde es posterior a hasta, la consulta se envía igual y no devuelve filas.

INPUT: {
  filterKey:     'fecha_registro' | 'fecha_ultimo_seguimiento'
  bound:         'desde' | 'hasta'
  filterValue:   'YYYY-MM-DD' del <input type="date">
                 valor vacío "" → quitar ese extremo de activeDates[filterKey]
}


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  MAPEO FILTRO → DÍA
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

| `key` | Desde | Hasta | Día que compara |
|---|---|---|---|
| `fecha_registro` | `filter_fecha_registro_desde` | `filter_fecha_registro_hasta` | `(victim_case_creation_date AT TIME ZONE 'America/Bogota')::date`. Es el mismo día de la columna `registration_date` (`creationDateCO`). |
| `fecha_ultimo_seguimiento` | `filter_fecha_ultimo_seguimiento_desde` | `filter_fecha_ultimo_seguimiento_hasta` | Día en Colombia de `completed_at` del `follow_up_v2` más reciente con `status = 'REALIZADO'`, `deleted_at IS NULL` y `completed_at` no nulo. Es el mismo valor de la columna `last_executed_follow_up` (`lastExecutedFollowUpDateCO`). No usa `scheduled_date`. |


━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FRONTEND — casos-component.js
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━


PASO 1 — Verificar si el extremo ya está activo

  SI bound no es 'desde' ni 'hasta':
    → No hacer nada
    → TERMINAR ejecución

  SI value no está vacío Y no coincide con YYYY-MM-DD:
    → No hacer nada
    → TERMINAR ejecución

  SI activeDates[filterKey][bound] === filterValue:
    → No hacer nada
    → TERMINAR ejecución

  → activeDates[filterKey][bound] = filterValue
  → SI desde y hasta quedan vacíos → delete activeDates[filterKey]
  → CONTINÚA PASO 2


PASO 2 — Resetear búsqueda y paginación

  searchText   = ""
  currentPage  = 1
  loading      = true
  loadError    = null
  cases        = []


PASO 3 — Consultar backend

  GET /api/v1/cases/list
    ?filter_fecha_registro_desde=YYYY-MM-DD
    &filter_fecha_registro_hasta=YYYY-MM-DD
    &filter_fecha_ultimo_seguimiento_desde=YYYY-MM-DD
    &filter_fecha_ultimo_seguimiento_hasta=YYYY-MM-DD
    // solo se envían los extremos con un día válido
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
se ignora: no entra en la cláusula y no se bindea.

PASO 5 — Fecha de registro

  expr = (vc.victim_case_creation_date AT TIME ZONE 'America/Bogota')::date

  CASO ambos extremos válidos → expr BETWEEN ?::date AND ?::date
  CASO solo desde            → expr >= ?::date
  CASO solo hasta            → expr <= ?::date

PASO 6 — Fecha del último seguimiento ejecutado

  La columna sigue siendo esta subconsulta (no cambia con el rango):

    SELECT TO_CHAR(fu.completed_at AT TIME ZONE 'America/Bogota', 'YYYY-MM-DD')
    FROM salvia.follow_up_v2 fu
    WHERE fu.case_id = vc.victim_case_i_code
      AND fu.status = 'REALIZADO'
      AND fu.deleted_at IS NULL
      AND fu.completed_at IS NOT NULL
    ORDER BY fu.completed_at DESC
    LIMIT 1

  El filtro compara `(subconsulta)::date` con el mismo BETWEEN / >= / <= de PASO 5.

  Sin seguimiento REALIZADO, o con `completed_at` nulo:
    → la subconsulta es NULL
    → la celda muestra "—"
    → el caso no entra en el filtro
