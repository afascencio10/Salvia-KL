# Notificaciones — API de listado paginado

Endpoint usado por la pantalla de Notificaciones para cargar oficios con paginación y filtros en base de datos.

## Endpoint principal

```
GET /api/v1/entity-letters
```

## Roles y alcance

| Rol | Tab | Parámetros clave |
|---|---|---|
| `op` / `ro` | Todos mis oficios | `agentId={userId}` |
| `op` / `ro` | Oficios por gestionar | `agentId={userId}&manageableOnly=true` |
| `op` / `ro` | Por proyectar | `agentId={userId}&state=por_proyectar` |
| `op` / `ro` | Por corregir | `agentId={userId}&state=en_correccion` |
| `an` / `sv` | Todos | `listAll=true` |
| `an` / `sv` | Por Revisar | `listAll=true&state=para_revisar` |
| `an` / `sv` | Por corregir | `listAll=true&state=en_correccion` |
| `an` / `sv` | Por radicar | `listAll=true&state=aprobacion_juridica` |
| `an` / `sv` | Por registrar respuesta | `listAll=true&state=radicado` |

El supervisor (`sv`) usa las mismas colas que el agente de notificaciones y no gestiona. `PUT /api/v1/entity-letters/:id/action` y `PUT /api/v1/entity-letters/:id/state` responden 403 si la sesión es `sv`. En «Por corregir» el agente `an` tampoco ve Gestionar: ese estado lo atienden `op` y `ro`.

## Paginación

| Parámetro | Tipo | Default | Descripción |
|---|---|---|---|
| `page` | int | 0 | Página base-0 |
| `limit` | int | 20 | Registros por página (**requerido** para respuesta paginada) |

## Filtros comunes

| Parámetro | Descripción |
|---|---|
| `state` | Estado exacto del oficio |
| `identidad` | ILIKE sobre documento de la víctima |
| `entidad` | ILIKE sobre sector de barrera |
| `numeroRadicado` | ILIKE sobre número radicado |
| `manageableOnly` | Solo estados gestionables según rol |

## Filtros agente de notificaciones (rol `an` y `sv`)

| Parámetro | Columna BD |
|---|---|
| `notificationUserIdReview` | `notification_user_id_review` |
| `notificationUserIdRadicado` | `notification_user_id_radicado` |
| `notificationUserIdResponse` | `notification_user_id_response` |

## Respuesta paginada

```json
{
  "items": [],
  "total": 42,
  "page": 0,
  "pageSize": 5,
  "pendingCount": 7,
  "countPorRevisar": 3,
  "countPorRadicar": 1,
  "countPorResponder": 4,
  "countPorCorregir": 2,
  "countPorProyectar": 5
}
```

`countPorRevisar`, `countPorRadicar` y `countPorResponder` cuentan oficios no borrados en `para_revisar`, `aprobacion_juridica` y `radicado`. No dependen de la pestaña ni de los filtros de texto. La etiqueta de pantalla de `countPorResponder` es «Por registrar respuesta». `countPorCorregir` cuenta `en_correccion`: el total del sistema si no hay `agentId` (colas de `an` y `sv`) y solo los oficios de ese agente si la consulta lo trae (`op`/`ro`). `countPorProyectar` cuenta `por_proyectar` solo cuando la consulta trae `agentId`; si no, vale 0. `pendingCount` sigue siendo el total gestionable del alcance de la consulta (`op`/`ro` o `an`).

## Catálogo de agentes `an`

```
GET /api/v1/agents/by-role?role=an
```

```json
{
  "agents": [
    { "icode": "USR001", "names": "María", "lastNames": "García", "team": "...", "canRadicar": false }
  ]
}
```

El filtro «Radicado por» usa solo los agentes con `canRadicar: true` (`security.general_user.general_user_can_radicar`). «Revisado por» y «Respuesta registrada por» siguen listando todos los `an` activos. El historial resuelve nombres con el listado completo.

La acción `radicar` (`PUT /api/v1/entity-letters/:id/action`) exige que el usuario de sesión tenga `canRadicar`. Si no, responde 403 y no cambia el oficio. `notification_user_id_radicado` y `radicado_by` quedan con el `UserICode` de esa sesión.

## Campos nuevos en entity_letter

| JSON | Se asigna en acción |
|---|---|
| `notificationUserIdReview` | `revisar`, `por_corregir` (solo desde `para_revisar`) |
| `notificationUserIdRadicado` | `radicar` (modal aprobar) |
| `notificationUserIdResponse` | `registrar_respuesta` |

Los campos legacy `review_by` y `radicado_by` se mantienen con su lógica actual.
