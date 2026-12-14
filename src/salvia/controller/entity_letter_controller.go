// Package controller expone los endpoints HTTP de EntityLetter usando Gin.
package controller

import (
	"bitsflow/common/db"
	"bitsflow/common/utils"
	"bitsflow/internal/repository"
	"bitsflow/salvia/service"
	security_daos "bitsflow/security/dao"
	"errors"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// EntityLetterController maneja las rutas REST del recurso EntityLetter (oficios).
type EntityLetterController struct {
	svc service.EntityLetterService
}

func NewEntityLetterController(svc service.EntityLetterService) *EntityLetterController {
	return &EntityLetterController{svc: svc}
}

// RegisterRoutes registra todas las rutas de EntityLetter en el grupo /api/v1.
//
//	GET    /api/v1/entity-letters                      → List (paginado; filtros: state, caseId, barrierId, agentId, notificationUserId)
//	GET    /api/v1/entity-letters/:id                  → GetByID
//	POST   /api/v1/entity-letters                      → Create
//	PUT    /api/v1/entity-letters/:id                  → Update (campos opcionales)
//	DELETE /api/v1/entity-letters/:id                  → Delete (soft delete)
//	PUT    /api/v1/entity-letters/:id/state            → UpdateState (transición de estado)
//	GET    /api/v1/entity-letters/case/:caseId         → ListByCase
//	GET    /api/v1/entity-letters/barrier/:barrierId   → ListByBarrier
func (c *EntityLetterController) RegisterRoutes(rg *gin.RouterGroup) {
	letters := rg.Group("/entity-letters")

	letters.GET("", c.List)
	letters.POST("", c.Create)

	// Rutas de colecciones con prefijo fijo (deben ir ANTES de /:id)
	letters.GET("/case/:caseId", c.ListByCase)
	letters.GET("/barrier/:barrierId", c.ListByBarrier)

	// Rutas con parámetro dinámico
	letters.GET("/:id", c.GetByID)
	letters.GET("/:id/history", c.History)
	letters.PUT("/:id", c.Update)
	letters.DELETE("/:id", c.Delete)
	letters.PUT("/:id/state", c.UpdateState)
	letters.PUT("/:id/action", c.Action)
}

// ─── List ─────────────────────────────────────────────────────────────────────

// List devuelve oficios paginados con filtros opcionales por query string.
//
//	GET /api/v1/entity-letters?page=0&limit=5&agentId=...&state=...&identidad=...&entidad=...&numeroRadicado=...&manageableOnly=true
//
// Con agentId o notificationUserId + limit: respuesta paginada enriquecida { items, total, page, pageSize, stateCounts }.
// Con agentId o notificationUserId sin limit: respuesta legacy (array completo) para compatibilidad con oficios-list.
func (c *EntityLetterController) List(ctx *gin.Context) {
	page := ginQueryInt(ctx, "page", 0)
	limit := ginQueryInt(ctx, "limit", 20)

	state := ctx.Query("state")
	caseID := ctx.Query("caseId")
	barrierID := ctx.Query("barrierId")
	agentID := ctx.Query("agentId")
	notificationUserID := ctx.Query("notificationUserId")
	identidad := ctx.Query("identidad")
	entidad := ctx.Query("entidad")
	numeroRadicado := ctx.Query("numeroRadicado")
	manageableOnly := ctx.Query("manageableOnly") == "true"
	listAll := ctx.Query("listAll") == "true"
	mineOnly := ctx.Query("mineOnly") == "true"
	notificationAgentID := ctx.Query("notificationAgentId")
	if mineOnly {
		listAll = false
		if notificationAgentID == "" {
			notificationAgentID = agentID
		}
	}
	filterReview := ctx.Query("notificationUserIdReview")
	filterRadicado := ctx.Query("notificationUserIdRadicado")
	filterResponse := ctx.Query("notificationUserIdResponse")
	_, hasLimit := ctx.GetQuery("limit")

	switch {
	case (caseID != "" || barrierID != "") && ctx.Query("conAgentes") == "true":
		// Lleva nombres de funcionarios, así que exige sesión.
		if requireSession(ctx) == nil {
			return
		}
		filter := repository.EntityLetterListFilter{CaseID: caseID, BarrierID: barrierID, ListAll: true}
		// ponytail: tope de 500; un caso o barrera tiene unos pocos oficios
		result, err := c.svc.ListWithRelationsFiltered(ctx.Request.Context(), filter, 0, 500)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, result.Items)

	case caseID != "":
		items, err := c.svc.ListByCase(ctx.Request.Context(), caseID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, items)

	case barrierID != "":
		items, err := c.svc.ListByBarrier(ctx.Request.Context(), barrierID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, items)

	case agentID != "" || notificationUserID != "" || listAll || mineOnly:
		if hasLimit {
			filter := repository.EntityLetterListFilter{
				AgentID:                    agentID,
				NotificationUserID:         notificationUserID,
				ListAll:                    listAll,
				MineOnly:                   mineOnly,
				NotificationAgentID:        notificationAgentID,
				State:                      state,
				Identidad:                  identidad,
				Entidad:                    entidad,
				NumeroRadicado:             numeroRadicado,
				ManageableOnly:             manageableOnly,
				NotificationUserIDReview:   filterReview,
				NotificationUserIDRadicado: filterRadicado,
				NotificationUserIDResponse: filterResponse,
			}
			result, err := c.svc.ListWithRelationsFiltered(ctx.Request.Context(), filter, page, limit)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
				return
			}
			ctx.JSON(http.StatusOK, gin.H{
				"items":             result.Items,
				"total":             result.Total,
				"page":              result.Page,
				"pageSize":          result.PageSize,
				"stateCounts":       result.StateCounts,
			})
			return
		}

		// Legacy: sin limit → array completo enriquecido
		if agentID != "" {
			items, err := c.svc.ListByAgentWithRelations(ctx.Request.Context(), agentID)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
				return
			}
			ctx.JSON(http.StatusOK, items)
			return
		}
		items, err := c.svc.ListByNotificationUserWithRelations(ctx.Request.Context(), notificationUserID)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, items)

	case state != "":
		result, err := c.svc.ListByState(ctx.Request.Context(), state, page, limit)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, result)

	default:
		result, err := c.svc.List(ctx.Request.Context(), page, limit)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		ctx.JSON(http.StatusOK, result)
	}
}

// History devuelve la trazabilidad de un oficio. Lleva nombres y motivos, así que
// exige sesión de un rol de la pantalla de Notificaciones.
//
//	GET /api/v1/entity-letters/:id/history
func (c *EntityLetterController) History(ctx *gin.Context) {
	if requireSessionRole(ctx, map[string]bool{"op": true, "ro": true, "an": true, "sv": true, "ad": true}) == nil {
		return
	}
	rows, err := c.svc.History(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"items": rows})
}

// ─── GetByID ──────────────────────────────────────────────────────────────────

// GetByID devuelve un oficio por su UUID.
//
//	GET /api/v1/entity-letters/:id
func (c *EntityLetterController) GetByID(ctx *gin.Context) {
	letter, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrEntityLetterNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "oficio no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, letter)
}

// ─── Create ───────────────────────────────────────────────────────────────────

// Create crea un nuevo oficio en estado inicial "por_proyectar".
//
//	POST /api/v1/entity-letters
//	Body: { "barrierId": "...", "caseId": "...", "agentId": "...", "notificationUserId": "..." }
func (c *EntityLetterController) Create(ctx *gin.Context) {
	var body struct {
		BarrierID          string  `json:"barrierId"          binding:"required"`
		CaseID             string  `json:"caseId"             binding:"required"`
		AgentID            *string `json:"agentId"`
		NotificationUserID *string `json:"notificationUserId"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	letter, err := c.svc.Create(ctx.Request.Context(), service.CreateEntityLetterInput{
		BarrierID:          body.BarrierID,
		CaseID:             body.CaseID,
		AgentID:            body.AgentID,
		NotificationUserID: body.NotificationUserID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusCreated, letter)
}

// ─── Update ───────────────────────────────────────────────────────────────────

// Update actualiza los campos opcionales de un oficio (sin cambiar el estado).
// Solo se actualizan los campos que vienen en el body (patch semántico).
//
//	PUT /api/v1/entity-letters/:id
//	Body: { "agentId": "...", "notificationUserId": "...", "reviewBy": "...", "radicadoBy": "...", "registerBy": "..." }
func (c *EntityLetterController) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	var body struct {
		AgentID            *string `json:"agentId"`
		NotificationUserID *string `json:"notificationUserId"`
		ReviewBy           *string `json:"reviewBy"`
		RadicadoBy         *string `json:"radicadoBy"`
		RegisterBy         *string `json:"registerBy"`
		Entidad            *string `json:"entidad"`
		Nivel              *string `json:"nivel"`
		UrlKofax           *string `json:"urlKofax"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	letter, err := c.svc.Update(ctx.Request.Context(), id, service.UpdateEntityLetterInput{
		AgentID:            body.AgentID,
		NotificationUserID: body.NotificationUserID,
		ReviewBy:           body.ReviewBy,
		RadicadoBy:         body.RadicadoBy,
		RegisterBy:         body.RegisterBy,
		Entidad:            body.Entidad,
		Nivel:              body.Nivel,
		UrlKofax:           body.UrlKofax,
	})
	if err != nil {
		if errors.Is(err, service.ErrEntityLetterNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "oficio no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, letter)
}

// ─── Delete ───────────────────────────────────────────────────────────────────

// Delete realiza un soft-delete del oficio.
//
//	DELETE /api/v1/entity-letters/:id
func (c *EntityLetterController) Delete(ctx *gin.Context) {
	if err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		if errors.Is(err, service.ErrEntityLetterNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "oficio no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}

// ─── UpdateState ──────────────────────────────────────────────────────────────

// UpdateState ejecuta una transición de estado validada.
// Si la transición no está permitida devuelve 422 con el error de dominio.
//
//	PUT /api/v1/entity-letters/:id/state
//	Body: { "state": "para_revisar", "userId": "uuid-del-agente" }
func (c *EntityLetterController) UpdateState(ctx *gin.Context) {
	if supervisorCannotManage(ctx) {
		return
	}
	id := ctx.Param("id")

	var body struct {
		State  string `json:"state"  binding:"required"`
		UserID string `json:"userId"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	letter, err := c.svc.UpdateState(ctx.Request.Context(), id, service.UpdateStateInput{
		State:  body.State,
		UserID: body.UserID,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEntityLetterNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "oficio no encontrado"})
		case errors.Is(err, service.ErrEntityLetterInvalidState):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		}
		return
	}
	ctx.JSON(http.StatusOK, letter)
}

// ─── ListByCase ───────────────────────────────────────────────────────────────

// ListByCase devuelve todos los oficios de un caso específico.
//
//	GET /api/v1/entity-letters/case/:caseId
func (c *EntityLetterController) ListByCase(ctx *gin.Context) {
	items, err := c.svc.ListByCase(ctx.Request.Context(), ctx.Param("caseId"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, items)
}

// ─── ListByBarrier ────────────────────────────────────────────────────────────

// ListByBarrier devuelve todos los oficios de una barrera específica.
//
//	GET /api/v1/entity-letters/barrier/:barrierId
func (c *EntityLetterController) ListByBarrier(ctx *gin.Context) {
	items, err := c.svc.ListByBarrier(ctx.Request.Context(), ctx.Param("barrierId"))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, items)
}

// ─── Action ───────────────────────────────────────────────────────────────────

// Action ejecuta la acción de un modal de gestión (actualiza campos + transición de estado).
// Es el endpoint unificado para todos los modales; el campo "action" determina qué lógica aplicar.
//
//	PUT /api/v1/entity-letters/:id/action
//	Body proyectar: { "action": "proyectar", "userId": "...", "nivel": "...", "entidad": "...", "urlKofax": "..." }
func (c *EntityLetterController) Action(ctx *gin.Context) {
	if supervisorCannotManage(ctx) {
		return
	}
	id := ctx.Param("id")

	var body struct {
		Action   string  `json:"action"              binding:"required"`
		UserID   string  `json:"userId"`
		Nivel    *string `json:"nivel"`
		Entidad  *string `json:"entidad"`
		UrlKofax *string `json:"urlKofax"`
		Priority *string `json:"priority"`
		// Campos nuevos del modal proyectar v2
		EntityBranchID     *int64  `json:"entityBranchId"`
		EntityName         *string `json:"entityName"`
		DepartmentID       *string `json:"departmentId"`
		CityID             *string `json:"cityId"`
		TownID             *string `json:"townId"`
		OfficialDependency *string `json:"officialDependency"`
		Subject            *string `json:"subject"`
		// Campos radicar / revisar / respuesta
		AsuntoRadicado   *string `json:"asuntoRadicado"`
		CorreoEntidad    *string `json:"correoEntidad"`
		NumeroRadicado   *string `json:"numeroRadicado"`
		ReasonCorrection *string `json:"reasonCorrection"`
		ResponseDate     *string `json:"responseDate"`
		CorreoRemitente  *string `json:"correoRemitente"`
		AsuntoRespuesta  *string `json:"asuntoRespuesta"`
		ResponseReviewBy *string `json:"responseReviewBy"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if body.Action == "radicar" {
		userICode, ok := sessionUserCanRadicar(ctx)
		if !ok {
			return
		}
		body.UserID = userICode
	}

	letter, err := c.svc.PerformAction(ctx.Request.Context(), id, service.ActionInput{
		Action:             body.Action,
		UserID:             body.UserID,
		Nivel:              body.Nivel,
		Entidad:            body.Entidad,
		UrlKofax:           body.UrlKofax,
		Priority:           body.Priority,
		EntityBranchID:     body.EntityBranchID,
		EntityName:         body.EntityName,
		DepartmentID:       body.DepartmentID,
		CityID:             body.CityID,
		TownID:             body.TownID,
		OfficialDependency: body.OfficialDependency,
		Subject:            body.Subject,
		AsuntoRadicado:     body.AsuntoRadicado,
		CorreoEntidad:      body.CorreoEntidad,
		NumeroRadicado:     body.NumeroRadicado,
		ReasonCorrection:   body.ReasonCorrection,
		ResponseDate:       body.ResponseDate,
		CorreoRemitente:    body.CorreoRemitente,
		AsuntoRespuesta:    body.AsuntoRespuesta,
		ResponseReviewBy:   body.ResponseReviewBy,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEntityLetterNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "oficio no encontrado"})
		case errors.Is(err, service.ErrEntityLetterInvalidState):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}
	ctx.JSON(http.StatusOK, letter)
}

// supervisorCannotManage responde 403 cuando la sesión es del supervisor.
// El rol sv consulta la pantalla y no puede cambiar el estado de un oficio.
// Sin sesión no bloquea: el resto de roles conserva el comportamiento actual.
func supervisorCannotManage(ctx *gin.Context) bool {
	sessionID, valid := sessions.Default(ctx).Get("userData").(string)
	if !valid || sessionID == "" {
		return false
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil || s == nil {
		return false
	}
	if s.CurrentRole != "sv" {
		return false
	}
	ctx.JSON(http.StatusForbidden, gin.H{"error": "el supervisor solo puede consultar oficios"})
	return true
}

// sessionUserCanRadicar exige sesión y el flag general_user_can_radicar del usuario logueado.
// Si responde, devuelve false y el caller no debe continuar.
func sessionUserCanRadicar(ctx *gin.Context) (string, bool) {
	sessionID, valid := sessions.Default(ctx).Get("userData").(string)
	if !valid || sessionID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return "", false
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil || s == nil || s.UserICode == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return "", false
	}

	conn := &db.ConnData{}
	defer db.ReleaseConnection(conn)
	clientCfg := utils.LoadDBCLientConfig()
	serverCfg := db.DBServerConfig{PoolSize: db.DefaultPoolSize}
	can, err := security_daos.GeneralUserCanRadicarByICode(s.UserICode, conn, &clientCfg, &serverCfg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return "", false
	}
	if !can {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su usuario no tiene permiso para radicar"})
		return "", false
	}
	return s.UserICode, true
}
