# Changelog — case-task-modal — noviembre 2026

## 2026-11-12 — Revisión Equipo Técnico: sin «Devuelto para acompañamiento»

El modal de `revision_equipo_tecnico` deja dos resultados: «Aprobado para caracterización ME» y «Devuelto para ajuste». Guardar revisión ya no acepta `devuelto_para_acompanamiento`. Devolver deja la remisión en `devuelta_para_justificacion` y el timeline dice que se devolvió para ajuste.

Las remisiones que ya estaban en `devuelta_a_seguimiento` no cambian. El modal de ajuste sigue diciendo «para acompañamiento» cuando el último concepto del equipo tiene ese resultado.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/case-task-modal.js` | Se quita el botón y deja de ser un resultado válido |
| `src/salvia/service/case_task_service.go` | La tarea solo devuelve para ajuste |
| `DocsMD/Componentes/case-task-modal/Flujos/flow-E09-cuando-confirma-formulario.md` | Dos resultados |
