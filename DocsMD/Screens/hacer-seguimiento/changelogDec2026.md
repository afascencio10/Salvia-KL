# Changelog — hacer seguimiento — diciembre 2026

## 2026-12-01 — Un seguimiento nuevo abre el formulario V.4

En el detalle del caso y en Mis seguimientos, Iniciar abre `/salvia/hacer-seguimiento-v4/:id`. Ya no pregunta si se usa el formulario vigente o el V.4. Un seguimiento que ya tiene envío del formulario vigente sigue en `/salvia/hacer-seguimiento/:id`.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| `src/frontend/js/components/follow-up-contact-modal.js` | Elige la ruta según el `form_id` ya guardado |
| `src/frontend/html/salvia/case_detail/get_case_detail_sv.html` | Iniciar envía `form_id` y el envío |
| `src/frontend/html/salvia/my_follow_ups/get_my_follow_ups.html` | Mis seguimientos conserva esos dos campos |

## 2026-12-01 — Confirmación de riesgo bajo en el V.4

En Valoración del riesgo, después de los factores extremos, el formulario muestra el aviso «El caso califica para reasignación al equipo de Riesgo Bajo. Confirma para continuar.» y pregunta «¿Confirmar reasignación del caso a riesgo bajo?». Aparecen si el caso está en nivel 3 o más, hay 3 o más protectores distintos de Ninguna y ningún factor extremo. Contestar Sí baja el caso a nivel 2 y al equipo Riesgo bajo: los seguimientos pendientes cambian de agente y el caso recibe «Reasignación de Caso». El calendario no se regenera.

Al completar, el servidor vuelve a contar. Un Sí que quedó guardado no baja el caso si después quitaron protectores o marcaron un extremo. «Seguimiento General» en «Equipo al que reasigna el caso» sigue bajando a nivel 2 aunque no se cumplan esas condiciones. Un extremo en nivel 1 o 2 sigue subiendo a nivel 4, y «Seguimiento de Riesgo» en nivel 1 o 2 sigue subiendo a nivel 3.

En una base que ya tiene el formulario, el aviso y la pregunta se agregan al arrancar, después de los extremos. Si la pregunta ya está activa, no se mueve el orden.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Preguntas y cuándo se ven |
| [`QA/acciones-al-completar.md`](QA/acciones-al-completar.md#seguimiento-al-plan-de-acción) | Qué nivel y equipo quedan al completar |
| `src/frontend/js/seguimiento-v4-state.js` | `canReassignLow` según nivel, protectores y extremos |
| `src/salvia/service/form_service_v4.go` | `v4ReasignacionDestino` |
| `src/internal/seed/seguimiento_v4_confirmar_bajo.sql` | Alta en bases que ya tienen el formulario |
| `scripts/gen_seguimiento_v4_seed.js` | Las mismas preguntas en el seed de una instalación nueva |

## 2026-12-01 — El sector Otra lista las alcaldías

En Identificación de entidades del V.4, el sector Otra muestra en Entidad las alcaldías del municipio y las sedes ya escritas de la entidad genérica Otra. La opción Otra queda al final. Elegir una alcaldía asocia esa sede del catálogo. Escribir «Otra ¿cuál?» sigue creando o reutilizando la sede genérica del sector.

### Archivos de referencia

| Archivo | Qué mirar |
|---|---|
| [`formulario-seguimiento-v4.md`](formulario-seguimiento-v4.md) | Desplegable de Entidad |
| `src/frontend/js/seguimiento-v4-state.js` | Catálogos `otra` y `otras_instituciones` cuando el sector es Otra |
