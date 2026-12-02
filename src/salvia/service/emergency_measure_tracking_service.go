package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/datatypes"
	"gorm.io/gorm"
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
	// Cotizaciones por medida (ver sección "Cotizaciones" del documento de la pestaña).
	ErrCotizacionInvalida  = errors.New("cotización inválida")
	ErrCotizacionNoEnviada = errors.New("no se pudieron enviar las cotizaciones a aprobación")
)

const (
	medidaComentarioMaxChars = 2000
	cotizacionLinkMaxChars   = 2000
	cotizacionValorMax       = 1e12
)

// MedidaTrazaItem es un renglón de la trazabilidad de una medida.
type MedidaTrazaItem struct {
	Fecha   time.Time `json:"fecha"`
	Tipo    string    `json:"tipo"`
	Titulo  string    `json:"titulo"`
	Detalle string    `json:"detalle,omitempty"`
	Actor   string    `json:"actor,omitempty"`
	// Link es la URL de la cotización (solo eventos de cotización).
	Link string `json:"link,omitempty"`
	// Fuente es "registrado" (evento guardado) o "derivado" (de datos existentes).
	Fuente string `json:"fuente"`
}

// MedidaEmergenciaItem es una tarjeta de la pestaña.
type MedidaEmergenciaItem struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	TypeLabel   string `json:"typeLabel"`
	Origin      string `json:"origin"`
	OriginLabel string `json:"originLabel"`
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
	Otorgada    bool   `json:"otorgada"`
	Progress    int    `json:"progress"`
	Notes       string `json:"notes,omitempty"`
	// Cotización vigente. Cotizable: la medida cuenta para el envío a aprobación
	// (solo las ACTIVAS; las otorgadas/cerradas no se cotizan).
	Cotizable    bool              `json:"cotizable"`
	QuotedValue  *float64          `json:"quotedValue"`
	QuoteComment string            `json:"quoteComment"`
	QuoteLink    string            `json:"quoteLink"`
	// QuoteStatus: decisión de Supervisión del Convenio sobre esta cotización
	// ("aprobada" | "devuelta" | "" sin revisar) y su motivo si se devolvió.
	QuoteStatus        string            `json:"quoteStatus"`
	QuoteReviewComment string            `json:"quoteReviewComment"`
	Traza              []MedidaTrazaItem `json:"traza"`
}

// CotizacionEstado resume el estado de la cotización de la remisión.
// Abierta: remisión por_cotizar con tarea cargar_cotizaciones en ToDo (se puede editar).
// Enviable: Abierta y todas las medidas cotizables tienen valor.
type CotizacionEstado struct {
	Abierta    bool     `json:"abierta"`
	Enviable   bool     `json:"enviable"`
	Pendientes []string `json:"pendientes"`
	// Devolucion: motivo de la última devolución de Supervisión del Convenio. Solo
	// viene cuando la carga está abierta tras un "No cumple"; es solo un aviso.
	Devolucion *CotizacionDevolucion `json:"devolucion,omitempty"`
}

// CotizacionDevolucion es el motivo de la última devolución de las cotizaciones.
type CotizacionDevolucion struct {
	Observaciones string `json:"observaciones"`
	Por           string `json:"por"`
	Fecha         string `json:"fecha"`
}

// MedidasEmergenciaResult es la respuesta de List.
type MedidasEmergenciaResult struct {
	Items      []MedidaEmergenciaItem
	Cotizacion CotizacionEstado
}

// EmergencyMeasureTrackingService implementa la pestaña. Cada método valida el
// alcance de la remisión con el mismo criterio que el detalle (FindDetail).
// El rol permitido por acción lo valida el controller antes de llamar.
type EmergencyMeasureTrackingService interface {
	List(ctx context.Context, vista, scopeKey, referralID string) (MedidasEmergenciaResult, error)
	AddComment(ctx context.Context, vista, scopeKey, referralID, measureID, text, actorID, actorName string) error
	SetProgress(ctx context.Context, vista, scopeKey, referralID, measureID string, percent *float64, actorID, actorName string) error
	MarkGranted(ctx context.Context, vista, scopeKey, referralID, measureID, actorID, actorName string) error
	// SaveQuote guarda la cotización vigente de una medida (valor obligatorio >= 0,
	// comentario y link opcionales) y la registra en la trazabilidad.
	SaveQuote(ctx context.Context, vista, scopeKey, referralID, measureID string, value *float64, comment, link, actorID, actorName string) error
	// SendQuotes envía las cotizaciones a aprobación: completa la tarea
	// cargar_cotizaciones con completeCargarCotizaciones.
	SendQuotes(ctx context.Context, vista, scopeKey, referralID, actorID, actorName string) error
}

type emergencyMeasureTrackingService struct {
	referrals repository.EmergencyMeasureReferralRepository
	tracking  repository.EmergencyMeasureTrackingRepository
	sender    CotizacionesSender
}

func NewEmergencyMeasureTrackingService(referrals repository.EmergencyMeasureReferralRepository, tracking repository.EmergencyMeasureTrackingRepository, sender CotizacionesSender) EmergencyMeasureTrackingService {
	return &emergencyMeasureTrackingService{referrals: referrals, tracking: tracking, sender: sender}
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
	case errors.Is(err, repository.ErrQuoteWindowClosed),
		errors.Is(err, repository.ErrMeasureNotQuotable),
		errors.Is(err, repository.ErrMeasureQuoteApproved):
		return fmt.Errorf("%w: %s", ErrMedidaConflicto, err.Error())
	case errors.Is(err, repository.ErrMeasureProgressInvalid):
		return ErrMedidaAvanceInvalido
	default:
		return err
	}
}

func (s *emergencyMeasureTrackingService) List(ctx context.Context, vista, scopeKey, referralID string) (MedidasEmergenciaResult, error) {
	var out MedidasEmergenciaResult
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return out, err
	}
	measures, err := s.tracking.ListMeasures(ctx, referralID)
	if err != nil {
		return out, err
	}
	events, err := s.tracking.ListEvents(ctx, referralID)
	if err != nil {
		return out, err
	}
	tasks, err := s.tracking.ListTasks(ctx, referralID, []string{
		models.CaseTaskTypeCargarCotizaciones,
		models.CaseTaskTypeAprobarCotizaciones,
		models.CaseTaskTypeGestionarTerritorio,
		models.CaseTaskTypeEntregarMedidaInmediata,
		models.CaseTaskTypeMarcarOtorgadas,
	})
	if err != nil {
		return out, err
	}
	abierta, err := s.tracking.QuoteWindowOpen(ctx, referralID)
	if err != nil {
		return out, err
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
	out.Items = items
	out.Cotizacion = CotizacionEstado{Abierta: abierta, Pendientes: []string{}}
	cotizables := 0
	for _, it := range items {
		if !it.Cotizable {
			continue
		}
		cotizables++
		if it.QuotedValue == nil {
			out.Cotizacion.Pendientes = append(out.Cotizacion.Pendientes, it.TypeLabel)
		}
	}
	out.Cotizacion.Enviable = abierta && cotizables > 0 && len(out.Cotizacion.Pendientes) == 0
	if abierta {
		out.Cotizacion.Devolucion = devolucionCotizaciones(tasks)
	}
	return out, nil
}

// devolucionCotizaciones arma el aviso de la última devolución de cotizaciones.
// Primero lee formData.devolucionAnterior de la tarea cargar_cotizaciones ToDo (la
// más reciente). Si no existe (devoluciones anteriores a este cambio), cae a la
// última aprobar_cotizaciones Done si su resultado fue devuelto. Devuelve nil si no
// hay devolución. tasks viene ordenado del más viejo al más nuevo.
func devolucionCotizaciones(tasks []models.CaseTask) *CotizacionDevolucion {
	var abierta, ultimaAprobar *models.CaseTask
	for i := range tasks {
		switch {
		case tasks[i].Type == models.CaseTaskTypeCargarCotizaciones && tasks[i].Status == models.CaseTaskStatusToDo:
			abierta = &tasks[i]
		case tasks[i].Type == models.CaseTaskTypeAprobarCotizaciones && tasks[i].Status == models.CaseTaskStatusDone:
			ultimaAprobar = &tasks[i]
		}
	}
	if abierta != nil && len(abierta.FormData) > 0 {
		var fd map[string]interface{}
		if err := json.Unmarshal(abierta.FormData, &fd); err == nil && fd != nil {
			if d, ok := fd["devolucionAnterior"].(map[string]interface{}); ok {
				if obs := fdString(d, "observaciones"); obs != "" {
					return &CotizacionDevolucion{Observaciones: obs, Por: fdString(d, "por"), Fecha: fdString(d, "fecha")}
				}
			}
		}
	}
	if ultimaAprobar == nil || len(ultimaAprobar.FormData) == 0 {
		return nil
	}
	var fd map[string]interface{}
	if err := json.Unmarshal(ultimaAprobar.FormData, &fd); err != nil || fd == nil {
		return nil
	}
	if fdString(fd, "resultado") == "aprobado" {
		return nil
	}
	obs := fdString(fd, "observaciones")
	if obs == "" {
		return nil
	}
	fecha := ultimaAprobar.CreatedAt
	if ultimaAprobar.CompletedAt != nil {
		fecha = *ultimaAprobar.CompletedAt
	}
	return &CotizacionDevolucion{Observaciones: obs, Fecha: fecha.Format(time.RFC3339)}
}

// validarCotizacion normaliza y valida valor (obligatorio, finito, 0 permitido),
// comentario (opcional, hasta 2000) y link (opcional; debe ser http:// o https://).
func validarCotizacion(value *float64, comment, link string) (float64, string, string, error) {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) || *value < 0 || *value > cotizacionValorMax {
		return 0, "", "", fmt.Errorf("%w: el valor cotizado es obligatorio y debe ser un número mayor o igual a 0", ErrCotizacionInvalida)
	}
	v := math.Round(*value*100) / 100
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > medidaComentarioMaxChars {
		return 0, "", "", fmt.Errorf("%w: el comentario no puede pasar de %d caracteres", ErrCotizacionInvalida, medidaComentarioMaxChars)
	}
	link = strings.TrimSpace(link)
	if link != "" {
		lower := strings.ToLower(link)
		u, err := url.Parse(link)
		if utf8.RuneCountInString(link) > cotizacionLinkMaxChars ||
			(!strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://")) ||
			err != nil || u.Host == "" {
			return 0, "", "", fmt.Errorf("%w: el link debe ser una URL que empiece por http:// o https://", ErrCotizacionInvalida)
		}
	}
	return v, comment, link, nil
}

func (s *emergencyMeasureTrackingService) SaveQuote(ctx context.Context, vista, scopeKey, referralID, measureID string, value *float64, comment, link, actorID, actorName string) error {
	v, comment, link, err := validarCotizacion(value, comment, link)
	if err != nil {
		return err
	}
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return err
	}
	return mapTrackingErr(s.tracking.SaveQuote(ctx, referralID, measureID, v, comment, link, actorID, actorName))
}

// SendQuotes valida que todas las medidas ACTIVAS (las otorgadas y cerradas no se
// cotizan) tengan valor y cierra la tarea cargar_cotizaciones con la lógica de
// completeCargarCotizaciones. form_data conserva la forma
// { cotizaciones: { "<label de la medida>": valor } } y suma cotizacionesDetalle
// { "<label>": { valor, comentario, link } }. Los eventos "cotizacion_enviada" se
// guardan en la misma transacción: si algo falla, no se marca nada.
func (s *emergencyMeasureTrackingService) SendQuotes(ctx context.Context, vista, scopeKey, referralID, actorID, actorName string) error {
	if s.sender == nil {
		return fmt.Errorf("%w: servicio de tareas no disponible", ErrCotizacionNoEnviada)
	}
	if err := s.checkScope(ctx, vista, scopeKey, referralID); err != nil {
		return err
	}
	abierta, err := s.tracking.QuoteWindowOpen(ctx, referralID)
	if err != nil {
		return err
	}
	if !abierta {
		return fmt.Errorf("%w: %s", ErrMedidaConflicto, repository.ErrQuoteWindowClosed.Error())
	}
	measures, err := s.tracking.ListMeasures(ctx, referralID)
	if err != nil {
		return err
	}
	cotizaciones := map[string]interface{}{}
	detalle := map[string]interface{}{}
	events := []models.EmergencyMeasureEvent{}
	pendientes := []string{}
	for _, m := range measures {
		if m.Status != models.EmergencyMeasureStatusActive {
			continue
		}
		label := models.EmergencyMeasureTypeLabel(m.Type)
		if m.QuotedValue == nil {
			pendientes = append(pendientes, label)
			continue
		}
		// Dos medidas del mismo tipo no deben pisarse en el objeto por etiqueta.
		key := label
		for n := 2; ; n++ {
			if _, taken := cotizaciones[key]; !taken {
				break
			}
			key = fmt.Sprintf("%s (%d)", label, n)
		}
		comment, link := "", ""
		if m.QuoteComment != nil {
			comment = *m.QuoteComment
		}
		if m.QuoteLink != nil {
			link = *m.QuoteLink
		}
		cotizaciones[key] = *m.QuotedValue
		yaAprobada := m.QuoteStatus != nil && *m.QuoteStatus == models.EmergencyMeasureQuoteAprobada
		detalle[key] = map[string]interface{}{"valor": *m.QuotedValue, "comentario": comment, "link": link, "measureId": m.ID, "yaAprobada": yaAprobada}
		// Las ya aprobadas viajan solo como referencia: no es un reenvío de ellas.
		if yaAprobada {
			continue
		}
		v := *m.QuotedValue
		events = append(events, models.EmergencyMeasureEvent{
			MeasureID:   m.ID,
			ReferralID:  strings.TrimSpace(referralID),
			Type:        models.EmergencyMeasureEventCotizacionEnviada,
			Text:        comment,
			QuotedValue: &v,
			QuoteLink:   link,
			ActorID:     actorID,
			ActorName:   actorName,
			CreatedAt:   time.Now(),
		})
	}
	if len(pendientes) > 0 {
		return fmt.Errorf("%w: faltan valores de cotización en: %s", ErrMedidaConflicto, strings.Join(pendientes, ", "))
	}
	if len(cotizaciones) == 0 {
		return fmt.Errorf("%w: no hay medidas activas por cotizar", ErrMedidaConflicto)
	}
	raw, err := json.Marshal(map[string]interface{}{"cotizaciones": cotizaciones, "cotizacionesDetalle": detalle})
	if err != nil {
		return err
	}
	if err := s.sender.EnviarCotizaciones(ctx, referralID, actorID, datatypes.JSON(raw), func(tx *gorm.DB) error {
		return s.tracking.RecordQuoteSent(tx, events)
	}); err != nil {
		return fmt.Errorf("%w: %s", ErrCotizacionNoEnviada, err.Error())
	}
	return nil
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
		Cotizable:   m.Status == models.EmergencyMeasureStatusActive,
		QuotedValue: m.QuotedValue,
	}
	if m.QuoteComment != nil {
		item.QuoteComment = *m.QuoteComment
	}
	if m.QuoteLink != nil {
		item.QuoteLink = *m.QuoteLink
	}
	if m.QuoteStatus != nil {
		item.QuoteStatus = *m.QuoteStatus
	}
	if m.QuoteReviewComment != nil {
		item.QuoteReviewComment = *m.QuoteReviewComment
	}
	// Cotización aprobada: queda fija, Cruz Roja ya no la edita.
	if item.QuoteStatus == models.EmergencyMeasureQuoteAprobada {
		item.Cotizable = false
	}

	traza := []MedidaTrazaItem{}
	creado := MedidaTrazaItem{Fecha: m.CreatedAt, Tipo: "creada", Titulo: "Medida creada", Detalle: "Origen: " + originLabel, Fuente: "derivado"}
	if notes != "" && originCode == "caracterizacion" {
		creado.Detalle += ". " + notes
	}
	traza = append(traza, creado)

	hayOtorgadaPropia := false
	hayCotizacionPropia := false
	for _, ev := range events {
		switch ev.Type {
		case models.EmergencyMeasureEventCotizacion, models.EmergencyMeasureEventCotizacionEnviada:
			hayCotizacionPropia = true
			titulo := "Cotización guardada"
			if ev.Type == models.EmergencyMeasureEventCotizacionEnviada {
				titulo = "Cotización enviada a aprobación"
			}
			detalle := "Valor: " + formatCotizacion(0.0)
			if ev.QuotedValue != nil {
				detalle = "Valor: " + formatCotizacion(*ev.QuotedValue)
			}
			if strings.TrimSpace(ev.Text) != "" {
				detalle += ". Comentario: " + strings.TrimSpace(ev.Text)
			}
			traza = append(traza, MedidaTrazaItem{Fecha: ev.CreatedAt, Tipo: ev.Type, Titulo: titulo, Detalle: detalle, Link: ev.QuoteLink, Actor: ev.ActorName, Fuente: "registrado"})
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
	// El hito derivado solo sirve para remisiones cotizadas antes de la pestaña; si la
	// medida ya tiene eventos de cotización propios, estos son la fuente.
	if ultimaCot != nil && !hayCotizacionPropia {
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
		if n != math.Trunc(n) {
			return fmt.Sprintf("$%.2f COP", n)
		}
		return fmt.Sprintf("$%.0f COP", n)
	case string:
		return strings.TrimSpace(n)
	default:
		return fmt.Sprint(v)
	}
}
