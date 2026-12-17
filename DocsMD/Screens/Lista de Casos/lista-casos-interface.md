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
| `src/frontend/js/components/case-decisions-modal.js` | Revisión, aplicación y mensajes del modal |
| `src/frontend/css/case-decisions-modal.css` | Capa de carga sobre el modal |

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

## Asignación (solo supervisor)

Después de Fecha último seguimiento, el rol `sv` ve dos desplegables. Mis casos y los demás roles no los ven.

Persona asignada busca también agentes inactivos de los mismos equipos. El nombre lleva la etiqueta **Inactivo**. Los activos no llevan marca y aparecen primero.

**Casos sin asignar**, opción Sin agente, envía `filter_sin_asignar=si`. Entra el caso si `agent_id` es nulo o está vacío.

**Agente inactivo**, opción Inactivo, envía `filter_agente_inactivo=si`. Entra el caso si `agent_id` es un usuario con rol `ro` y `general_user_status` distinto de `e`. Un caso asignado a otro rol no entra.

Si los dos están en Sí, el listado une las condiciones con OR. Cada uno por separado acota solo su grupo. El reporte de agentes sigue sumando los dos grupos en una sola fila. `GET /api/v1/cases/list` descarta ambos parámetros si la sesión no es `sv`. La descarga de decisiones los conserva, porque esa ruta ya exige `sv`.

## Decisiones de casos (solo supervisor)

«Descargar casos» exporta todas las filas que coinciden con los filtros de la tabla, no solo la página visible. El tope es 5.000. Si hay más, el servidor pide acotar. Mientras corre, el botón pasa a «Descargando casos», el ícono gira y queda deshabilitado. Encima de la página aparece el aviso «Cargando / Estamos procesando tu requerimiento». Al terminar, el botón vuelve a su texto. Si falla, el mensaje queda debajo del encabezado.

El Excel tiene la hoja `Casos` y la hoja `Agentes`. En `Casos` se pueden editar `Estado` y `Correo agente`. El resto es contexto y la importación no lo escribe: `ID caso`, víctima, documento, fecha de registro, nivel de riesgo, seguimientos realizados, último seguimiento ejecutado, hechos del caso, nombre del agente, barreras activas, medidas de emergencia y equipo del agente. El nivel de riesgo es el del formulario (Bajo, Moderado, Alto, Extremo); si el caso no tiene nivel, la celda queda vacía. Los seguimientos realizados cuentan los `follow_up_v2` en estado REALIZADO. Los hechos salen de `victim_case_form2_facts_description` y, si está vacío, de `victim_case_form1_facts_description`.

Barreras activas lista los sectores distintos de `barrier_v2` en estado `OPEN`, del más antiguo al más reciente: Salud, Justicia, Protección, Otras instituciones, Barrera Transversal. Un sector que no está en esa lista se escribe como está guardado. Si hay barreras abiertas y ninguna tiene sector, la celda dice Abierta. Si no hay ninguna, queda vacía. Medidas de emergencia lista los tipos distintos de `emergency_measure` en estado `ACTIVE` (Alojamiento, Transporte, Alimentación y el resto del catálogo), también del más antiguo al más reciente. Entregadas y cerradas no entran. Sin medidas activas, la celda queda vacía. Equipo del agente es `general_user_team` de la persona asignada: Riesgo bajo se ve como Equipo de seguimiento general y Riesgo alto como Equipo de seguimiento de riesgo. Hombres y cualquier otro valor se escriben como están guardados. Sin agente o sin equipo, queda vacía. No es el equipo del caso.

La importación no depende del orden. Alcanza con que existan, en cualquier posición, `ID caso`, `Estado` y `Correo agente` (también se acepta el encabezado `Correo`). El caso se busca por `ID caso`. La columna Documento no lo identifica: solo aporta el número del error cuando ese caso no está en la base. Un archivo anterior, con `ID agente`, ya no se importa: hay que volver a descargarlo.

`Agentes` lista cada correo registrado de los operadores activos (`ro`), con nombre y equipo, para copiar el que corresponda. El correo es el de `security.email`, no el usuario de acceso. Si el agente tiene varios, la hoja `Casos` muestra el más antiguo.

«Importar decisiones» no se cierra al pulsar fuera. Solo se cierra con la X o con Cerrar. Al revisar el archivo, una capa sobre el modal dice «Revisando archivo…». Al confirmar, dice «Importando decisiones…». Mientras esa capa está visible, la X y Cerrar quedan deshabilitados. Después muestra la vista previa o el resultado, y escribe solo las filas válidas.

Cada error de fila se lee como `Fila 2 (documento 1098765432): mensaje`. El número es `victim_case_victim_doc_number`. Si el caso no está en la base, se usa la columna Documento del Excel. Si no hay número, o si es el provisional `0000000000`, el paréntesis no aparece.

Las filas válidas se escriben así:

- El agente se identifica por el correo, sin distinguir mayúsculas. Tiene que coincidir con un solo agente activo. Si falta, no existe o lo comparten dos agentes activos, la fila se rechaza. Para quitar el agente hay que escribir `sin asignar`: `victim_case.agent_id` queda vacío y el caso deja de verse en Mis casos de quien lo tenía. Los seguimientos que no están realizados ni cerrados también quedan sin agente; el equipo del caso no cambia. Si el caso ya no tenía agente, `sin asignar` no es un cambio. Una celda vacía no quita la asignación. Escribir otro correo del mismo agente no lo reasigna. La reasignación usa el mismo `i_code` de la reasignación masiva: equipo y seguimientos abiertos.
- El estado solo actualiza `victim_case_status` y deja timeline. No llama al cierre formal y no toca el calendario de seguimientos. Pasar a Cerrado deja los seguimientos pendientes abiertos.
- La columna Estado escribe Borrador cuando el caso guardado es `bo`, Iniciado cuando es `in`, y Activo cuando es `te`, `ra` o está vacío. Esos códigos no se reescriben. La lista para editar la columna solo ofrece Activo y Cerrado. Si el caso guardado es `bo`, `in` o `te`, la fila entera se rechaza, también el cambio de agente. Con un solo caso, el modal muestra la fila y «Este caso aún se encuentra en fase de registro, por lo cual no se puede actualizar desde este archivo.» Con dos o más, esos rechazos se agrupan en «N casos aún se encuentran en fase de registro, por lo cual no se pueden actualizar desde este archivo.» El conteo de filas con error sigue sumando cada una. Los demás errores se listan de a uno, hasta 30, y «Y N errores más» no incluye los de registro ya agrupados. Tampoco se aceptan como destino. El filtro Activo de la descarga incluye `te` junto con `ra` y el estado vacío, y deja fuera Borrador e Iniciado.

`GET /api/v1/cases/decisions/export`, `POST /api/v1/cases/decisions/preview` y `POST /api/v1/cases/decisions/apply` exigen rol `sv`.
