package controller

import (
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"bitsflow/salvia/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// EmergencyMeasureTrackingController expone la pestaña "Medidas de emergencia"
// del detalle de la remisión. Cada acción valida: sesión (401), rol permitido
// (403), remisión dentro del alcance del rol (404, mismo criterio que el
// detalle) y que la medida pertenezca a la remisión (404).
type EmergencyMeasureTrackingController struct {
	svc service.EmergencyMeasureTrackingService
}

func NewEmergencyMeasureTrackingController(svc service.EmergencyMeasureTrackingService) *EmergencyMeasureTrackingController {
	return &EmergencyMeasureTrackingController{svc: svc}
}

func (c *EmergencyMeasureTrackingController) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/emergency-measure-referrals/:id/medidas", c.List)
	rg.POST("/emergency-measure-referrals/:id/medidas/:measureId/comentarios", c.Comment)
	rg.PUT("/emergency-measure-referrals/:id/medidas/:measureId/avance", c.Progress)
	rg.POST("/emergency-measure-referrals/:id/medidas/:measureId/otorgar", c.Grant)
	rg.PUT("/emergency-measure-referrals/:id/medidas/:measureId/cotizacion", c.Quote)
	rg.POST("/emergency-measure-referrals/:id/medidas/enviar-cotizaciones", c.SendQuotes)
}

// trackingSession resuelve la sesión, exige el permiso y calcula la vista y la
// clave de alcance. Devuelve nil si ya respondió el error.
func trackingSession(ctx *gin.Context, permission string) (s *utils.CommonSession, vista, scopeKey string) {
	s = referralSession(ctx)
	if s == nil {
		return nil, "", ""
	}
	if !salvia_config.PermissionsByRole[permission][s.CurrentRole] {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para esta acción"})
		return nil, "", ""
	}
	v, _, ok := salvia_config.VistaRemisionesMedidas(s.CurrentRole)
	if !ok {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "este rol no tiene acceso a las medidas"})
		return nil, "", ""
	}
	return s, v, referralScopeKey(s, v)
}

func actorName(s *utils.CommonSession) string {
	name := strings.TrimSpace(s.Names + " " + s.LastNames)
	if name == "" {
		name = s.UserICode
	}
	return name
}

func writeTrackingErr(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrReferralNotFound), errors.Is(err, service.ErrMedidaNoEncontrada):
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrMedidaComentarioInvalido), errors.Is(err, service.ErrMedidaAvanceInvalido), errors.Is(err, service.ErrCotizacionInvalida):
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrMedidaConflicto), errors.Is(err, service.ErrCotizacionNoEnviada):
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al procesar las medidas de la remisión"})
	}
}

// List: GET /emergency-measure-referrals/:id/medidas (solo lectura; mismo permiso que el detalle).
func (c *EmergencyMeasureTrackingController) List(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "get_remision_medida_detalle")
	if s == nil {
		return
	}
	res, err := c.svc.List(ctx.Request.Context(), vista, key, ctx.Param("id"))
	if err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"items":      res.Items,
		"cotizacion": res.Cotizacion,
		"permisos": gin.H{
			"editarAvance": salvia_config.PermissionsByRole["edit_avance_medida_emergencia"][s.CurrentRole],
			"otorgar":      salvia_config.PermissionsByRole["otorgar_medida_emergencia"][s.CurrentRole],
			"comentar":     salvia_config.PermissionsByRole["comentar_medida_emergencia"][s.CurrentRole],
			"cotizar":      salvia_config.PermissionsByRole["cotizar_medida_emergencia"][s.CurrentRole],
		},
	})
}

// Comment: POST .../medidas/:measureId/comentarios. Roles am, cr, en.
func (c *EmergencyMeasureTrackingController) Comment(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "comentar_medida_emergencia")
	if s == nil {
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	if err := c.svc.AddComment(ctx.Request.Context(), vista, key, ctx.Param("id"), ctx.Param("measureId"), body.Text, s.UserICode, actorName(s)); err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"ok": true})
}

// Progress: PUT .../medidas/:measureId/avance. Roles am, cr, en, sv.
func (c *EmergencyMeasureTrackingController) Progress(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "edit_avance_medida_emergencia")
	if s == nil {
		return
	}
	var body struct {
		Percent *float64 `json:"percent"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	if err := c.svc.SetProgress(ctx.Request.Context(), vista, key, ctx.Param("id"), ctx.Param("measureId"), body.Percent, s.UserICode, actorName(s)); err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// Quote: PUT .../medidas/:measureId/cotizacion. Roles cr, sv. Valor obligatorio
// (0 permitido), comentario y link opcionales. 403 sin permiso, 409 si la remisión
// no está por cotizar o no hay tarea cargar_cotizaciones pendiente.
func (c *EmergencyMeasureTrackingController) Quote(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "cotizar_medida_emergencia")
	if s == nil {
		return
	}
	var body struct {
		Value   *float64 `json:"value"`
		Comment string   `json:"comment"`
		Link    string   `json:"link"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	if err := c.svc.SaveQuote(ctx.Request.Context(), vista, key, ctx.Param("id"), ctx.Param("measureId"), body.Value, body.Comment, body.Link, s.UserICode, actorName(s)); err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// SendQuotes: POST .../medidas/enviar-cotizaciones. Roles cr, sv. Completa la tarea
// cargar_cotizaciones (remisión por_cotizar -> por_aprobar_cotizaciones).
func (c *EmergencyMeasureTrackingController) SendQuotes(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "cotizar_medida_emergencia")
	if s == nil {
		return
	}
	if err := c.svc.SendQuotes(ctx.Request.Context(), vista, key, ctx.Param("id"), s.UserICode, actorName(s)); err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}

// Grant: POST .../medidas/:measureId/otorgar. Roles cr, sv; exige avance 100.
// Solo cambia el estado de esa medida: no toca la remisión ni las tareas.
func (c *EmergencyMeasureTrackingController) Grant(ctx *gin.Context) {
	s, vista, key := trackingSession(ctx, "otorgar_medida_emergencia")
	if s == nil {
		return
	}
	if err := c.svc.MarkGranted(ctx.Request.Context(), vista, key, ctx.Param("id"), ctx.Param("measureId"), s.UserICode, actorName(s)); err != nil {
		writeTrackingErr(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}
