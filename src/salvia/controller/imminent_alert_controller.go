package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"bitsflow/internal/models"
	"bitsflow/salvia/service"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Quién puede levantar una alerta: toda persona que atiende casos.
var imminentAlertReporters = map[string]bool{
	"op": true, "ro": true, "an": true, "ps": true, "ts": true, "sv": true, "te": true,
	"sm": true, "em": true, "sc": true, "cr": true, "am": true, "en": true,
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Categorías de criterios del formulario, en el orden en que se muestran.
var imminentAlertCriteriaGroups = []struct{ key, label string }{
	{"generales", "b. Criterios generales"},
	{"rutas", "c. Criterios ante rutas de respuesta diferenciada"},
	{"poblacion", "d. Criterios por grupo poblacional o sujeto de especial protección"},
}

type imminentAlertInput struct {
	CaseID         string              `json:"caseId"`
	CaseAgentName  string              `json:"caseAgentName"`
	Scenario       string              `json:"scenario"`
	SupervisorID   string              `json:"supervisorId"`
	SupervisorName string              `json:"supervisorName"`
	ActivatorID    string              `json:"activatorId"`
	ActivatorName  string              `json:"activatorName"`
	ActivatorRole  string              `json:"activatorRole"`
	Criteria       map[string][]string `json:"criteria"`
	Observation    string              `json:"observation"`
}

// validate recorta los textos y exige lo mínimo: caso, escenario, supervisor, agente
// activador y un criterio. Devuelve el mensaje de error o "".
func (in *imminentAlertInput) validate() string {
	for _, p := range []*string{&in.CaseID, &in.CaseAgentName, &in.Scenario, &in.Observation,
		&in.SupervisorID, &in.SupervisorName, &in.ActivatorID, &in.ActivatorName, &in.ActivatorRole} {
		*p = strings.TrimSpace(*p)
	}
	if !uuidRe.MatchString(in.CaseID) {
		return "seleccione el caso de la alerta"
	}
	if in.Scenario == "" || len(in.Scenario) > 200 {
		return "escenario requerido"
	}
	if in.SupervisorID == "" || in.SupervisorName == "" {
		return "seleccione el supervisor o supervisora"
	}
	if in.ActivatorID == "" || in.ActivatorName == "" {
		return "seleccione el agente activador"
	}
	if len(in.SupervisorID) > 36 || len(in.ActivatorID) > 36 || len(in.SupervisorName) > 200 ||
		len(in.ActivatorName) > 200 || len(in.ActivatorRole) > 60 || len(in.CaseAgentName) > 200 {
		return "datos demasiado largos"
	}
	total := 0
	for _, g := range imminentAlertCriteriaGroups {
		for _, c := range in.Criteria[g.key] {
			if len(c) > 300 {
				return "datos demasiado largos"
			}
		}
		total += len(in.Criteria[g.key])
	}
	if total < 1 {
		return "marque al menos un criterio"
	}
	if total > 60 || len(in.Observation) > 2000 {
		return "datos demasiado largos"
	}
	return ""
}

// respuestas arma las preguntas del formulario con lo que se respondió, en el orden del
// formulario. Es lo que se guarda en urgent_alert.respuestas y lo que muestra el modal.
func (in *imminentAlertInput) respuestas() []models.UrgentAlertRespuesta {
	activador := in.ActivatorName
	if in.ActivatorRole != "" {
		activador += " · " + in.ActivatorRole
	}
	out := []models.UrgentAlertRespuesta{
		{Clave: "agenteCaso", Pregunta: "Agente asignado al caso", Respuesta: in.CaseAgentName},
		{Clave: "situacion", Pregunta: "La activación procede ante la identificación de", Respuesta: in.Scenario},
		{Clave: "supervisor", Pregunta: "Supervisor o supervisora", Respuesta: in.SupervisorName, ID: in.SupervisorID},
		{Clave: "agenteActivador", Pregunta: "Agente activador (dupla de apoyo)", Respuesta: activador, ID: in.ActivatorID},
	}
	for _, g := range imminentAlertCriteriaGroups {
		lista := in.Criteria[g.key]
		if lista == nil {
			lista = []string{}
		}
		out = append(out, models.UrgentAlertRespuesta{Clave: "criterios_" + g.key, Pregunta: g.label, Respuesta: lista})
	}
	return append(out, models.UrgentAlertRespuesta{Clave: "observacion", Pregunta: "Observación", Respuesta: in.Observation})
}

type ImminentAlertController struct {
	db    *gorm.DB
	forms service.FormService
}

func NewImminentAlertController(db *gorm.DB, forms service.FormService) *ImminentAlertController {
	return &ImminentAlertController{db: db, forms: forms}
}

//	POST /api/v1/imminent-alerts          → guarda el formulario de la alerta en el caso (salvia.urgent_alert)
//	GET  /api/v1/imminent-alerts/referral/:id → detalle de una alerta antigua que originó una remisión (204 si no nació de una)
func (c *ImminentAlertController) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/imminent-alerts")
	g.POST("", c.Create)
	g.GET("/referral/:id", c.ByReferral)
	g.GET("/case/:caseId", c.ByCase)
}

// ByCase lista las alertas inminentes (salvia.urgent_alert) de un caso, la más reciente
// primero, con el formulario completo para el modal del detalle del caso.
//
//	GET /api/v1/imminent-alerts/case/:caseId
func (c *ImminentAlertController) ByCase(ctx *gin.Context) {
	if requireSessionRole(ctx, imminentAlertReporters) == nil {
		return
	}
	caseID := ctx.Param("caseId")
	if !uuidRe.MatchString(caseID) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "caso inválido"})
		return
	}
	alertas := []models.UrgentAlert{}
	if err := c.db.Where("case_id = ?", caseID).Order("created_at DESC").Find(&alertas).Error; err != nil {
		log.Printf("[ImminentAlert] no se pudieron listar las alertas del caso %s: %v", caseID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"alertas": alertas})
}

// Create guarda el formulario de Alerta Inminente. Ya no crea remisiones ni tareas:
// solo queda el registro de las preguntas y respuestas.
func (c *ImminentAlertController) Create(ctx *gin.Context) {
	s := requireSessionRole(ctx, imminentAlertReporters)
	if s == nil {
		return
	}
	var in imminentAlertInput
	if err := ctx.ShouldBindJSON(&in); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		return
	}
	if msg := in.validate(); msg != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	// El caso debe existir (los IDs de caso son i_code de victim_case).
	var existe int64
	if err := c.db.Table("salvia.victim_case").Where("victim_case_i_code = ?", in.CaseID).Count(&existe).Error; err != nil {
		log.Printf("[ImminentAlert] no se pudo validar el caso %s: %v", in.CaseID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo enviar la alerta"})
		return
	}
	if existe == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "el caso no existe"})
		return
	}

	resp, err := json.Marshal(in.respuestas())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo enviar la alerta"})
		return
	}
	a := models.UrgentAlert{
		CaseID: in.CaseID, FormVersion: models.UrgentAlertFormVersion, Respuestas: datatypes.JSON(resp),
		CreatedByID: s.UserICode, CreatedByName: strings.TrimSpace(s.Names + " " + s.LastNames), CreatedByRole: s.CurrentRole,
	}
	// El consecutivo del día sale de contar; si dos alertas chocan, el índice único obliga a reintentar.
	prefix := "AI-" + time.Now().Format("20060102") + "-"
	for i := 0; i < 5; i++ {
		var n int64
		c.db.Model(&models.UrgentAlert{}).Where("code LIKE ?", prefix+"%").Count(&n)
		a.Code = fmt.Sprintf("%s%02d", prefix, n+1+int64(i))
		if err = c.db.Create(&a).Error; err == nil {
			break
		}
	}
	if err != nil {
		log.Printf("[ImminentAlert] no se pudo guardar la alerta del caso %s: %v", in.CaseID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo enviar la alerta"})
		return
	}
	ctx.JSON(http.StatusCreated, a)
}

// ByReferral devuelve el detalle de la alerta que originó una remisión (Medidas o Psicosocial).
func (c *ImminentAlertController) ByReferral(ctx *gin.Context) {
	if requireSessionRole(ctx, imminentAlertReporters) == nil {
		return
	}
	id := ctx.Param("id")
	if !uuidRe.MatchString(id) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "remisión inválida"})
		return
	}
	var a models.ImminentAlert
	if err := c.db.Where("referral_id = ?", id).Order("created_at DESC").First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.Status(http.StatusNoContent)
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, a)
}
