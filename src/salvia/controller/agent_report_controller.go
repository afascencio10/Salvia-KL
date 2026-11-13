// Package controller — agent_report_controller.go
// Matriz de casos por agente de seguimiento. Solo el rol sv.
package controller

import (
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"bitsflow/salvia/service"
	"errors"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// AgentReportController maneja GET /api/v1/reporte-agentes.
type AgentReportController struct {
	svc service.AgentReportService
}

func NewAgentReportController(svc service.AgentReportService) *AgentReportController {
	return &AgentReportController{svc: svc}
}

// RegisterRoutes registra la matriz del reporte por agentes.
//
//	GET /api/v1/reporte-agentes?dimension=estado_caso|riesgo|seguimientos|equipo|intentos_3x3
//	    &filter_riesgo=&filter_equipo=&filter_estado_caso=
//	    &filter_fecha_registro_desde=&filter_fecha_registro_hasta=
//	    &filter_fecha_ultimo_seguimiento_desde=&filter_fecha_ultimo_seguimiento_hasta=
//	    &filter_fecha_seguimiento_ejecutado_desde=&filter_fecha_seguimiento_ejecutado_hasta=
//	    &filter_intentos_3x3=lt3|3a8|gte9|sin
//	    &filter_sin_asignar=si|no
func (c *AgentReportController) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/reporte-agentes", c.Report)
}

// Report devuelve la matriz. Sin sesión o con un rol distinto de sv responde 401.
func (c *AgentReportController) Report(ctx *gin.Context) {
	sessionID, ok := sessions.Default(ctx).Get("userData").(string)
	if !ok || sessionID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	sess, err := utils.GetCommonSession(sessionID)
	if err != nil || sess == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "sesión expirada"})
		return
	}
	if !utils.CheckPermission(salvia_config.PermissionsByRole, "get_reporte_agentes", sess.CurrentRole, ctx) {
		return
	}

	result, err := c.svc.Report(ctx.Request.Context(), service.AgentReportInput{
		Dimension:                            ctx.Query("dimension"),
		FilterRiesgo:                         ctx.Query("filter_riesgo"),
		FilterEquipo:                         ctx.Query("filter_equipo"),
		FilterEstadoCaso:                     ctx.Query("filter_estado_caso"),
		FilterFechaRegistroDesde:             ctx.Query("filter_fecha_registro_desde"),
		FilterFechaRegistroHasta:             ctx.Query("filter_fecha_registro_hasta"),
		FilterFechaUltimoSeguimientoDesde:    ctx.Query("filter_fecha_ultimo_seguimiento_desde"),
		FilterFechaUltimoSeguimientoHasta:    ctx.Query("filter_fecha_ultimo_seguimiento_hasta"),
		FilterFechaSeguimientoEjecutadoDesde: ctx.Query("filter_fecha_seguimiento_ejecutado_desde"),
		FilterFechaSeguimientoEjecutadoHasta: ctx.Query("filter_fecha_seguimiento_ejecutado_hasta"),
		FilterIntentos3x3:                    ctx.Query("filter_intentos_3x3"),
		FilterSinAsignar:                     ctx.Query("filter_sin_asignar"),
	})
	if errors.Is(err, service.ErrInvalidAgentReportDimension) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "variable no válida"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error al cargar el reporte"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
