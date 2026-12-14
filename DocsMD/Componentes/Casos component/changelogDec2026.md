# Changelog — Lista de casos — diciembre 2026

## 2026-12-14 — Nivel de riesgo sin calcular

En la columna Nivel de riesgo, un caso sin nivel (el slug `desconocido`, típico de Borrador e Iniciado) muestra «Sin calcular» en lugar de «Desconocido». El valor guardado no cambia y el filtro sigue sin ofrecer esa opción.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/casos-component.js` | Etiqueta del badge de riesgo ausente |
| `src/frontend/js/components/reasignar-casos-modal.js` | La misma etiqueta en la lista del modal |
| `src/frontend/css/casos-component.css` | El badge no capitaliza «Sin calcular» |

## 2026-12-14 — Errores de registro agrupados en Importar decisiones

Si el archivo trae dos o más casos en fase de registro, el modal deja de listar cada fila con el mismo texto. Muestra «N casos aún se encuentran en fase de registro, por lo cual no se pueden actualizar desde este archivo.» Un solo caso sigue viéndose con su fila y su documento. «Con error» y «Filas no escritas» siguen contando cada fila. Los demás errores se listan de a uno, hasta 30. «Y N errores más» no cuenta los de registro ya agrupados.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/case-decisions-modal.js` | Separa los errores de fase de registro cuando hay dos o más |
| `src/frontend/html/salvia/list-cases/case_decisions_modal.html` | Frase agrupada encima de la lista de errores |

## 2026-12-14 — Borrador e Iniciado se ven aparte de Activo

En la tabla de Lista de casos y de Mis casos, `bo` muestra Borrador e `in` muestra Iniciado, cada uno con su badge. `te` sigue como Activo, con el badge de `ra`. El código guardado no cambia.

El filtro Estado del caso ofrece Borrador, Iniciado, Activo y Cerrado. Activo trae `ra`, el estado vacío y `te`. Borrador e Iniciado son igualdad exacta. Con novedad, Vencido, Por aprobar, Recontacto, Completado e Inválido salen del desplegable. Si una fila vieja trae uno de esos códigos, la columna conserva la etiqueta.

En el Excel de Descargar casos, la columna Estado usa las mismas etiquetas. La lista para editarla queda en Activo y Cerrado. Un caso guardado en `bo`, `in` o `te` sigue sin poder modificarse desde el archivo, y esos tres códigos siguen sin poder asignarse como destino. Un caso `te` se descarga como Activo y, al reimportarlo, se rechaza porque el código guardado sigue siendo `te`.

### Archivos modificados

| Archivo | Cambio |
|---|---|
| `src/frontend/js/components/casos-component.js` | Etiquetas y badge de `bo`, `in` y `te` |
| `src/frontend/html/salvia/list-cases/list_cases.html` | Opciones del filtro Estado del caso |
| `src/frontend/html/salvia/my_cases/get_my_cases.html` | Mismas opciones en Mis casos |
| `src/internal/repository/cases_list_repository.go` | Activo agrupado incluye `te` y excluye `bo` e `in` |
| `src/salvia/service/case_decisions_excel.go` | Etiquetas de exportación y lista editable Activo y Cerrado |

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
