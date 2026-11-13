// Package controller — case_detail_controller.go
// Controlador HTTP para la pantalla de detalle de caso (rol sv).
//
// ARQUITECTURA:
//
//	main.go → RegisterRoutes → CaseDetailGET (fachada HTML)
//	main.go → GET /api/v1/casos/:id/detalle → GetByID (API JSON)
//
// La ruta HTML vive en MainRouter.go (sistema de fachadas existente).
// La ruta API JSON se registra aquí con RegisterRoutes.
package controller

import (
	"bitsflow/common/utils"
	internaldb "bitsflow/internal/db"
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"bitsflow/salvia/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// entidadMecanismoRoles — roles externos (entidad, mecanismo) sin visibilidad sobre la
// gestión interna de SALVIA en el detalle de caso (Timeline, Derivaciones, Tareas, Seguimientos).
//
// "mc" es el rol del mecanismo articulador (models.ArticulatingMechanismRoleCode) y
// entra acá porque Casos Mecanismo abre esta misma pantalla
// (/salvia/casos/:id/detalle, ver casos-mecanismo.js).
var entidadMecanismoRoles = map[string]bool{"et": true, "mn": true, "mc": true}

// stripInternalCaseData oculta, a nivel de backend, los datos de gestión interna de SALVIA
// (Derivaciones y Seguimientos) del payload de detalle de caso cuando el usuario autenticado
// tiene rol de entidad o mecanismo. Gestión Institucional (Barriers), Timeline resumen de
// "Hechos del caso" e Info General se dejan intactos: solo lo listado en la DoD se restringe.
func stripInternalCaseData(ctx *gin.Context, detail *repository.CaseDetailData) {
	sessionID, _ := sessions.Default(ctx).Get("userData").(string)
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		return
	}
	applyEntidadMecanismoRestriction(detail, s.CurrentRole)
}

// applyEntidadMecanismoRestriction oculta Derivaciones (EmergencyMeasures,
// PsychosocialSupports, EconomicStabilizations) y Seguimientos (FollowUp, Entries,
// FollowUpsV2) cuando role es entidad o mecanismo. Deja intactos Case/Form1/Form2,
// Barriers (Gestión Institucional) y TimelineEvents (usado por Info General).
func applyEntidadMecanismoRestriction(detail *repository.CaseDetailData, role string) {
	if !entidadMecanismoRoles[role] {
		return
	}
	detail.FollowUp = nil
	detail.Entries = nil
	detail.FollowUpsV2 = nil
	detail.EmergencyMeasures = nil
	detail.PsychosocialSupports = nil
	detail.EconomicStabilizations = nil
}

// agentRoleCodesDefault — roles al listar agentes por equipo (M-02 reasignar-casos-modal).
// Para incluir operadores 'op', agregar "op" a este slice o pasar ?role=op en la query.
var agentRoleCodesDefault = []string{"ro"}

// teamVariantsForQuery normaliza equipos con variantes de capitalización en BD.
func teamVariantsForQuery(team string) []string {
	team = strings.TrimSpace(team)
	if team == "" {
		return nil
	}
	switch strings.ToLower(team) {
	case "riesgo alto":
		return []string{"Riesgo alto", "Riesgo Alto"}
	case "riesgo bajo":
		return []string{"Riesgo bajo", "Riesgo Bajo"}
	default:
		return []string{team}
	}
}

type CaseDetailController struct {
	svc          service.CaseDetailService
	timelineRepo repository.CaseTimelineEventRepository
	cierreSvc    service.CasoCierreService
}

func NewCaseDetailController(svc service.CaseDetailService, timelineRepo repository.CaseTimelineEventRepository, cierreSvc service.CasoCierreService) *CaseDetailController {
	return &CaseDetailController{svc: svc, timelineRepo: timelineRepo, cierreSvc: cierreSvc}
}

// RegisterRoutes registra el endpoint JSON en /api/v1.
//
//	GET /api/v1/casos/:id/detalle
//	GET /api/v1/operadores
//	GET /api/v1/reportes/:icode/timeline-events   (historial de un reporte — WP-1 T5)
func (c *CaseDetailController) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/casos/:id/detalle", c.GetByID)
	rg.GET("/operadores", c.GetOperadores)
	rg.GET("/agentes-ro", c.GetAgentesRO)
	rg.GET("/equipo-operadores", c.GetOperadoresByTeam)
	rg.POST("/casos/:id/seguimiento", c.CrearSeguimiento)
	rg.POST("/casos/:id/timeline", c.AddTimelineEvent)
	rg.GET("/casos/:id/timeline-events", c.GetTimelineEvents)
	rg.GET("/reportes/:icode/timeline-events", c.GetReportTimelineEvents)
	rg.GET("/casos/:id/enlaces", c.GetEnlacesDepartamento)
	rg.GET("/casos/:id/barreras-activas", c.GetBarrerasActivasCaso)
	rg.POST("/casos/:id/reasignar", c.ReasignarCaso)
	rg.POST("/casos/:id/reabrir", c.ReabrirCaso)
	rg.PUT("/seguimiento/:segId/reasignar", c.ReassignFollowUp)
	rg.PUT("/seguimiento/:segId/editar", c.EditFollowUp)
}

// GetByID responde con el detalle completo del caso en JSON.
func (c *CaseDetailController) GetByID(ctx *gin.Context) {
	icode := ctx.Param("id")
	detail, err := c.svc.GetDetail(ctx.Request.Context(), icode)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidICode):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "icode inválido"})
		case errors.Is(err, service.ErrCaseNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "caso no encontrado"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno"})
		}
		return
	}
	stripInternalCaseData(ctx, detail)
	ctx.JSON(http.StatusOK, detail)
}

// GetOperadores devuelve la lista de operadores (rol "op") para el dropdown de asignación.
func (c *CaseDetailController) GetOperadores(ctx *gin.Context) {
	team := ctx.Query("team")
	type OperadorResult struct {
		ICode    string `json:"icode" gorm:"column:general_user_i_code"`
		FullName string `json:"fullName" gorm:"column:full_name"`
		Team     string `json:"team" gorm:"column:general_user_team"`
	}
	var results []OperadorResult
	var err error
	err = internaldb.WithRetry(func() error {
		results = nil
		if team != "" {
			return c.svc.GetDB().Raw(`
				SELECT DISTINCT gu.general_user_i_code,
					   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names as full_name,
					   gu.general_user_team
				FROM security.general_user gu
				JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
				JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
				JOIN security.role r ON r.role_id = rr.role_id
				WHERE r.role_code = 'ro' AND gu.general_user_status = 'e' AND gu.general_user_team = ?
				ORDER BY full_name ASC`, team).Scan(&results).Error
		}
		return c.svc.GetDB().Raw(`
			SELECT DISTINCT gu.general_user_i_code,
				   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names as full_name,
				   gu.general_user_team
			FROM security.general_user gu
			JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
			JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
			JOIN security.role r ON r.role_id = rr.role_id
			WHERE r.role_code = 'ro' AND gu.general_user_status = 'e'
			ORDER BY full_name ASC`).Scan(&results).Error
	})
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if results == nil {
		results = []OperadorResult{}
	}
	ctx.JSON(200, results)
}

// GetAgentesRO devuelve usuarios con rol "ro" (para nuevo seguimiento y reasignar seguimiento).
func (c *CaseDetailController) GetAgentesRO(ctx *gin.Context) {
	team := ctx.Query("team")
	type OperadorResult struct {
		ICode    string `json:"icode" gorm:"column:general_user_i_code"`
		FullName string `json:"fullName" gorm:"column:full_name"`
		Team     string `json:"team" gorm:"column:general_user_team"`
	}
	var results []OperadorResult
	var err error
	err = internaldb.WithRetry(func() error {
		results = nil
		if team != "" {
			return c.svc.GetDB().Raw(`
				SELECT DISTINCT gu.general_user_i_code,
					   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names as full_name,
					   gu.general_user_team
				FROM security.general_user gu
				JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
				JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
				JOIN security.role r ON r.role_id = rr.role_id
				WHERE r.role_code = 'ro' AND gu.general_user_status = 'e' AND gu.general_user_team = ?
				ORDER BY full_name ASC`, team).Scan(&results).Error
		}
		return c.svc.GetDB().Raw(`
			SELECT DISTINCT gu.general_user_i_code,
				   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names as full_name,
				   gu.general_user_team
			FROM security.general_user gu
			JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
			JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
			JOIN security.role r ON r.role_id = rr.role_id
			WHERE r.role_code = 'ro' AND gu.general_user_status = 'e'
			ORDER BY full_name ASC`).Scan(&results).Error
	})
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if results == nil {
		results = []OperadorResult{}
	}
	ctx.JSON(200, results)
}

// GetOperadoresByTeam devuelve agentes activos filtrados por team.
// Query opcional: ?team=...&role=ro (&role=op para habilitar operadores en el futuro).
func (c *CaseDetailController) GetOperadoresByTeam(ctx *gin.Context) {
	team := ctx.Query("team")
	roleCodes := ctx.QueryArray("role")
	if len(roleCodes) == 0 {
		roleCodes = agentRoleCodesDefault
	}

	type OperadorResult struct {
		ICode     string `json:"icode" gorm:"column:general_user_i_code"`
		FullName  string `json:"fullName" gorm:"column:full_name"`
		Team      string `json:"team" gorm:"column:general_user_team"`
		Names     string `json:"names" gorm:"column:general_user_profile_names"`
		LastNames string `json:"lastNames" gorm:"column:general_user_profile_last_names"`
	}

	var results []OperadorResult
	query := `
		SELECT DISTINCT gu.general_user_i_code,
			   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names as full_name,
			   gu.general_user_team,
			   gup.general_user_profile_names,
			   gup.general_user_profile_last_names
		FROM security.general_user gu
		JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role r ON r.role_id = rr.role_id
		WHERE r.role_code IN ?
		  AND gu.general_user_status = 'e'
	`
	args := []interface{}{roleCodes}
	if team != "" {
		teamVariants := teamVariantsForQuery(team)
		query += " AND gu.general_user_team IN ?"
		args = append(args, teamVariants)
	}
	query += " ORDER BY full_name ASC"

	internaldb.WithRetry(func() error {
		results = nil
		return c.svc.GetDB().Raw(query, args...).Scan(&results).Error
	})

	if results == nil {
		results = []OperadorResult{}
	}

	type FrontendUser struct {
		ICode    string `json:"icode"`
		FullName string `json:"fullName"`
		Team     string `json:"team"`
	}
	var output []FrontendUser
	for _, r := range results {
		output = append(output, FrontendUser{
			ICode:    r.ICode,
			FullName: r.FullName,
			Team:     r.Team,
		})
	}
	if output == nil {
		output = []FrontendUser{}
	}
	ctx.JSON(200, output)
}

// CrearSeguimiento crea un registro básico en follow_up_v2.
// POST /api/v1/casos/:id/seguimiento
func (c *CaseDetailController) CrearSeguimiento(ctx *gin.Context) {
	caseICode := ctx.Param("id")

	var body struct {
		AgentID       string `json:"agent_id"       binding:"required"`
		ScheduledDate string `json:"scheduled_date"  binding:"required"`
		Notas         string `json:"notas"`
		CreatedBy     string `json:"created_by"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	followUp, err := c.svc.CreateFollowUp(ctx.Request.Context(), caseICode, body.AgentID, body.ScheduledDate, body.Notas, body.CreatedBy)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, followUp)
}

// AddTimelineEvent registra un evento en el timeline del caso.
// POST /api/v1/casos/:id/timeline
func (c *CaseDetailController) AddTimelineEvent(ctx *gin.Context) {
	caseICode := ctx.Param("id")
	var body struct {
		EventType   string `json:"event_type"   binding:"required"`
		Description string `json:"description"  binding:"required"`
		ActorName   string `json:"actor_name"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.svc.AddTimelineEvent(ctx.Request.Context(), caseICode, body.EventType, body.Description, "", body.ActorName); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"ok": true})
}

// GetTimelineEvents retorna los eventos del timeline de un caso con el nombre del actor resuelto.
// GET /api/v1/casos/:id/timeline-events?barrierId=xxx
func (c *CaseDetailController) GetTimelineEvents(ctx *gin.Context) {
	caseID    := ctx.Param("id")
	barrierID := ctx.Query("barrierId")
	psychosocialID := ctx.Query("psychosocialId")

	// La pestaña Timeline (sin barrierId/psychosocialId) es gestión interna de SALVIA,
	// oculta para entidad/mecanismo. El timeline embebido en Gestión Institucional o en
	// una remisión psicosocial específica (con barrierId/psychosocialId) sigue disponible.
	if barrierID == "" && psychosocialID == "" {
		sessionID, _ := sessions.Default(ctx).Get("userData").(string)
		if s, err := utils.GetCommonSession(sessionID); err == nil && entidadMecanismoRoles[s.CurrentRole] {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para acceder a este recurso"})
			return
		}
	}

	events, err := c.timelineRepo.GetByCaseID(ctx.Request.Context(), caseID, barrierID, psychosocialID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al cargar eventos del timeline"})
		return
	}
	ctx.JSON(http.StatusOK, events)
}

// GetReportTimelineEvents retorna el historial (timeline) de un reporte, el más
// reciente primero, con el nombre del actor resuelto. Solo op y sv, igual que el
// modal de gestión del reporte (permiso manage_victim_contacts).
// GET /api/v1/reportes/:icode/timeline-events
func (c *CaseDetailController) GetReportTimelineEvents(ctx *gin.Context) {
	if requireVictimContactsAccess(ctx) == nil {
		return // requireVictimContactsAccess ya escribió el 401
	}
	events, err := c.timelineRepo.GetByVictimContactID(ctx.Request.Context(), ctx.Param("icode"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al cargar el historial del reporte"})
		return
	}
	ctx.JSON(http.StatusOK, events)
}

// GetEnlacesDepartamento devuelve los enlaces territoriales (rol 'en') del
// departamento al que pertenece el caso, resuelto vía victim_case → town → city
// → department. Lo usa el modal "Decisiones del Comité" (Activar Enlace): si hay
// más de uno, muestra un dropdown para elegir.
// GET /api/v1/casos/:id/enlaces
func (c *CaseDetailController) GetEnlacesDepartamento(ctx *gin.Context) {
	caseICode := ctx.Param("id")
	type EnlaceResult struct {
		ICode    string `json:"icode" gorm:"column:general_user_i_code"`
		FullName string `json:"fullName" gorm:"column:full_name"`
	}
	var results []EnlaceResult
	// Resuelve el departamento del caso y busca los enlaces 'en' cuyo departamento
	// (por su municipio de perfil) coincide con el del caso.
	err := c.svc.GetDB().WithContext(ctx.Request.Context()).Raw(`
		WITH caso_dept AS (
			SELECT ci.department_id AS department_id
			FROM salvia.victim_case vc
			JOIN security.town t ON t.town_code = vc.victim_case_victim_town_code
			JOIN security.city ci ON ci.city_id = t.city_id
			WHERE vc.victim_case_i_code = ?
			LIMIT 1
		)
		SELECT DISTINCT gu.general_user_i_code,
			   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names AS full_name
		FROM security.general_user gu
		JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		JOIN security.town et ON et.town_code = gup.general_user_profile_town
		JOIN security.city eci ON eci.city_id = et.city_id
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role r ON r.role_id = rr.role_id
		JOIN caso_dept cd ON cd.department_id = eci.department_id
		WHERE r.role_code = 'en'
		  AND gu.general_user_status = 'e'
		ORDER BY full_name ASC`, caseICode).Scan(&results).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al cargar enlaces del departamento"})
		return
	}
	if results == nil {
		results = []EnlaceResult{}
	}
	ctx.JSON(http.StatusOK, results)
}

// GetBarrerasActivasCaso devuelve las barreras activas (abiertas o en gestión)
// del caso. Lo usa el selector opcional "¿Sobre qué barrera es?" del modal
// "Decisiones del Comité" cuando la tarea no tiene barrera y se activa el enlace.
// GET /api/v1/casos/:id/barreras-activas
func (c *CaseDetailController) GetBarrerasActivasCaso(ctx *gin.Context) {
	caseICode := ctx.Param("id")
	type BarreraResult struct {
		ID          string `json:"id" gorm:"column:id"`
		Sector      string `json:"sector" gorm:"column:sector"`
		Description string `json:"description" gorm:"column:description"`
		Status      string `json:"status" gorm:"column:status"`
	}
	var results []BarreraResult
	err := c.svc.GetDB().WithContext(ctx.Request.Context()).Raw(`
		SELECT b.id::text AS id, COALESCE(b.sector, '') AS sector,
		       COALESCE(b.description, '') AS description, b.status
		FROM salvia.barrier_v2 b
		WHERE b.case_id = ?
		  AND b.deleted_at IS NULL
		  AND b.status IN (?, ?)
		ORDER BY b.created_at DESC`,
		caseICode, models.BarrierV2StatusOpen, models.BarrierV2StatusEnGestion,
	).Scan(&results).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al cargar las barreras del caso"})
		return
	}
	if results == nil {
		results = []BarreraResult{}
	}
	ctx.JSON(http.StatusOK, results)
}

// ReassignFollowUp actualiza el agent_id de un seguimiento.
// PUT /api/v1/seguimiento/:segId/reasignar
func (c *CaseDetailController) ReassignFollowUp(ctx *gin.Context) {
	segID := ctx.Param("segId")
	var body struct {
		AgentID string `json:"agent_id" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.svc.ReassignFollowUp(ctx.Request.Context(), segID, body.AgentID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// EditFollowUp actualiza la fecha y hora de un seguimiento.
// PUT /api/v1/seguimiento/:segId/editar
func (c *CaseDetailController) EditFollowUp(ctx *gin.Context) {
	segID := ctx.Param("segId")
	var body struct {
		ScheduledDate string `json:"scheduled_date" binding:"required"`
		ActorName     string `json:"actor_name"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.svc.EditFollowUpDate(ctx.Request.Context(), segID, body.ScheduledDate, body.ActorName); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// ReasignarCaso reasigna un caso a un nuevo operador usando GORM directamente.
// POST /api/v1/casos/:id/reasignar
func (c *CaseDetailController) ReasignarCaso(ctx *gin.Context) {
	caseICode := ctx.Param("id")
	var body struct {
		OperadorICode string `json:"operador_icode" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.svc.ReasignarCaso(ctx.Request.Context(), caseICode, body.OperadorICode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// ReabrirCaso pasa un caso cerrado (cd) a activo (ra). Solo el rol "sv" puede
// ejecutarlo — misma validación de sesión que ya usa case-entities
// (requireCaseDetailAccess, definido en entity_case_controller.go).
// POST /api/v1/casos/:id/reabrir
func (c *CaseDetailController) ReabrirCaso(ctx *gin.Context) {
	s := requireCaseDetailAccess(ctx)
	if s == nil {
		return
	}
	if s.CurrentRole != "sv" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "solo un supervisor puede reabrir el caso"})
		return
	}
	caseICode := ctx.Param("id")
	if c.cierreSvc == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "servicio de cierre no disponible"})
		return
	}
	if err := c.cierreSvc.ReabrirCaso(ctx.Request.Context(), caseICode, s.UserICode); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

