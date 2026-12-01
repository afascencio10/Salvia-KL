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

// Medidas que se pueden pedir con la alerta (las mismas del modal «Remisión a equipos»).
var imminentAlertMeasures = map[string]bool{
	"alojamiento": true, "transporte": true, "alimentacion": true, "vestuario": true, "apoyo_psico": true, "otras_me": true,
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type imminentAlertInput struct {
	CaseID        string              `json:"caseId"`
	CaseAgentName string              `json:"caseAgentName"`
	Destination   string              `json:"destination"`
	Medidas       []string            `json:"medidas"`
	Scenario      string              `json:"scenario"`
	Criteria      map[string][]string `json:"criteria"`
	Observation   string              `json:"observation"`
}

// validate recorta los textos y exige lo mínimo: caso, destino, escenario, un criterio y,
// si va a Medidas de Emergencia, al menos una medida. Devuelve el mensaje de error o "".
func (in *imminentAlertInput) validate() string {
	for _, p := range []*string{&in.CaseID, &in.CaseAgentName, &in.Scenario, &in.Observation} {
		*p = strings.TrimSpace(*p)
	}
	if !uuidRe.MatchString(in.CaseID) {
		return "seleccione el caso de la alerta"
	}
	if in.Destination != models.ImminentAlertToPsychosocial && in.Destination != models.ImminentAlertToMeasures {
		return "destino inválido"
	}
	if in.Scenario == "" || len(in.Scenario) > 200 {
		return "escenario requerido"
	}
	if in.Destination == models.ImminentAlertToMeasures {
		if len(in.Medidas) == 0 {
			return "seleccione al menos una medida"
		}
		for _, m := range in.Medidas {
			if !imminentAlertMeasures[m] {
				return "medida inválida"
			}
		}
	} else {
		in.Medidas = nil
	}
	total := 0
	for _, g := range []string{"generales", "rutas", "poblacion"} {
		total += len(in.Criteria[g])
	}
	if total < 1 {
		return "marque al menos un criterio"
	}
	if total > 60 || len(in.Observation) > 2000 {
		return "datos demasiado largos"
	}
	return ""
}

// detalle arma el texto que acompaña a la remisión: situación, criterios y observación.
func (in *imminentAlertInput) detalle() string {
	var b strings.Builder
	b.WriteString("ALERTA INMINENTE\nSituación: " + in.Scenario)
	for _, g := range []struct{ key, label string }{{"generales", "Criterios generales"}, {"rutas", "Rutas de respuesta diferenciada"}, {"poblacion", "Grupo poblacional"}} {
		if len(in.Criteria[g.key]) > 0 {
			b.WriteString("\n" + g.label + ": " + strings.Join(in.Criteria[g.key], "; "))
		}
	}
	if in.Observation != "" {
		b.WriteString("\nObservación: " + in.Observation)
	}
	return b.String()
}

type ImminentAlertController struct {
	db    *gorm.DB
	forms service.FormService
}

func NewImminentAlertController(db *gorm.DB, forms service.FormService) *ImminentAlertController {
	return &ImminentAlertController{db: db, forms: forms}
}

//	POST /api/v1/imminent-alerts          → crea la alerta como remisión del caso (cualquier profesional)
//	GET  /api/v1/imminent-alerts/referral/:id → detalle de la alerta que originó una remisión (204 si no nació de una)
func (c *ImminentAlertController) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/imminent-alerts")
	g.POST("", c.Create)
	g.GET("/referral/:id", c.ByReferral)
}

func historyEntry(by, action string) string {
	b, _ := json.Marshal([]map[string]string{{"ts": time.Now().Format(time.RFC3339), "by": by, "action": action}})
	return string(b)
}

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
	res, err := c.forms.CrearRemisionRiesgoInminente(ctx.Request.Context(), service.RemisionRiesgoInminenteInput{
		CaseID: in.CaseID, ActorID: s.UserICode, Destination: in.Destination, Medidas: in.Medidas, Detalle: in.detalle(),
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCaseNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "el caso no existe"})
		case errors.Is(err, service.ErrAlertaInminenteSinMedidas), errors.Is(err, service.ErrAlertaInminenteInvalida):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "datos inválidos"})
		default:
			log.Printf("[ImminentAlert] no se pudo crear la remisión del caso %s: %v", in.CaseID, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo enviar la alerta"})
		}
		return
	}

	crit, _ := json.Marshal(map[string][]string{"generales": in.Criteria["generales"], "rutas": in.Criteria["rutas"], "poblacion": in.Criteria["poblacion"]})
	name := strings.TrimSpace(s.Names + " " + s.LastNames)
	a := models.ImminentAlert{
		CaseID: &in.CaseID, CaseAgentName: in.CaseAgentName, Destination: in.Destination, Scenario: in.Scenario,
		Criteria: datatypes.JSON(crit), Observation: in.Observation, Status: models.ImminentAlertPending,
		ReferralType: res.ReferralType, ReferralID: &res.ReferralID,
		CreatedByID: s.UserICode, CreatedByName: name, CreatedByRole: s.CurrentRole,
		History: datatypes.JSON(historyEntry(name+" ("+s.CurrentRole+")", "Alerta reportada y enviada como remisión a "+teamLabel(in.Destination))),
	}
	// El consecutivo del día sale de contar; si dos alertas chocan, el índice único obliga a reintentar.
	prefix := "AI-" + time.Now().Format("20060102") + "-"
	for i := 0; i < 5; i++ {
		var n int64
		c.db.Model(&models.ImminentAlert{}).Where("code LIKE ?", prefix+"%").Count(&n)
		a.Code = fmt.Sprintf("%s%02d", prefix, n+1+int64(i))
		if err = c.db.Create(&a).Error; err == nil {
			break
		}
	}
	if err != nil {
		// La remisión ya quedó creada y gestiona la alerta; solo falló guardar su detalle.
		log.Printf("[ImminentAlert] remisión %s creada pero no se guardó el detalle: %v", res.ReferralID, err)
		ctx.JSON(http.StatusCreated, gin.H{"referralType": res.ReferralType, "referralId": res.ReferralID, "destination": in.Destination})
		return
	}
	ctx.JSON(http.StatusCreated, a)
}

func teamLabel(t string) string {
	if t == models.ImminentAlertToPsychosocial {
		return "Psicosocial"
	}
	return "Medidas de Emergencia"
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
