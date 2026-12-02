# SOG Salvia — Descripción General

SOG Salvia (Sistema de Orientación y Gestión) es una plataforma web para organizaciones que atienden casos de violencia basada en género (VBG). Permite registrar víctimas, gestionar casos, realizar seguimientos programados, identificar barreras institucionales e intervenir con medidas de protección, apoyo psicosocial y estabilización económica.

El flujo principal comienza cuando un operador registra un caso: completa un formulario con datos de la víctima, los hechos, el agresor y un tamizaje de riesgo (sí/no) que el backend recalcula para asignar un nivel (bajo, moderado, alto o extremo). Al guardar, se genera automáticamente un calendario de seguimientos según el nivel de riesgo y se asigna un agente de forma balanceada entre el equipo.

Los agentes realizan los seguimientos desde la pantalla **Hacer Seguimiento**, que carga un formulario dinámico por secciones. Cada sección registra si la víctima visitó la entidad, si recibió atención y qué barreras encontró. Las barreras activas del Enlace Territorial se gestionan desde **Mis Barreras**. El historial completo del caso se visualiza en el componente **Timeline**.

El sistema también gestiona casos de **feminicidio** y **riesgo de feminicidio** con formularios propios.

**Tecnologías:** Go (Gin) en el backend, Vue 3 (cargado vía `vue3-sfc-loader` dentro de templates Go), PostgreSQL en Supabase. Flutter para la aplicación móvil.

## Servidor local (puerto 9090)

Los archivos del frontend (JS, HTML, CSS) se embeben en el binario con `//go:embed` en tiempo de compilación. Go cachea el binario compilado y **no detecta cambios en archivos embebidos** a menos que se fuerce la recompilación.

**Iniciar (con recompilación forzada para ver cambios de frontend):**
```bash
# Matar proceso anterior (go run + binario compilado)
kill $(lsof -ti :9090) 2>/dev/null; pkill -f "go run" 2>/dev/null

# Arrancar forzando rebuild completo
cd SOG_SALVIA/src && PORT=9090 go run -a . >> /tmp/salvia_server.log 2>&1 &

# Esperar a que el puerto esté listo
until lsof -i :9090 | grep -q LISTEN; do sleep 2; done && echo "Listo"
```

**Iniciar normal (sin cambios de frontend):**
```bash
kill $(lsof -ti :9090) 2>/dev/null; pkill -f "go run" 2>/dev/null
cd SOG_SALVIA/src && PORT=9090 go run . >> /tmp/salvia_server.log 2>&1 &
```

> `pkill -f "go run"` solo mata el proceso `go run`, **no el binario `bitsflow`** que éste lanza. Usar siempre `kill $(lsof -ti :9090)` para matar el proceso que realmente ocupa el puerto.

**Roles:** Supervisor (`sv`), Operador (`op`), Operador de Riesgo (`ro`), Administrador (`ad`), Operador de Feminicidio (`fo`), Operadores Territoriales (`no`, `do`), Entidad (`et`), Usuario externo (`us`). Qué puede hacer cada rol está en [Roles y capacidades](roles-y-capacidades.md). Qué pantalla abre cada uno está en [Roles y pantallas](roles-pantallas.md).

---

Los códigos de `victim_case_status` y la acción que escribe cada uno están en [Estados del caso](estados-del-caso.md)  .

## Índice de pantallas y módulos

| Pantalla / Módulo                                                              | Descripción                                                                                      | Archivo principal                                                 |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------- |
| [`Registro de Caso`](../Screens/Registro%20de%20Caso/registro-caso-index.md)   | Formulario para registrar un caso VBG: datos de víctima, hechos, agresor y tamizaje de riesgo.   | `src/frontend/html/salvia/victim_case/set_victim_case.html`       |
| [`Registro de víctima (Registro V3)`](../Screens/Registro%20V3/registro-v3-index.md) | Registro de víctima en `/salvia/registro-v3`: autorización de datos, búsqueda por documento o teléfono y formulario de 8 módulos (menú vertical con avance, flechas y avance al guardar) con Tamizaje, Ruta de atención integral, Plan de acción Salvia y cierre. Mientras el Caso está en Borrador, las entidades y barreras viven en un JSON y se materializan al iniciarse el Caso (quedan en solo lectura). | `src/frontend/html/salvia/registro_v3/registro_v3.html` |
| [`Ruta de atención integral (módulo de Registro V3)`](../Screens/Ruta%20de%20atenci%C3%B3n%20integral/ruta-atencion-integral-index.md) | Módulo del Registro V3 donde la agente registra a qué entidades ya acudió la persona (con sede, radicado, acciones completadas y pendientes, y su activación) y las barreras que encontró en cada una. | `src/frontend/html/salvia/registro_v3/registro_v3.html` |
| [`Detalle del Caso`](../Screens/Detalle%20del%20Caso/detalle-caso-index.md)    | Vista completa del caso con timeline, barreras, seguimientos, oficios e intervenciones activas.  | `src/frontend/html/salvia/case_detail/get_case_detail_sv.html`    |
| [`Hacer Seguimiento`](../Screens/hacer-seguimiento/hacer-seguimiento-index.md) | Pantalla donde el agente completa el formulario dinámico de un seguimiento programado.           | `src/frontend/html/salvia/follow_up_v2/hacer_seguimiento.html`    |
| `Mis Seguimientos`                                                             | Vista del agente con sus seguimientos del día: pendientes, prioritarios y completados.           | `src/frontend/html/salvia/my_follow_ups/get_my_follow_ups.html`   |
| `Seguimientos Área`                                                            | Vista del supervisor con todos los seguimientos del área organizados por estado y equipo.        | `src/frontend/html/salvia/follow_up_v2/seguimientos_area.html`    |
| [`Mis Barreras`](../Screens/Mis%20Barreras/mis-barreras-index.md)              | Barreras activas asignadas al Enlace territorial (`user_territory_link_id`) con acción Gestionar. | `src/frontend/html/salvia/barriers/barrieris.html`                |
| [`Barreras Departamento`](../Screens/Barreras%20Departamento/barreras-departamento-index.md) | Listado de barreras del departamento asignado al Enlace territorial (`en`), todos los estados. | `src/frontend/html/salvia/barriers/barreras_departamento_v2.html` |
| [`Barrera Detalle`](../Screens/Barrera%20Detalle/barrera-detalle-index.md)     | Vista interna de una barrera: historial de actuaciones, oficios enviados y respuestas recibidas. | `src/frontend/html/salvia/barriers/barrera_detalle.html`          |
| `Notificaciones`                                                               | Centro de notificaciones del sistema para alertas de casos y seguimientos.                       | `src/frontend/html/salvia/notifications/notificaciones.html`      |
| `Registro de Contacto Víctima`                                                 | Formulario de ingreso inicial de la víctima como contacto antes de abrir un caso formal.         | `src/frontend/html/salvia/victim_contact/set_victim_contact.html` |
| [`Registro de Contacto Víctima V2`](../Screens/Registro%20de%20Contacto%20V%C3%ADctima%20V2/registro-contacto-victima-v2-index.md) | Segunda versión pública del reporte ciudadano (`/salvia/public-v2`): wizard de 5 pasos (con «¿Tiene usuario?»), 4 tipos de reportante y radicado `XXXX-XXXX`. Coexiste con la V1 sin reemplazarla. | `src/frontend/html/salvia/victim_contact/set_victim_contact_v2.html` |
| [`Consulta Reporte Pública`](../Screens/Consulta%20Reporte%20Publica/consulta-reporte-publica-index.md) | Pantalla pública (`/salvia/public-consulta`, sin sesión) donde la persona consulta con su radicado `XXXX-XXXX` el estado de su reporte V2 (recibido, en gestión o cerrado), sin datos personales y con límite de intentos por IP. | `src/frontend/html/salvia/victim_contact/consulta_reporte.html` |
| [`Listado Reportes`](../Screens/Listado%20Reportes/listado-reportes-index.md) | Todos los reportes (`victim_contact`) con filtros por estado y asignación, búsqueda y orden; el supervisor los reasigna a un agente integral y abre el modal de gestión. | `src/frontend/html/salvia/reportes/list_reportes.html` |
| [`Mis Reportes`](../Screens/Mis%20Reportes/mis-reportes-index.md) | Los reportes asignados al agente integral de la sesión: mismos filtros y modal de gestión que Listado Reportes, sin reasignación. | `src/frontend/html/salvia/reportes/get_my_reportes.html` |
| `Feminicidio`                                                                  | Listado y registro de casos de feminicidio con formulario de datos de la víctima y familia.      | `src/frontend/html/salvia/feminicide/set_feminicide.html`         |
| `Riesgo de Feminicidio`                                                        | Listado y registro de casos de riesgo de feminicidio con formulario propio.                      | `src/frontend/html/salvia/feminicide/set_feminicide_risk.html`    |
| [`Casos Entidad`](../Screens/Casos%20Entidad/casos-entidad-index.md)           | Listado de casos con víctimas referidas a la entidad: filtros, última acción y acceso a detalle. | `src/frontend/html/salvia/entity_case/casos_entidad.html` |
| [`Casos Mecanismo`](../Screens/Casos%20Mecanismo/casos-mecanismo-index.md)     | Listado de escalamientos activos del rol `mc`: filtros, último comentario y Gestionar.           | `src/frontend/html/salvia/casos-mecanismo/casos_mecanismo.html` |
| [`Lista de casos`](../Screens/Lista%20de%20Casos/lista-casos-index.md)         | Tabla reutilizable de `victim_case`. El rol `en` ve solo los casos de su departamento asignado. | `src/frontend/html/salvia/list-cases/list_cases.html` |
| [`Reporte por agentes`](../Screens/Reporte%20por%20agentes/reporte-agentes-index.md) | Matriz del supervisor (`sv`): agentes de seguimiento activos en filas y una variable discreta en columnas, con la cantidad de casos asignados. | `src/frontend/html/salvia/reporte-agentes/reporte_agentes.html` |
| `Entidades`                                                                    | Catálogo de entidades institucionales que participan en la ruta de atención.                     | —                                                                 |
| `Sedes`                                                                        | Gestión de sedes (branches) de entidades con ubicación geográfica y municipio.                   | `src/frontend/html/salvia/entity_branch/get_entity_branches.html` |
| `Asignar Operadores`                                                           | Herramienta para asignar manualmente operadores a casos.                                         | `src/frontend/html/salvia/victim_case/assign_operators.html`      |
| `Gestión de Usuarios`                                                          | Creación y configuración de usuarios, roles y equipos del sistema.                               | `src/frontend/html/security/general_user/set_general_user.html`   |

## Índice de componentes reutilizables

| Componente | Descripción | Archivo principal |
|---|---|---|
| `casos-component` | Tabla reutilizable de casos con filtros, paginación y acciones de fila. | `src/frontend/js/components/casos-component.js` |
| `dinamic-form` | Componente reutilizable que renderiza formularios dinámicos por secciones con guardado parcial. | `src/frontend/js/components/dinamic-form.js` |
| `case-timeline` | Componente reutilizable que muestra el historial cronológico de eventos de un caso. | `src/frontend/js/components/case-timeline.js` |
| [`gestion-reporte-modal`](../Componentes/Gestion%20Reporte%20Modal/gestion-reporte-modal-index.md) | Modal que gestiona un reporte: validación previa, esquema de recontacto 3x3 (intentos) y cierre por no información mínima, no contacto, no competencia o decisión de la persona. | `src/frontend/js/components/gestion-reporte-modal.js` |
| `case-mecanismos` | Cadena de escalamiento a mecanismos articuladores en Gestión institucional. | `src/frontend/js/components/case-mecanismos.js` |

Línea de prueba.
Otra linea de prueba de felipe
Línea de prueba 1.
Línea de prueba 2.
Línea de prueba 3.
