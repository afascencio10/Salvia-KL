## 2026-11-04 — Lista de casos: filtros de fecha por rango

Los filtros `fecha_registro` y `fecha_ultimo_seguimiento` dejan de ser un día exacto. Cada uno tiene Desde y Hasta. Con ambos extremos el listado usa `BETWEEN`; con uno solo, `>=` o `<=`. La columna «Último seguimiento ejecutado» no cambia.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/html/salvia/case_component/case_component.html` | Dos inputs por filtro `date` |
| `src/frontend/js/components/casos-component.js` | `activeDates` guarda `{ desde, hasta }` y envía `_desde` / `_hasta` |
| `src/frontend/css/casos-component.css` | Fila `.cc-date-range` |
| `src/salvia/controller/cases_list_controller.go` | Lee los cuatro query params |
| `src/salvia/service/cases_list_service.go` | Los pasa al repositorio |
| `src/internal/repository/cases_list_repository.go` | `appendCalendarRange` en lugar de la igualdad de un día |

## 2026-11-04 — Lista de casos: filtros de un día y último seguimiento ejecutado

Lista de casos suma dos filtros `type: 'date'` (fecha de registro y fecha del último seguimiento ejecutado) y la columna «Último seguimiento ejecutado». Cada filtro compara un día en America/Bogota. El día del seguimiento es `completed_at` del `follow_up_v2` REALIZADO más reciente; la columna muestra ese mismo día. Mis casos y reportes no declaran el tipo y no cambian. Cómo pasar después a un rango desde/hasta está en [flow-E17](./Flujos/flow-E17-cuando-filtra-por-fecha.md), sin implementarlo.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/html/salvia/list-cases/list_cases.html` | Filtros `fecha_registro` y `fecha_ultimo_seguimiento`; columna `last_executed_follow_up` |
| `src/frontend/html/salvia/case_component/case_component.html` | Control `date` y celda de la columna |
| `src/frontend/js/components/casos-component.js` | `activeDates`, `setDateFilter`, query params |
| `src/frontend/css/casos-component.css` | `.cc-date-input` |
| `src/salvia/controller/cases_list_controller.go` | Lee los dos query params |
| `src/salvia/service/cases_list_service.go` | Los pasa al repositorio |
| `src/internal/repository/cases_list_repository.go` | WHERE de un día y subconsulta de la columna |
| `src/internal/models/case_list_item.go` | `lastExecutedFollowUpDateCO` |

## 2026-11-04 — Lista de casos: 200 registros por página

`casos-component` acepta el prop opcional `pageSize` (default `20`). Solo Lista de casos lo pasa en `200`. Mis casos y las pantallas de reportes no lo pasan y siguen paginando de a 20. El backend ya acepta `page_size` sin tope; el default del API sigue siendo 20 cuando el parámetro no llega.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/casos-component.js` | Prop `pageSize` (default 20); deja de estar fijo en el estado interno |
| `src/frontend/html/salvia/list-cases/list_cases.html` | `:page-size="200"` |

## 2026-11-02 — REP-12: la columna «Fecha Reporte» de los reportes deja de salir en «—»

Sin cambios en el componente: la celda `registration_date` ya leía `creationDateCO` (`formatFechaCO`, sin `new Date()`). El cambio es de datos: `ReportListItem` agrega `creationDateCO` (día de creación en hora de Bogotá), el mismo nombre que ya traía `CaseListItem`, así que Listado Reportes y Mis Reportes dejan de mostrar «—». Se actualiza la documentación de la columna.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/internal/models/report_list_item.go · src/internal/repository/victim_contacts_list_repository.go` | El listado de reportes devuelve `creationDateCO` — ver changelog de Listado Reportes |
