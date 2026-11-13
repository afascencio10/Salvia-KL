package repository

import (
	"bitsflow/internal/models"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// EmergencyReferralListFilter es el recorte de la vista más los filtros de UI.
// AgentICode es el icode de sesión. Lo usan las vistas agente y remitente.
// AgentID es el filtro del supervisor: un icode o "sin-asignar".
// Page y PageSize recortan el listado. PageSize en 0 devuelve todas las filas.
type EmergencyReferralListFilter struct {
	Vista      string
	AgentICode string
	Q          string
	Status     string
	AgentID    string
	Urgency    string
	ID         string
	Page       int
	PageSize   int
}

// EmergencyReferralRow es una fila ya unida al caso, al agente y a la revisión.
type EmergencyReferralRow struct {
	ID                     string
	CaseICode              string
	CaseName               string
	DocNumber              string
	VictimPhone            string
	RiskLabel              string
	Municipality           string
	Measures               []string
	Urgency                string
	SubmittedByName        string
	ReferredAt             string
	Status                 string
	AssignedAgentID        string
	AssignedAgentName      string
	ReviewProfessionalName string
	ReviewConcept          string
	ReviewResult           string
	ReviewDate             string
	Reason                 string
}

// EmergencyReferralDetailRow es la fila del detalle: la del listado más motivo,
// devolución, equipo del remitente e hijos e intérprete del caso.
type EmergencyReferralDetailRow struct {
	EmergencyReferralRow
	RejectionReason     string
	AssignmentComment   string
	SubmittedByTeam     string
	ChildrenNumber      *int
	ChildrenAges        string
	RequiresInterpreter bool
}

type emergencyReferralScan struct {
	ID                     string `gorm:"column:id"`
	CaseICode              string `gorm:"column:case_i_code"`
	CaseName               string `gorm:"column:case_name"`
	DocNumber              string `gorm:"column:doc_number"`
	VictimPhone            string `gorm:"column:victim_phone"`
	RiskLabel              string `gorm:"column:risk_label"`
	Municipality           string `gorm:"column:municipality"`
	MeasuresJSON           string `gorm:"column:measures"`
	Urgency                string `gorm:"column:urgency"`
	SubmittedByName        string `gorm:"column:submitted_by_name"`
	ReferredAt             string `gorm:"column:referred_at"`
	Status                 string `gorm:"column:status"`
	AssignedAgentID        string `gorm:"column:assigned_agent_id"`
	AssignedAgentName      string `gorm:"column:assigned_agent_name"`
	ReviewProfessionalName string `gorm:"column:review_professional_name"`
	ReviewConcept          string `gorm:"column:review_concept"`
	ReviewResult           string `gorm:"column:review_result"`
	ReviewDate             string `gorm:"column:review_date"`
	Reason                 string `gorm:"column:reason"`
}

type emergencyReferralDetailScan struct {
	ID                     string        `gorm:"column:id"`
	CaseICode              string        `gorm:"column:case_i_code"`
	CaseName               string        `gorm:"column:case_name"`
	DocNumber              string        `gorm:"column:doc_number"`
	VictimPhone            string        `gorm:"column:victim_phone"`
	RiskLabel              string        `gorm:"column:risk_label"`
	Municipality           string        `gorm:"column:municipality"`
	MeasuresJSON           string        `gorm:"column:measures"`
	Urgency                string        `gorm:"column:urgency"`
	SubmittedByName        string        `gorm:"column:submitted_by_name"`
	ReferredAt             string        `gorm:"column:referred_at"`
	Status                 string        `gorm:"column:status"`
	AssignedAgentID        string        `gorm:"column:assigned_agent_id"`
	AssignedAgentName      string        `gorm:"column:assigned_agent_name"`
	ReviewProfessionalName string        `gorm:"column:review_professional_name"`
	ReviewConcept          string        `gorm:"column:review_concept"`
	ReviewResult           string        `gorm:"column:review_result"`
	ReviewDate             string        `gorm:"column:review_date"`
	Reason                 string        `gorm:"column:reason"`
	RejectionReason        string        `gorm:"column:rejection_reason"`
	AssignmentComment      string        `gorm:"column:assignment_comment"`
	SubmittedByTeam        string        `gorm:"column:submitted_by_team"`
	ChildrenNumber         sql.NullInt64 `gorm:"column:children_number"`
	ChildrenAges           string        `gorm:"column:children_ages"`
	InterpreterCode        string        `gorm:"column:interpreter_code"`
}

type statusCountRow struct {
	Status string `gorm:"column:status"`
	N      int    `gorm:"column:n"`
}

// EmergencyMeasureReferralRepository lee y actualiza la bandeja de medidas.
type EmergencyMeasureReferralRepository interface {
	CountByStatus(ctx context.Context, vista, agentICode string) (map[string]int, error)
	// Count cuenta las filas del listado después de los filtros de UI.
	Count(ctx context.Context, f EmergencyReferralListFilter) (int, error)
	List(ctx context.Context, f EmergencyReferralListFilter) ([]EmergencyReferralRow, error)
	// FindDetail lee una remisión dentro del recorte de la vista. Nil si no entra.
	FindDetail(ctx context.Context, vista, agentICode, id string) (*EmergencyReferralDetailRow, error)
	UserHasActiveRole(ctx context.Context, iCode, roleCode string) (bool, error)
	Reassign(ctx context.Context, ids []string, agentID, actorID string, comments map[string]string) error
	Review(ctx context.Context, id, professionalID, concept, result, newStatus, reviewDate string) (found bool, pending bool, err error)
	// CreateWithMeasures inserta la cabecera y sus medidas en una transacción.
	// El id de la cabecera queda en referral.ID. riesgoInminente se copia en cada medida.
	CreateWithMeasures(ctx context.Context, referral *models.EmergencyMeasureReferral, measureTypes []string, riesgoInminente bool) error
}

type emergencyMeasureReferralRepository struct {
	db *gorm.DB
}

func NewEmergencyMeasureReferralRepository(db *gorm.DB) EmergencyMeasureReferralRepository {
	return &emergencyMeasureReferralRepository{db: db}
}

// CreateWithMeasures crea una remisión y una medida ACTIVE por cada tipo.
// Si no queda ningún tipo, no inserta nada. riesgoInminente queda en cada medida.
func (r *emergencyMeasureReferralRepository) CreateWithMeasures(ctx context.Context, referral *models.EmergencyMeasureReferral, measureTypes []string, riesgoInminente bool) error {
	types := make([]string, 0, len(measureTypes))
	for _, tipo := range measureTypes {
		if tipo = strings.TrimSpace(tipo); tipo != "" {
			types = append(types, tipo)
		}
	}
	if referral == nil || strings.TrimSpace(referral.CaseID) == "" || len(types) == 0 {
		return fmt.Errorf("remisión sin caso o sin medidas")
	}
	if referral.ID == "" {
		referral.ID = uuid.NewString()
	}
	if referral.Status == "" {
		referral.Status = models.EmergencyReferralStatusPendienteDeRevision
	}
	if referral.Urgency == "" {
		referral.Urgency = models.EmergencyReferralUrgencyNormal
	}
	if referral.ReferredAt == nil {
		now := time.Now()
		day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		referral.ReferredAt = &day
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(referral).Error; err != nil {
			return err
		}
		referralID := referral.ID
		for _, tipo := range types {
			measure := &models.EmergencyMeasure{
				CaseID:          referral.CaseID,
				FollowUpID:      referral.FollowUpID,
				Type:            tipo,
				Status:          "ACTIVE",
				ReferralID:      &referralID,
				RiesgoInminente: riesgoInminente,
			}
			if err := tx.Create(measure).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// referralVictimPhoneSelect usa el mismo criterio que el listado de casos:
// teléfono del form 2 y, si no hay, el del contacto.
const referralVictimPhoneSelect = `
COALESCE(
	NULLIF((
		SELECT vf2.victim_case_form2_victim_phone::text
		FROM salvia.victim_case_form2 vf2
		WHERE vc.victim_case_id IS NOT NULL
		  AND vf2.victim_case_form2_victim_case = vc.victim_case_id
		ORDER BY vf2.victim_case_form2_id DESC
		LIMIT 1
	), ''),
	(
		SELECT vcf1.victim_contact_form1_phone::text
		FROM salvia.victim_contact_form1 vcf1
		WHERE vc.victim_case_victim_contact IS NOT NULL
		  AND vcf1.victim_contact_form1_victim_contact = vc.victim_case_victim_contact
		ORDER BY vcf1.victim_contact_form1_id DESC
		LIMIT 1
	),
	''
)`

const referralListSelect = `
	r.id::text AS id,
	COALESCE(vc.victim_case_i_code, r.case_id, '') AS case_i_code,
	TRIM(CONCAT(COALESCE(vc.victim_case_victim_names, ''), ' ', COALESCE(vc.victim_case_victim_last_names, ''))) AS case_name,
	COALESCE(vc.victim_case_victim_doc_number, '') AS doc_number,
	(` + referralVictimPhoneSelect + `) AS victim_phone,
	CASE
		WHEN risk_level.level IS NOT NULL THEN
			CASE risk_level.level
				WHEN 1 THEN 'Bajo'
				WHEN 2 THEN 'Moderado'
				WHEN 3 THEN 'Alto'
				WHEN 4 THEN 'Extremo'
				ELSE ''
			END
		WHEN COALESCE(f1.victim_case_form1_victim_femicide_risk, '') = '1' THEN 'Alto (feminicidio)'
		ELSE ''
	END AS risk_label,
	COALESCE(t.town_name, '') AS municipality,
	COALESCE((
		SELECT json_agg(em.type ORDER BY em.created_at)
		FROM salvia.emergency_measure em
		WHERE em.referral_id = r.id AND em.deleted_at IS NULL
	), '[]'::json)::text AS measures,
	COALESCE(r.urgency, '') AS urgency,
	TRIM(CONCAT(COALESCE(submitter_gup.general_user_profile_names, ''), ' ', COALESCE(submitter_gup.general_user_profile_last_names, ''))) AS submitted_by_name,
	COALESCE(TO_CHAR(r.referred_at, 'YYYY-MM-DD'), '') AS referred_at,
	COALESCE(r.status, '') AS status,
	COALESCE(r.assigned_agent_id, '') AS assigned_agent_id,
	TRIM(CONCAT(COALESCE(agent_gup.general_user_profile_names, ''), ' ', COALESCE(agent_gup.general_user_profile_last_names, ''))) AS assigned_agent_name,
	TRIM(CONCAT(COALESCE(review_gup.general_user_profile_names, ''), ' ', COALESCE(review_gup.general_user_profile_last_names, ''))) AS review_professional_name,
	COALESCE(r.review_concept, '') AS review_concept,
	COALESCE(r.review_result, '') AS review_result,
	COALESCE(TO_CHAR(r.review_date, 'YYYY-MM-DD'), '') AS review_date,
	COALESCE(r.reason, '') AS reason
`

const referralListFrom = `
FROM salvia.emergency_measure_referral r
LEFT JOIN salvia.victim_case vc
       ON NULLIF(BTRIM(r.case_id::text), '') IS NOT NULL
      AND vc.victim_case_i_code = BTRIM(r.case_id::text)
LEFT JOIN LATERAL (
       SELECT vf2.victim_case_form2_risk_level AS level
       FROM salvia.victim_case_form2 vf2
       WHERE vc.victim_case_id IS NOT NULL
         AND vf2.victim_case_form2_victim_case = vc.victim_case_id
       ORDER BY vf2.victim_case_form2_id DESC
       LIMIT 1
) risk_level ON true
LEFT JOIN LATERAL (
       SELECT f1.victim_case_form1_victim_femicide_risk
       FROM salvia.victim_case_form1 f1
       WHERE vc.victim_case_id IS NOT NULL
         AND f1.victim_case_form1_victim_case = vc.victim_case_id
       ORDER BY f1.victim_case_form1_id DESC
       LIMIT 1
) f1 ON true
LEFT JOIN security.town t
       ON t.town_code = vc.victim_case_victim_town_code
LEFT JOIN security.general_user submitter_gu
       ON NULLIF(BTRIM(r.submitted_by::text), '') IS NOT NULL
      AND submitter_gu.general_user_i_code::text = BTRIM(r.submitted_by::text)
LEFT JOIN security.general_user_profile submitter_gup
       ON submitter_gu.general_user_i_code IS NOT NULL
      AND submitter_gup.general_user_profile_id = submitter_gu.general_user_general_user_profile
LEFT JOIN security.general_user agent_gu
       ON NULLIF(BTRIM(r.assigned_agent_id::text), '') IS NOT NULL
      AND agent_gu.general_user_i_code::text = BTRIM(r.assigned_agent_id::text)
LEFT JOIN security.general_user_profile agent_gup
       ON agent_gu.general_user_i_code IS NOT NULL
      AND agent_gup.general_user_profile_id = agent_gu.general_user_general_user_profile
LEFT JOIN security.general_user review_gu
       ON NULLIF(BTRIM(r.review_professional_id::text), '') IS NOT NULL
      AND review_gu.general_user_i_code::text = BTRIM(r.review_professional_id::text)
LEFT JOIN security.general_user_profile review_gup
       ON review_gu.general_user_i_code IS NOT NULL
      AND review_gup.general_user_profile_id = review_gu.general_user_general_user_profile
`

const referralDetailExtraSelect = `
	COALESCE(r.rejection_reason, '') AS rejection_reason,
	COALESCE(r.assignment_comment, '') AS assignment_comment,
	COALESCE(r.submitted_by_team, '') AS submitted_by_team,
	kids.children_number AS children_number,
	COALESCE(kids.children_ages, '') AS children_ages,
	COALESCE(interp.interpreter_code, '') AS interpreter_code
`

const referralDetailExtraFrom = `
LEFT JOIN LATERAL (
       SELECT f1c.victim_case_form1_victim_children_number AS children_number,
              COALESCE(f1c.victim_case_form1_victim_children_age, '') AS children_ages
       FROM salvia.victim_case_form1 f1c
       WHERE vc.victim_case_id IS NOT NULL
         AND f1c.victim_case_form1_victim_case = vc.victim_case_id
       ORDER BY f1c.victim_case_form1_id DESC
       LIMIT 1
) kids ON true
LEFT JOIN LATERAL (
       SELECT COALESCE(ri.victim_case_form2_enums_code, '') AS interpreter_code
       FROM salvia.victim_case_form2 vf2
       LEFT JOIN salvia.victim_case_form2_enums ri
              ON ri.victim_case_form2_enums_id = vf2.victim_case_form2_require_language_interpreter
       WHERE vc.victim_case_id IS NOT NULL
         AND vf2.victim_case_form2_victim_case = vc.victim_case_id
       ORDER BY vf2.victim_case_form2_id DESC
       LIMIT 1
) interp ON true
`

func (r *emergencyMeasureReferralRepository) CountByStatus(ctx context.Context, vista, agentICode string) (map[string]int, error) {
	clause, args := scopeClause(vista, agentICode)
	var rows []statusCountRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT r.status AS status, COUNT(*)::int AS n
		FROM salvia.emergency_measure_referral r
		WHERE r.deleted_at IS NULL
		`+clause+`
		GROUP BY r.status
	`, args...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, row := range rows {
		out[row.Status] = row.N
	}
	return out, nil
}

func (r *emergencyMeasureReferralRepository) Count(ctx context.Context, f EmergencyReferralListFilter) (int, error) {
	clause, args := scopeClause(f.Vista, f.AgentICode)
	clause, args = appendFilters(clause, args, f)
	var n int
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT r.id)::int
		`+referralListFrom+`
		WHERE r.deleted_at IS NULL
		`+clause+`
	`, args...).Scan(&n).Error
	return n, err
}

func (r *emergencyMeasureReferralRepository) List(ctx context.Context, f EmergencyReferralListFilter) ([]EmergencyReferralRow, error) {
	clause, args := scopeClause(f.Vista, f.AgentICode)
	clause, args = appendFilters(clause, args, f)
	query := `
		SELECT ` + referralListSelect + `
		` + referralListFrom + `
		WHERE r.deleted_at IS NULL
		` + clause + `
		ORDER BY r.created_at DESC`
	if f.PageSize > 0 {
		page := f.Page
		if page < 1 {
			page = 1
		}
		query += `
		LIMIT ? OFFSET ?`
		args = append(args, f.PageSize, (page-1)*f.PageSize)
	}
	var scanned []emergencyReferralScan
	err := r.db.WithContext(ctx).Raw(query, args...).Scan(&scanned).Error
	if err != nil {
		return nil, err
	}
	out := make([]EmergencyReferralRow, 0, len(scanned))
	for _, row := range scanned {
		measures := []string{}
		if row.MeasuresJSON != "" && row.MeasuresJSON != "null" {
			_ = json.Unmarshal([]byte(row.MeasuresJSON), &measures)
		}
		if measures == nil {
			measures = []string{}
		}
		out = append(out, EmergencyReferralRow{
			ID:                     row.ID,
			CaseICode:              strings.TrimSpace(row.CaseICode),
			CaseName:               strings.TrimSpace(row.CaseName),
			DocNumber:              row.DocNumber,
			VictimPhone:            strings.TrimSpace(row.VictimPhone),
			RiskLabel:              row.RiskLabel,
			Municipality:           row.Municipality,
			Measures:               measures,
			Urgency:                row.Urgency,
			SubmittedByName:        strings.TrimSpace(row.SubmittedByName),
			ReferredAt:             row.ReferredAt,
			Status:                 row.Status,
			AssignedAgentID:        row.AssignedAgentID,
			AssignedAgentName:      strings.TrimSpace(row.AssignedAgentName),
			ReviewProfessionalName: strings.TrimSpace(row.ReviewProfessionalName),
			ReviewConcept:          row.ReviewConcept,
			ReviewResult:           row.ReviewResult,
			ReviewDate:             row.ReviewDate,
			Reason:                 strings.TrimSpace(row.Reason),
		})
	}
	return out, nil
}

// FindDetail aplica el mismo recorte que el listado. Una remisión fuera de la
// bandeja del rol devuelve nil, igual que si no existiera.
func (r *emergencyMeasureReferralRepository) FindDetail(ctx context.Context, vista, agentICode, id string) (*EmergencyReferralDetailRow, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, nil
	}
	clause, args := scopeClause(vista, agentICode)
	args = append(args, id)
	var scanned emergencyReferralDetailScan
	tx := r.db.WithContext(ctx).Raw(`
		SELECT `+referralListSelect+`,
		`+referralDetailExtraSelect+`
		`+referralListFrom+`
		`+referralDetailExtraFrom+`
		WHERE r.deleted_at IS NULL
		`+clause+`
		  AND r.id::text = ?
		LIMIT 1
	`, args...).Scan(&scanned)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if strings.TrimSpace(scanned.ID) == "" {
		return nil, nil
	}
	measures := []string{}
	if scanned.MeasuresJSON != "" && scanned.MeasuresJSON != "null" {
		_ = json.Unmarshal([]byte(scanned.MeasuresJSON), &measures)
	}
	if measures == nil {
		measures = []string{}
	}
	row := &EmergencyReferralDetailRow{
		EmergencyReferralRow: EmergencyReferralRow{
			ID:                     scanned.ID,
			CaseICode:              strings.TrimSpace(scanned.CaseICode),
			CaseName:               strings.TrimSpace(scanned.CaseName),
			DocNumber:              scanned.DocNumber,
			VictimPhone:            strings.TrimSpace(scanned.VictimPhone),
			RiskLabel:              scanned.RiskLabel,
			Municipality:           scanned.Municipality,
			Measures:               measures,
			Urgency:                scanned.Urgency,
			SubmittedByName:        strings.TrimSpace(scanned.SubmittedByName),
			ReferredAt:             scanned.ReferredAt,
			Status:                 scanned.Status,
			AssignedAgentID:        scanned.AssignedAgentID,
			AssignedAgentName:      strings.TrimSpace(scanned.AssignedAgentName),
			ReviewProfessionalName: strings.TrimSpace(scanned.ReviewProfessionalName),
			ReviewConcept:          scanned.ReviewConcept,
			ReviewResult:           scanned.ReviewResult,
			ReviewDate:             scanned.ReviewDate,
			Reason:                 strings.TrimSpace(scanned.Reason),
		},
		RejectionReason:     strings.TrimSpace(scanned.RejectionReason),
		AssignmentComment:   strings.TrimSpace(scanned.AssignmentComment),
		SubmittedByTeam:     strings.TrimSpace(scanned.SubmittedByTeam),
		ChildrenAges:        strings.TrimSpace(scanned.ChildrenAges),
		RequiresInterpreter: scanned.InterpreterCode == "y",
	}
	if scanned.ChildrenNumber.Valid {
		n := int(scanned.ChildrenNumber.Int64)
		row.ChildrenNumber = &n
	}
	return row, nil
}

func (r *emergencyMeasureReferralRepository) UserHasActiveRole(ctx context.Context, iCode, roleCode string) (bool, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::int
		FROM security.general_user gu
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role role ON role.role_id = rr.role_id
		WHERE gu.general_user_i_code = ?
		  AND role.role_code = ?
		  AND gu.general_user_status = 'e'
	`, iCode, roleCode).Scan(&n).Error
	return n > 0, err
}

type referralAssignmentNotice struct {
	CaseID     string
	FollowUpID string
	TaskID     string
	Comment    string
}

func (r *emergencyMeasureReferralRepository) Reassign(ctx context.Context, ids []string, agentID, actorID string, comments map[string]string) error {
	var notices []referralAssignmentNotice
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			var row struct {
				Status     string         `gorm:"column:status"`
				CaseID     string         `gorm:"column:case_id"`
				FollowUpID sql.NullString `gorm:"column:follow_up_id"`
			}
			if err := tx.Raw(`
				SELECT status, case_id, follow_up_id::text AS follow_up_id
				FROM salvia.emergency_measure_referral
				WHERE id::text = ?
				  AND deleted_at IS NULL
				FOR UPDATE
			`, id).Scan(&row).Error; err != nil {
				return err
			}
			if strings.TrimSpace(row.CaseID) == "" {
				return errReferralMissing
			}
			comment := ""
			if comments != nil {
				comment = strings.TrimSpace(comments[id])
			}
			var res *gorm.DB
			if comment != "" {
				res = tx.Exec(`
					UPDATE salvia.emergency_measure_referral
					   SET assigned_agent_id = ?,
					       status = ?,
					       assignment_comment = ?,
					       updated_at = NOW()
					 WHERE id::text = ?
					   AND deleted_at IS NULL
				`, agentID, models.EmergencyReferralStatusAsignada, comment, id)
			} else {
				res = tx.Exec(`
					UPDATE salvia.emergency_measure_referral
					   SET assigned_agent_id = ?,
					       status = ?,
					       updated_at = NOW()
					 WHERE id::text = ?
					   AND deleted_at IS NULL
				`, agentID, models.EmergencyReferralStatusAsignada, id)
			}
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return errReferralMissing
			}
			if row.Status != models.EmergencyReferralStatusPorAsignar {
				continue
			}
			refID := id
			next := &models.CaseTask{
				Category:                   models.CaseTaskCategoryMedidas,
				Type:                       models.CaseTaskTypeIntentarContacto3x3,
				Description:                models.CaseTaskDescIntentarContacto3x3,
				AssignedUserID:             agentID,
				Status:                     models.CaseTaskStatusToDo,
				CaseID:                     row.CaseID,
				EmergencyMeasureReferralID: &refID,
			}
			followUp := ""
			if row.FollowUpID.Valid {
				followUp = strings.TrimSpace(row.FollowUpID.String)
			}
			if followUp != "" {
				fu := followUp
				next.FollowUpID = &fu
			}
			if err := tx.Create(next).Error; err != nil {
				return err
			}
			payloadMap := map[string]string{"agentId": agentID}
			if comment != "" {
				payloadMap["comentario"] = comment
			}
			payload, err := json.Marshal(payloadMap)
			if err != nil {
				return err
			}
			res = tx.Model(&models.CaseTask{}).
				Where("emergency_measure_referral_id = ? AND type = ? AND status = ?", id, models.CaseTaskTypeAsignarAgenteMedidas, models.CaseTaskStatusToDo).
				Updates(map[string]interface{}{
					"status":       models.CaseTaskStatusDone,
					"completed_at": time.Now(),
					"form_data":    datatypes.JSON(payload),
				})
			if res.Error != nil {
				return res.Error
			}
			taskID := next.ID
			if res.RowsAffected > 0 {
				var closed string
				if err := tx.Raw(`
					SELECT id::text
					FROM salvia.case_task
					WHERE emergency_measure_referral_id::text = ?
					  AND type = ?
					  AND status = ?
					  AND deleted_at IS NULL
					ORDER BY completed_at DESC NULLS LAST
					LIMIT 1
				`, id, models.CaseTaskTypeAsignarAgenteMedidas, models.CaseTaskStatusDone).Scan(&closed).Error; err != nil {
					return err
				}
				if strings.TrimSpace(closed) != "" {
					taskID = strings.TrimSpace(closed)
				}
			}
			notices = append(notices, referralAssignmentNotice{
				CaseID:     row.CaseID,
				FollowUpID: followUp,
				TaskID:     taskID,
				Comment:    comment,
			})
		}
		return nil
	}); err != nil {
		return err
	}
	r.registrarTimelineAsignaciones(ctx, notices, actorID)
	return nil
}

func descripcionAsignacionAgente(comment string) string {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return models.TimelineDescAgenteMedidasAsignado
	}
	return models.TimelineDescAgenteMedidasAsignado + " " + comment
}

func (r *emergencyMeasureReferralRepository) registrarTimelineAsignaciones(ctx context.Context, notices []referralAssignmentNotice, actorID string) {
	if len(notices) == 0 {
		return
	}
	actorID = strings.TrimSpace(actorID)
	actorName := actorID
	if actorID != "" {
		var name string
		err := r.db.WithContext(ctx).Raw(`
			SELECT TRIM(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, ''))
			FROM security.general_user gu
			JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
			WHERE gu.general_user_i_code = ?
			LIMIT 1
		`, actorID).Scan(&name).Error
		if err != nil {
			log.Printf("[registrarTimelineAsignaciones] WARN: no se pudo leer el nombre de %s: %v", actorID, err)
		} else if strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	now := time.Now()
	for _, notice := range notices {
		event := &models.CaseTimelineEvent{
			CaseID:      notice.CaseID,
			FollowUpID:  notice.FollowUpID,
			TaskID:      notice.TaskID,
			EventType:   models.TimelineEventAgenteMedidasAsignado,
			Category:    models.TimelineCategoryMedidas,
			Type:        models.TimelineTypeAgenteMedidasAsignado,
			Icon:        models.TimelineIconRiesgoInminente,
			Color:       models.TimelineColorRed,
			Description: descripcionAsignacionAgente(notice.Comment),
			EventUserID: actorID,
			ActorID:     actorID,
			ActorName:   actorName,
			Date:        now,
			CreatedAt:   now,
		}
		if err := r.db.WithContext(ctx).Create(event).Error; err != nil {
			log.Printf("[registrarTimelineAsignaciones] WARN: no se pudo crear el evento del caso %s: %v", notice.CaseID, err)
		}
	}
}

func (r *emergencyMeasureReferralRepository) Review(ctx context.Context, id, professionalID, concept, result, newStatus, reviewDate string) (bool, bool, error) {
	found := false
	pending := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current struct {
			Status string `gorm:"column:status"`
		}
		if err := tx.Raw(`
			SELECT status FROM salvia.emergency_measure_referral
			 WHERE id::text = ? AND deleted_at IS NULL
		`, id).Scan(&current).Error; err != nil {
			return err
		}
		if current.Status == "" {
			return nil
		}
		found = true
		if current.Status != models.EmergencyReferralStatusPendienteDeRevision {
			return nil
		}
		pending = true
		return tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET review_professional_id = ?,
			       review_concept = ?,
			       review_result = ?,
			       review_date = ?::date,
			       status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, professionalID, concept, result, reviewDate, newStatus, id, models.EmergencyReferralStatusPendienteDeRevision).Error
	})
	return found, pending, err
}

// errReferralMissing se traduce a 404 cuando algún id del lote no existe.
var errReferralMissing = errSentinel("remision no encontrada")

type errSentinel string

func (e errSentinel) Error() string { return string(e) }

// ErrReferralMissing es el error de un reasignar con un id inexistente.
var ErrReferralMissing = errReferralMissing

func scopeClause(vista, agentICode string) (string, []interface{}) {
	switch vista {
	case "equipo-tecnico":
		return "AND r.status = ?", []interface{}{models.EmergencyReferralStatusPendienteDeRevision}
	case "supervision-convenio":
		return "AND r.status IN ?", []interface{}{models.EmergencyReferralStatusesConvenio()}
	case "cruz-roja":
		return "AND r.status IN ?", []interface{}{models.EmergencyReferralStatusesCruzRoja()}
	case "agente":
		return "AND r.assigned_agent_id = ? AND r.status IN ?", []interface{}{agentICode, models.EmergencyReferralStatusesAgente()}
	case "remitente":
		return "AND BTRIM(r.submitted_by::text) = ?", []interface{}{agentICode}
	case "enlace":
		// Enlace Territorial (en). Aquí agentICode lleva el departamento asignado
		// del enlace en sesión (AssignedDepartmentID), no un icode. La remisión
		// entra si tiene una tarea gestionar_territorio (cualquier estado) y el
		// caso es de ese departamento (mismo criterio que las barreras del enlace:
		// town -> city.department_id). Sin departamento no ve ninguna. La cláusula
		// no depende de los joins del listado.
		if strings.TrimSpace(agentICode) == "" {
			return "AND 1 = 0", nil
		}
		return `AND EXISTS (
			SELECT 1 FROM salvia.case_task gt
			 WHERE gt.emergency_measure_referral_id = r.id
			   AND gt.type = ?
			   AND gt.deleted_at IS NULL
		)
		AND EXISTS (
			SELECT 1
			  FROM salvia.victim_case vcd
			  JOIN security.town td ON td.town_code = vcd.victim_case_victim_town_code
			  JOIN security.city cd ON cd.city_id = td.city_id
			 WHERE vcd.victim_case_i_code = BTRIM(r.case_id::text)
			   AND cd.department_id::text = ?
		)`, []interface{}{models.CaseTaskTypeGestionarTerritorio, strings.TrimSpace(agentICode)}
	default:
		return "", nil
	}
}

func appendFilters(clause string, args []interface{}, f EmergencyReferralListFilter) (string, []interface{}) {
	if q := strings.TrimSpace(f.Q); q != "" {
		like := "%" + q + "%"
		clause += ` AND (
			TRIM(CONCAT(COALESCE(vc.victim_case_victim_names, ''), ' ', COALESCE(vc.victim_case_victim_last_names, ''))) ILIKE ?
			OR COALESCE(vc.victim_case_victim_doc_number, '') ILIKE ?
		)`
		args = append(args, like, like)
	}
	if f.Status != "" {
		clause += " AND r.status = ?"
		args = append(args, f.Status)
	}
	if f.Urgency != "" {
		clause += " AND r.urgency = ?"
		args = append(args, f.Urgency)
	}
	if f.Vista == "supervisor" && f.AgentID != "" {
		if f.AgentID == "sin-asignar" {
			clause += " AND (r.assigned_agent_id IS NULL OR BTRIM(r.assigned_agent_id) = '')"
		} else {
			clause += " AND r.assigned_agent_id = ?"
			args = append(args, f.AgentID)
		}
	}
	if f.ID != "" {
		clause += " AND r.id::text = ?"
		args = append(args, f.ID)
	}
	return clause, args
}
