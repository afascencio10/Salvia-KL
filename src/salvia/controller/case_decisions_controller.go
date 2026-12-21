package controller

import (
	"bitsflow/common/utils"
	"bitsflow/salvia/service"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const decisionUploadMaxBytes = 10 << 20

// CaseDecisionsController descarga e importa el Excel de decisiones (solo rol sv).
type CaseDecisionsController struct {
	svc service.CaseDecisionsService
}

func NewCaseDecisionsController(svc service.CaseDecisionsService) *CaseDecisionsController {
	return &CaseDecisionsController{svc: svc}
}

func (c *CaseDecisionsController) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/cases/decisions/export", c.Export)
	rg.POST("/cases/decisions/preview", c.Preview)
	rg.POST("/cases/decisions/apply", c.Apply)
}

func (c *CaseDecisionsController) Export(ctx *gin.Context) {
	if _, ok := requireDecisionSupervisor(ctx); !ok {
		return
	}
	file, err := c.svc.Export(ctx.Request.Context(), casesListInputFromQuery(ctx))
	if err != nil {
		if errors.Is(err, service.ErrDecisionsTooMany) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el archivo."})
		return
	}
	defer file.Close()

	ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	ctx.Header("Content-Disposition", `attachment; filename="decisiones-casos.xlsx"`)
	ctx.Header("Cache-Control", "no-store")
	if err := file.Write(ctx.Writer); err != nil {
		return
	}
}

func (c *CaseDecisionsController) Preview(ctx *gin.Context) {
	if _, ok := requireDecisionSupervisor(ctx); !ok {
		return
	}
	file, err := readDecisionUpload(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	preview, err := c.svc.Preview(ctx.Request.Context(), file)
	if err != nil {
		writeDecisionError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, preview)
}

func (c *CaseDecisionsController) Apply(ctx *gin.Context) {
	sess, ok := requireDecisionSupervisor(ctx)
	if !ok {
		return
	}
	file, err := readDecisionUpload(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	actorName := strings.TrimSpace(sess.Names + " " + sess.LastNames)
	result, err := c.svc.Apply(ctx.Request.Context(), file, sess.UserICode, actorName)
	if err != nil {
		writeDecisionError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func requireDecisionSupervisor(ctx *gin.Context) (*utils.CommonSession, bool) {
	sess := casesListSession(ctx)
	if sess == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "sesión inválida"})
		return nil, false
	}
	if sess.CurrentRole != "sv" {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "solo el supervisor puede descargar e importar decisiones"})
		return nil, false
	}
	return sess, true
}

func readDecisionUpload(ctx *gin.Context) ([]byte, error) {
	file, _, err := ctx.Request.FormFile("file")
	if err != nil {
		return nil, errDecisionUpload
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, decisionUploadMaxBytes+1))
	if err != nil {
		return nil, errDecisionUpload
	}
	if len(body) > decisionUploadMaxBytes {
		return nil, errDecisionTooLarge
	}
	if len(body) == 0 {
		return nil, errDecisionUpload
	}
	return body, nil
}

var (
	errDecisionUpload   = errString("Se requiere un archivo Excel en el campo file.")
	errDecisionTooLarge = errString("El archivo supera el tamaño permitido.")
)

type errString string

func (e errString) Error() string { return string(e) }

func writeDecisionError(ctx *gin.Context, err error) {
	var fileErr *service.DecisionsFileError
	if errors.As(err, &fileErr) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fileErr.Error()})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo procesar el archivo."})
}

func casesListInputFromQuery(ctx *gin.Context) service.CasesListInput {
	return service.CasesListInput{
		FilterKey:                         ctx.Query("filter_key"),
		FilterValue:                       ctx.Query("filter_value"),
		ChipFilter:                        ctx.Query("chip_filter"),
		DropdownFilterKey:                 ctx.Query("dropdown_filter_key"),
		DropdownFilterValue:               ctx.Query("dropdown_filter_value"),
		FilterRiesgo:                      ctx.Query("filter_riesgo"),
		FilterEquipo:                      ctx.Query("filter_equipo"),
		FilterSeguimientosEjecutados:      ctx.Query("filter_seguimientos_ejecutados"),
		FilterEstadoCaso:                  ctx.Query("filter_estado_caso"),
		FilterBarrerasActivas:             ctx.Query("filter_barreras_activas"),
		FilterSinAsignar:                  ctx.Query("filter_sin_asignar"),
		FilterAgenteInactivo:              ctx.Query("filter_agente_inactivo"),
		FilterFechaRegistroDesde:          ctx.Query("filter_fecha_registro_desde"),
		FilterFechaRegistroHasta:          ctx.Query("filter_fecha_registro_hasta"),
		FilterFechaUltimoSeguimientoDesde: ctx.Query("filter_fecha_ultimo_seguimiento_desde"),
		FilterFechaUltimoSeguimientoHasta: ctx.Query("filter_fecha_ultimo_seguimiento_hasta"),
		FilterFechaAlertaDesde:            ctx.Query("filter_fecha_alerta_desde"),
		FilterFechaAlertaHasta:            ctx.Query("filter_fecha_alerta_hasta"),
		FilterCantidadAlertas:             ctx.Query("filter_cantidad_alertas"),
		Search:                            ctx.Query("search"),
		Sort:                              ctx.DefaultQuery("sort", "registration_date"),
		Order:                             ctx.DefaultQuery("order", "desc"),
		Page:                              casesListQueryInt(ctx, "page", 1),
		PageSize:                          casesListQueryInt(ctx, "page_size", 20),
	}
}
