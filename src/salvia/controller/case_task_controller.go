package controller

import (
	"bitsflow/common/utils"
	"bitsflow/internal/models"
	"bitsflow/salvia/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

// CaseTaskController expone los endpoints HTTP de CaseTask usando Gin.
type CaseTaskController struct {
	svc service.CaseTaskService
}

func NewCaseTaskController(svc service.CaseTaskService) *CaseTaskController {
	return &CaseTaskController{svc: svc}
}

// enlaceTerritorialRoles — únicos roles con acceso a los endpoints
// restringidos por departamento del Enlace Territorial.
var enlaceTerritorialRoles = map[string]bool{"en": true}

// misBarrerasRoles — roles con acceso a "Mis Barreras" (barreras asignadas
// personalmente al usuario vía user_territory_link_id). A diferencia de
// enlaceTerritorialRoles, no exige departamento asignado porque "no"
// (Operador territorial nacional) no tiene ámbito departamental.
var misBarrerasRoles = map[string]bool{"en": true, "no": true}

// requireEnlaceAccess valida la sesión (sessions.Default + utils.GetCommonSession,
// mismo patrón que entity_case_controller.go), exige rol "en" y que el usuario
// tenga un departamento asignado. No reutiliza salvia_config.PermissionsByRole
// porque la pantalla Detalle de Barrera (BarreraDetalleGET) hoy no tiene ningún
// permiso de rol asociado — el resto de /api/v1 en este repo no valida sesión
// en absoluto (hallazgo reportado aparte); estos endpoints no replican ese
// hueco a sabiendas. Devuelve la sesión resuelta, o nil si ya respondió.
// Usado por CreateGestionPropia (case_task_controller.go) y por el endpoint
// de "Barreras Departamento" (barrier_v2_gin_controller.go).
func requireEnlaceAccess(ctx *gin.Context) *utils.CommonSession {
	s := requireSessionRole(ctx, enlaceTerritorialRoles)
	if s == nil {
		return nil
	}
	if s.AssignedDepartmentID == "" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su usuario no tiene un departamento asignado"})
		return nil
	}
	return s
}

// requireMisBarrerasAccess valida la sesión y exige que el rol esté en
// misBarrerasRoles. Usado por ListMine (barrier_v2_gin_controller.go), que
// se filtra por s.UserICode y no depende del departamento asignado.
func requireMisBarrerasAccess(ctx *gin.Context) *utils.CommonSession {
	return requireSessionRole(ctx, misBarrerasRoles)
}

// requireSessionRole resuelve la sesión y exige que el rol actual esté entre los
// permitidos. Devuelve nil si ya respondió con 401/403.
func requireSessionRole(ctx *gin.Context, allowed map[string]bool) *utils.CommonSession {
	sessionID, ok := sessions.Default(ctx).Get("userData").(string)
	if !ok || sessionID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return nil
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return nil
	}
	if !allowed[s.CurrentRole] {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para acceder a este recurso"})
		return nil
	}
	return s
}

// requireSession valida la sesión (mismo patrón que requireSessionRole) sin
// restringir por rol — cualquier rol autenticado puede continuar. Devuelve
// nil si ya respondió con 401.
func requireSession(ctx *gin.Context) *utils.CommonSession {
	sessionID, ok := sessions.Default(ctx).Get("userData").(string)
	if !ok || sessionID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return nil
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return nil
	}
	return s
}

// misTareasRoles — roles con acceso a la bandeja de "Mis Tareas".
// misTareasRoles — roles con acceso a la bandeja "Mis Tareas" (GET /case-tasks/mine).
// 'et' (Entidad) queda fuera a propósito: no debe ver "Mis Tareas" ni por menú, ni
// por URL de la pantalla, ni por la API que la alimenta.
var misTareasRoles = map[string]bool{"op": true, "ro": true, "sv": true, "no": true, "do": true, "us": true, "fo": true, "ad": true, "an": true, "ps": true, "ts": true, "ab": true, "mn": true, "te": true}

// equipoTecnicoRoles — único rol que puede agregar comentarios del Equipo
// Técnico en el tab Derivaciones de Detalle del Caso.
var equipoTecnicoRoles = map[string]bool{"te": true}

// medidasTaskRoles puede pedir las tareas de una remisión. No abre la bandeja
// completa del caso: el listado va filtrado por referralId.
// 'en' (Enlace Territorial) se incluye para que pueda ver y gestionar su tarea
// de la cadena de medidas (gestionar_territorio). 'te' comparte el pool de 'em':
// ve las tareas guardadas con assigned_role = em. El recorte lo aplica
// filterTasksByAssignedRole.
var medidasTaskRoles = map[string]bool{"sm": true, "em": true, "te": true, "sc": true, "cr": true, "am": true, "en": true, "sv": true, "ro": true}

// abrirMesaTecnicaRoles — únicos roles que pueden remitir un caso a mesa técnica a
// mano (botón "Remitir a mesa técnica" del detalle del caso, pestaña Atención SALVIA).
var abrirMesaTecnicaRoles = map[string]bool{"sv": true}

// misTareasRolesExcludingEntidadMecanismo — mismos roles que misTareasRoles salvo
// entidad y mecanismo. Gatea las tareas de un caso completo (caseId sin barrierId ni
// psychosocialId), que alimentan la pestaña "Tareas" del detalle de caso — gestión
// interna de SALVIA oculta para esos dos roles.
var misTareasRolesExcludingEntidadMecanismo = map[string]bool{"op": true, "ro": true, "sv": true, "no": true, "do": true, "us": true, "fo": true, "ad": true, "an": true, "ps": true, "ts": true, "ab": true, "te": true}

// RegisterRoutes registra las rutas de CaseTask en el grupo /api/v1.
//
//	GET  /api/v1/case-tasks?assignedUserId=<id>   → tareas con barrera asignadas al usuario
//	POST /api/v1/case-tasks/:id/complete           → marcar tarea como completada (flujo legacy "Gestionar")
//	PUT  /api/v1/case-tasks/:id/complete           → completar tarea con formData (case-task-modal)
//	POST /api/v1/case-tasks/gestion-propia         → Enlace registra gestión propia (crea+completa en un paso)
func (c *CaseTaskController) RegisterRoutes(rg *gin.RouterGroup) {
	group := rg.Group("/case-tasks")
	group.GET("", c.ListByAssignedUser)
	group.GET("/mine", c.ListMine)
	group.GET("/:id", c.GetByID)
	group.GET("/:id/chat", c.Chat)
	group.POST("/:id/complete", c.Complete)
	group.PUT("/:id/complete", c.CompleteWithFormData)
	group.POST("/:id/reassign", c.Reassign)
	group.POST("/:id/init-caracterizacion", c.InitCaracterizacion)
	group.POST("/gestion-propia", c.CreateGestionPropia)
	group.POST("/articulacion-territorial", c.SaveArticulacionTerritorial)
	group.POST("/gestion-mecanismo", c.SaveGestionMecanismo)
	group.POST("/comentario-equipo-tecnico", c.SaveComentarioEquipoTecnico)
	group.POST("/abrir-mesa-tecnica", c.AbrirMesaTecnica)
	// Solo lectura: derivados de las mesas técnicas del caso (Análisis del caso).
	rg.GET("/casos/:id/mesa-tecnica-derivados", c.MesaTecnicaDerivados)
}

// ListByAssignedUser devuelve las tareas con barrierId asignadas al usuario,
// enriquecidas con datos de barrier_v2 y victim_case.
// También soporta filtro por caseId.
//
// GetByID retorna una tarea por su ID, enriquecida con el nombre del usuario
// asignado (assignedUserName) — necesario para vistas de solo lectura como
// case-task-history, que muestran "Completado por" sin re-consultar aparte.
// GET /api/v1/case-tasks/:id
func (c *CaseTaskController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id requerido"})
		return
	}
	task, err := c.svc.GetByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		return
	}
	resp := c.enrichTaskWithName(*task)
	// Decisiones del Comité nacida de "Alerta por barreras": contexto de la barrera
	// para el modal. Solo aquí (detalle de una tarea), no en los listados.
	// Mesa técnica abierta a mano (sin barrera): las barreras activas del caso.
	if task.Type == "comite_caso" {
		if task.BarrierID != nil && *task.BarrierID != "" {
			if bc := c.lookupBarreraContexto(*task.BarrierID); bc != nil {
				resp["barreraContexto"] = bc
			}
		} else if activas := c.lookupBarrerasActivasContexto(task.CaseID); len(activas) > 0 {
			resp["barrerasActivasContexto"] = activas
		}
	}
	ctx.JSON(http.StatusOK, resp)
}

// lookupBarrerasActivasContexto devuelve el contexto (lookupBarreraContexto) de
// cada barrera activa del caso (OPEN o En Gestion), más reciente primero. Mismo
// criterio de "activa" que GET /casos/:id/barreras-activas.
func (c *CaseTaskController) lookupBarrerasActivasContexto(caseID string) []gin.H {
	if caseID == "" {
		return nil
	}
	var rows []struct {
		ID string `gorm:"column:id"`
	}
	c.svc.GetDB().Raw(`
		SELECT b.id::text AS id
		FROM salvia.barrier_v2 b
		WHERE b.case_id = ? AND b.deleted_at IS NULL AND b.status IN (?, ?)
		ORDER BY b.created_at DESC`,
		caseID, models.BarrierV2StatusOpen, models.BarrierV2StatusEnGestion).Scan(&rows)
	out := []gin.H{}
	for _, r := range rows {
		if bc := c.lookupBarreraContexto(r.ID); bc != nil {
			out = append(out, bc)
		}
	}
	return out
}

// lookupBarreraContexto devuelve los datos de la barrera que generó una tarea de
// comité: sector, barreras, entidad/sede, ubicación, quién la identificó, enlace
// asignado y estado. Los códigos (CSV) se traducen con salvia.option, el mismo
// catálogo del formulario de barreras. Solo lectura, sin efectos sobre la barrera.
func (c *CaseTaskController) lookupBarreraContexto(barrierID string) gin.H {
	var row struct {
		ID                   string `gorm:"column:id"`
		Status               string `gorm:"column:status"`
		Sector               string `gorm:"column:sector"`
		SpecificBarriers     string `gorm:"column:specific_barriers"`
		SpecificInstitutions string `gorm:"column:specific_institutions"`
		InstitutionName      string `gorm:"column:institution_name"`
		OtherBarrierDesc     string `gorm:"column:other_barrier_desc"`
		Description          string `gorm:"column:description"`
		OfficialDependency   string `gorm:"column:official_dependency"`
		BarrierDate          string `gorm:"column:barrier_date"`
		ManagementActions    string `gorm:"column:management_actions"`
		EnlaceActivado       bool   `gorm:"column:enlace_activado"`
		CreatedAtCO          string `gorm:"column:created_at_co"`
		EntityBranchName     string `gorm:"column:entity_branch_name"`
		EntityName           string `gorm:"column:entity_name"`
		TownName             string `gorm:"column:town_name"`
		CityName             string `gorm:"column:city_name"`
		DepartmentName       string `gorm:"column:department_name"`
		CreatedByName        string `gorm:"column:created_by_name"`
		EnlaceName           string `gorm:"column:enlace_name"`
	}
	err := c.svc.GetDB().Raw(`
		SELECT b.id::text AS id,
		       COALESCE(b.status, '')                AS status,
		       COALESCE(b.sector, '')                AS sector,
		       COALESCE(b.specific_barriers, '')     AS specific_barriers,
		       COALESCE(b.specific_institutions, '') AS specific_institutions,
		       COALESCE(b.institution_name, '')      AS institution_name,
		       COALESCE(b.other_barrier_desc, '')    AS other_barrier_desc,
		       COALESCE(b.description, '')           AS description,
		       COALESCE(b.official_dependency, '')   AS official_dependency,
		       COALESCE(b.barrier_date, '')          AS barrier_date,
		       COALESCE(b.management_actions, '')    AS management_actions,
		       COALESCE(b.enlace_activado, false)    AS enlace_activado,
		       TO_CHAR(b.created_at AT TIME ZONE 'America/Bogota', 'YYYY-MM-DD') AS created_at_co,
		       COALESCE(eb.entity_branch_name, '')   AS entity_branch_name,
		       COALESCE(e.entity_name, '')           AS entity_name,
		       COALESCE(t.town_name, '')             AS town_name,
		       COALESCE(ci.city_name, ci2.city_name, '') AS city_name,
		       COALESCE(d.department_name, d2.department_name, d3.department_name, '') AS department_name,
		       COALESCE((SELECT TRIM(gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names)
		                 FROM security.general_user gu
		                 JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		                 WHERE gu.general_user_i_code = b.created_by_id LIMIT 1), '') AS created_by_name,
		       COALESCE((SELECT TRIM(gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names)
		                 FROM security.general_user gu
		                 JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		                 WHERE gu.general_user_i_code = b.user_territory_link_id LIMIT 1), '') AS enlace_name
		FROM salvia.barrier_v2 b
		LEFT JOIN salvia.entity_branch eb ON eb.entity_branch_id = b.entity_branch_id
		LEFT JOIN salvia.entity e         ON e.entity_id = eb.entity_id
		LEFT JOIN security.town t         ON t.town_code::text = NULLIF(b.town_id, '')
		LEFT JOIN security.city ci        ON ci.city_id = t.city_id
		LEFT JOIN security.department d   ON d.department_id = ci.department_id
		LEFT JOIN security.city ci2       ON t.town_code IS NULL AND ci2.city_id::text = NULLIF(b.city_id, '')
		LEFT JOIN security.department d2  ON d2.department_id = ci2.department_id
		LEFT JOIN security.department d3  ON d3.department_id::text = NULLIF(b.department_id, '')
		WHERE b.id::text = ? AND b.deleted_at IS NULL
		LIMIT 1`, barrierID).Scan(&row).Error
	if err != nil || row.ID == "" {
		return nil
	}

	csv := func(s string) []string {
		out := []string{}
		for _, v := range strings.Split(s, ",") {
			if v = strings.TrimSpace(v); v != "" {
				out = append(out, v)
			}
		}
		return out
	}
	barreras := csv(row.SpecificBarriers)
	instituciones := csv(row.SpecificInstitutions)
	acciones := csv(row.ManagementActions)
	sector := csv(row.Sector)

	// Traducción de códigos a etiquetas con el catálogo del formulario.
	codigos := append(append(append(append([]string{}, barreras...), instituciones...), acciones...), sector...)
	etiquetas := map[string]string{}
	if len(codigos) > 0 {
		var opts []struct {
			Value string `gorm:"column:value"`
			Label string `gorm:"column:label"`
		}
		c.svc.GetDB().Raw(`
			SELECT DISTINCT ON (o.value) o.value, o.label
			FROM salvia.option o
			WHERE o.value IN ? AND o.deleted_at IS NULL
			ORDER BY o.value, o.label`, codigos).Scan(&opts)
		for _, o := range opts {
			etiquetas[o.Value] = o.Label
		}
	}
	traducir := func(codes []string) []string {
		out := make([]string, 0, len(codes))
		for _, k := range codes {
			if l, ok := etiquetas[k]; ok && l != "" {
				out = append(out, l)
			} else {
				out = append(out, k)
			}
		}
		return out
	}
	sectorLabel := row.Sector
	if l, ok := etiquetas[row.Sector]; ok && l != "" {
		sectorLabel = l
	}

	return gin.H{
		"id":                 row.ID,
		"status":             row.Status,
		"sector":             sectorLabel,
		"barreras":           traducir(barreras),
		"instituciones":      traducir(instituciones),
		"institucionNombre":  row.InstitutionName,
		"otraBarrera":        row.OtherBarrierDesc,
		"descripcion":        row.Description,
		"dependencia":        row.OfficialDependency,
		"fechaBarrera":       row.BarrierDate,
		"accionesGestion":    traducir(acciones),
		"enlaceActivado":     row.EnlaceActivado,
		"identificadaEl":     row.CreatedAtCO,
		"sede":               row.EntityBranchName,
		"entidad":            row.EntityName,
		"municipio":          row.TownName,
		"ciudad":             row.CityName,
		"departamento":       row.DepartmentName,
		"identificadaPor":    row.CreatedByName,
		"enlaceNombre":       row.EnlaceName,
	}
}

// Chat devuelve el hilo de revisión de la remisión de la tarea.
// GET /api/v1/case-tasks/:id/chat
func (c *CaseTaskController) Chat(ctx *gin.Context) {
	s := optionalSession(ctx)
	if s == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	task, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		return
	}
	if service.HiloSolicitudID(task.FormData) != "" {
		if !puedeVerChatSolicitud(s, task) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para acceder a este recurso"})
			return
		}
		items, err := c.svc.SolicitudChat(ctx.Request.Context(), task.FormData)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"items": items})
		return
	}
	if !puedeVerChatRemision(s, task) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para acceder a este recurso"})
		return
	}
	referralID := ""
	if task.EmergencyMeasureReferralID != nil {
		referralID = *task.EmergencyMeasureReferralID
	}
	items, err := c.svc.ReferralChat(ctx.Request.Context(), referralID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"items": items})
}

func puedeVerChatSolicitud(s *utils.CommonSession, task *models.CaseTask) bool {
	if s == nil || task == nil {
		return false
	}
	if s.CurrentRole == "sv" || s.CurrentRole == models.CaseTaskRoleAgenteNotificaciones {
		return true
	}
	if s.UserICode != "" && task.AssignedUserID == s.UserICode {
		return true
	}
	if s.UserICode != "" && service.AgenteSeguimientoDeSolicitud(task.FormData) == s.UserICode {
		return true
	}
	return task.AssignedRole != nil && *task.AssignedRole == s.CurrentRole
}

func puedeVerChatRemision(s *utils.CommonSession, task *models.CaseTask) bool {
	if s == nil || task == nil {
		return false
	}
	if s.CurrentRole == "sv" || s.CurrentRole == "em" || s.CurrentRole == "te" || s.CurrentRole == "sm" {
		return true
	}
	if strings.TrimSpace(task.AssignedUserID) != "" && task.AssignedUserID == s.UserICode {
		return true
	}
	return task.AssignedRole != nil && rolComparteTareaMedidas(s.CurrentRole, *task.AssignedRole)
}

// rolComparteTareaMedidas dice si la sesión ve una tarea de remisión guardada
// con assignedRole. te comparte el pool de em: esas tareas siguen creadas con
// assigned_role = em.
func rolComparteTareaMedidas(sessionRole, assignedRole string) bool {
	if sessionRole == assignedRole {
		return true
	}
	return sessionRole == "te" && assignedRole == models.CaseTaskRoleEquipoTecnicoMedidas
}

// ListByAssignedUser devuelve las tareas asignadas a un usuario o las de un caso.
//
//	GET /api/v1/case-tasks?assignedUserId=<userICode>
//	GET /api/v1/case-tasks?caseId=<caseICode>
func (c *CaseTaskController) ListByAssignedUser(ctx *gin.Context) {
	assignedUserID := ctx.Query("assignedUserId")
	caseID := ctx.Query("caseId")
	referralID := strings.TrimSpace(ctx.Query("referralId"))

	if referralID != "" {
		s := requireSessionRole(ctx, medidasTaskRoles)
		if s == nil {
			return
		}
		items, err := c.svc.ListByReferralID(ctx.Request.Context(), referralID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		// Detalle de la remisión: todos los roles de medidas ven todas las tareas de
		// la cadena (para saber qué está pendiente y quién la tiene). Solo lectura:
		// completar sigue validando el rol en CompleteWithFormData.
		ctx.JSON(http.StatusOK, c.enrichTasksWithNames(items))
		return
	}

	if assignedUserID == "" && caseID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parámetro 'assignedUserId' o 'caseId' requerido"})
		return
	}

	if caseID != "" {
		barrierID := ctx.Query("barrierId")
		if barrierID != "" {
			items, err := c.svc.ListByCaseIDAndBarrier(ctx.Request.Context(), caseID, barrierID)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
				return
			}
			ctx.JSON(http.StatusOK, c.enrichTasksWithNames(c.filterTasksForTeamRole(ctx, c.filterTasksForEntityRole(ctx, items))))
			return
		}
		psychosocialID := ctx.Query("psychosocialId")
		if psychosocialID != "" {
			items, err := c.svc.ListByCaseIDAndPsychosocial(ctx.Request.Context(), caseID, psychosocialID)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
				return
			}
			ctx.JSON(http.StatusOK, c.enrichTasksWithNames(c.filterTasksForTeamRole(ctx, c.filterTasksForEntityRole(ctx, items))))
			return
		}
		// La pestaña Tareas (caseId sin barrierId/psychosocialId) es gestión interna de
		// SALVIA, oculta para entidad/mecanismo. Las tareas por barrera (usadas dentro
		// de Gestión Institucional) y por remisión psicosocial siguen disponibles arriba.
		if requireSessionRole(ctx, misTareasRolesExcludingEntidadMecanismo) == nil {
			return
		}
		items, err := c.svc.ListByCaseID(ctx.Request.Context(), caseID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, c.enrichTasksWithNames(c.filterTasksForTeamRole(ctx, c.filterTasksForEntityRole(ctx, items))))
		return
	}

	items, err := c.svc.ListByAssignedUserIDWithRelations(ctx.Request.Context(), assignedUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, items)
}

// optionalSession lee la sesión si existe; no responde 401 cuando falta
// (GET /case-tasks por caseId sigue abierto para otros roles).
func optionalSession(ctx *gin.Context) *utils.CommonSession {
	sessionID, ok := sessions.Default(ctx).Get("userData").(string)
	if !ok || sessionID == "" {
		return nil
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		return nil
	}
	return s
}

// filterTasksByAssignedRole deja, para un rol distinto de sv, las tareas cuyo
// assigned_role coincide con la sesión y las asignadas al usuario de la sesión.
// te también ve las de em. sv ve todas las de la remisión.
func filterTasksByAssignedRole(items []models.CaseTask, role, userID string) []models.CaseTask {
	if role == "sv" {
		return items
	}
	out := make([]models.CaseTask, 0, len(items))
	for _, t := range items {
		if t.AssignedRole != nil && rolComparteTareaMedidas(role, *t.AssignedRole) {
			out = append(out, t)
			continue
		}
		if userID != "" && t.AssignedUserID == userID {
			out = append(out, t)
			continue
		}
		if t.Type == models.CaseTaskTypeIntentarContacto3x3 && t.Status == models.CaseTaskStatusDone {
			out = append(out, t)
		}
	}
	return out
}

// filterTasksForEntityRole deja solo las asignadas al usuario si el rol de
// sesión es et. Otros roles y ausencia de sesión no filtran.
func (c *CaseTaskController) filterTasksForEntityRole(ctx *gin.Context, items []models.CaseTask) []models.CaseTask {
	s := optionalSession(ctx)
	if s == nil || s.CurrentRole != "et" {
		return items
	}
	out := make([]models.CaseTask, 0, len(items))
	for _, t := range items {
		if t.AssignedUserID == s.UserICode {
			out = append(out, t)
		}
	}
	return out
}

// filterTasksForTeamRole ajusta la visibilidad de tareas para el Equipo Técnico
// (rol 'te'): un integrante ve las tareas asignadas a él y, además, todas las
// tareas "comite_caso" que estén en el pool (sin dueño, assigned_user_id vacío),
// para que cualquiera del equipo técnico pueda tomarlas y gestionarlas. Las tareas
// comite_caso ya reclamadas por otro 'te' (assigned_user_id con su icode) no se
// muestran. También ve los registros ya cerrados que alimentan "Análisis del caso":
// articulacion_territorial y revision_equipo_tecnico en Done. Otros roles y
// ausencia de sesión no filtran.
func (c *CaseTaskController) filterTasksForTeamRole(ctx *gin.Context, items []models.CaseTask) []models.CaseTask {
	s := optionalSession(ctx)
	if s == nil || s.CurrentRole != "te" {
		return items
	}
	out := make([]models.CaseTask, 0, len(items))
	for _, t := range items {
		if t.AssignedUserID == s.UserICode {
			out = append(out, t)
			continue
		}
		// Pool del Equipo Técnico: comite_caso sin dueño visible para todos los 'te'.
		if t.Type == "comite_caso" && t.AssignedUserID == "" {
			out = append(out, t)
			continue
		}
		// Gestiones ya completadas por el enlace territorial (articulacion_territorial
		// Done): son un registro del caso, no una tarea personal del enlace, así que el
		// equipo técnico debe verlas en "Análisis del caso" aunque no sean suyas.
		if t.Type == models.CaseTaskTypeArticulacionTerritorial && t.Status == models.CaseTaskStatusDone {
			out = append(out, t)
			continue
		}
		// Revisiones ya cerradas del Equipo Técnico de Medidas: el concepto queda
		// en Análisis del caso. Las pendientes siguen ocultas para este rol.
		if t.Type == models.CaseTaskTypeRevisionEquipoTecnico && t.Status == models.CaseTaskStatusDone {
			out = append(out, t)
		}
	}
	return out
}

// ListMine devuelve, paginadas, las tareas del agente autenticado — pantalla
// "Mis Tareas". El usuario se resuelve siempre desde la sesión y nunca desde un
// parámetro del cliente, a diferencia de GET /api/v1/case-tasks?assignedUserId=.
//
//	GET /api/v1/case-tasks/mine?status=ToDo&page=1&pageSize=20
func (c *CaseTaskController) ListMine(ctx *gin.Context) {
	s := requireSessionRole(ctx, misTareasRoles)
	if s == nil {
		return
	}

	status := ctx.Query("status")
	if status != "" && status != models.CaseTaskStatusToDo && status != models.CaseTaskStatusDone {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "estado inválido: " + status})
		return
	}

	page, _ := strconv.Atoi(ctx.Query("page"))
	pageSize, _ := strconv.Atoi(ctx.Query("pageSize"))

	res, err := c.svc.ListByAssignedUserIDPaged(ctx.Request.Context(), s.UserICode, status, s.CurrentRole, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"items":    res.Items,
		"total":    res.Total,
		"page":     res.Page,
		"pageSize": res.PageSize,
	})
}

// Complete marca una CaseTask como completada registrando su resultado.
// Si la tarea tiene EntityLetter asociado, también actualiza el oficio.
//
//	POST /api/v1/case-tasks/:id/complete
//	Body: { "result": "...", "nivel": "municipal", "entidad": "...", "kofaxPath": "...", "prioridad": "normal" }
func (c *CaseTaskController) Complete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id requerido"})
		return
	}

	var body struct {
		Result    string `json:"result" binding:"required"`
		Nivel     string `json:"nivel"`
		Entidad   string `json:"entidad"`
		KofaxPath string `json:"kofaxPath"`
		Prioridad string `json:"prioridad"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campo 'result' requerido"})
		return
	}

	if err := c.svc.Complete(ctx.Request.Context(), id, body.Result); err != nil {
		if err == service.ErrCaseTaskNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	// Si la tarea tenía EntityLetter y se enviaron datos de oficio, actualizar el EntityLetter
	if body.KofaxPath != "" || body.Entidad != "" {
		task, _ := c.svc.GetByID(ctx.Request.Context(), id)
		if task != nil && task.EntityLetterID != nil && *task.EntityLetterID != "" {
			updates := map[string]interface{}{
				"state": "para_revisar",
			}
			if body.KofaxPath != "" {
				updates["url_kofax"] = body.KofaxPath
			}
			if body.Entidad != "" {
				updates["entidad"] = body.Entidad
			}
			if body.Nivel != "" {
				updates["nivel"] = body.Nivel
			}
			if body.Prioridad != "" {
				updates["priority"] = body.Prioridad
			}
			c.svc.UpdateEntityLetter(ctx.Request.Context(), *task.EntityLetterID, updates)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "tarea completada exitosamente"})
}

// CompleteWithFormData completa una CaseTask guardando el JSON del formulario
// y ejecutando los efectos de lado propios del tipo (proyectar_oficio,
// gestion_llamada, comite_caso, Corregir oficio).
//
//	PUT /api/v1/case-tasks/:id/complete
//	Body: { "userId": "icode-usuario", "formData": { ... } }
func (c *CaseTaskController) CompleteWithFormData(ctx *gin.Context) {
	id := ctx.Param("id")

	var body struct {
		UserID   string         `json:"userId"   binding:"required"`
		FormData datatypes.JSON `json:"formData" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// El usuario que gestiona la tarea se toma de la sesión cuando está disponible,
	// no del body: así el registro de "quién gestionó" (usado, entre otros, por la
	// tarea comite_caso del Equipo Técnico) es confiable y no manipulable desde el
	// cliente. Si no hay sesión, se cae al userId del body para no romper llamadas
	// existentes.
	effectiveUserID := body.UserID
	reqCtx := ctx.Request.Context()
	if s := optionalSession(ctx); s != nil {
		if s.UserICode != "" {
			effectiveUserID = s.UserICode
		}
		reqCtx = service.WithCaseTaskActorRole(reqCtx, s.CurrentRole)
	}

	task, err := c.svc.CompleteWithFormData(reqCtx, id, effectiveUserID, body.FormData)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCaseTaskNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		case errors.Is(err, service.ErrSolicitudNoAutorizada):
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrEntityLetterInvalidState),
			errors.Is(err, service.ErrDevolucionSinObservaciones),
			errors.Is(err, service.ErrCierreSinDatos):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrEntityUserNotFound), errors.Is(err, service.ErrEntityUserNotUnique):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}
	ctx.JSON(http.StatusOK, task)
}

// caracterizacionInitRoles — roles que pueden abrir la entrevista de
// caracterización: el Agente de Medidas (solo su tarea) y el Supervisor.
var caracterizacionInitRoles = map[string]bool{"am": true, "sv": true}

// InitCaracterizacion crea (o reutiliza) el submission precargado del formulario
// de la entrevista de caracterización y lo enlaza a la tarea. Idempotente.
//
//	POST /api/v1/case-tasks/:id/init-caracterizacion
//	Respuesta: { "submissionId": "...", "formId": "...", "reused": false, "prefilled": 24, "omitted": [...] }
func (c *CaseTaskController) InitCaracterizacion(ctx *gin.Context) {
	s := requireSessionRole(ctx, caracterizacionInitRoles)
	if s == nil {
		return
	}
	out, err := c.svc.InitCaracterizacion(ctx.Request.Context(), ctx.Param("id"), s.UserICode, s.CurrentRole)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCaseTaskNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		case errors.Is(err, service.ErrCaracterizacionForbidden):
			ctx.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrCaracterizacionTaskInvalid),
			errors.Is(err, service.ErrCaracterizacionFormMissing):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	ctx.JSON(http.StatusOK, out)
}

// Reassign reasigna una CaseTask a otro usuario.
// POST /api/v1/case-tasks/:id/reassign
// Body: { "assignedUserId": "<icode>" }
func (c *CaseTaskController) Reassign(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id requerido"})
		return
	}

	var body struct {
		AssignedUserID string `json:"assignedUserId" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campo 'assignedUserId' requerido"})
		return
	}

	if err := c.svc.Reassign(ctx.Request.Context(), id, body.AssignedUserID); err != nil {
		if err == service.ErrCaseTaskNotFound {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "tarea reasignada exitosamente"})
}

// tiposGestionPropiaValidos — opciones válidas para el campo "tipo" del
// endpoint de gestión propia (mismas 4 opciones del modal ModalRegistrarGestion).
var tiposGestionPropiaValidos = map[string]bool{
	"Llamada":           true,
	"Visita presencial": true,
	"Oficio a entidad":  true,
	"Otra gestión":      true,
}

// CreateGestionPropia crea una CaseTask ya completada para una gestión que el
// Enlace Territorial registró por iniciativa propia sobre una barrera — sin
// que exista una tarea "ToDo" previa. Solo el rol "en" puede llamarlo, y solo
// sobre barreras del departamento asignado al Enlace de la sesión.
//
//	POST /api/v1/case-tasks/gestion-propia
//	Body: { "caseId": "...", "barrierId": "...", "tipo": "Llamada", "descripcion": "..." }
func (c *CaseTaskController) CreateGestionPropia(ctx *gin.Context) {
	s := requireEnlaceAccess(ctx)
	if s == nil {
		return
	}

	var body struct {
		CaseID      string `json:"caseId" binding:"required"`
		BarrierID   string `json:"barrierId" binding:"required"`
		Tipo        string `json:"tipo" binding:"required"`
		Descripcion string `json:"descripcion" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'caseId', 'barrierId', 'tipo' y 'descripcion' requeridos"})
		return
	}
	if !tiposGestionPropiaValidos[body.Tipo] {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tipo de gestión inválido: " + body.Tipo})
		return
	}

	task, err := c.svc.CreateGestionPropia(ctx.Request.Context(), body.CaseID, body.BarrierID, body.Tipo, body.Descripcion, s.UserICode, s.AssignedDepartmentID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBarrierNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "barrera no encontrada"})
		case errors.Is(err, service.ErrBarrierDepartmentMismatch):
			ctx.JSON(http.StatusForbidden, gin.H{"error": "esta barrera no pertenece a tu departamento asignado"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		}
		return
	}

	ctx.JSON(http.StatusOK, c.enrichTaskWithName(*task))
}

// SaveArticulacionTerritorial completa o crea+completa una tarea de
// Articulación territorial (Mis Barreras y «Registrar gestión propia» en Detalle).
//
//	POST /api/v1/case-tasks/articulacion-territorial
//	Body: { "barrierId": "...", "taskId": "...", "formData": { ... } }
func (c *CaseTaskController) SaveArticulacionTerritorial(ctx *gin.Context) {
	s := requireEnlaceAccess(ctx)
	if s == nil {
		return
	}

	var body struct {
		BarrierID string         `json:"barrierId"`
		TaskID    string         `json:"taskId"`
		FormData  datatypes.JSON `json:"formData" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'barrierId' y 'formData' requeridos"})
		return
	}
	// barrierId es obligatorio salvo para la solicitud de mesa técnica sin
	// barrera, que se identifica por su taskId.
	if strings.TrimSpace(body.BarrierID) == "" && strings.TrimSpace(body.TaskID) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'barrierId' y 'formData' requeridos"})
		return
	}

	task, err := c.svc.SaveArticulacionTerritorial(ctx.Request.Context(), s.UserICode, s.AssignedDepartmentID, body.BarrierID, body.TaskID, body.FormData)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBarrierNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "barrera no encontrada"})
		case errors.Is(err, service.ErrBarrierLinkMismatch):
			ctx.JSON(http.StatusForbidden, gin.H{"error": "esta barrera no está asignada a tu usuario"})
		case errors.Is(err, service.ErrBarrierDepartmentMismatch):
			ctx.JSON(http.StatusForbidden, gin.H{"error": "esta barrera no pertenece a tu departamento asignado"})
		case errors.Is(err, service.ErrCaseTaskNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "tarea no encontrada"})
		case errors.Is(err, service.ErrArticulacionInvalid):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "completa fecha de contacto, compromiso y seguimiento si aplica"})
		case errors.Is(err, service.ErrArticulacionNotAssigned):
			ctx.JSON(http.StatusForbidden, gin.H{"error": "esta solicitud no está asignada a tu usuario"})
		case errors.Is(err, service.ErrArticulacionTaskMismatch):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "la tarea no corresponde a esta barrera"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		}
		return
	}

	ctx.JSON(http.StatusOK, c.enrichTaskWithName(*task))
}

// SaveGestionMecanismo crea una case_task Done con el formulario del mecanismo.
//
//	POST /api/v1/case-tasks/gestion-mecanismo
//	Body: { "mechanismId": "...", "formData": { ... } }
func (c *CaseTaskController) SaveGestionMecanismo(ctx *gin.Context) {
	s := requireMcAccess(ctx)
	if s == nil {
		return
	}

	var body struct {
		MechanismID string         `json:"mechanismId" binding:"required"`
		FormData    datatypes.JSON `json:"formData" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'mechanismId' y 'formData' requeridos"})
		return
	}

	task, err := c.svc.SaveGestionMecanismo(ctx.Request.Context(), s.UserICode, body.MechanismID, body.FormData)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMechanismNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "mecanismo no encontrado"})
		case errors.Is(err, service.ErrMechanismNotAssigned):
			ctx.JSON(http.StatusForbidden, gin.H{"error": "este caso no está asignado a tu usuario"})
		case errors.Is(err, service.ErrMechanismNotActive):
			ctx.JSON(http.StatusConflict, gin.H{"error": "este escalamiento ya no está activo"})
		case errors.Is(err, service.ErrGestionMecanismoInvalid),
			errors.Is(err, service.ErrMechanismInvalidScope):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "completa los campos requeridos del formulario"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		}
		return
	}

	ctx.JSON(http.StatusOK, c.enrichTaskWithName(*task))
}

// SaveComentarioEquipoTecnico crea una case_task Done con un comentario del
// Equipo Técnico sobre un caso (tab Derivaciones → Comentarios del Equipo
// Técnico). Solo accesible para el rol 'te'.
//
//	POST /api/v1/case-tasks/comentario-equipo-tecnico
//	Body: { "caseId": "...", "texto": "..." }
func (c *CaseTaskController) SaveComentarioEquipoTecnico(ctx *gin.Context) {
	s := requireSessionRole(ctx, equipoTecnicoRoles)
	if s == nil {
		return
	}

	var body struct {
		CaseID string `json:"caseId" binding:"required"`
		Texto  string `json:"texto" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'caseId' y 'texto' requeridos"})
		return
	}

	task, err := c.svc.SaveComentarioEquipoTecnico(ctx.Request.Context(), s.UserICode, body.CaseID, body.Texto)
	if err != nil {
		if errors.Is(err, service.ErrComentarioEquipoTecnicoInvalid) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "el comentario no puede estar vacío"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusCreated, c.enrichTaskWithName(*task))
}

// AbrirMesaTecnica crea una case_task ToDo tipo "comite_caso" en el pool del
// Equipo Técnico (sin barrierId ni dueño) para analizar el caso en mesa
// técnica — mismo efecto que marcar "Alerta por barreras" al guardar un
// seguimiento. Solo el Supervisor (sv) puede remitir un caso a mesa técnica a mano;
// la vía automática ("Alerta por barreras" en el seguimiento) no pasa por aquí.
//
//	POST /api/v1/case-tasks/abrir-mesa-tecnica
//	Body: { "caseId": "...", "justificacion": "..." }
func (c *CaseTaskController) AbrirMesaTecnica(ctx *gin.Context) {
	s := requireSessionRole(ctx, abrirMesaTecnicaRoles)
	if s == nil {
		return
	}

	var body struct {
		CaseID        string `json:"caseId" binding:"required"`
		Justificacion string `json:"justificacion" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "campos 'caseId' y 'justificacion' requeridos"})
		return
	}

	task, err := c.svc.AbrirMesaTecnica(ctx.Request.Context(), s.UserICode, body.CaseID, body.Justificacion)
	if err != nil {
		if errors.Is(err, service.ErrAbrirMesaTecnicaInvalid) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "caso o justificación inválidos"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	ctx.JSON(http.StatusCreated, c.enrichTaskWithName(*task))
}

// lookupReferralMeasureLabels devuelve los nombres legibles de las medidas
// solicitadas de una remisión (salvia.emergency_measure.referral_id), para que
// el modal de revisar caracterización muestre las medidas reales. Devuelve una
// lista vacía si no hay medidas o si el id está vacío.
func (c *CaseTaskController) lookupReferralMeasureLabels(referralID string) []string {
	out := []string{}
	if strings.TrimSpace(referralID) == "" {
		return out
	}
	var types []string
	c.svc.GetDB().Raw(`
		SELECT type
		FROM salvia.emergency_measure
		WHERE referral_id::text = ?
		  AND deleted_at IS NULL
		ORDER BY created_at
	`, referralID).Scan(&types)
	for _, t := range types {
		out = append(out, models.EmergencyMeasureTypeLabel(t))
	}
	return out
}

// lookupCotizacionesCargadas devuelve el objeto { "<label medida>": <valor> } que
// Cruz Roja guardó en el form_data de la ÚLTIMA tarea cargar_cotizaciones (Done) de
// la remisión. Es la vía mínima para que el modal de aprobar_cotizaciones (rol sc)
// muestre los montos cotizados: no existe columna de valor cotizado en
// salvia.emergency_measure, por eso viven en form_data (ver
// medidas-modal-cargar-cotizaciones.md). Devuelve nil si no hay ninguna previa o si
// el form_data no trae el objeto "cotizaciones" (el modal cae a su fallback).
func (c *CaseTaskController) lookupCotizacionesCargadas(referralID string) map[string]interface{} {
	if strings.TrimSpace(referralID) == "" {
		return nil
	}
	var raw string
	c.svc.GetDB().Raw(`
		SELECT COALESCE(form_data::text, '')
		FROM salvia.case_task
		WHERE emergency_measure_referral_id::text = ?
		  AND type = ?
		  AND status = ?
		  AND deleted_at IS NULL
		ORDER BY completed_at DESC NULLS LAST, created_at DESC
		LIMIT 1
	`, referralID, models.CaseTaskTypeCargarCotizaciones, models.CaseTaskStatusDone).Scan(&raw)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var fd map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &fd); err != nil {
		return nil
	}
	cot, ok := fd["cotizaciones"].(map[string]interface{})
	if !ok || len(cot) == 0 {
		return nil
	}
	return cot
}

// lookupCotizacionesDetalle devuelve { "<label medida>": { valor, comentario, link } }
// de la ÚLTIMA cargar_cotizaciones Done (llave form_data.cotizacionesDetalle que
// escribe la pestaña "Medidas de emergencia" al enviar a aprobación). Nil si no hay
// (remisiones cotizadas con el modal anterior): el modal del sc solo muestra valores.
func (c *CaseTaskController) lookupCotizacionesDetalle(referralID string) map[string]interface{} {
	if strings.TrimSpace(referralID) == "" {
		return nil
	}
	var raw string
	c.svc.GetDB().Raw(`
		SELECT COALESCE(form_data::text, '')
		FROM salvia.case_task
		WHERE emergency_measure_referral_id::text = ?
		  AND type = ?
		  AND status = ?
		  AND deleted_at IS NULL
		ORDER BY completed_at DESC NULLS LAST, created_at DESC
		LIMIT 1
	`, referralID, models.CaseTaskTypeCargarCotizaciones, models.CaseTaskStatusDone).Scan(&raw)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var fd map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &fd); err != nil {
		return nil
	}
	det, ok := fd["cotizacionesDetalle"].(map[string]interface{})
	if !ok || len(det) == 0 {
		return nil
	}
	return det
}

// lookupCaracterizacionResumen devuelve los datos reales de la ÚLTIMA
// entrevista_caracterizacion Done con resultado 'caracterizado' de la remisión
// (hallazgos, planAccion, enlaceCruzRoja, enlaceDeclaracion y submissionId), para
// el panel de resumen del modal de revisar caracterización (rol sm). Devuelve nil
// si no hay ninguna o si el form_data no es legible (el modal degrada con "—").
func (c *CaseTaskController) lookupCaracterizacionResumen(referralID string) gin.H {
	if strings.TrimSpace(referralID) == "" {
		return nil
	}
	var raw string
	c.svc.GetDB().Raw(`
		SELECT COALESCE(form_data::text, '')
		FROM salvia.case_task
		WHERE emergency_measure_referral_id::text = ?
		  AND type = ?
		  AND status = ?
		  AND COALESCE(form_data->>'resultado', 'caracterizado') = 'caracterizado'
		  AND deleted_at IS NULL
		ORDER BY completed_at DESC NULLS LAST, created_at DESC
		LIMIT 1
	`, referralID, models.CaseTaskTypeEntrevistaCaracterizacion, models.CaseTaskStatusDone).Scan(&raw)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var fd map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &fd); err != nil {
		return nil
	}
	out := gin.H{}
	for _, k := range []string{"hallazgos", "planAccion", "enlaceCruzRoja", "enlaceDeclaracion", "submissionId"} {
		if v, ok := fd[k].(string); ok && strings.TrimSpace(v) != "" {
			out[k] = strings.TrimSpace(v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// lookupCaracterizacionHeader resuelve los datos de cabecera que el modal de la
// entrevista de caracterización (rol am) muestra en el PASO 1: nombre de la
// víctima, código del caso (victim_case_i_code, el "SAL-xxx") y la fecha del
// contacto efectivo. El nombre/código salen de salvia.victim_case (unido por
// case_id = victim_case_i_code). La fecha de contacto efectivo se toma de la
// última tarea intentar_contacto_3x3 en Done cuyo form_data->>'contesto' = 'si'
// de esa remisión (se usa completed_at). Es best-effort: cualquier campo que no
// se encuentre vuelve "" y el modal degrada con un placeholder razonable.
func (c *CaseTaskController) lookupCaracterizacionHeader(caseID, referralID string) gin.H {
	out := gin.H{}
	if strings.TrimSpace(caseID) != "" {
		var row struct {
			Name string `gorm:"column:victim_name"`
			Code string `gorm:"column:case_code"`
		}
		c.svc.GetDB().Raw(`
			SELECT TRIM(CONCAT(COALESCE(victim_case_victim_names, ''), ' ', COALESCE(victim_case_victim_last_names, ''))) AS victim_name,
			       COALESCE(victim_case_i_code, '') AS case_code
			FROM salvia.victim_case
			WHERE victim_case_i_code = ?
			LIMIT 1
		`, caseID).Scan(&row)
		if strings.TrimSpace(row.Name) != "" {
			out["victimName"] = row.Name
		}
		if strings.TrimSpace(row.Code) != "" {
			out["caseCode"] = row.Code
		}
	}
	if strings.TrimSpace(referralID) != "" {
		var contactDate string
		c.svc.GetDB().Raw(`
			SELECT COALESCE(TO_CHAR(completed_at, 'YYYY-MM-DD'), '')
			FROM salvia.case_task
			WHERE emergency_measure_referral_id::text = ?
			  AND type = ?
			  AND status = ?
			  AND form_data->>'contesto' = 'si'
			  AND deleted_at IS NULL
			ORDER BY completed_at DESC NULLS LAST, created_at DESC
			LIMIT 1
		`, referralID, models.CaseTaskTypeIntentarContacto3x3, models.CaseTaskStatusDone).Scan(&contactDate)
		if strings.TrimSpace(contactDate) != "" {
			out["contactoEfectivoFecha"] = contactDate
		}
	}
	return out
}

// lookupUserName resuelve el nombre completo de un usuario a partir de su icode.
// Devuelve "" si el icode está vacío o no se encuentra.
func (c *CaseTaskController) lookupUserName(userID string) string {
	if userID == "" {
		return ""
	}
	var name string
	c.svc.GetDB().Raw(`
		SELECT COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')
		FROM security.general_user gu
		JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		WHERE gu.general_user_i_code = ?
	`, userID).Scan(&name)
	return name
}

// taskToJSON arma el gin.H completo de una tarea, incluyendo el nombre del
// usuario asignado ya resuelto. Centraliza el shape para que GetByID y el
// listado devuelvan siempre el mismo conjunto de campos.
func (c *CaseTaskController) taskToJSON(t models.CaseTask, assignedUserName, entityName string) gin.H {
	result := gin.H{
		"id":                         t.ID,
		"caseId":                     t.CaseID,
		"category":                   t.Category,
		"type":                       t.Type,
		"description":                t.Description,
		"status":                     t.Status,
		"assignedUserId":             t.AssignedUserID,
		"assignedUserName":           assignedUserName,
		"assignedRole":               t.AssignedRole,
		"emergencyMeasureReferralId": t.EmergencyMeasureReferralID,
		"barrierId":                  t.BarrierID,
		"entityLetterId":             t.EntityLetterID,
		"entityCaseId":               t.EntityCaseID,
		"followUpId":                 t.FollowUpID,
		"result":                     t.Result,
		"formData":                   t.FormData,
		"completedAt":                t.CompletedAt,
		"createdAt":                  t.CreatedAt,
		"updatedAt":                  t.UpdatedAt,
	}
	if entityName != "" {
		result["entityName"] = entityName
	}
	// Medidas solicitadas de la remisión asociada (para el modal de revisar
	// caracterización): se exponen los labels legibles de salvia.emergency_measure.
	if t.EmergencyMeasureReferralID != nil && *t.EmergencyMeasureReferralID != "" {
		result["referralMeasures"] = c.lookupReferralMeasureLabels(*t.EmergencyMeasureReferralID)
		// Para la tarea aprobar_cotizaciones (rol sc): exponer los montos que Cruz
		// Roja cargó en la última cargar_cotizaciones (Done), { "<medida>": valor },
		// para que el modal arme el panel de resumen con su Total. Análogo a
		// referralMeasures; vía mínima sin endpoints nuevos.
		if t.Type == models.CaseTaskTypeAprobarCotizaciones {
			if cot := c.lookupCotizacionesCargadas(*t.EmergencyMeasureReferralID); cot != nil {
				result["cotizacionesCargadas"] = cot
			}
			// Comentario y link de cada medida (pestaña Medidas de emergencia).
			if det := c.lookupCotizacionesDetalle(*t.EmergencyMeasureReferralID); det != nil {
				result["cotizacionesDetalle"] = det
			}
		}
		// Para la tarea revisar_caracterizacion (rol sm): exponer lo que el agente
		// guardó en la última entrevista (hallazgos, plan, enlaces). Análogo a
		// cotizacionesCargadas.
		// También revisar_trazabilidad (rol sc): muestra el plan de acción real.
		if t.Type == models.CaseTaskTypeRevisarCaracterizacion || t.Type == models.CaseTaskTypeRevisarTrazabilidad {
			if res := c.lookupCaracterizacionResumen(*t.EmergencyMeasureReferralID); res != nil {
				result["caracterizacionResumen"] = res
			}
		}
		// Para la tarea entrevista_caracterizacion (rol am): exponer los datos de
		// cabecera del PASO 1 del modal (nombre de la víctima, código del caso y
		// fecha del contacto efectivo). Vía mínima, análoga a referralMeasures.
		if t.Type == models.CaseTaskTypeEntrevistaCaracterizacion {
			for k, v := range c.lookupCaracterizacionHeader(t.CaseID, *t.EmergencyMeasureReferralID) {
				result[k] = v
			}
		}
	}
	// Resolver sector y entidad de la barrera si tiene barrierId
	if t.BarrierID != nil && *t.BarrierID != "" {
		var barrierRow struct {
			Sector           string `gorm:"column:sector"`
			EntityBranchID   *int64 `gorm:"column:entity_branch_id"`
			EntityBranchName string `gorm:"column:entity_branch_name"`
		}
		c.svc.GetDB().Raw(`
			SELECT COALESCE(b.sector, '') AS sector,
			       b.entity_branch_id,
			       COALESCE(eb.entity_branch_name, '') AS entity_branch_name
			FROM salvia.barrier_v2 b
			LEFT JOIN salvia.entity_branch eb ON eb.entity_branch_id = b.entity_branch_id
			WHERE b.id = ? LIMIT 1`, *t.BarrierID).Scan(&barrierRow)
		result["barrierSector"] = barrierRow.Sector
		result["barrierEntityBranchId"] = barrierRow.EntityBranchID
		result["barrierEntityName"] = barrierRow.EntityBranchName
	}
	return result
}

func (c *CaseTaskController) lookupEntityNames(entityCaseIDs []string) map[string]string {
	out := make(map[string]string)
	if len(entityCaseIDs) == 0 {
		return out
	}
	type row struct {
		ID   string `gorm:"column:id"`
		Name string `gorm:"column:entity_name"`
	}
	var rows []row
	c.svc.GetDB().Raw(`
		SELECT ec.id, COALESCE(e.entity_name, '') AS entity_name
		FROM salvia.entity_case ec
		JOIN salvia.entity_branch eb ON eb.entity_branch_id = ec.entity_branch_id
		JOIN salvia.entity e ON e.entity_id = eb.entity_id
		WHERE ec.id IN ?
	`, entityCaseIDs).Scan(&rows)
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out
}

func (c *CaseTaskController) entityNameForTask(t models.CaseTask) string {
	if t.EntityCaseID == nil || *t.EntityCaseID == "" {
		return ""
	}
	return c.lookupEntityNames([]string{*t.EntityCaseID})[*t.EntityCaseID]
}

// enrichTaskWithName enriquece una tarea individual con el nombre del usuario
// asignado. Usado por GetByID — vistas de detalle como case-task-history
// necesitan "todos los datos" de una sola tarea, incluyendo el nombre legible.
func (c *CaseTaskController) enrichTaskWithName(t models.CaseTask) gin.H {
	return c.taskToJSON(t, c.lookupUserName(t.AssignedUserID), c.entityNameForTask(t))
}

// enrichTasksWithNames agrega el nombre del usuario asignado a cada tarea.
// Resuelve los nombres en batch (una consulta por icode único) para evitar
// N+1 queries cuando el listado tiene muchas tareas del mismo agente.
func (c *CaseTaskController) enrichTasksWithNames(tasks []models.CaseTask) []gin.H {
	// Recolectar IDs únicos
	idsMap := make(map[string]bool)
	ecIDsMap := make(map[string]bool)
	for _, t := range tasks {
		if t.AssignedUserID != "" {
			idsMap[t.AssignedUserID] = true
		}
		if t.EntityCaseID != nil && *t.EntityCaseID != "" {
			ecIDsMap[*t.EntityCaseID] = true
		}
	}

	// Resolver nombres
	namesMap := make(map[string]string)
	for id := range idsMap {
		if name := c.lookupUserName(id); name != "" {
			namesMap[id] = name
		}
	}

	ecIDs := make([]string, 0, len(ecIDsMap))
	for id := range ecIDsMap {
		ecIDs = append(ecIDs, id)
	}
	entityNames := c.lookupEntityNames(ecIDs)

	// Construir response enriquecido
	var result []gin.H
	for _, t := range tasks {
		entityName := ""
		if t.EntityCaseID != nil {
			entityName = entityNames[*t.EntityCaseID]
		}
		result = append(result, c.taskToJSON(t, namesMap[t.AssignedUserID], entityName))
	}
	if result == nil {
		result = []gin.H{}
	}
	return result
}
