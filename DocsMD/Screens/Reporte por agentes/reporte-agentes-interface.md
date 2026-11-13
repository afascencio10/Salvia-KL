# Reporte por agentes — Interfaz

Pantalla del supervisor para ver cuántos casos tiene cada agente de seguimiento y partir ese total por una variable discreta. Archivo: `src/frontend/html/salvia/reporte-agentes/reporte_agentes.html`.

El conteo usa `victim_case.agent_id`, el mismo campo que Lista de casos usa en «Persona asignada». Los filtros se traducen con `buildCasesListWhere` de [cases_list_repository.go](../../../src/internal/repository/cases_list_repository.go), así que un caso entra o sale igual que en Lista de casos.

## Filas

Un usuario entra en la matriz si tiene rol `ro` y `general_user_status = 'e'` (el mismo criterio de agente activo de la reasignación). Si no tiene casos dentro del filtro, la fila sigue y las celdas quedan en 0.

Los agentes van agrupados por su equipo (`general_user_team`). Cada grupo es una fila de encabezado con el nombre del equipo y la suma de sus agentes, y debajo van las filas de esos agentes. El orden de los grupos es Equipo de seguimiento general (`Riesgo bajo`), Equipo de seguimiento de riesgo (`Riesgo alto`), Hombres, luego cualquier otro equipo por nombre, y al final Sin equipo. Dentro del grupo, los agentes van por nombre. Un grupo solo aparece si tiene al menos un agente activo. Un agente sin equipo entra en Sin equipo.

## Casos sin asignar

La fila **Casos sin asignar** va después de los grupos y antes del total general. Entra un caso del filtro cuando:

- `agent_id` es nulo o está vacío, o
- `agent_id` es un usuario con rol `ro` y `general_user_status` distinto de `e`.

Un caso asignado a otro rol no entra en las filas de agentes ni en esta fila. La fila usa los mismos cubos de la variable. Si aparece un valor que los agentes no tienen, ese valor suma una columna. El total general y los totales de columna la incluyen cuando está visible.

## Columnas

Un selector, una variable a la vez. Valor inicial: `estado_caso`. El catálogo se muestra completo, también las columnas en cero.

| `dimension` | Columnas | Cubo |
|---|---|---|
| `estado_caso` | Activo (`ra`), Con novedad (`is`), Cerrado (`cd`), Vencido (`ex`), Por aprobar (`r`), Recontacto (`fc`), Borrador (`bo`), Iniciado (`in`), Terminado (`te`), Completado (`c`), Inválido (`iv`) | `victim_case_status`. Vacío o en blanco cuenta como `ra`. Un código fuera de esta lista suma una columna con ese código. |
| `riesgo` | Bajo, Moderado, Alto, Extremo, Sin dato (`desconocido`) | `victim_case_form2_risk_level`: 1, 2, 3, 4 y el resto. |
| `seguimientos` | `0` … `10` y `11+` («11 o más») | Cantidad de `follow_up_v2` con `status = 'REALIZADO'` y `deleted_at` nulo. Si hay rango de seguimientos ejecutados, solo entran los `REALIZADO` cuyo día de `completed_at` cae ahí. |
| `intentos_3x3` | `0` … `9` y, al final, Sin seguimiento abierto (`sin`). Un `attempts` mayor a 9 suma una columna con ese número, antes de Sin seguimiento abierto. | `attempts` del seguimiento abierto: el `PENDIENTE` o `REPROGRAMADO` más antiguo, sin borrar. Sin ese seguimiento, el cubo es `sin`. |
| `equipo` | Equipo de seguimiento general (`Riesgo bajo`), Equipo de seguimiento de riesgo (`Riesgo alto`), Hombres, luego cualquier otro `victim_case_team`, y Sin equipo (`sin_equipo`) | `victim_case_team`. «Riesgo bajo» y «Riesgo alto» agrupan las variantes de mayúsculas. El vacío es Sin equipo. |

## Filtros

La variable de columnas y los filtros van en tarjetas distintas. El botón **Aplicar** queda fuera de las dos y los envía juntos. La carga inicial no envía filtros.

| Control | Query param | Criterio (igual que Lista de casos) |
|---|---|---|
| Fecha de registro, desde / hasta | `filter_fecha_registro_desde`, `filter_fecha_registro_hasta` | Día de `victim_case_creation_date` en `America/Bogota`. |
| Fecha último seguimiento, desde / hasta | `filter_fecha_ultimo_seguimiento_desde`, `filter_fecha_ultimo_seguimiento_hasta` | Día en Colombia de `completed_at` del `REALIZADO` más reciente. |
| Equipo | `filter_equipo` | `victim_case_team` igual al valor (`Riesgo bajo`, `Riesgo alto`, `Hombres`). |
| Estado del caso | `filter_estado_caso` | Código de estado. Activo incluye el estado vacío. |
| Nivel de riesgo | `filter_riesgo` | `bajo`, `moderado`, `alto`, `extremo`. |
| Intentos 3x3 | `filter_intentos_3x3` | Vacío: todos. `lt3`: seguimiento abierto con `attempts` 0, 1 o 2. `3a8`: de 3 a 8. `gte9`: 9 o más. `sin`: no hay `PENDIENTE` ni `REPROGRAMADO`. Acota agentes y sin asignar. |
| Casos sin asignar | `filter_sin_asignar` | Vacío: grupos y la fila de sin asignar. `si`: solo esa fila. `no`: solo los grupos. |
| Fecha de seguimientos ejecutados, desde / hasta | `filter_fecha_seguimiento_ejecutado_desde`, `filter_fecha_seguimiento_ejecutado_hasta` | Solo se envía y se aplica cuando la variable es `seguimientos`. Entra en el conteo de esa columna: el caso sigue en la fila y, si en el rango no hay `REALIZADO`, la celda queda en 0. |

Si la variable de las columnas y un filtro nombran la misma dimensión (columnas = estado y filtro = Activo, o columnas = intentos 3x3 y filtro = Menos de 3), las demás columnas quedan en 0.

Un día que no sea `YYYY-MM-DD` se ignora. Si desde es posterior a hasta en fecha de registro o en fecha de último seguimiento, la consulta no devuelve casos. En la fecha de seguimientos ejecutados, ese rango invertido deja el conteo de la columna en 0 y el agente sigue en la fila.

## Respuesta `GET /api/v1/reporte-agentes`

```json
{
  "columns": [{ "key": "ra", "label": "Activo" }],
  "groups": [{
    "team": "Riesgo bajo",
    "label": "Equipo de seguimiento general",
    "rows": [{
      "agentId": "…",
      "agentName": "…",
      "team": "Riesgo bajo",
      "counts": { "ra": 3 },
      "total": 3
    }],
    "counts": { "ra": 3 },
    "total": 3
  }],
  "unassigned": { "counts": { "ra": 1 }, "total": 1 },
  "columnTotals": { "ra": 4 },
  "grandTotal": 4
}
```

`rows[].total` y `groups[].total` son la suma de su `counts`. `columnTotals` suma cada columna visible. `grandTotal` suma los grupos visibles y, si está, la fila de sin asignar. `counts` trae todas las columnas, con 0 donde no hay casos.

`groups[].team` es el equipo guardado del agente (`general_user_team`). `label` es el texto del encabezado: «Riesgo bajo» → Equipo de seguimiento general, «Riesgo alto» → Equipo de seguimiento de riesgo, vacío → Sin equipo.

`unassigned` falta cuando el filtro es `no`. `groups` llega vacío cuando el filtro es `si`.

## Acceso

`get_reporte_agentes` solo tiene `sv` en `PermissionsByRole`. Lo comprueban la página y el API. Otro rol, o una sesión ausente, recibe 401. El ítem **Reporte por agentes** del menú lateral solo se pinta con `currentRole == "sv"`.
