# Reporte por agentes — Interfaz

Pantalla del supervisor para ver cuántos casos tiene cada agente de seguimiento y partir ese total por una variable discreta. Archivo: `src/frontend/html/salvia/reporte-agentes/reporte_agentes.html`.

El conteo usa `victim_case.agent_id`, el mismo campo que Lista de casos usa en «Persona asignada». Los filtros se traducen con `buildCasesListWhere` de [cases_list_repository.go](../../../src/internal/repository/cases_list_repository.go), así que un caso entra o sale igual que en Lista de casos.

## Filas

Un usuario entra en la matriz si tiene rol `ro` y `general_user_status = 'e'` (el mismo criterio de agente activo de la reasignación). El orden es el nombre. Si no tiene casos dentro del filtro, la fila sigue y las celdas quedan en 0.

Los casos del filtro cuyo `agent_id` no es un `ro` activo no ocupan fila. El API los devuelve en `casosSinAgenteActivo` y la pantalla los menciona cuando el número es mayor que cero.

## Columnas

Un selector, una variable a la vez. Valor inicial: `estado_caso`. El catálogo se muestra completo, también las columnas en cero.

| `dimension` | Columnas | Cubo |
|---|---|---|
| `estado_caso` | Activo (`ra`), Con novedad (`is`), Cerrado (`cd`), Vencido (`ex`), Por aprobar (`r`), Recontacto (`fc`), Borrador (`bo`), Iniciado (`in`), Terminado (`te`), Completado (`c`), Inválido (`iv`) | `victim_case_status`. Vacío o en blanco cuenta como `ra`. Un código fuera de esta lista suma una columna con ese código. |
| `riesgo` | Bajo, Moderado, Alto, Extremo, Sin dato (`desconocido`) | `victim_case_form2_risk_level`: 1, 2, 3, 4 y el resto. |
| `seguimientos` | `0` … `10` y `11+` («11 o más») | Cantidad de `follow_up_v2` con `status = 'REALIZADO'` y `deleted_at` nulo. |
| `equipo` | Equipo de seguimiento general (`Riesgo bajo`), Equipo de seguimiento de riesgo (`Riesgo alto`), Hombres, luego cualquier otro `victim_case_team`, y Sin equipo (`sin_equipo`) | `victim_case_team`. «Riesgo bajo» y «Riesgo alto» agrupan las variantes de mayúsculas. El vacío es Sin equipo. |

## Filtros

Se combinan. El botón **Aplicar** los envía junto con la variable. La carga inicial no envía filtros.

| Control | Query param | Criterio (igual que Lista de casos) |
|---|---|---|
| Fecha de registro, desde / hasta | `filter_fecha_registro_desde`, `filter_fecha_registro_hasta` | Día de `victim_case_creation_date` en `America/Bogota`. |
| Fecha último seguimiento, desde / hasta | `filter_fecha_ultimo_seguimiento_desde`, `filter_fecha_ultimo_seguimiento_hasta` | Día en Colombia de `completed_at` del `REALIZADO` más reciente. |
| Equipo | `filter_equipo` | `victim_case_team` igual al valor (`Riesgo bajo`, `Riesgo alto`, `Hombres`). |
| Estado del caso | `filter_estado_caso` | Código de estado. Activo incluye el estado vacío. |
| Nivel de riesgo | `filter_riesgo` | `bajo`, `moderado`, `alto`, `extremo`. |

Si la variable de las columnas y un filtro nombran la misma dimensión (columnas = estado y filtro = Activo), las demás columnas quedan en 0.

Un día que no sea `YYYY-MM-DD` se ignora. Si desde es posterior a hasta, la consulta no devuelve casos.

## Respuesta `GET /api/v1/reporte-agentes`

```json
{
  "columns": [{ "key": "ra", "label": "Activo" }],
  "rows": [{
    "agentId": "…",
    "agentName": "…",
    "team": "Riesgo bajo",
    "counts": { "ra": 3 },
    "total": 3
  }],
  "columnTotals": { "ra": 3 },
  "grandTotal": 3,
  "casosSinAgenteActivo": 0
}
```

`rows[].total` es la suma de `counts`. `columnTotals` suma cada columna. `grandTotal` suma los totales de fila. `counts` trae todas las columnas, con 0 donde no hay casos.

`team` es el equipo guardado del agente (`general_user_team`). La pantalla lo muestra con las mismas etiquetas de Lista de casos: «Riesgo bajo» → Equipo de seguimiento general, «Riesgo alto» → Equipo de seguimiento de riesgo.

## Acceso

`get_reporte_agentes` solo tiene `sv` en `PermissionsByRole`. Lo comprueban la página y el API. Otro rol, o una sesión ausente, recibe 401. El ítem **Reporte por agentes** del menú lateral solo se pinta con `currentRole == "sv"`.
