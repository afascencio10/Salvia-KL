# Roles y pantallas — SOG Salvia

Qué rol puede abrir cada pantalla. El acceso es el permiso de la ruta: si el rol no está, la pantalla no carga aunque el menú muestre el enlace.

Complementa [Roles y capacidades](roles-y-capacidades.md). Fuentes: `src/salvia/config/Menu.go`, `src/security/config/Menu.go` y el menú lateral.

Las pantallas públicas no piden rol: el reporte ciudadano (`/salvia/public` y `/salvia/public-v2`) y la consulta por radicado (`/salvia/public-consulta`).

## Casos, reportes y seguimiento

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Casos y seguimiento))
    Reportes
      sv
      op
      ro
      an
      fo
      no
      do
      us
    Lista de casos
      sv
      op
      ro
      ad
      an
      fo
      no
      do
      us
      ps
      ts
    Listado de reportes
      sv
      op
    Mis reportes
      op
    Registro de caso
      op
      ro
      an
    Registro de caso V2
      sv
      op
      ro
      ad
      an
      fo
      no
      do
      et
    Registro V3
      sv
      op
    Detalle del caso
      sv
      op
      ro
      ad
      an
      fo
      no
      do
      en
      et
      us
      ps
      ts
      te
      mc
      mn
    Mis casos
      sv
      op
      ro
      ad
      an
      no
      et
    Hacer seguimiento
      op
      ro
      ad
    Seguimientos del área
      sv
      ad
    Mis tareas
      sv
      op
      ro
      ad
      an
      fo
      no
      do
      us
      ps
      ts
      te
      ab
      mn
    Notificaciones
      sv
      op
      ro
      ad
      an
      no
      et
    Dashboard
      sv
      ad
    Reporte por agentes
      sv
    Asignar operadores
      sv
    Feminicidio
      ro
      fo
    Riesgo de feminicidio
      ro
      fo
```

| Pantalla | Ruta | Roles |
|---|---|---|
| Reportes | `/salvia/casos` | `sv` `op` `ro` `an` `fo` `no` `do` `us` |
| Lista de casos | `/salvia/lista-casos` | `sv` `op` `ro` `ad` `an` `fo` `no` `do` `us` `ps` `ts` |
| Listado de reportes | `/salvia/reportes` | `sv` `op` |
| Mis reportes | `/salvia/mis-reportes` | `op` |
| Registro de caso | `/salvia/casos/nuevo` | `op` `ro` `an` |
| Registro de caso V2 | `/salvia/casos/nuevo-v2` | `sv` `op` `ro` `ad` `an` `fo` `no` `do` `et` |
| Registro V3 | `/salvia/registro-v3` | `sv` `op` |
| Detalle del caso | `/salvia/casos/:id/detalle` | `sv` `op` `ro` `ad` `an` `fo` `no` `do` `en` `et` `us` `ps` `ts` `te` `mc` `mn` |
| Mis casos | `/salvia/mis-casos` | `sv` `op` `ro` `ad` `an` `no` `et` |
| Hacer seguimiento | `/salvia/hacer-seguimiento/:id` | `op` `ro` `ad` |
| Seguimientos del área | `/salvia/seguimientos/area` | `sv` `ad` |
| Mis tareas | `/salvia/mis-tareas` | `sv` `op` `ro` `ad` `an` `fo` `no` `do` `us` `ps` `ts` `te` `ab` `mn` |
| Notificaciones | `/salvia/notificaciones` | `sv` `op` `ro` `ad` `an` `no` `et` |
| Dashboard | `/salvia/kpis` | `sv` `ad` |
| Reporte por agentes | `/salvia/reporte-agentes` | `sv` |
| Asignar operadores | `/salvia/asignar_operadores` | `sv` |
| Feminicidio | `/salvia/feminicidio` | `ro` `fo` |
| Riesgo de feminicidio | `/salvia/riesgo_feminicidio` | `ro` `fo` |

Hacer seguimiento V4 (`/salvia/hacer-seguimiento-v4/:id`) usa el mismo permiso que Hacer seguimiento.

## Territorio, entidades y administración

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Territorio y administración))
    Mis barreras
      en
      no
    Barreras del departamento
      en
    Casos entidad
      et
      op
      ro
      sv
      en
    Mis acciones institucionales
      et
    Casos mecanismo
      mc
    Directorio
      sv
      op
      ro
      ad
      an
      fo
      no
      do
      et
      us
      ps
      ts
      ab
      mn
    Usuarios
      ad
      do
```

| Pantalla | Ruta | Roles |
|---|---|---|
| Mis barreras | `/salvia/mis-barreras` | `en` `no` |
| Barreras del departamento | `/salvia/barreras-departamento` | `en` |
| Casos entidad | `/salvia/casos-entidad` | `et` `op` `ro` `sv` `en` |
| Detalle de caso entidad | `/salvia/casos-entidad/:id/detalle` | `et` `op` `ro` `sv` `en` |
| Mis acciones institucionales | `/salvia/mis-acciones-institucionales` | `et` |
| Casos mecanismo | `/salvia/casos-mecanismo` | `mc` |
| Directorio | `/salvia/directorio-entidades` | `sv` `op` `ro` `ad` `an` `fo` `no` `do` `et` `us` `ps` `ts` `ab` `mn` |
| Usuarios | `/seguridad/usuarios` | `ad` `do` |

El detalle de una barrera (`/salvia/barreras/:id`) abre con cualquier sesión. No filtra por rol.

## Atención psicosocial

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Psicosocial))
    Mis remisiones
      ps
      ts
    Historial de remisiones
      sv
    Detalle de la remisión
      ps
      ts
      sv
    Calendario
      ps
      ts
      sv
    Registrar sesión
      ps
      ts
    Administrar duplas
      sv
```

| Pantalla | Ruta | Roles |
|---|---|---|
| Mis remisiones | `/salvia/mis-remisiones-psicosocial` | `ps` `ts` |
| Historial de remisiones | `/salvia/historial-remisiones` | `sv` |
| Detalle de la remisión | `/salvia/remision-psicosocial/:id` | `ps` `ts` `sv` |
| Calendario | `/salvia/calendario-psicosocial` | `ps` `ts` `sv` |
| Registrar sesión | `/salvia/psicosocial/registrar/:id` | `ps` `ts` |
| Administrar duplas | `/salvia/administrar-duplas` | `sv` |

## Medidas de emergencia

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Medidas de emergencia))
    Remisiones de medidas
      sm
      em
      te
      sc
      cr
      sv
    Mis remisiones de medidas
      am
      ro
    Detalle de la remisión
      sm
      em
      te
      sc
      cr
      sv
      am
      ro
      en
```

| Pantalla | Ruta | Roles |
|---|---|---|
| Remisiones de medidas | `/salvia/remisiones-medidas` | `sm` `em` `te` `sc` `cr` `sv` |
| Mis remisiones de medidas | `/salvia/mis-remisiones-medidas` | `am` `ro` |
| Detalle de la remisión | `/salvia/remision-medida/:id` | `sm` `em` `te` `sc` `cr` `sv` `am` `ro` `en` |

## Donde el menú no coincide con el permiso

El enlace del menú y la ruta no siempre listan los mismos roles.

| Pantalla | El menú muestra el enlace | La ruta deja entrar |
|---|---|---|
| Notificaciones | `op` `ro` `an` | También `sv` `ad` `no` `et` |
| Mis casos | `ro` | También `sv` `op` `ad` `an` `no` `et` |
| Mis tareas | No se lo muestra a `ad` | `ad` entra por la URL |
| Usuarios | Solo `ad` | `do` entra por el módulo de seguridad |
| Reportes y Lista de casos | El enlace también le aparece a `en` | El permiso de Reportes no incluye a `en`. El de Lista de casos tampoco |

`ab` y `mn` no tienen nombre en el catálogo. Entran a Mis tareas y al Directorio. `mn` también entra al detalle del caso, con la misma restricción que entidad y mecanismo: no ve derivaciones ni seguimientos internos.
