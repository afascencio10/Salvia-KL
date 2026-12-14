# Roles y capacidades — SOG Salvia

Qué puede hacer cada rol dentro de la plataforma. El rol activo de la sesión define el menú y las acciones. Un usuario puede tener varios roles asignados, pero entra con uno.

Fuentes: menú lateral (`src/frontend/html/sidebar/sidebar.html`), permisos (`src/salvia/config/Menu.go` y `src/security/config/Menu.go`) y el catálogo `security.role`. Qué pantalla abre cada rol está en [Roles y pantallas](roles-pantallas.md).

## Mapa de roles

```mermaid
%%{init: {'theme':'base','themeVariables':{'primaryColor':'#E7EEF4','primaryTextColor':'#1B2430','primaryBorderColor':'#3D5A73','lineColor':'#5C6B7A','textColor':'#1B2430','nodeTextColor':'#1B2430','mainBkg':'#E7EEF4','clusterBkg':'#F7F9FB','clusterBorder':'#3D5A73','titleColor':'#1B2430'}}}%%
flowchart TB
  subgraph atencion [Atención del caso]
    sv["Supervisor · sv"]
    op["Operador · op"]
    ro["Operador de riesgo · ro"]
    an["Agente de notificaciones · an"]
    fo["Operador de feminicidio · fo"]
  end
  subgraph territorio [Territorio]
    en["Enlace territorial · en"]
    no["Operador territorial nacional · no"]
    do["Operador territorial departamental · do"]
  end
  subgraph externos [Entidades y consulta]
    et["Entidad · et"]
    mc["Mecanismo · mc"]
    us["Usuario externo · us"]
  end
  subgraph psico [Atención psicosocial]
    ps["Psicólogo · ps"]
    ts["Trabajador social · ts"]
  end
  subgraph medidas [Medidas de emergencia]
    sm["Supervisor de medidas · sm"]
    em["Equipo técnico de medidas · em"]
    te["Equipo técnico · te"]
    sc["Supervisión del convenio · sc"]
    cr["Cruz Roja · cr"]
    am["Agente de medidas · am"]
  end
  ad["Administrador · ad"]
```

El supervisor también entra a psicosocial (consulta) y a medidas de emergencia (revisa y reasigna). El operador de riesgo ve las remisiones de medidas que él envió. El enlace territorial gestiona el territorio de una remisión cuando tiene esa tarea.

## Atención del caso

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Atención del caso))
    Supervisor sv
      Ve reportes y la lista de casos
      Reasigna reportes a un agente integral
      Ve el dashboard, el reporte por agentes y los seguimientos del área
      Reabre un caso cerrado y asigna operadores
      Consulta el historial y el calendario psicosocial
      Administra duplas
      Revisa y reasigna medidas de emergencia
      Administra el directorio y crea el usuario de una entidad
      Diligencia el Registro V3
      Consulta Notificaciones y no gestiona oficios
    Operador op
      Ve reportes, la lista de casos y el listado de reportes
      Gestiona sus reportes y también cualquier reporte
      Registra el caso y el Registro V3
      Hace el seguimiento del día
      Proyecta y corrige oficios
      Atiende sus tareas
      Consulta el directorio
    Operador de riesgo ro
      Ve reportes, la lista de casos y sus casos
      Hace seguimiento
      Ve las remisiones de medidas que envió
      Registra feminicidio y riesgo de feminicidio
      Proyecta y corrige oficios
      Atiende sus tareas
      Consulta el directorio
    Agente de notificaciones an
      Revisa oficios
      Radica si tiene permiso de radicar
      Registra la respuesta de la entidad
      Registra un caso nuevo
      Ve reportes y la lista de casos
      Atiende sus tareas
      Consulta el directorio
    Operador de feminicidio fo
      Registra y consulta feminicidio
      Registra y consulta riesgo de feminicidio
      Ve reportes y la lista de casos
      Atiende sus tareas
      Consulta el directorio
```

El operador es el agente integral de los reportes. El operador de riesgo es el agente de seguimiento.

## Territorio

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Territorio))
    Enlace territorial en
      Gestiona sus barreras
      Ve las barreras de su departamento
      Registra gestión propia en una barrera de su departamento
      Ve la lista de casos de su departamento
      En medidas, gestiona el territorio de su departamento
      Actualiza el avance y comenta la medida
    Operador territorial nacional no
      Ve reportes y la lista de casos
      Ve sus barreras
      Registra casos y consulta contactos
      Atiende sus tareas
      Consulta el directorio
    Operador territorial departamental do
      Ve reportes y la lista de casos
      Crea y edita sedes
      Registra la actuación de un seguimiento
      Atiende sus tareas
      Consulta el directorio
      Administra usuarios en el módulo de seguridad
```

El menú lateral de Salvia muestra **Usuarios** solo al administrador. El operador departamental conserva alta, edición y activación de usuarios en el módulo de seguridad, y no puede eliminarlos.

## Entidades, mecanismos y consulta

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Consulta externa))
    Entidad et
      Ve los casos remitidos a su sede
      Registra sus acciones institucionales
      Crea entidades en el directorio
      Consulta contactos
      En el detalle no ve derivaciones ni seguimientos internos
    Mecanismo mc
      Ve los escalamientos de su ámbito
      Gestiona el escalamiento
      El ámbito es municipal, departamental o nacional
      En el detalle no ve la gestión interna
    Usuario externo us
      Consulta reportes y la lista de casos
      Deja bitácora en el caso
      Atiende sus tareas
      Consulta el directorio
```

## Atención psicosocial

Psicólogo (`ps`) y trabajador social (`ts`) hacen lo mismo. El supervisor consulta y no registra la sesión.

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Psicosocial))
    Psicólogo ps y trabajador social ts
      Gestionan sus remisiones
      Registran contacto y consentimiento
      Agendan y registran sesiones
      Cierran el proceso
      Ven su calendario
      Ven la lista de casos y el detalle
      Atienden sus tareas
      Consultan el directorio
    Supervisor sv
      Ve el historial de remisiones
      Ve el calendario
      Lee el detalle y los intentos de contacto
      Administra las duplas
```

## Medidas de emergencia

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Medidas de emergencia))
    Supervisor de medidas sm
      Ve todas las remisiones
      Asigna y reasigna el agente
      Revisa la caracterización
    Equipo técnico de medidas em
      Emite el concepto técnico
    Equipo técnico te
      Emite el mismo concepto que em
      Gestiona las decisiones del comité
      Ve la lista de casos
    Supervisión del convenio sc
      Revisa la trazabilidad
      Aprueba cotizaciones
      Escala a Cruz Roja
    Cruz Roja cr
      Cotiza y envía a aprobación
      Otorga la medida
      Entrega la medida inmediata
      Actualiza el avance y comenta
    Agente de medidas am
      Gestiona las remisiones asignadas
      Actualiza el avance y comenta
    Supervisor sv
      Ve la bandeja completa
      Revisa y reasigna el agente
    Operador de riesgo ro
      Ve las remisiones que envió
    Enlace territorial en
      Gestiona el territorio de su departamento
      Actualiza el avance y comenta
```

## Administración

```mermaid
%%{init: {'theme':'base','themeVariables':{'cScale0':'#E7EEF4','cScale1':'#E7EEF4','cScale2':'#E7EEF4','cScale3':'#E7EEF4','cScale4':'#E7EEF4','cScale5':'#E7EEF4','cScale6':'#E7EEF4','cScale7':'#E7EEF4','cScale8':'#E7EEF4','cScale9':'#E7EEF4','cScale10':'#E7EEF4','cScale11':'#E7EEF4','cScaleLabel0':'#1B2430','cScaleLabel1':'#1B2430','cScaleLabel2':'#1B2430','cScaleLabel3':'#1B2430','cScaleLabel4':'#1B2430','cScaleLabel5':'#1B2430','cScaleLabel6':'#1B2430','cScaleLabel7':'#1B2430','cScaleLabel8':'#1B2430','cScaleLabel9':'#1B2430','cScaleLabel10':'#1B2430','cScaleLabel11':'#1B2430','lineColor':'#5C6B7A'}}}%%
mindmap
  root((Administrador ad))
    Crea y edita usuarios
    Activa, desactiva y elimina usuarios
    Consulta el dashboard de KPIs
    Consulta la lista de casos
    Ve los seguimientos del área
    Descarga reportes consolidados
    Administra el directorio
    Crea el usuario de una entidad
    Carga archivos planos
```

El administrador no ve el menú de reportes ni Mis tareas. El permiso de Mis tareas sigue existiendo en la URL.

## Catálogo

| Código | Rol | Ámbito |
|---|---|---|
| `ad` | Administrador | Plataforma |
| `sv` | Supervisor | Casos, psicosocial y medidas |
| `op` | Operador | Reportes, registro y seguimiento |
| `ro` | Operador de riesgo | Seguimiento, medidas enviadas y feminicidio |
| `an` | Agente de notificaciones | Oficios |
| `fo` | Operador de feminicidio | Feminicidio |
| `en` | Enlace territorial | Barreras y territorio |
| `no` | Operador territorial nacional | Casos y barreras propias |
| `do` | Operador territorial departamental | Sedes y actuación territorial |
| `et` | Entidad | Casos de su sede |
| `mc` | Mecanismo | Escalamientos de su ámbito |
| `us` | Usuario externo | Consulta |
| `ps` | Psicólogo | Remisiones psicosociales |
| `ts` | Trabajador social | Remisiones psicosociales |
| `sm` | Supervisor de medidas | Bandeja de medidas |
| `em` | Equipo técnico de medidas | Concepto técnico |
| `te` | Equipo técnico | Concepto técnico y comité |
| `sc` | Supervisión del convenio | Trazabilidad y cotizaciones |
| `cr` | Cruz Roja | Cotización y otorgamiento |
| `am` | Agente de medidas | Remisiones asignadas |

Los códigos `ab` y `mn` aparecen en el menú y en permisos puntuales, y el catálogo documentado no les asigna nombre. `mn` se trata como entidad o mecanismo al abrir el detalle del caso: no ve derivaciones ni seguimientos internos.
