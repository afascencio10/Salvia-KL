# Changelog — Lista de casos — diciembre 2026

## 2026-12-06 — Descarga, modal de importación y errores de la fila

«Descargar casos» muestra el aviso de página «Cargando / Estamos procesando tu requerimiento» y el botón pasa a «Descargando casos» mientras el Excel se genera. Queda deshabilitado hasta que termina.

«Importar decisiones» no se cierra al pulsar fuera. Solo se cierra con la X o con Cerrar. Al revisar el archivo, el modal muestra «Revisando archivo…». Al aplicar, «Importando decisiones…». Esas dos acciones quedan deshabilitadas mientras el proceso corre.

El error de una fila muestra el documento de la víctima, no el `i_code`. El número sale de `victim_case_victim_doc_number`. Si el caso no está en la base, se usa la columna Documento del Excel. Si no hay número, o si es el provisional `0000000000`, el paréntesis no aparece. La importación sigue exigiendo `ID caso`, `Estado` y `Correo agente`. Documento no identifica el caso.

Si el caso guardado es Borrador, Iniciado o Terminado, la fila entera se rechaza, también el cambio de agente. El mensaje es «Este caso aún se encuentra en fase de registro, por lo cual no se puede actualizar desde este archivo.»

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/html/salvia/list-cases/list_cases.html` | Texto, spinner y aviso de página en Descargar casos |
| `src/frontend/html/salvia/list-cases/case_decisions_modal.html` | Capa de carga y documento en el error; el clic afuera no cierra |
| `src/frontend/js/components/case-decisions-modal.js` | Textos «Revisando archivo…» e «Importando decisiones…» |
| `src/frontend/css/case-decisions-modal.css` | Capa y spinner sobre el modal |
| `src/salvia/service/case_decisions_excel.go` | Documento del error y mensaje de fase de registro |
| `src/salvia/service/case_decisions_service.go` | Pasa el documento guardado al error, también si la escritura falla |
| `src/internal/repository/case_decisions_repository.go` | La lectura del caso actual incluye el documento |
