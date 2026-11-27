## 2026-11-27 — Excel de decisiones: barreras, medidas y equipo del agente

La descarga del supervisor suma tres columnas de solo lectura, antes de Estado y Correo agente. Barreras activas lista los sectores distintos de las barreras `OPEN`. Si hay barreras abiertas sin sector, la celda dice Abierta. Medidas de emergencia lista los tipos distintos de las medidas `ACTIVE`. Equipo del agente es el equipo de la persona asignada, con el mismo nombre que usa la lista. La importación no las escribe.

## 2026-11-20 — Lista de casos: Borrador, Iniciado y Terminado se ven como Activo

En la tabla de Lista de casos y de Mis casos, `bo`, `in` y `te` muestran la etiqueta y el badge de Activo. El filtro ya no ofrece esas tres opciones. Elegir Activo sigue trayendo `ra` y el estado vacío, y ahora también esos tres códigos. El valor guardado no se reescribe: Registro V3 sigue usándolos. El Excel de decisiones escribe Activo en la columna Estado; si el caso guardado es uno de esos tres, la importación rechaza la fila y no lo cambia. El Reporte por agentes conserva las tres columnas.

## 2026-11-11 — Lista de casos: inactivos y dos filtros de asignación

Persona asignada también encuentra agentes inactivos y los marca con la etiqueta Inactivo. Los activos siguen primero. Casos sin asignar y Agente inactivo son dos desplegables: el primero deja los casos sin agente y el segundo los de un agente de seguimiento inactivo. Si los dos están activos, el listado une los grupos.

## 2026-11-10 — Lista de casos: filtro Casos sin asignar

El supervisor ve el desplegable Casos sin asignar. La opción Sin asignar deja los casos sin agente y los asignados a un agente de seguimiento inactivo, el mismo criterio del reporte de agentes. Se combina con los demás filtros y la descarga de decisiones lo respeta. Otros roles no ven el filtro y el listado ignora el parámetro.

## 2026-11-10 — Excel de decisiones: quitar agente con «sin asignar»

Para dejar un caso sin agente, el supervisor escribe `sin asignar` en Correo agente. Una celda vacía ya no quita la asignación: esa fila se rechaza.

## 2026-11-09 — Excel de decisiones: riesgo, hechos y correo del agente

El Excel del supervisor suma nivel de riesgo, seguimientos realizados y hechos del caso como columnas de solo lectura. El agente deja de identificarse por ID y pasa a identificarse por su correo registrado. La importación lee `ID caso`, `Estado` y `Correo agente` por el nombre del encabezado, en cualquier orden. Un archivo descargado con `ID agente` hay que volver a generarlo.

Dejar vacía la celda del correo quita el agente del caso. Así deja de salir en Mis casos de quien lo tenía. Los seguimientos pendientes también quedan sin agente.

## 2026-11-05 — Lista de casos: descargar e importar decisiones

El supervisor (`sv`) puede descargar los casos que coinciden con los filtros actuales y volver a subir el Excel para cambiar el agente asignado o el estado. El componente expone `listQueryParams()` para armar esa descarga con los mismos query params del listado, sin página. Mis casos y los reportes no llaman ese método.

El archivo admite hasta 5.000 filas. El estado se escribe como etiqueta administrativa: no ejecuta el cierre formal ni modifica seguimientos. Borrador, Iniciado y Terminado quedan fuera. Pasar a Cerrado no cierra los seguimientos pendientes. El agente se actualiza con la misma escritura de la reasignación masiva y tiene que ser un usuario activo.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/html/salvia/list-cases/list_cases.html` | Botones Descargar casos e Importar decisiones, solo `sv` |
| `src/frontend/html/salvia/list-cases/case_decisions_modal.html` | Vista previa y confirmación de la importación |
| `src/frontend/js/components/case-decisions-modal.js` | Preview y apply del Excel |
| `src/frontend/js/components/casos-component.js` | `listQueryParams()` con los filtros actuales |
| `src/salvia/controller/case_decisions_controller.go` | Export, preview y apply; solo rol `sv` |
| `src/salvia/service/case_decisions_service.go` | Reasignación por fila y cambio de estado con timeline |
| `src/internal/repository/case_decisions_repository.go` | Lectura con los mismos filtros del listado |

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
