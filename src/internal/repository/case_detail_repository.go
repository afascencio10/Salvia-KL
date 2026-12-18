// Package repository — case_detail_repository.go
// Repositorio GORM para la pantalla de detalle de caso (rol sv).
package repository

import (
	"bitsflow/internal/models"
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CaseDetailData agrupa los datos que necesita la pantalla de detalle.
type CaseDetailData struct {
	Case       models.VictimCase
	Form1      *models.VictimCaseForm1
	Form2      *models.VictimCaseForm2
	FollowUp   *models.FollowUp
	Entries    []models.FollowUpEntry
	FollowUpsV2 []models.FollowUpV2
	TownName    string `json:"townName"`
	DeptName    string `json:"deptName"`
	DenunciasAnteriores int `json:"denunciasAnteriores"`
	AgentName           string `json:"agentName"`
	TimelineEvents []models.CaseTimelineEvent `json:"timelineEvents"`
	EmergencyMeasures      []models.EmergencyMeasure      `json:"emergencyMeasures"`
	// EmergencyReferrals AJU-3: remisiones bajo las que se agrupan las medidas (ver
	// case_detail_emergency_referrals.go).
	EmergencyReferrals []EmergencyReferralView `json:"emergencyReferrals"`
	PsychosocialSupports   []PsychosocialSupportView      `json:"psychosocialSupports"`
	EconomicStabilizations []models.EconomicStabilization `json:"economicStabilizations"`
	ComentariosEquipoTecnico []models.CaseTaskCommentItem  `json:"comentariosEquipoTecnico"`
	Barriers               []models.BarrierV2              `json:"barriers"`
	// Campos resumen del caso (form2 enums resueltos)
	TipoViolencia     []string `json:"tipoViolencia"`
	SubtipoViolencia  []string `json:"subtipoViolencia"`
	AmbitoViolencia   []string `json:"ambitoViolencia"`
	Nacionalidad      string   `json:"nacionalidadResumen"`
	Genero            string   `json:"generoResumen"`
	Diversidad        string   `json:"diversidadResumen"`
	LugarHechos       string   `json:"lugarHechos"`
	TerritorioOcurrencia string `json:"territorioOcurrencia"`
	EdadCalculada        *int64 `json:"edadCalculada"`
	TipoAgresorResumen   string `json:"tipoAgresorResumen"`
	NombreIdentitario    string `json:"nombreIdentitario"`
	PlanAtencion         []string `json:"planAtencion"`
	PlanAtencionExplicacion string `json:"planAtencionExplicacion"`
	AjusteRazonable      []string `json:"ajusteRazonable"`
}

// PsychosocialSessionView — sesión programada dentro de una remisión psicosocial.
type PsychosocialSessionView struct {
	ID               string  `json:"id"`
	ScheduledDate    *string `json:"scheduledDate"`
	ScheduledTime    string  `json:"scheduledTime"`
	Status           string  `json:"status"`
	IsCompleted      bool    `json:"isCompleted"`
	// IsPsicoSession indica si el contacto fue una sesión psicosocial efectiva.
	// Un primer contacto sin voluntariedad queda completado pero con isPsicoSession=false,
	// lo que permite al frontend mostrarlo como "no efectivo por voluntariedad".
	IsPsicoSession   bool    `json:"isPsicoSession"`
	SessionType      string  `json:"sessionType"`
	Summary          string  `json:"summary"`
	ProfessionalName string  `json:"professionalName"`
	ProfessionalID   string  `json:"professionalId"`
	Observations     string  `json:"observations"`
	RegisteredByName string  `json:"registeredByName"`
}

// PsychosocialSupportView — remisión + sus sesiones + asignación resuelta.
type PsychosocialSupportView struct {
	models.PsychosocialSupport
	Sessions          []PsychosocialSessionView `json:"sessions"`
	SubmittedByName   string                    `json:"submittedByName"`
	DuplaName         string                    `json:"duplaName"`
	PsychologistName  string                    `json:"psychologistName"`
	SocialWorkerName  string                    `json:"socialWorkerName"`
	ProfessionalName  string                    `json:"professionalName"`
	ProfessionalRole  string                    `json:"professionalRole"`
}

type CaseDetailRepository interface {
	GetByICode(ctx context.Context, caseICode string) (*CaseDetailData, error)
	CreateFollowUpV2(ctx context.Context, followUp *models.FollowUpV2) error
	CountFollowUpsByCaseID(ctx context.Context, caseID string) (int, error)
	CreateTimelineEvent(ctx context.Context, event *models.CaseTimelineEvent) error
	UpdateFollowUpAgent(ctx context.Context, followUpID string, newAgentID string) error
}

type caseDetailRepository struct {
	db           *gorm.DB
	caseTaskRepo CaseTaskRepository
}

func NewCaseDetailRepository(db *gorm.DB, caseTaskRepo CaseTaskRepository) CaseDetailRepository {
	return &caseDetailRepository{db: db, caseTaskRepo: caseTaskRepo}
}

func (r *caseDetailRepository) GetByICode(ctx context.Context, caseICode string) (*CaseDetailData, error) {
	result := &CaseDetailData{}

	// Query 1: caso por icode
	var vc models.VictimCase
	if err := r.db.WithContext(ctx).
		Where("victim_case_i_code = ?", caseICode).
		First(&vc).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	result.Case = vc

	// Resolver nombre del agente asignado (agent_id en victim_case)
	if vc.AgentId != nil && *vc.AgentId != "" {
		var agentName string
		r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')
			FROM security.general_user gu
			JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
			WHERE gu.general_user_i_code = ?
		`, *vc.AgentId).Scan(&agentName)
		result.AgentName = strings.TrimSpace(agentName)
	}

	// Resolver nombre del municipio y departamento
	// Cadena: victim_case.town_code → town.city_id → city.city_name + city.department_id → department.department_name
	if vc.VictimCaseTownCode != "" {
		type townCityDept struct {
			CityName string `gorm:"column:city_name"`
			DeptName string `gorm:"column:department_name"`
		}
		var tcd townCityDept
		err := r.db.WithContext(ctx).Raw(`
			SELECT c.city_name, d.department_name
			FROM security.town t
			JOIN security.city c ON c.city_id = t.city_id
			JOIN security.department d ON d.department_id = c.department_id
			WHERE t.town_code = ?
			LIMIT 1
		`, vc.VictimCaseTownCode).Scan(&tcd).Error
		if err == nil {
			result.TownName = tcd.CityName
			result.DeptName = tcd.DeptName
		}
	}

	// Contar denuncias anteriores: cuántos victim_case tienen el mismo doc_number
	if vc.VictimCaseVictimDocNumber != "" {
		var count int64
		r.db.WithContext(ctx).
			Model(&models.VictimCase{}).
			Where("victim_case_victim_doc_number = ?", vc.VictimCaseVictimDocNumber).
			Count(&count)
		if count > 1 {
			result.DenunciasAnteriores = int(count - 1) // restar el caso actual
		}
	}

	// Query 2: form_1 del caso — usa el ID numérico como FK
	var form1 models.VictimCaseForm1
	if err := r.db.WithContext(ctx).
		Where("victim_case_form1_victim_case = ?", vc.VictimCaseId).
		First(&form1).Error; err == nil {
		result.Form1 = &form1
	}

	// Query: form2 del caso (nivel de riesgo)
	var form2 models.VictimCaseForm2
	if err := r.db.WithContext(ctx).
		Where("victim_case_form2_victim_case = ?", vc.VictimCaseId).
		First(&form2).Error; err == nil {
		result.Form2 = &form2

		// Cargar enums relacionados al form2 (tipo violencia, subtipo, ámbito)
		// La tabla relacional usa victim_case_form2_id (PK de form2)
		type enumRow struct {
			Name     string `gorm:"column:enum_name"`
			Category string `gorm:"column:enum_category"`
		}
		var enums []enumRow
		r.db.WithContext(ctx).Raw(`
			SELECT e.victim_case_form2_enums_name AS enum_name,
			       e.victim_case_form2_enums_category AS enum_category
			FROM salvia.rel_victim_case_form2_enums_victim_case_form2 rel
			JOIN salvia.victim_case_form2_enums e ON e.victim_case_form2_enums_id = rel.victim_case_form2_enums_id
			WHERE rel.victim_case_form2_id = (
				SELECT victim_case_form2_id FROM salvia.victim_case_form2
				WHERE victim_case_form2_victim_case = ? LIMIT 1
			)
		`, vc.VictimCaseId).Scan(&enums)

		for _, en := range enums {
			cat := en.Category
			switch {
			case strings.Contains(cat, "subtype_violence_experienced"):
				result.SubtipoViolencia = append(result.SubtipoViolencia, en.Name)
			case strings.Contains(cat, "type_violence_experienced"):
				result.TipoViolencia = append(result.TipoViolencia, en.Name)
			case strings.Contains(cat, "scope_of_violence"):
				result.AmbitoViolencia = append(result.AmbitoViolencia, en.Name)
			case strings.Contains(cat, "action_plan"):
				result.PlanAtencion = append(result.PlanAtencion, en.Name)
			case strings.Contains(cat, "adjustments_gbv"):
				result.AjusteRazonable = append(result.AjusteRazonable, en.Name)
			}
		}

		// Resolver género y nacionalidad (campos de selección única ya resueltos por el componente case-info)
		// Para el resumen usamos los mismos JOINs que case_info_repository
		type resumenRow struct {
			Genero       string `gorm:"column:genero"`
			Nacionalidad string `gorm:"column:nacionalidad"`
			Edad         *int64 `gorm:"column:edad"`
			RelAgresor   string `gorm:"column:rel_agresor"`
		}
		var resumen resumenRow
		r.db.WithContext(ctx).Raw(`
			SELECT
				COALESCE(gi.victim_case_form2_enums_name, '') AS genero,
				COALESCE(na.victim_case_form2_enums_name, '') AS nacionalidad,
				EXTRACT(YEAR FROM AGE(NOW(), f2.victim_case_form2_birth_date))::int AS edad,
				COALESCE(ra.victim_case_form2_enums_name, '') AS rel_agresor
			FROM salvia.victim_case_form2 f2
			LEFT JOIN salvia.victim_case_form2_enums gi ON gi.victim_case_form2_enums_id = f2.victim_case_form2_gender_identity
			LEFT JOIN salvia.victim_case_form2_enums na ON na.victim_case_form2_enums_id = f2.victim_case_form2_nationality
			LEFT JOIN salvia.victim_case_form2_enums ra ON ra.victim_case_form2_enums_id = f2.victim_case_form2_relationship_with_presumed_aggressor
			WHERE f2.victim_case_form2_victim_case = ? LIMIT 1
		`, vc.VictimCaseId).Scan(&resumen)
		result.Genero = resumen.Genero
		result.Nacionalidad = resumen.Nacionalidad
		result.EdadCalculada = resumen.Edad
		result.TipoAgresorResumen = resumen.RelAgresor

		// Nombre identitario: V2 guarda en victim_case_form2_identity_name y
		// Registro V3 (CI_3) en victim_case_form2_victim_identity_name.
		var identityName string
		r.db.WithContext(ctx).Raw(`SELECT COALESCE(victim_case_form2_identity_name, '') FROM salvia.victim_case_form2 WHERE victim_case_form2_victim_case = ?`, vc.VictimCaseId).Scan(&identityName)
		if strings.TrimSpace(identityName) == "" {
			// Consulta separada: si la columna V3 no existe en algún entorno, no afecta la lectura V2.
			r.db.WithContext(ctx).Raw(`SELECT COALESCE(victim_case_form2_victim_identity_name, '') FROM salvia.victim_case_form2 WHERE victim_case_form2_victim_case = ?`, vc.VictimCaseId).Scan(&identityName)
		}
		if identityName != "" {
			result.NombreIdentitario = identityName
		} else {
			result.NombreIdentitario = "No registra"
		}

		// Territorio de ocurrencia (municipio de los hechos)
		if form2FactsTown := ""; true {
			var factsTown string
			r.db.WithContext(ctx).Raw(`
				SELECT COALESCE(c.city_name, '') FROM salvia.victim_case_form2 f2
				LEFT JOIN security.town t ON t.town_code = f2.victim_case_form2_facts_town_code
				LEFT JOIN security.city c ON c.city_id = t.city_id
				WHERE f2.victim_case_form2_victim_case = ? LIMIT 1
			`, vc.VictimCaseId).Scan(&factsTown)
			_ = form2FactsTown
			result.TerritorioOcurrencia = factsTown
		}

		// Explicación de gestión (salivaManagementExplanation)
		var mgmtExplanation string
		r.db.WithContext(ctx).Raw(`SELECT COALESCE(victim_case_form2_saliva_management_explanation, '') FROM salvia.victim_case_form2 WHERE victim_case_form2_victim_case = ?`, vc.VictimCaseId).Scan(&mgmtExplanation)
		result.PlanAtencionExplicacion = mgmtExplanation

	}

	// Actualización perezosa de vencimiento: los seguimientos que siguen
	// PENDIENTE/REPROGRAMADO pero cuya fecha programada ya quedó atrás (comparando
	// contra la fecha actual en hora Colombia) se marcan como VENCIDO en la BD.
	// Esto mantiene el estado consistente sin depender de un job programado; se
	// hace por caso al abrir el detalle, con un UPDATE acotado a este caso.
	//
	// El día programado se calcula con followUpScheduledDayExpr (misma regla que la
	// lista de casos y el detalle): las fechas del calendario automático se guardan a
	// medianoche UTC y pasarlas a Bogotá las corría al día anterior, así que un
	// seguimiento de HOY quedaba VENCIDO desde la mañana. Ahora vence al día siguiente.
	//
	// AJU-1: un seguimiento con el formulario iniciado (form_submission_id) puede
	// terminarse hasta las 12:00 m. (Colombia) del siguiente día hábil después de su
	// día programado (FollowUpFormDeadline: los fines de semana y festivos no cuentan).
	// Pasado ese instante queda NO_COMPLETADO, no VENCIDO. Ese plazo se calcula en Go
	// (una sola definición, que también recibe el frontend en form_deadline) y se
	// compara contra el instante actual, no contra la fecha.
	hoyBogota := "(now() AT TIME ZONE '" + casesListTimezone + "')::date"
	iniciado := "COALESCE(form_submission_id, '') <> ''"
	abiertos := []string{models.FollowUpStatusPendiente, models.FollowUpStatusReprogramado}

	// Sin iniciar: vencen al día siguiente del programado.
	r.db.WithContext(ctx).
		Model(&models.FollowUpV2{}).
		Where("case_id = ?", vc.VictimCaseICode).
		Where("status IN ?", abiertos).
		Where("NOT (" + iniciado + ")").
		Where(followUpScheduledDayExpr + " < " + hoyBogota).
		Update("status", models.FollowUpStatusVencido)

	// Sin iniciar marcados VENCIDO antes de tiempo (día programado hoy o futuro):
	// vuelven a PENDIENTE. Este UPDATE perezoso es el único lugar que escribe VENCIDO.
	r.db.WithContext(ctx).
		Model(&models.FollowUpV2{}).
		Where("case_id = ?", vc.VictimCaseICode).
		Where("status = ?", models.FollowUpStatusVencido).
		Where("completed_at IS NULL").
		Where("NOT (" + iniciado + ")").
		Where(followUpScheduledDayExpr + " >= " + hoyBogota).
		Update("status", models.FollowUpStatusPendiente)

	// Iniciados sin terminar: según el plazo pasan a NO_COMPLETADO (ya venció) o a
	// PENDIENTE (siguen en tiempo; corrige los que una regla anterior dejó VENCIDO
	// o NO_COMPLETADO antes de tiempo).
	var iniciados []models.FollowUpV2
	r.db.WithContext(ctx).
		Where("case_id = ?", vc.VictimCaseICode).
		Where("status IN ?", append([]string{models.FollowUpStatusVencido, models.FollowUpStatusNoCompletado}, abiertos...)).
		Where("completed_at IS NULL").
		Where(iniciado).
		Find(&iniciados)
	ahora := time.Now()
	var idsNoCompletado, idsPendiente []string
	for _, f := range iniciados {
		vencido := !ahora.Before(FollowUpFormDeadline(f))
		switch {
		case vencido && f.Status != models.FollowUpStatusNoCompletado:
			idsNoCompletado = append(idsNoCompletado, f.ID)
		case !vencido && (f.Status == models.FollowUpStatusVencido || f.Status == models.FollowUpStatusNoCompletado):
			idsPendiente = append(idsPendiente, f.ID)
		}
	}
	if len(idsNoCompletado) > 0 {
		r.db.WithContext(ctx).
			Model(&models.FollowUpV2{}).
			Where("id IN ?", idsNoCompletado).
			Update("status", models.FollowUpStatusNoCompletado)
	}
	if len(idsPendiente) > 0 {
		r.db.WithContext(ctx).
			Model(&models.FollowUpV2{}).
			Where("id IN ?", idsPendiente).
			Update("status", models.FollowUpStatusPendiente)
	}

	// Query 4: seguimientos v2 del caso (por icode) — ordenados por fecha programada
	var followUpsV2 []models.FollowUpV2
	r.db.WithContext(ctx).
		Where("case_id = ?", vc.VictimCaseICode).
		Order("scheduled_date ASC").
		Find(&followUpsV2)
	FillFollowUpFormDeadlines(followUpsV2)

	// Cargar intentos de contacto para cada seguimiento (esquema 3×3)
	for i := range followUpsV2 {
		var attempts []models.FollowUpAttempt
		r.db.WithContext(ctx).
			Where("follow_up_id = ?", followUpsV2[i].ID).
			Order("created_at ASC").
			Find(&attempts)
		followUpsV2[i].FollowUpAttempts = attempts

		// Resolver el nombre del agente del seguimiento en el backend (igual que el
		// responsable del caso) para que el frontend muestre SIEMPRE el nombre y nunca
		// el código. Se matchea por i_code (lo normal) o por general_user_id (UUID),
		// cubriendo registros donde el agent_id quedó guardado como UUID.
		if followUpsV2[i].AgentID != nil && *followUpsV2[i].AgentID != "" {
			var agentName string
			r.db.WithContext(ctx).Raw(`
				SELECT TRIM(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, ''))
				FROM security.general_user gu
				JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
				WHERE gu.general_user_i_code = ? OR gu.general_user_id::text = ?
				LIMIT 1
			`, *followUpsV2[i].AgentID, *followUpsV2[i].AgentID).Scan(&agentName)
			followUpsV2[i].AgentFullName = strings.TrimSpace(agentName)
		}
	}

	result.FollowUpsV2 = followUpsV2

	// Query: eventos del timeline del caso
	var events []models.CaseTimelineEvent
	r.db.WithContext(ctx).
		Where("case_id = ?", vc.VictimCaseICode).
		Order("created_at DESC").
		Find(&events)
	result.TimelineEvents = events

	// Derivaciones: medidas de emergencia, psicosocial, estabilizacion economica
	var em []models.EmergencyMeasure
	r.db.WithContext(ctx).Where("case_id = ?", vc.VictimCaseICode).Find(&em)
	result.EmergencyMeasures = em
	result.EmergencyReferrals = r.loadEmergencyReferrals(ctx, vc.VictimCaseICode, em)

	var ps []models.PsychosocialSupport
	r.db.WithContext(ctx).Where("case_id = ?", vc.VictimCaseICode).Find(&ps)

	// Cargar sesiones (team_contact) y asignación resuelta (remitente, dupla, profesional) por remisión.
	psViews := make([]PsychosocialSupportView, 0, len(ps))
	for _, remision := range ps {
		var enrich struct {
			SubmittedByNames      string `gorm:"column:submitted_by_names"`
			SubmittedByLastNames  string `gorm:"column:submitted_by_last_names"`
			DuplaName             string `gorm:"column:dupla_name"`
			PsychologistName      string `gorm:"column:psychologist_name"`
			SocialWorkerName      string `gorm:"column:social_worker_name"`
			ProfessionalName      string `gorm:"column:professional_name"`
			ProfessionalSpecialty string `gorm:"column:professional_specialty"`
			ImminentRisk          bool   `gorm:"column:imminent_risk"`
		}
		r.db.WithContext(ctx).Raw(`
			SELECT
				COALESCE(submitter_gup.general_user_profile_names, '') AS submitted_by_names,
				COALESCE(submitter_gup.general_user_profile_last_names, '') AS submitted_by_last_names,
				COALESCE(d.name, '') AS dupla_name,
				COALESCE(psych_gup.general_user_profile_names || ' ' || psych_gup.general_user_profile_last_names, '') AS psychologist_name,
				COALESCE(sw_gup.general_user_profile_names || ' ' || sw_gup.general_user_profile_last_names, '') AS social_worker_name,
				COALESCE(prof_gup.general_user_profile_names || ' ' || prof_gup.general_user_profile_last_names, '') AS professional_name,
				`+psychosocialProfSpecialtySelect+` AS professional_specialty,
				`+psychosocialImminentSQL+` AS imminent_risk
			`+psychosocialListBaseFrom+`
			WHERE ps.id = ?
		`, remision.ID).Scan(&enrich)

		var sessions []PsychosocialSessionView
		r.db.WithContext(ctx).Raw(`
			SELECT
				tc.id AS id,
				TO_CHAR(tc.scheduled_date AT TIME ZONE 'America/Bogota', 'YYYY-MM-DD') AS scheduled_date,
				COALESCE(tc.scheduled_time, '') AS scheduled_time,
				CASE WHEN tc.is_completed THEN 'realizada' ELSE COALESCE(tc.status, 'programada') END AS status,
				tc.is_completed AS is_completed,
				tc.is_psico_session AS is_psico_session,
				COALESCE(tc.session_type, '') AS session_type,
				COALESCE(tc.summary, '') AS summary,
				COALESCE(TRIM(CONCAT(gup.general_user_profile_names, ' ', gup.general_user_profile_last_names)), '') AS professional_name,
				COALESCE(gu.general_user_i_code::text, tc.professional_id, '') AS professional_id,
				COALESCE(tc.observations, '') AS observations,
				COALESCE(tc.registered_by_name, '') AS registered_by_name
			FROM salvia.team_contact tc
			LEFT JOIN security.general_user gu
			       ON gu.general_user_id::text = BTRIM(COALESCE(tc.professional_id,''))
			       OR gu.general_user_i_code::text = BTRIM(COALESCE(tc.professional_id,''))
			LEFT JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
			WHERE tc.deleted_at IS NULL
			  AND (tc.psicosocial_id = ? OR tc.case_id = ?)
			  AND (
			        tc.is_psico_session = true
			        -- Primer contacto sin voluntariedad: completado, no es sesión efectiva,
			        -- pero debe listarse como "no efectivo por voluntariedad".
			     OR (tc.is_completed = true AND tc.is_psico_session = false AND tc.session_type = 'PRIMER_CONTACTO')
			  )
			ORDER BY tc.scheduled_date DESC
		`, remision.ID, vc.VictimCaseICode).Scan(&sessions)
		remision.ImminentRisk = enrich.ImminentRisk
		psViews = append(psViews, PsychosocialSupportView{
			PsychosocialSupport: remision,
			Sessions:            sessions,
			SubmittedByName:     strings.TrimSpace(enrich.SubmittedByNames + " " + enrich.SubmittedByLastNames),
			DuplaName:           enrich.DuplaName,
			PsychologistName:    strings.TrimSpace(enrich.PsychologistName),
			SocialWorkerName:    strings.TrimSpace(enrich.SocialWorkerName),
			ProfessionalName:    strings.TrimSpace(enrich.ProfessionalName),
			ProfessionalRole:    psychosocialRoleLabelFromSpecialty(enrich.ProfessionalSpecialty),
		})
	}
	result.PsychosocialSupports = psViews

	var es []models.EconomicStabilization
	r.db.WithContext(ctx).Where("case_id = ?", vc.VictimCaseICode).Find(&es)
	result.EconomicStabilizations = es

	comentarios, cErr := r.caseTaskRepo.FindCommentsByCaseID(ctx, vc.VictimCaseICode)
	if cErr == nil {
		result.ComentariosEquipoTecnico = comentarios
	} else {
		result.ComentariosEquipoTecnico = []models.CaseTaskCommentItem{}
	}

	var barriers []models.BarrierV2
	r.db.WithContext(ctx).Where("case_id = ?", vc.VictimCaseICode).Find(&barriers)
	result.Barriers = barriers

	// Si no tiene follow_up asignado, retornar solo el caso, form1 y followUpsV2
	if vc.VictimCaseFollowUpId == nil || *vc.VictimCaseFollowUpId == 0 {
		return result, nil
	}

	// Query 2: follow_up
	var fu models.FollowUp
	if err := r.db.WithContext(ctx).
		Where("follow_up_id = ?", *vc.VictimCaseFollowUpId).
		First(&fu).Error; err == nil {
		result.FollowUp = &fu
	}

	// Query 3: entries del follow_up
	var entries []models.FollowUpEntry
	r.db.WithContext(ctx).
		Where("follow_up_id = ?", *vc.VictimCaseFollowUpId).
		Order("follow_up_entry_completion_date ASC").
		Find(&entries)
	result.Entries = entries

	return result, nil
}

func (r *caseDetailRepository) CreateFollowUpV2(ctx context.Context, followUp *models.FollowUpV2) error {
	return r.db.WithContext(ctx).Create(followUp).Error
}

// CountFollowUpsByCaseID cuenta cuántos seguimientos tiene un caso para calcular el sequence_number.
func (r *caseDetailRepository) CountFollowUpsByCaseID(ctx context.Context, caseID string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.FollowUpV2{}).
		Where("case_id = ?", caseID).
		Count(&count).Error
	return int(count), err
}

func (r *caseDetailRepository) CreateTimelineEvent(ctx context.Context, event *models.CaseTimelineEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *caseDetailRepository) UpdateFollowUpAgent(ctx context.Context, followUpID string, newAgentID string) error {
	return r.db.WithContext(ctx).
		Model(&models.FollowUpV2{}).
		Where("id = ?", followUpID).
		Update("agent_id", newAgentID).Error
}
