package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Pestaña "Medidas de emergencia" del detalle de la remisión.
//
// Lista las medidas de la remisión (salvia.emergency_measure.referral_id) con su
// avance y su trazabilidad. La trazabilidad de cada medida junta:
//
//	(a) eventos guardados en salvia.emergency_measure_event (comentario, avance,
//	    otorgada), y
//	(b) hitos DERIVADOS de datos que ya existen, sin guardar nada nuevo:
//	    - Medida creada y su origen: created_at de la medida; origen = riesgo
//	      inminente si RiesgoInminente, caracterización si Notes empieza por
//	      "Caracterización:", si no "origen no identificado".
//	    - Valor cotizado: form_data.cotizaciones[<etiqueta del tipo>] de la última
//	      tarea cargar_cotizaciones Done de la remisión.
//	    - Aprobación de cotizaciones: cada tarea aprobar_cotizaciones Done
//	      (form_data.resultado "aprobado"; otro valor = devuelta, con observaciones).
//	    - Gestión en territorio: tarea gestionar_territorio Done (fechaGestion, acciones).
//	    - Otorgamiento por el flujo previo: riesgo inminente -> tarea
//	      entregar_medida_inmediata Done cuyo form_data.medidas incluye el tipo;
//	      flujo normal -> tarea marcar_otorgadas Done (fechaOtorgamiento, comentarios),
//	      solo si la medida está ENTREGADA y no tiene evento "otorgada" propio.
//	Los hitos de tareas solo salen si la tarea se completó en o después de la
//	creación de la medida.
var (
	ErrMedidaComentarioInvalido = errors.New("el comentario no puede estar vacío ni pasar de 2000 caracteres")
	ErrMedidaAvanceInvalido     = errors.New("el avance debe ser un entero entre 0 y 100")
	ErrMedidaNoEncontrada       = errors.New("medida no encontrada en la remisión")
	ErrMedidaConflicto          = errors.New("la medida no admite esta operación")
)

const medidaComentarioMaxChars = 2000

// MedidaTrazaItem es un renglón de la trazabilidad de una medida.
type MedidaTrazaItem struct {
	Fecha   time.Time `json:"fecha"`
	Tipo    string    `json:"tipo"`
	Titulo  string    `json:"titulo"`
	Detalle string    `json:"detalle,omitempty"`
	Actor   string    `json:"actor,omitempty"`
	// Fuente es "registrado" (evento guardado) o "derivado" (de datos existentes).
	Fuente string `json:"fuente"`
}

// MedidaEmergenciaItem es una tarjeta de la pestaña.
type MedidaEmergenciaItem struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	TypeLabel   string            `json:"typeLabel"`
	Origin      string            `json:"origin"`
	OriginLabel string            `json:"originLabel"`
	Status      string            `json:"status"`
	StatusLabel string            `json:"statusLabel"`
	Otorgada    bool              `json:"otorgada"`
	Progress    int               `json:"progress"`
	Notes       string            `json:"notes,omitempty"`
	Traza       []MedidaTrazaItem `json:"traza"`
}

// EmergencyMeasureTrackingService implementa la pestaña. Cada método valida el
// alcance de la remisión con el mismo criterio que el detalle (FindDetail).
// El rol permitido por acción lo valida el controller antes de llamar.
type EmergencyMeasureTrackingService interface {
	List(ctx context.Context, vista, scopeKey, referralID string) ([]MedidaEmergenciaItem, error)
	AddComment(ctx context.Context, vista, scopeKey, referralID, measureID, text, actorID, actorName string) error
	SetProgress(ctx context.Context, vista, scopeKey, referralID, measureID string, percent *float64, actorID, actorName string) error
	MarkGranted(ctx context.Context, vista, scopeKey, referralID, measureID, actorID, actorName string) error
}

type emergencyMeasureTrackingService struct {
	referrals repository.EmergencyMeasureReferralRepository
	tracking  repository.EmergencyMeasureTrackingRepository
}

func NewEmergencyMeasureTrackingService(referrals repository.EmergencyMeasureReferralRepository, tracking repository.EmergencyMeasureTrackingRepository) EmergencyMeasureTrackingService {
	return &emergencyMeasureTrackingService{referrals: referrals, tracking: tracking}
}

// checkScope devuelve ErrReferralNotFound si la remisión no entra en el recorte del rol.
func (s *emergencyMeasureTrackingService) checkScope(ctx context.Context, vista, scopeKey, referralID string) error {
	row, err := s.referrals.FindDetail(ctx, vista, scopeKey, referralID)
	if err != nil {
		return err
	}
	if row == nil {
		return ErrReferralNotFound
	}
	return nil
}

// mapTrackingErr traduce los errores del repositorio a los del servicio.
func mapTrackingErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrMeasureNotInReferral):
		return ErrMedidaNoEncontrada
	case errors.Is(err, repository.ErrMeasureProgressNot100),
		errors.Is(err, repository.ErrMeasureAlreadyGranted),
		errors.Is(err, repository.ErrMeasureNotGrantable):
		return fmt.Errorf("%w: %s", ErrMedidaConflicto, err.Error())
	case errors.Is(err, repository.ErrMeasureProgressInvalid):
		return ErrMedidaAvanceInvalido
	default:
		return err
	}
}

func (s *emergencyMeasureTrackingService) List(ctx context.Context, vista, scopeKey, referralID string) ([]MedidaEmergenciaItem, error) {
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return nil, err
	}
	measures, err := s.tracking.ListMeasures(ctx, referralID)
	if err != nil {
		return nil, err
	}
	events, err := s.tracking.ListEvents(ctx, referralID)
	if err != nil {
		return nil, err
	}
	tasks, err := s.tracking.ListTasks(ctx, referralID, []string{
		models.CaseTaskTypeCargarCotizaciones,
		models.CaseTaskTypeAprobarCotizaciones,
		models.CaseTaskTypeGestionarTerritorio,
		models.CaseTaskTypeEntregarMedidaInmediata,
		models.CaseTaskTypeMarcarOtorgadas,
	})
	if err != nil {
		return nil, err
	}
	byMeasure := map[string][]models.EmergencyMeasureEvent{}
	for _, ev := range events {
		byMeasure[ev.MeasureID] = append(byMeasure[ev.MeasureID], ev)
	}
	done := parseDoneTasks(tasks)
	items := make([]MedidaEmergenciaItem, 0, len(measures))
	for _, m := range measures {
		items = append(items, buildMedidaItem(m, byMeasure[m.ID], done))
	}
	return items, nil
}

func (s *emergencyMeasureTrackingService) AddComment(ctx context.Context, vista, scopeKey, referralID, measureID, text, actorID, actorName string) error {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > medidaComentarioMaxChars {
		return ErrMedidaComentarioInvalido
	}
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return err
	}
	return mapTrackingErr(s.tracking.AddComment(ctx, referralID, measureID, &models.EmergencyMeasureEvent{
		Text:      text,
		ActorID:   actorID,
		ActorName: actorName,
	}))
}

func (s *emergencyMeasureTrackingService) SetProgress(ctx context.Context, vista, scopeKey, referralID, measureID string, percent *float64, actorID, actorName string) error {
	if percent == nil || math.IsNaN(*percent) || math.IsInf(*percent, 0) || *percent != math.Trunc(*percent) || *percent < 0 || *percent > 100 {
		return ErrMedidaAvanceInvalido
	}
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return err
	}
	_, err := s.tracking.SetProgress(ctx, referralID, measureID, int(*percent), actorID, actorName)
	return mapTrackingErr(err)
}

func (s *emergencyMeasureTrackingService) MarkGranted(ctx context.Context, vista, scopeKey, referralID, measureID, actorID, actorName string) error {
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return err
	}
	return mapTrackingErr(s.tracking.MarkGranted(ctx, referralID, measureID, actorID, actorName))
}

// ── Construcción de la tarjeta y su trazabilidad ─────────────────────────────

// doneTask es una tarea Done ya con su form_data leído.
type doneTask struct {
	Type        string
	CompletedAt time.Time
	FD          map[string]interface{}
}

func parseDoneTasks(tasks []models.CaseTask) []doneTask {
	out := make([]doneTask, 0, len(tasks))
	for _, t := range tasks {
		if t.Status != models.CaseTaskStatusDone {
			continue
		}
		when := t.CreatedAt
		if t.CompletedAt != nil {
			when = *t.CompletedAt
		}
		fd := map[string]interface{}{}
		if len(t.FormData) > 0 {
			if err := json.Unmarshal(t.FormData, &fd); err != nil || fd == nil {
				fd = map[string]interface{}{}
			}
		}
		out = append(out, doneTask{Type: t.Type, CompletedAt: when, FD: fd})
	}
	// Del más viejo al más nuevo: el último de cada tipo es el más reciente.
	sort.SliceStable(out, func(i, j int) bool { return out[i].CompletedAt.Before(out[j].CompletedAt) })
	return out
}

func medidaOrigen(m models.EmergencyMeasure) (code, label string) {
	notes := ""
	if m.Notes != nil {
		notes = strings.TrimSpace(*m.Notes)
	}
	switch {
	case m.RiesgoInminente:
		return "riesgo_inminente", "Riesgo inminente"
	case strings.HasPrefix(notes, prefijoNotasCaracterizacion):
		return "caracterizacion", "Caracterización"
	default:
		return "desconocido", "Origen no identificado"
	}
}

func medidaStatusLabel(status string) string {
	switch status {
	case models.EmergencyMeasureStatusActive:
		return "Activa"
	case models.EmergencyMeasureStatusEntregada:
		return "Otorgada"
	case models.EmergencyMeasureStatusClosed:
		return "Cerrada"
	default:
		return status
	}
}

func fdString(fd map[string]interface{}, key string) string {
	v, _ := fd[key].(string)
	return strings.TrimSpace(v)
}

func buildMedidaItem(m models.EmergencyMeasure, events []models.EmergencyMeasureEvent, tasks []doneTask) MedidaEmergenciaItem {
	originCode, originLabel := medidaOrigen(m)
	notes := ""
	if m.Notes != nil {
		notes = strings.TrimSpace(*m.Notes)
	}
	label := models.EmergencyMeasureTypeLabel(m.Type)
	item := MedidaEmergenciaItem{
		ID:          m.ID,
		Type:        m.Type,
		TypeLabel:   label,
		Origin:      originCode,
		OriginLabel: originLabel,
		Status:      m.Status,
		StatusLabel: medidaStatusLabel(m.Status),
		Otorgada:    m.Status == models.EmergencyMeasureStatusEntregada,
		Progress:    m.ProgressPercent,
		Notes:       notes,
	}

	traza := []MedidaTrazaItem{}
	creado := MedidaTrazaItem{Fecha: m.CreatedAt, Tipo: "creada", Titulo: "Medida creada", Detalle: "Origen: " + originLabel, Fuente: "derivado"}
	if notes != "" && originCode == "caracterizacion" {
		creado.Detalle += ". " + notes
	}
	traza = append(traza, creado)

	hayOtorgadaPropia := false
	for _, ev := range events {
		switch ev.Type {
		case models.EmergencyMeasureEventComentario:
			traza = append(traza, MedidaTrazaItem{Fecha: ev.CreatedAt, Tipo: "comentario", Titulo: "Comentario", Detalle: ev.Text, Actor: ev.ActorName, Fuente: "registrado"})
		case models.EmergencyMeasureEventAvance:
			antes, despues := 0, 0
			if ev.PercentBefore != nil {
				antes = *ev.PercentBefore
			}
			if ev.PercentAfter != nil {
				despues = *ev.PercentAfter
			}
			traza = append(traza, MedidaTrazaItem{Fecha: ev.CreatedAt, Tipo: "avance", Titulo: fmt.Sprintf("Avance: %d %% → %d %%", antes, despues), Actor: ev.ActorName, Fuente: "registrado"})
		case models.EmergencyMeasureEventOtorgada:
			hayOtorgadaPropia = true
			traza = append(traza, MedidaTrazaItem{Fecha: ev.CreatedAt, Tipo: "otorgada", Titulo: "Marcada como otorgada", Actor: ev.ActorName, Fuente: "registrado"})
		}
	}

	var ultimaCot *doneTask
	for i := range tasks {
		t := tasks[i]
		if t.CompletedAt.Before(m.CreatedAt) {
			continue
		}
		switch t.Type {
		case models.CaseTaskTypeCargarCotizaciones:
			ultimaCot = &tasks[i]
		case models.CaseTaskTypeAprobarCotizaciones:
			if fdString(t.FD, "resultado") == "aprobado" {
				traza = append(traza, MedidaTrazaItem{Fecha: t.CompletedAt, Tipo: "aprobacion", Titulo: "Cotizaciones aprobadas", Fuente: "derivado"})
			} else {
				traza = append(traza, MedidaTrazaItem{Fecha: t.CompletedAt, Tipo: "aprobacion", Titulo: "Cotizaciones devueltas a Cruz Roja", Detalle: fdString(t.FD, "observaciones"), Fuente: "derivado"})
			}
		case models.CaseTaskTypeGestionarTerritorio:
			detalle := fdString(t.FD, "acciones")
			if f := fdString(t.FD, "fechaGestion"); f != "" {
				detalle = "Fecha de gestión: " + f + ". " + detalle
			}
			traza = append(traza, MedidaTrazaItem{Fecha: t.CompletedAt, Tipo: "territorio", Titulo: "Gestión en territorio", Detalle: strings.TrimSpace(detalle), Fuente: "derivado"})
		case models.CaseTaskTypeEntregarMedidaInmediata:
			if !m.RiesgoInminente {
				continue
			}
			if lista, ok := t.FD["medidas"].([]interface{}); ok {
				for _, it := range lista {
					if code, _ := it.(string); strings.TrimSpace(code) == m.Type {
						traza = append(traza, MedidaTrazaItem{Fecha: t.CompletedAt, Tipo: "otorgada_previa", Titulo: "Entregada por Cruz Roja (riesgo inminente)", Detalle: fdString(t.FD, "comentario"), Fuente: "derivado"})
						break
					}
				}
			}
		case models.CaseTaskTypeMarcarOtorgadas:
			if m.RiesgoInminente || item.Status != models.EmergencyMeasureStatusEntregada || hayOtorgadaPropia {
				continue
			}
			detalle := fdString(t.FD, "comentarios")
			if f := fdString(t.FD, "fechaOtorgamiento"); f != "" {
				detalle = "Fecha de otorgamiento: " + f + ". " + detalle
			}
			traza = append(traza, MedidaTrazaItem{Fecha: t.CompletedAt, Tipo: "otorgada_previa", Titulo: "Otorgada por Cruz Roja (marcado de la remisión)", Detalle: strings.TrimSpace(detalle), Fuente: "derivado"})
		}
	}
	if ultimaCot != nil {
		if cot, ok := ultimaCot.FD["cotizaciones"].(map[string]interface{}); ok {
			if val, found := cot[label]; found {
				traza = append(traza, MedidaTrazaItem{Fecha: ultimaCot.CompletedAt, Tipo: "cotizacion", Titulo: "Valor cotizado", Detalle: formatCotizacion(val), Fuente: "derivado"})
			}
		}
	}

	sort.SliceStable(traza, func(i, j int) bool { return traza[i].Fecha.Before(traza[j].Fecha) })
	item.Traza = traza
	return item
}

func formatCotizacion(v interface{}) string {
	switch n := v.(type) {
	case float64:
		return fmt.Sprintf("$%.0f COP", n)
	case string:
		return strings.TrimSpace(n)
	default:
		return fmt.Sprint(v)
	}
}
