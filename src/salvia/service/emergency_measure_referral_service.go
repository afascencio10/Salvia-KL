package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"errors"
	"log"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

var (
	ErrReferralNotFound      = errors.New("remision no encontrada")
	ErrReferralConflict      = errors.New("la remisión no está pendiente de revisión")
	ErrReferralInvalidFilter = errors.New("filtro inválido")
	ErrReferralInvalidAgent  = errors.New("agente inválido")
	ErrReferralInvalidReview = errors.New("revisión inválida")
)

// emergencyReferralPageSize es el tamaño fijo de cada página del listado.
const emergencyReferralPageSize = 10

// EmergencyReferralListInput es lo que el controller ya resolvió desde la sesión.
type EmergencyReferralListInput struct {
	Vista          string
	SessionAgentID string
	Q              string
	Status         string
	AgentID        string
	Urgency        string
	Page           int
}

// EmergencyReferralCard es una métrica del recorte, antes de los filtros de UI.
type EmergencyReferralCard struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value int    `json:"value"`
}

// EmergencyReferralBanner es el aviso de equipo técnico, convenio o Cruz Roja.
type EmergencyReferralBanner struct {
	Tono  string `json:"tono"`
	Texto string `json:"texto"`
}

// EmergencyReferralAgent es el agente asignado de una fila.
type EmergencyReferralAgent struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// EmergencyReferralReview es la revisión técnica que pinta la fila.
type EmergencyReferralReview struct {
	ProfessionalName string `json:"professionalName"`
	Concept          string `json:"concept"`
	Result           string `json:"result"`
	ResultLabel      string `json:"resultLabel"`
	Date             string `json:"date"`
}

// EmergencyReferralDetail es la lectura de una remisión para la pantalla de detalle.
type EmergencyReferralDetail struct {
	EmergencyReferralItem
	Reason              string `json:"reason"`
	RejectionReason     string `json:"rejectionReason"`
	AssignmentComment   string `json:"assignmentComment,omitempty"`
	SubmittedByTeam     string `json:"submittedByTeam"`
	ChildrenNumber      *int   `json:"childrenNumber"`
	ChildrenAges        string `json:"childrenAges"`
	RequiresInterpreter bool   `json:"requiresInterpreter"`
	// Caracterizacion es la última versión guardada de la entrevista (solo
	// lectura); null si la remisión aún no tiene. CaracterizacionError avisa que
	// existe pero no se pudo leer, sin tumbar el resto del detalle.
	Caracterizacion      *CaracterizacionDetalle `json:"caracterizacion"`
	CaracterizacionError string                  `json:"caracterizacionError,omitempty"`
	// ObservacionSeguimiento es lo que escribió el agente en el seguimiento desde
	// el que se remitió (solo lectura); null si la remisión no viene de un
	// seguimiento o la pregunta no tiene respuesta.
	ObservacionSeguimiento *ObservacionSeguimientoRemision `json:"observacionSeguimiento"`
}

// ObservacionSeguimientoRemision es la observación del seguimiento que originó
// la remisión, con la fecha en que se realizó el seguimiento.
type ObservacionSeguimientoRemision struct {
	Texto string `json:"texto"`
	Fecha string `json:"fecha"`
}

// qSeguimientoV4AccionesRealizadas es "Describa las acciones realizadas en el
// seguimiento" (sección "Seguimiento al plan de acción" del Seguimiento V.4,
// donde se marca la remisión a medidas de emergencia).
const qSeguimientoV4AccionesRealizadas = "7c4d6706-c01f-41ba-b7cf-0f88b92063b7"

// leerObservacionSeguimiento lee, sin escribir nada, la observación del
// seguimiento de la remisión: remisión.follow_up_id -> follow_up_v2 ->
// form_submission_id -> answer de qSeguimientoV4AccionesRealizadas.
func leerObservacionSeguimiento(ctx context.Context, db *gorm.DB, referralID string) (*ObservacionSeguimientoRemision, error) {
	type row struct {
		Texto string `gorm:"column:texto"`
		Fecha string `gorm:"column:fecha"`
	}
	var r row
	err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(a.value, '') AS texto,
		       COALESCE(TO_CHAR(COALESCE(f.completed_at, f.scheduled_date), 'YYYY-MM-DD'), '') AS fecha
		  FROM salvia.emergency_measure_referral r
		  JOIN salvia.follow_up_v2 f ON f.id::text = r.follow_up_id::text AND f.deleted_at IS NULL
		  JOIN salvia.answer a ON a.form_submission_id::text = f.form_submission_id::text
		                      AND a.question_id::text = ?
		                      AND a.repeater_entry_id IS NULL
		                      AND a.deleted_at IS NULL
		 WHERE r.id::text = ?
		   AND r.deleted_at IS NULL
		 ORDER BY a.created_at DESC
		 LIMIT 1
	`, qSeguimientoV4AccionesRealizadas, referralID).Scan(&r).Error
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(r.Texto) == "" {
		return nil, nil
	}
	return &ObservacionSeguimientoRemision{Texto: strings.TrimSpace(r.Texto), Fecha: r.Fecha}, nil
}

// EmergencyReferralItem es una fila del listado.
type EmergencyReferralItem struct {
	ID              string                   `json:"id"`
	CaseICode       string                   `json:"caseICode"`
	CaseName        string                   `json:"caseName"`
	DocNumber       string                   `json:"docNumber"`
	VictimPhone     string                   `json:"victimPhone"`
	RiskLabel       string                   `json:"riskLabel"`
	Municipality    string                   `json:"municipality"`
	Measures        []string                 `json:"measures"`
	Urgency         string                   `json:"urgency"`
	UrgencyLabel    string                   `json:"urgencyLabel"`
	SubmittedByName string                   `json:"submittedByName"`
	ReferredAt      string                   `json:"referredAt"`
	Reason          string                   `json:"reason"`
	Status          string                   `json:"status"`
	StatusLabel     string                   `json:"statusLabel"`
	AssignedAgent   *EmergencyReferralAgent  `json:"assignedAgent"`
	TechnicalReview *EmergencyReferralReview `json:"technicalReview"`
}

// EmergencyReferralListResponse es la respuesta de E-01.
type EmergencyReferralListResponse struct {
	Alcance  int                      `json:"alcance"`
	Cards    []EmergencyReferralCard  `json:"cards"`
	Banner   *EmergencyReferralBanner `json:"banner"`
	Items    []EmergencyReferralItem  `json:"items"`
	Total    int                      `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
}

// EmergencyReferralCatalogItem es una opción de agente o de profesional.
type EmergencyReferralCatalogItem struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// EmergencyReferralCatalogResponse envuelve el catálogo.
type EmergencyReferralCatalogResponse struct {
	Items []EmergencyReferralCatalogItem `json:"items"`
}

// EmergencyReferralReassignResult es la respuesta de E-10.
type EmergencyReferralReassignResult struct {
	Updated []string `json:"updated"`
}

// EmergencyMeasureReferralService implementa la bandeja documentada.
type EmergencyMeasureReferralService interface {
	List(ctx context.Context, in EmergencyReferralListInput) (*EmergencyReferralListResponse, error)
	Detail(ctx context.Context, vista, sessionAgentID, id string) (*EmergencyReferralDetail, error)
	Agents(ctx context.Context) (*EmergencyReferralCatalogResponse, error)
	Reviewers(ctx context.Context) (*EmergencyReferralCatalogResponse, error)
	Reassign(ctx context.Context, ids []string, agentID, actorID string, comments map[string]string) (*EmergencyReferralReassignResult, error)
	Review(ctx context.Context, id, professionalID, concept, result string) (*EmergencyReferralItem, error)
}

type emergencyMeasureReferralService struct {
	repo            repository.EmergencyMeasureReferralRepository
	agents          repository.AgentLightRepository
	caracterizacion CaracterizacionReader
	// db habilita la lectura de la observación del seguimiento en el detalle.
	db *gorm.DB
}

// WithObservacionSeguimiento habilita, en el detalle de la remisión, la
// observación del seguimiento desde el que se remitió (solo lectura).
func WithObservacionSeguimiento(db *gorm.DB) EmergencyReferralOption {
	return func(s *emergencyMeasureReferralService) { s.db = db }
}

// EmergencyReferralOption ajusta dependencias opcionales del servicio.
type EmergencyReferralOption func(*emergencyMeasureReferralService)

// WithCaracterizacionReader habilita el bloque "Entrevista de caracterización"
// en el detalle de la remisión.
func WithCaracterizacionReader(r CaracterizacionReader) EmergencyReferralOption {
	return func(s *emergencyMeasureReferralService) { s.caracterizacion = r }
}

func NewEmergencyMeasureReferralService(repo repository.EmergencyMeasureReferralRepository, agents repository.AgentLightRepository, opts ...EmergencyReferralOption) EmergencyMeasureReferralService {
	s := &emergencyMeasureReferralService{repo: repo, agents: agents}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *emergencyMeasureReferralService) List(ctx context.Context, in EmergencyReferralListInput) (*EmergencyReferralListResponse, error) {
	if err := validateListFilters(in); err != nil {
		return nil, err
	}
	counts, err := s.repo.CountByStatus(ctx, in.Vista, in.SessionAgentID)
	if err != nil {
		return nil, err
	}
	page := in.Page
	if page < 1 {
		page = 1
	}
	filter := repository.EmergencyReferralListFilter{
		Vista:      in.Vista,
		AgentICode: in.SessionAgentID,
		Q:          strings.TrimSpace(in.Q),
		Status:     in.Status,
		AgentID:    in.AgentID,
		Urgency:    in.Urgency,
		Page:       page,
		PageSize:   emergencyReferralPageSize,
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	items := make([]EmergencyReferralItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	resp := &EmergencyReferralListResponse{
		Alcance:  sumCounts(counts),
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: emergencyReferralPageSize,
	}
	if in.Vista == "supervisor" {
		resp.Cards = supervisorCards(counts, resp.Alcance)
	} else if in.Vista == "agente" || in.Vista == "remitente" {
		resp.Cards = agenteCards(counts, resp.Alcance)
	} else {
		resp.Banner = bannerDe(in.Vista)
	}
	return resp, nil
}

func (s *emergencyMeasureReferralService) Detail(ctx context.Context, vista, sessionAgentID, id string) (*EmergencyReferralDetail, error) {
	row, err := s.repo.FindDetail(ctx, vista, sessionAgentID, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, ErrReferralNotFound
	}
	detail := &EmergencyReferralDetail{
		EmergencyReferralItem: toItem(row.EmergencyReferralRow),
		Reason:                row.Reason,
		RejectionReason:       row.RejectionReason,
		AssignmentComment:     row.AssignmentComment,
		SubmittedByTeam:       row.SubmittedByTeam,
		ChildrenNumber:        row.ChildrenNumber,
		ChildrenAges:          row.ChildrenAges,
		RequiresInterpreter:   row.RequiresInterpreter,
	}
	// Solo se llega aquí si FindDetail ya validó el alcance de la vista; el bloque
	// hereda el permiso get_remision_medida_detalle del endpoint.
	if s.caracterizacion != nil {
		c, err := s.caracterizacion.PorRemision(ctx, row.ID)
		if err != nil {
			log.Printf("[EmergencyReferral.Detail] WARN: no se pudo leer la caracterización de %s: %v", row.ID, err)
			detail.CaracterizacionError = "No se pudo cargar la entrevista de caracterización."
		} else {
			detail.Caracterizacion = c
		}
	}
	if s.db != nil {
		obs, err := leerObservacionSeguimiento(ctx, s.db, row.ID)
		if err != nil {
			log.Printf("[EmergencyReferral.Detail] WARN: no se pudo leer la observación del seguimiento de %s: %v", row.ID, err)
		} else {
			detail.ObservacionSeguimiento = obs
		}
	}
	return detail, nil
}

func (s *emergencyMeasureReferralService) Agents(ctx context.Context) (*EmergencyReferralCatalogResponse, error) {
	return s.catalog(ctx, "am")
}

func (s *emergencyMeasureReferralService) Reviewers(ctx context.Context) (*EmergencyReferralCatalogResponse, error) {
	return s.catalogRoles(ctx, models.CaseTaskRoleEquipoTecnicoMedidas, "te")
}

func (s *emergencyMeasureReferralService) catalog(ctx context.Context, role string) (*EmergencyReferralCatalogResponse, error) {
	people, err := s.agents.FindAllByRole(ctx, role)
	if err != nil {
		return nil, err
	}
	items := make([]EmergencyReferralCatalogItem, 0, len(people))
	for _, person := range people {
		items = append(items, EmergencyReferralCatalogItem{
			ID:     person.ICode,
			Nombre: strings.TrimSpace(person.Names + " " + person.LastNames),
		})
	}
	return &EmergencyReferralCatalogResponse{Items: items}, nil
}

// catalogRoles junta usuarios activos de varios roles y deja uno por icode.
func (s *emergencyMeasureReferralService) catalogRoles(ctx context.Context, roles ...string) (*EmergencyReferralCatalogResponse, error) {
	seen := map[string]struct{}{}
	items := make([]EmergencyReferralCatalogItem, 0)
	for _, role := range roles {
		people, err := s.agents.FindAllByRole(ctx, role)
		if err != nil {
			return nil, err
		}
		for _, person := range people {
			if _, ok := seen[person.ICode]; ok {
				continue
			}
			seen[person.ICode] = struct{}{}
			items = append(items, EmergencyReferralCatalogItem{
				ID:     person.ICode,
				Nombre: strings.TrimSpace(person.Names + " " + person.LastNames),
			})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Nombre < items[j].Nombre
	})
	return &EmergencyReferralCatalogResponse{Items: items}, nil
}

// userHasReviewerRole acepta Equipo Técnico de Medidas (em) y Equipo Técnico (te).
func (s *emergencyMeasureReferralService) userHasReviewerRole(ctx context.Context, professionalID string) (bool, error) {
	for _, role := range []string{models.CaseTaskRoleEquipoTecnicoMedidas, "te"} {
		active, err := s.repo.UserHasActiveRole(ctx, professionalID, role)
		if err != nil {
			return false, err
		}
		if active {
			return true, nil
		}
	}
	return false, nil
}

func (s *emergencyMeasureReferralService) Reassign(ctx context.Context, ids []string, agentID, actorID string, comments map[string]string) (*EmergencyReferralReassignResult, error) {
	clean := uniqueIDs(ids)
	if len(clean) == 0 || strings.TrimSpace(agentID) == "" {
		return nil, ErrReferralInvalidFilter
	}
	ok, err := s.repo.UserHasActiveRole(ctx, agentID, "am")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrReferralInvalidAgent
	}
	if err := s.repo.Reassign(ctx, clean, agentID, actorID, comments); err != nil {
		if errors.Is(err, repository.ErrReferralMissing) {
			return nil, ErrReferralNotFound
		}
		return nil, err
	}
	return &EmergencyReferralReassignResult{Updated: clean}, nil
}

func (s *emergencyMeasureReferralService) Review(ctx context.Context, id, professionalID, concept, result string) (*EmergencyReferralItem, error) {
	concept = strings.TrimSpace(concept)
	newStatus, ok := models.EmergencyReferralStatusPorRevision(result)
	if strings.TrimSpace(id) == "" || strings.TrimSpace(professionalID) == "" || concept == "" || !ok {
		return nil, ErrReferralInvalidReview
	}
	active, err := s.userHasReviewerRole(ctx, professionalID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, ErrReferralInvalidReview
	}
	today := time.Now().Format("2006-01-02")
	found, pending, err := s.repo.Review(ctx, id, professionalID, concept, result, newStatus, today)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrReferralNotFound
	}
	if !pending {
		return nil, ErrReferralConflict
	}
	rows, err := s.repo.List(ctx, repository.EmergencyReferralListFilter{Vista: "supervisor", ID: id})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.ID == id {
			item := toItem(row)
			return &item, nil
		}
	}
	return nil, ErrReferralNotFound
}

func validateListFilters(in EmergencyReferralListInput) error {
	if in.Urgency != "" && in.Urgency != models.EmergencyReferralUrgencyRiesgoInminente && in.Urgency != models.EmergencyReferralUrgencyNormal {
		return ErrReferralInvalidFilter
	}
	if in.Status == "" {
		return nil
	}
	if !statusKnown(in.Status) {
		return ErrReferralInvalidFilter
	}
	if in.Vista == "agente" && !contains(models.EmergencyReferralStatusesAgente(), in.Status) {
		return ErrReferralInvalidFilter
	}
	return nil
}

func statusKnown(status string) bool {
	return models.EmergencyReferralStatusLabel(status) != status
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func uniqueIDs(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func sumCounts(counts map[string]int) int {
	n := 0
	for _, v := range counts {
		n += v
	}
	return n
}

func countOf(counts map[string]int, statuses ...string) int {
	n := 0
	for _, status := range statuses {
		n += counts[status]
	}
	return n
}

func supervisorCards(counts map[string]int, total int) []EmergencyReferralCard {
	return []EmergencyReferralCard{
		{Key: "total", Label: "Total", Value: total},
		{Key: "riesgo", Label: "🔥 Riesgo inminente", Value: countOf(counts, models.EmergencyReferralStatusesRiesgo()...)},
		{Key: "revision", Label: "Pendiente de Revisión", Value: counts[models.EmergencyReferralStatusPendienteDeRevision]},
		{Key: "porAsignar", Label: "Por asignar", Value: counts[models.EmergencyReferralStatusPorAsignar]},
		{Key: "asignadas", Label: "Asignadas", Value: counts[models.EmergencyReferralStatusAsignada]},
		{Key: "gestion", Label: "En gestión documental", Value: counts[models.EmergencyReferralStatusEnGestionDocumental]},
		{Key: "caracterizado", Label: "Caracterizado", Value: counts[models.EmergencyReferralStatusCaracterizado]},
		{Key: "aprobadas", Label: "Aprobadas", Value: counts[models.EmergencyReferralStatusAprobadas]},
	}
}

func agenteCards(counts map[string]int, total int) []EmergencyReferralCard {
	return []EmergencyReferralCard{
		{Key: "total", Label: "Mis remisiones", Value: total},
		{Key: "riesgo", Label: "🔥 Riesgo inminente", Value: counts[models.EmergencyReferralStatusRiesgoPorConfirmarSeguridad]},
		{Key: "asignadas", Label: "Asignadas", Value: counts[models.EmergencyReferralStatusAsignada]},
		{Key: "gestion", Label: "En gestión documental", Value: counts[models.EmergencyReferralStatusEnGestionDocumental]},
		{Key: "aprobadas", Label: "Aprobadas", Value: counts[models.EmergencyReferralStatusAprobadas]},
		{Key: "seguimiento", Label: "En Seguimiento", Value: counts[models.EmergencyReferralStatusEnSeguimiento]},
	}
}

func bannerDe(vista string) *EmergencyReferralBanner {
	switch vista {
	case "equipo-tecnico":
		return &EmergencyReferralBanner{
			Tono:  "equipo",
			Texto: "Bandeja \"Pendiente de Revisión\": casos remitidos a Medidas de Emergencia a la espera del concepto cualificado del Equipo Técnico.",
		}
	case "supervision-convenio":
		return &EmergencyReferralBanner{
			Tono:  "convenio",
			Texto: "Mostrando casos \"Por revisar trazabilidad\", \"Por aprobar cotizaciones\" y \"Riesgo inminente: por escalar a Cruz Roja\" (prioritario) a cargo de Supervisión del Convenio.",
		}
	case "cruz-roja":
		return &EmergencyReferralBanner{
			Tono:  "cruz-roja",
			Texto: "Mostrando casos \"Por cotizar\", \"Riesgo inminente: por entregar medida\" (prioritario) y \"Aprobadas\" pendientes de otorgamiento.",
		}
	default:
		return nil
	}
}

func toItem(row repository.EmergencyReferralRow) EmergencyReferralItem {
	item := EmergencyReferralItem{
		ID:              row.ID,
		CaseICode:       row.CaseICode,
		CaseName:        row.CaseName,
		DocNumber:       row.DocNumber,
		VictimPhone:     row.VictimPhone,
		RiskLabel:       row.RiskLabel,
		Municipality:    row.Municipality,
		Measures:        row.Measures,
		Urgency:         row.Urgency,
		UrgencyLabel:    models.EmergencyReferralUrgencyLabel(row.Urgency),
		SubmittedByName: row.SubmittedByName,
		ReferredAt:      row.ReferredAt,
		Reason:          row.Reason,
		Status:          row.Status,
		StatusLabel:     models.EmergencyReferralStatusLabel(row.Status),
	}
	if item.Measures == nil {
		item.Measures = []string{}
	}
	if row.AssignedAgentID != "" {
		item.AssignedAgent = &EmergencyReferralAgent{ID: row.AssignedAgentID, Nombre: row.AssignedAgentName}
	}
	if row.ReviewResult != "" || row.ReviewProfessionalName != "" {
		item.TechnicalReview = &EmergencyReferralReview{
			ProfessionalName: row.ReviewProfessionalName,
			Concept:          row.ReviewConcept,
			Result:           row.ReviewResult,
			ResultLabel:      models.EmergencyReferralReviewLabel(row.ReviewResult),
			Date:             row.ReviewDate,
		}
	}
	return item
}
