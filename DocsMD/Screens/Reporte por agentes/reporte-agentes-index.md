# Reporte por agentes (rol `sv`) — Índice

Matriz de carga de los agentes de seguimiento. Cada fila es un agente activo con rol `ro`. Cada columna es un valor de la variable discreta que el supervisor elige. La celda cuenta los casos (`victim_case`) asignados a ese agente en ese valor, después de los filtros.

> **Fuente de datos:** `GET /api/v1/reporte-agentes`  
> **Permiso:** `get_reporte_agentes` (solo `sv`)  
> **Ruta:** `GET /salvia/reporte-agentes`

---

## Navegación

| Documento | Link |
|---|---|
| Interfaz | [reporte-agentes-interface.md](./reporte-agentes-interface.md) |

---

## Roles con acceso

| Rol | Código | Alcance |
|---|---|---|
| Supervisor | `sv` | Todos los agentes de seguimiento activos y sus casos, con los filtros de la pantalla. |
| Cualquier otro | — | El menú no muestra la entrada. La URL y el API responden 401. |

---

## Resumen de eventos

| # | Evento | Tipo |
|---|---|---|
| E01 | Cuando carga la pantalla | Lifecycle. Pide la matriz con variable «Estado del caso» y sin filtros. |
| E02 | Cuando presiona Aplicar | User interaction. Reenvía la variable y los filtros juntos. |

La primera columna (agente) queda fija. Hay total por fila, total por columna y total general. Los agentes activos que el filtro deja en cero siguen en la tabla.
