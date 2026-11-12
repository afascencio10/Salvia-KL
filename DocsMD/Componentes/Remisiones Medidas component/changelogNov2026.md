# Changelog — remisiones-medidas-component — noviembre 2026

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
