# Lista de casos — Interfaz

**Ruta:** `GET /salvia/lista-casos`  
**Template:** `src/frontend/html/salvia/list-cases/list_cases.html`  
**Facade:** `ListCasesGET` en `src/salvia/facades/VictimCaseFacade.go`

## Archivos relevantes

| Archivo | Rol |
|---|---|
| `src/frontend/html/salvia/list-cases/list_cases.html` | Pantalla padre |
| `src/frontend/js/components/casos-component.js` | Tabla y filtros |
| `src/frontend/html/salvia/list-cases/reasignar_casos_modal.html` | Modal reasignación (`sv`) |
| `src/frontend/html/salvia/list-cases/consolidated_report_modal.html` | Reporte consolidado (`sv`/`ad`) |
| `src/frontend/html/salvia/list-cases/case_decisions_modal.html` | Importar decisiones (`sv`) |

## Árbol de interfaz

```
list_cases  (.salvia-main > .container)
│
├── WelcomeSection  (.welcome-section)
│   ├── TitleWrap
│   │   ├── h2  "Lista de casos"
│   │   └── [v-if isEnDepartmentScope]
│   │       Subtitle  (.text-muted)  "Casos del departamento asignado al usuario"
│   └── Actions
│       ├── [v-if canGestionarDecisiones]  Btn  "Descargar casos"
│       ├── [v-if canGestionarDecisiones]  Btn  "Importar decisiones"
│       ├── [v-if canDescargarReporte]  Btn  "Descargar reporte consolidado"
│       └── Link  /salvia/casos/nuevo  Btn  "Crear Nuevo caso"
│
├── [v-if enMissingDepartment]
│   Alert  (.alert.alert-danger)
│   └── "Tu usuario no tiene un departamento asignado..."
│
└── [v-else]
    ├── casos-component  (:page-size="200")
    ├── [v-if canReasignarCasos]  reasignar-casos-modal
    ├── [v-if canDescargarReporte]  consolidated-report-modal
    └── [v-if canGestionarDecisiones]  case-decisions-modal
```

`enMissingDepartment` = `currentRole === 'en'` y `assignedDepartmentId` vacío.  
`isEnDepartmentScope` = `currentRole === 'en'` y hay `assignedDepartmentId`.  
`canReasignarCasos` = rol `sv`.  
`canDescargarReporte` = rol `sv` o `ad`.  
`canGestionarDecisiones` = rol `sv`.

## Decisiones de casos (solo supervisor)

«Descargar casos» exporta todas las filas que coinciden con los filtros de la tabla, no solo la página visible. El tope es 5.000. Si hay más, el servidor pide acotar.

El Excel tiene la hoja `Casos` y la hoja `Agentes`. En `Casos` se pueden editar `Estado` e `ID agente`. El resto (`ID caso`, víctima, documento, fecha de registro, último seguimiento ejecutado, nombre del agente) es contexto: la importación no lo lee. `Agentes` lista operadores activos (`ro`) para copiar el ID.

«Importar decisiones» muestra una vista previa y, al confirmar, escribe solo las filas válidas:

- El agente se reasigna igual que la reasignación masiva: agente activo, equipo y seguimientos abiertos. No se deja un caso sin agente.
- El estado solo actualiza `victim_case_status` y deja timeline. No llama al cierre formal y no toca el calendario de seguimientos. Pasar a Cerrado deja los seguimientos pendientes abiertos.
- Borrador, Iniciado y Terminado no se aceptan ni como estado actual ni como destino.

`GET /api/v1/cases/decisions/export`, `POST /api/v1/cases/decisions/preview` y `POST /api/v1/cases/decisions/apply` exigen rol `sv`.
