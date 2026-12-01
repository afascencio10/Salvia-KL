// Package controller expone los endpoints HTTP de EntityCase (componente case-entities).
package controller

import (
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"bitsflow/salvia/service"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// EntityCaseController maneja las rutas REST de EntityCase — entidades
// relacionadas manualmente con un caso ("Gestión institucional").
type EntityCaseController struct {
	svc service.EntityCaseService
	// OtraSede crea o reutiliza la sede de «Otra ¿cuál?». Nil: esa opción
	// responde que no se pudo registrar la entidad.
	OtraSede service.OtraSedeResolver
}

func NewEntityCaseController(svc service.EntityCaseService) *EntityCaseController {
	return &EntityCaseController{svc: svc}
}

// entityCaseWriteRoles — roles que pueden agregar una entidad al caso.
// Más restrictivo que el acceso de lectura: cualquiera que vea la pantalla de
// Detalle del Caso puede ver/filtrar entidades, pero solo sv/op/ro/ad pueden agregar
// (ver DocsMD/Componentes/case-entities/case-entities-interface.md).
var entityCaseWriteRoles = map[string]bool{"sv": true, "op": true, "ro": true, "ad": true}

// requireCaseDetailAccess valida la sesión igual que las fachadas HTML
// (sessions.Default + utils.GetCommonSession) y exige el mismo permiso que ya
// protege la pantalla de Detalle del Caso ("get_case_detail_sv" en
// salvia_config.PermissionsByRole) — no una lista de roles propia, para que
// ambos se mantengan sincronizados automáticamente. Responde 401 JSON en vez
// de redirigir — el resto de /api/v1 en este repo no hace ningún chequeo de
// sesión (hallazgo reportado aparte); estos dos endpoints nuevos no replican
// ese hueco a sabiendas. Devuelve la sesión resuelta, o nil si ya respondió.
func requireCaseDetailAccess(ctx *gin.Context) *utils.CommonSession {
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
	if !utils.CheckPermission(salvia_config.PermissionsByRole, "get_case_detail_sv", s.CurrentRole, ctx) {
		return nil // CheckPermission ya escribió el 401
	}
	return s
}

// RegisterRoutes registra las rutas de EntityCase en el grupo /api/v1.
//
// Usa ":id" (no ":caseId") para el segmento de caso porque Gin exige que el
// nombre del wildcard sea el mismo en todas las rutas que comparten la misma
// posición del árbol — CaseDetailController ya registró "/casos/:id/..." en
// este mismo grupo; un nombre distinto aquí provoca panic en el arranque.
//
//	GET  /api/v1/casos/:id/entidades   → List
//	POST /api/v1/casos/:id/entidades   → Create
//	GET  /api/v1/casos/:id/obligaciones-resumen → ObligacionesResumen
//	GET  /api/v1/entity-cases          → ListByEntity (Casos Entidad)
//	GET  /api/v1/entity-cases/:entityCaseId/obligations → ListObligations
//	GET  /api/v1/entity-cases/:entityCaseId/detail → GetDetail
func (c *EntityCaseController) RegisterRoutes(rg *gin.RouterGroup) {
	casos := rg.Group("/casos/:id/entidades")
	casos.GET("", c.List)
	casos.POST("", c.Create)

	rg.GET("/casos/:id/obligaciones-resumen", c.ObligacionesResumen)
	rg.GET("/entity-cases", c.ListByEntity)
	rg.GET("/entity-cases/:entityCaseId/obligations", c.ListObligations)
	rg.GET("/entity-cases/:entityCaseId/detail", c.GetDetail)
}

// ObligacionesResumen — GET /api/v1/casos/:id/obligaciones-resumen
// Agregado de obligaciones (global + por sector + detalle) de todas las
// entidades del caso, para el componente case-gestion-institucional.
func (c *EntityCaseController) ObligacionesResumen(ctx *gin.Context) {
	if requireCaseDetailAccess(ctx) == nil {
		return
	}
	caseID := ctx.Param("id")
	result, err := c.svc.GetObligacionesResumen(ctx.Request.Context(), caseID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ListObligations — GET /api/v1/entity-cases/:entityCaseId/obligations?status=pendiente
// Checklist de entity_case_obligation (labels resueltos) + nombre de la organización.
func (c *EntityCaseController) ListObligations(ctx *gin.Context) {
	if requireCaseDetailAccess(ctx) == nil {
		return
	}
	entityCaseID := ctx.Param("entityCaseId")
	if entityCaseID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "entityCaseId requerido"})
		return
	}
	result, err := c.svc.ListObligations(ctx.Request.Context(), entityCaseID, ctx.Query("status"))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "relación entidad-caso no encontrada"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ListByEntity — GET /api/v1/entity-cases?document=&page=&pageSize=
// Listado paginado de Casos Entidad (rol et). Filtra por entity_branch_id de sesión.
func (c *EntityCaseController) ListByEntity(ctx *gin.Context) {
	s := requireCasosEntidadAccess(ctx)
	if s == nil {
		return
	}
	if s.EntityBranchId <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el usuario no tiene sede (entity_branch_id) asignada"})
		return
	}

	page := ginQueryInt(ctx, "page", 0)
	pageSize := ginQueryInt(ctx, "pageSize", 5)
	if pageSize <= 0 {
		pageSize = 5
	}

	result, err := c.svc.ListByEntity(ctx.Request.Context(), service.EntityCaseListFilter{
		EntityBranchID: s.EntityBranchId,
		Document:       ctx.Query("document"),
		Page:           page,
		PageSize:       pageSize,
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "la sede asignada no existe o no tiene entidad padre"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// List devuelve las entidades relacionadas con un caso.
//
//	GET /api/v1/casos/:id/entidades
func (c *EntityCaseController) List(ctx *gin.Context) {
	if requireCaseDetailAccess(ctx) == nil {
		return
	}
	caseID := ctx.Param("id")
	items, err := c.svc.ListByCase(ctx.Request.Context(), caseID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, items)
}

// Create asocia una sede de entidad (entity_branch) al caso. Si el cuerpo
// trae otra, primero crea o reutiliza la sede de la entidad genérica del sector.
//
//	POST /api/v1/casos/:id/entidades
//	Body: { "entityBranchId": 12, "objetivo": "...", "createdById": "icode" }
//	  o   { "otra": { "sector", "nombre", "departamento", "municipio", "ciudad" }, ... }
func (c *EntityCaseController) Create(ctx *gin.Context) {
	s := requireCaseDetailAccess(ctx)
	if s == nil {
		return
	}
	if !entityCaseWriteRoles[s.CurrentRole] {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para agregar entidades"})
		return
	}
	caseID := ctx.Param("id")

	var body struct {
		EntityBranchID int64    `json:"entityBranchId"`
		Objetivo       *string  `json:"objetivo"`
		Solicitud      *string  `json:"solicitud"`
		Radicado       *string  `json:"radicado"`
		CreatedByID    string   `json:"createdById" binding:"required"`
		ObligationIds  []string `json:"obligationIds"`
		// Acciones escritas a mano (la «Otra» del seguimiento): no están en el catálogo.
		CustomObligations []string `json:"customObligations"`
		Otra              *struct {
			Sector       string `json:"sector"`
			Nombre       string `json:"nombre"`
			Departamento string `json:"departamento"`
			Municipio    string `json:"municipio"`
			Ciudad       string `json:"ciudad"`
		} `json:"otra"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	branchID := body.EntityBranchID
	if body.Otra != nil {
		if c.OtraSede == nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar la entidad"})
			return
		}
		id, err := c.OtraSede.FindOrCreate(ctx.Request.Context(), service.OtraSedeInput{
			Sector:       body.Otra.Sector,
			Nombre:       body.Otra.Nombre,
			Departamento: body.Otra.Departamento,
			Municipio:    body.Otra.Municipio,
			Ciudad:       body.Otra.Ciudad,
		})
		if err != nil {
			log.Printf("[entity-case] otra sede: %v", err)
			if otraEsErrorDeDatos(err) {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo registrar la entidad. Revisa el nombre, el sector y el territorio."})
				return
			}
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar la entidad"})
			return
		}
		branchID = id
	}
	if branchID <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Selecciona una entidad"})
		return
	}

	ec, err := c.svc.Create(ctx.Request.Context(), service.CreateEntityCaseInput{
		CaseID:            caseID,
		EntityBranchID:    branchID,
		Objetivo:          body.Objetivo,
		Solicitud:         body.Solicitud,
		Radicado:          body.Radicado,
		CreatedByID:       body.CreatedByID,
		ObligationIds:     body.ObligationIds,
		CustomObligations: body.CustomObligations,
	})
	if err != nil {
		if errors.Is(err, service.ErrEntityCaseDuplicate) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "Esta entidad ya está asociada a este caso"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusCreated, ec)
}

// otraEsErrorDeDatos distingue un territorio o un nombre que no se puede
// guardar de un fallo al escribir en la base.
func otraEsErrorDeDatos(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "sin entidad genérica") ||
		strings.Contains(msg, "falta el nombre") ||
		strings.Contains(msg, "no tiene código DANE") ||
		strings.Contains(msg, "falta la ciudad")
}

// GetDetail — GET /api/v1/entity-cases/:entityCaseId/detail
// Devuelve el detalle completo de un entity_case (rol et).
func (c *EntityCaseController) GetDetail(ctx *gin.Context) {
	if requireCasosEntidadAccess(ctx) == nil {
		return
	}
	entityCaseID := ctx.Param("entityCaseId")
	if entityCaseID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "entityCaseId requerido"})
		return
	}

	detail, err := c.svc.GetEntityCaseDetail(ctx.Request.Context(), entityCaseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "relación caso-entidad no encontrada"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, detail)
}
