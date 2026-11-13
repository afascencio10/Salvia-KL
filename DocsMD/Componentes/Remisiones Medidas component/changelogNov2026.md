# Changelog — remisiones-medidas-component — noviembre 2026

## 2026-11-13 — Concepto técnico antes de asignar

El supervisor ve, antes de elegir al agente, el nombre del caso, las medidas, el motivo y el concepto técnico. Puede dejar una recomendación opcional. Eso vale para la tarea «Asignar agente» y para el modal de la barra. El comentario queda en `assignment_comment` y, en solo lectura, en el detalle de la remisión.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/case-task-modal.js` | Contexto y comentario en `asignar_agente_medidas` |
| `src/frontend/html/salvia/remisiones-medidas/remisiones_medidas_component.html` | El modal de la barra muestra una ficha por remisión |
| `src/frontend/js/components/remisiones-medidas-component.js` | Envía `comments` al reasignar |
| `src/frontend/html/salvia/remision-medida/remision_medida_detalle.html` | Muestra la recomendación si existe |
| `src/salvia/service/case_task_service.go` | Guarda el comentario al completar la tarea |
| `src/internal/repository/emergency_measure_referral_repository.go` | `reason` en el listado y `assignment_comment` al reasignar |
| `src/internal/models/emergency_measure_referral.go` | Columna `assignment_comment` |

## 2026-11-12 — Revisión Equipo Técnico: sin «Devuelto para acompañamiento»

El modal de la bandeja del supervisor deja dos resultados: «Aprobado para caracterización ME» y «Devuelto para ajuste». `POST .../revision` rechaza `devuelto_para_acompanamiento`. La etiqueta y el estado `devuelta_a_seguimiento` siguen para las remisiones que ya se guardaron con ese resultado.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/remisiones-medidas-component.js` | Se quita el botón del modal |
| `src/internal/models/emergency_measure_referral.go` | E-13 ya no mapea ese resultado a un estado |
| `DocsMD/Componentes/Remisiones Medidas component/remisiones-medidas-component-interface.md` | Dos resultados |
| `DocsMD/Componentes/Remisiones Medidas component/Flujos/flow-E11-cuando-abre-revision.md` | Dos botones |
| `DocsMD/Componentes/Remisiones Medidas component/Flujos/flow-E13-cuando-confirma-revision.md` | El tercer resultado se rechaza |
