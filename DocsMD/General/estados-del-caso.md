# Estados del caso

`salvia.victim_case.victim_case_status` guarda un código de uno o dos caracteres. El catálogo está en `src/salvia/config/Enums.go` (`VICTIM_CASE_STATUS`). Este documento dice qué acción escribe cada código. La lista de casos no cambia el valor: solo lo muestra.

| Código | Etiqueta en lista | Qué lo escribe |
|---|---|---|
| `bo` | Borrador | Crear el caso en Registro V2 o Registro V3 |
| `in` | Iniciado | Registro V3, al completar la tríada |
| `te` | Activo | Registro V3, al finalizar el formulario |
| `ra` | Activo | Alta clásica (cualquier rol distinto de enlace territorial), aprobar un caso, activar Registro V2, reabrir un cerrado, o el Excel |
| *(vacío)* | Activo | No es una transición. La lista y el detalle lo leen como Activo y no lo reescriben |
| `r` | Por aprobar | Alta clásica hecha por el enlace territorial (`et`), o el Excel |
| `c` | Completado | Aprobar el último momento pendiente del caso, o el Excel |
| `cd` | Cerrado | Cierre desde seguimiento, o el Excel |
| `is` | Con novedad | Solo el Excel de decisiones |
| `ex` | Vencido | Solo el Excel de decisiones |
| `fc` | Recontacto | Solo el Excel de decisiones. En el catálogo el texto es «primer contacto» |
| `iv` | Inválido | Solo el Excel de decisiones |

`bo`, `in` y `te` siguen guardados así porque Registro V3 y el borrador en JSON dependen de ellos. En Lista de casos y Mis casos, `bo` se ve como Borrador e `in` como Iniciado. `te` se ve como Activo, igual que `ra` y el estado vacío. La columna Estado del Excel usa las mismas etiquetas. La lista para editar esa columna solo ofrece Activo y Cerrado.

## Diagrama

```mermaid
stateDiagram-v2
    [*] --> bo: Registro V2 o V3 crea el caso
    [*] --> r: Alta clasica del enlace territorial
    [*] --> ra: Alta clasica de otro rol

    bo --> in: V3 completa la triada
    bo --> ra: V2 completa el formulario
    in --> te: V3 finaliza el formulario
    r --> ra: Aprobar el caso
    ra --> c: Ultimo momento aprobado

    bo --> cd: Cierre de seguimiento
    in --> cd: Cierre de seguimiento
    te --> cd: Cierre de seguimiento
    ra --> cd: Cierre de seguimiento
    c --> cd: Cierre de seguimiento
    cd --> ra: Supervisor reabre el caso
```

El Excel de decisiones no está en las flechas. Si el caso guardado no es `bo`, `in` ni `te`, la importación puede dejar `ra`, `is`, `cd`, `ex`, `r`, `fc`, `c` o `iv`. No ejecuta el cierre formal ni mueve seguimientos. Si el caso sí es `bo`, `in` o `te`, la fila entera se rechaza y el código no cambia. Con un solo caso, el modal dice la fila y «Este caso aún se encuentra en fase de registro, por lo cual no se puede actualizar desde este archivo.» Con dos o más, esa lista se sustituye por «N casos aún se encuentran en fase de registro, por lo cual no se pueden actualizar desde este archivo.»

## Dónde se escribe cada paso

**Registro V3.** `CreateDraft` inserta el caso en `bo`. También cuando el caso nace desde un reporte. Al guardar Contacto e identificación, Datos personales, Contacto de apoyo, Hechos de violencia o Características del agresor, si la tríada ya está completa y el caso sigue en `bo`, pasa a `in`. Finalizar el formulario pasa de `in` a `te`. No vuelve atrás: un caso ya terminado o cerrado no regresa a `in` por un guardado parcial. El cierre posterior es de Seguimiento.

**Registro V2.** El formulario dinámico crea el caso en `bo`. Al terminar el formulario, `Activate` lo deja en `ra` sin mirar el estado anterior.

**Alta clásica.** Al insertar el caso, el rol `et` lo deja en `r`. Cualquier otro rol lo deja en `ra`. Aprobar el caso (`approve_case`) lo pasa a `ra`.

**Momentos.** Cuando se aprueba un momento y ya no queda ninguno sin aprobar, el caso pasa a `c`.

**Cierre y reapertura.** La conclusión del seguimiento v4 llama a `CerrarCaso` y deja `cd`, desde cualquier estado que no sea ya cerrado. El formulario antiguo de cierre de caso también escribe `cd` directo. Reabrir, desde el detalle y solo con rol `sv`, pasa de `cd` a `ra`. Un caso de Registro V3 que estaba en `te`, se cerró y se reabrió, queda en `ra`, no vuelve a `te`.

**Excel de decisiones.** `case_decisions_service` actualiza `victim_case_status` con el código de la celda Estado. Es el único escritor actual de `is`, `ex`, `fc` e `iv`. No hay un job en este repositorio que pase un caso a Vencido, Con novedad, Recontacto o Inválido.

## Qué no modifica el estado

La tabla de Lista de casos y Mis casos traduce `te` y el valor vacío a la etiqueta Activo. `bo` e `in` se muestran con su nombre. El filtro del caso ofrece Borrador, Iniciado, Activo y Cerrado. Activo agrupa `ra`, el vacío y `te`. Borrador e Iniciado son igualdad exacta. El Reporte por agentes no los agrupa: sigue contando `bo`, `in` y `te` en columnas propias.

El detalle del caso y Registro V3 muestran Borrador, Iniciado y Terminado con su nombre. Ahí el código sí se usa para decidir si las entidades y las barreras siguen en el JSON del borrador.
