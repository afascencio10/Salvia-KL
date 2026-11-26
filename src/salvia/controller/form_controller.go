// Package controller expone los endpoints HTTP de Form y FormSection usando Gin.
package controller

import (
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	salvia_daos "bitsflow/salvia/dao"
	"bitsflow/salvia/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// ─── Form ─────────────────────────────────────────────────────────────────────
type FormController struct {
	svc               service.FormService
	victimCaseFormSvc service.VictimCaseFormService
}

func NewFormController(svc service.FormService, victimCaseFormSvc service.VictimCaseFormService) *FormController {
	return &FormController{svc: svc, victimCaseFormSvc: victimCaseFormSvc}
}

// RegisterRoutes registra las rutas de Form en el grupo /api/v1.
//
//	GET    /api/v1/forms
//	GET    /api/v1/forms/:id
//	POST   /api/v1/forms
//	PUT    /api/v1/forms/:id
//	DELETE /api/v1/forms/:id
//	GET    /api/v1/forms/:id/load?submissionId=<optional>
//	POST   /api/v1/forms/:id/load   { submissionId, formState }
//	GET    /api/v1/competences?sector=<q1>&institutions=<q3|q6|q9>
func (c *FormController) RegisterRoutes(rg *gin.RouterGroup) {
	forms := rg.Group("/forms")
	forms.GET("", c.List)
	forms.GET("/:id", c.GetByID)
	forms.POST("", c.Create)
	forms.PUT("/:id", c.Update)
	forms.DELETE("/:id", c.Delete)
	forms.GET("/:id/load", c.LoadForm)
	forms.POST("/:id/load", c.LoadForm)
	forms.POST("/saveSection", c.SaveSection)

	rg.GET("/testEndpoint", c.TestEndpoint)
	rg.GET("/victim-case-forms/:submissionId/result", c.GetVictimCaseFormResult)
	rg.GET("/victim-case-forms/enums", c.GetVictimCaseFormEnums)
	rg.GET("/competences", c.ListCompetences)
}

// TestEndpoint es un sandbox de pruebas.
//
//	?fn=getFormStructure&id=<formId>
//	?fn=getFormSubmission&id=<submissionId>
//	?fn=listSubmissions&id=<formId>
//	?fn=validateAnswers&submissionId=<submissionId>
//	?fn=checkVisibility&id=<formId>&submissionId=<submissionId>
//	(sin fn) → default de TestFunction
func (c *FormController) TestEndpoint(ctx *gin.Context) {
	fn := ctx.Query("fn")
	id := ctx.Query("id")
	submissionID := ctx.Query("submissionId")

	var (
		result interface{}
		err    error
	)

	switch fn {
	case "getFormStructure":
		result, err = c.svc.GetFormStructure(ctx.Request.Context(), id)
	case "getFormSubmission":
		result, err = c.svc.GetFormSubmission(ctx.Request.Context(), submissionID)
	default:
		result, err = c.svc.TestFunction(ctx.Request.Context(), fn, id, submissionID)
	}

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (c *FormController) List(ctx *gin.Context) {
	page := ginQueryInt(ctx, "page", 0)
	limit := ginQueryInt(ctx, "limit", 20)

	result, err := c.svc.List(ctx.Request.Context(), page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (c *FormController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	form, err := c.svc.GetByID(ctx.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrFormNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "formulario no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, form)
}

func (c *FormController) Create(ctx *gin.Context) {
	var body struct {
		Name        string `json:"name"        binding:"required"`
		Description string `json:"description" binding:"required"`
		Status      string `json:"status"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	form, err := c.svc.Create(ctx.Request.Context(), service.CreateFormInput{
		Name:        body.Name,
		Description: body.Description,
		Status:      body.Status,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusCreated, form)
}

func (c *FormController) Update(ctx *gin.Context) {
	id := ctx.Param("id")
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	form, err := c.svc.Update(ctx.Request.Context(), id, service.UpdateFormInput{
		Name:        body.Name,
		Description: body.Description,
		Status:      body.Status,
	})
	if err != nil {
		if errors.Is(err, service.ErrFormNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "formulario no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, form)
}

func (c *FormController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.svc.Delete(ctx.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrFormNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "formulario no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}

// LoadForm carga la estructura del form, la submission si existe, y la sección actual.
// GET  /api/v1/forms/:id/load?submissionId=<optional>&formState=<optional JSON>
// POST /api/v1/forms/:id/load  { "submissionId": "...", "formState": { ... } }
//
// El POST existe porque formState (departamentos, entidades y obligaciones) alarga
// la URL por encima del límite del proxy de pruebas y ese responde 414.
func (c *FormController) LoadForm(ctx *gin.Context) {
	submissionID := ctx.Query("submissionId")
	var formState map[string]interface{}
	if ctx.Request.Method == http.MethodPost {
		var body struct {
			SubmissionID string                 `json:"submissionId"`
			FormState    map[string]interface{} `json:"formState"`
		}
		if err := ctx.ShouldBindJSON(&body); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "cuerpo inválido: " + err.Error()})
			return
		}
		submissionID = body.SubmissionID
		formState = body.FormState
	} else if raw := ctx.Query("formState"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &formState); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "formState inválido: " + err.Error()})
			return
		}
	}
	result, err := c.svc.LoadForm(ctx.Request.Context(), ctx.Param("id"), submissionID, formState)
	if err != nil {
		if errors.Is(err, service.ErrFormNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "formulario no encontrado"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// SaveSection guarda las respuestas de una sección y retorna el LoadFormResult actualizado.
// POST /api/v1/forms/saveSection
func (c *FormController) SaveSection(ctx *gin.Context) {
	var body service.SaveSectionInput
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if body.FormID == "" || body.FormSectionID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "formId y formSectionId son requeridos"})
		return
	}

	// Inyectar actor desde la sesión del servidor y validar rol contra el formulario de seguimiento.
	if sessionID, ok := sessions.Default(ctx).Get("userData").(string); ok && sessionID != "" {
		if s, err := utils.GetCommonSession(sessionID); err == nil {
			body.ActorID = s.UserICode

			// El seguimiento es de solo lectura para profesional en Psicología (ps) y trabajador social (ts):
			// no pueden guardar respuestas del formulario "vivo" de seguimiento, sólo consultarlo.
			if body.FormID == service.SeguimientoFormID && (s.CurrentRole == "ps" || s.CurrentRole == "ts") {
				ctx.JSON(http.StatusForbidden, gin.H{"error": "el rol actual no tiene permiso para editar el seguimiento"})
				return
			}
		}
	}

	result, err := c.svc.SaveSection(ctx.Request.Context(), body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// GetVictimCaseFormResult (E-05): retorna las credenciales + caseId una vez
// que processVictimCaseSubmission (E-04) activó el caso. ready=false mientras
// el caso siga en Borrador o no exista.
func (c *FormController) GetVictimCaseFormResult(ctx *gin.Context) {
	submissionID := ctx.Param("submissionId")
	if submissionID == "" || c.victimCaseFormSvc == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "submissionId requerido"})
		return
	}
	result, err := c.victimCaseFormSvc.GetResult(ctx.Request.Context(), submissionID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !result.Ready {
		ctx.JSON(http.StatusAccepted, result)
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// GetVictimCaseFormEnums expone el catálogo salvia.victim_case_form2_enums
// (cargado en memoria al iniciar el servidor) como { label, value } por
// categoría, para que dinamic-form lo resuelva vía state_options_path
// ("enums.<categoria>"). Ver form-registro-caso-v2-data.md.
type enumOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func (c *FormController) GetVictimCaseFormEnums(ctx *gin.Context) {
	out := make(map[string][]enumOption, len(salvia_daos.VictimCaseForm2Enums))
	for category, rows := range salvia_daos.VictimCaseForm2Enums {
		opts := make([]enumOption, 0, len(rows))
		for _, r := range rows {
			opts = append(opts, enumOption{Label: r.VictimCaseForm2EnumsName, Value: r.VictimCaseForm2EnumsICode})
		}
		out[category] = opts
	}
	ctx.JSON(http.StatusOK, out)
}

// ListCompetences expone el catálogo de competencias (acciones institucionales)
// de las entidades como { label, value }, para que dinamic-form lo resuelva vía
// state_options_path en el repeater de barreras del formulario de seguimiento —
// el mismo mecanismo que ya usan Ciudad y Municipio de ese repeater.
//
//	GET /api/v1/competences?sector=salud&institutions=ips,eps
//
// sector es el valor de la pregunta de sector de la barrera (Q1) e institutions
// los de la pregunta "¿A qué institución acudió?" (Q3/Q6/Q9), separados por coma.
// Sin institución marcada devuelve las competencias de todo el sector.
//
// Sin sesión ni rol, igual que los demás catálogos de opciones del formulario
// (/victim-case-forms/enums, /locations/*): es normativa pública, no dato de caso.
func (c *FormController) ListCompetences(ctx *gin.Context) {
	institutions := make([]string, 0, 4)
	for _, raw := range strings.Split(ctx.Query("institutions"), ",") {
		if institution := strings.TrimSpace(raw); institution != "" {
			institutions = append(institutions, institution)
		}
	}
	ctx.JSON(http.StatusOK, salvia_config.CompetenceOptions(ctx.Query("sector"), institutions))
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func ginQueryInt(ctx *gin.Context, key string, defaultVal int) int {
	raw := ctx.Query(key)
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return defaultVal
	}
	return v
}
