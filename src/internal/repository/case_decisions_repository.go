package repository

import (
	"context"
	"fmt"
	"strings"

	"bitsflow/internal/models"

	"gorm.io/gorm"
)

// CaseDecisionExportRow es una fila de la hoja Casos del Excel de decisiones.
type CaseDecisionExportRow struct {
	ICode                      string `gorm:"column:i_code"`
	VictimName                 string `gorm:"column:victim_name"`
	DocNumber                  string `gorm:"column:doc_number"`
	CreationDateCO             string `gorm:"column:creation_date_co"`
	LastExecutedFollowUpDateCO string `gorm:"column:last_executed_follow_up_date_co"`
	Status                     string `gorm:"column:status"`
	RiskStatus                 string `gorm:"column:risk_status"`
	CompletedFollowUps         int    `gorm:"column:completed_follow_ups"`
	FactsDescription           string `gorm:"column:facts_description"`
	AgentEmail                 string `gorm:"column:agent_email"`
	AgentName                  string `gorm:"column:agent_name"`
	ActiveBarrierSectors       string `gorm:"column:active_barrier_sectors"`
	ActiveMeasureTypes         string `gorm:"column:active_measure_types"`
	AgentTeam                  string `gorm:"column:agent_team"`
}

// CaseDecisionAgentRow es una fila de la hoja Agentes (catálogo, no se importa).
type CaseDecisionAgentRow struct {
	Email    string `gorm:"column:email"`
	FullName string `gorm:"column:full_name"`
	Team     string `gorm:"column:team"`
}

// CaseDecisionCurrentRow es el estado, el agente y el documento guardados, para comparar el Excel.
type CaseDecisionCurrentRow struct {
	ICode     string `gorm:"column:i_code"`
	Status    string `gorm:"column:status"`
	AgentID   string `gorm:"column:agent_id"`
	DocNumber string `gorm:"column:doc_number"`
}

// CaseDecisionAgentRecord es el agente que trae el Excel, activo o no.
type CaseDecisionAgentRecord struct {
	ICode    string `gorm:"column:i_code"`
	FullName string `gorm:"column:full_name"`
	Team     string `gorm:"column:team"`
	Status   string `gorm:"column:status"`
	Email    string `gorm:"column:email"`
}

// CaseDecisionsRepository lee casos y agentes para la descarga e importación de decisiones.
type CaseDecisionsRepository interface {
	ListForExport(ctx context.Context, filters CasesListFilters, limit int) ([]CaseDecisionExportRow, error)
	ListActiveOperators(ctx context.Context) ([]CaseDecisionAgentRow, error)
	LoadCurrent(ctx context.Context, caseICodes []string) ([]CaseDecisionCurrentRow, error)
	FindAgentsByEmails(ctx context.Context, emails []string) ([]CaseDecisionAgentRecord, error)
}

type caseDecisionsRepository struct {
	db *gorm.DB
}

func NewCaseDecisionsRepository(db *gorm.DB) CaseDecisionsRepository {
	return &caseDecisionsRepository{db: db}
}

const decisionExportSelect = `
    vc.victim_case_i_code AS i_code,
    TRIM(COALESCE(vc.victim_case_victim_names, '') || ' ' || COALESCE(vc.victim_case_victim_last_names, '')) AS victim_name,
    COALESCE(vc.victim_case_victim_doc_number, '') AS doc_number,
    TO_CHAR(vc.victim_case_creation_date AT TIME ZONE '` + casesListTimezone + `', 'YYYY-MM-DD') AS creation_date_co,
    (` + lastExecutedFollowUpDateCOSubquery + `) AS last_executed_follow_up_date_co,
    (` + caseStatusSelect + `) AS status,
    (` + riskStatusSelect + `) AS risk_status,
    (` + completedFollowUpsCountSubquery + `) AS completed_follow_ups,
    COALESCE(
        NULLIF(vf2.victim_case_form2_facts_description, ''),
        (
            SELECT NULLIF(vf1.victim_case_form1_facts_description, '')
            FROM salvia.victim_case_form1 vf1
            WHERE vf1.victim_case_form1_victim_case = vc.victim_case_id
              AND NULLIF(vf1.victim_case_form1_facts_description, '') IS NOT NULL
            ORDER BY vf1.victim_case_form1_id DESC
            LIMIT 1
        ),
        ''
    ) AS facts_description,
    COALESCE((
        SELECT TRIM(em.e_mail_data)
        FROM security.email em
        WHERE em.e_mail_general_user_profile = gup.general_user_profile_id
          AND TRIM(COALESCE(em.e_mail_data, '')) <> ''
        ORDER BY em.e_mail_id ASC
        LIMIT 1
    ), '') AS agent_email,
    TRIM(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')) AS agent_name,
    (` + decisionOpenBarrierSectorsSelect + `) AS active_barrier_sectors,
    (` + decisionActiveMeasureTypesSelect + `) AS active_measure_types,
    COALESCE(gu.general_user_team, '') AS agent_team
`

// decisionOpenBarrierSectorsSelect lista los sectores distintos de las barreras
// OPEN del caso, del más antiguo al más reciente. Si hay barreras abiertas y
// ninguna tiene sector, devuelve Abierta. Sin barreras, queda vacío.
const decisionOpenBarrierSectorsSelect = `
COALESCE((
    SELECT CASE
        WHEN COUNT(*) = 0 THEN ''
        WHEN bool_or(sector IS NOT NULL) THEN string_agg(sector, ', ' ORDER BY first_seen, sector)
        ELSE 'Abierta'
    END
    FROM (
        SELECT NULLIF(TRIM(b.sector), '') AS sector,
               MIN(b.created_at) AS first_seen
        FROM salvia.barrier_v2 b
        WHERE b.case_id = vc.victim_case_i_code
          AND b.status = '` + models.BarrierV2StatusOpen + `'
          AND b.deleted_at IS NULL
        GROUP BY NULLIF(TRIM(b.sector), '')
    ) sectores
), '')
`

// decisionActiveMeasureTypesSelect lista los tipos distintos de las medidas
// ACTIVE del caso, del más antiguo al más reciente. Entregadas y cerradas no entran.
const decisionActiveMeasureTypesSelect = `
COALESCE((
    SELECT string_agg(tipo, ', ' ORDER BY first_seen, tipo)
    FROM (
        SELECT NULLIF(TRIM(m.type), '') AS tipo,
               MIN(m.created_at) AS first_seen
        FROM salvia.emergency_measure m
        WHERE m.case_id = vc.victim_case_i_code
          AND m.status = '` + models.EmergencyMeasureStatusActive + `'
          AND m.deleted_at IS NULL
          AND NULLIF(TRIM(m.type), '') IS NOT NULL
        GROUP BY NULLIF(TRIM(m.type), '')
    ) tipos
), '')
`

// decisionNextFollowUpExpr es el mismo próximo seguimiento que ordena el listado
// (followUpScheduledDayExpr, igual que el detalle). Solo se usa en ORDER BY de la exportación.
const decisionNextFollowUpExpr = `(
    SELECT scheduled_date
    FROM salvia.follow_up_v2
    WHERE case_id = vc.victim_case_i_code
      AND status = 'PENDIENTE'
      AND deleted_at IS NULL
      AND ` + followUpScheduledDayExpr + ` >= (NOW() AT TIME ZONE '` + casesListTimezone + `')::date
    ORDER BY scheduled_date ASC
    LIMIT 1
)`

func decisionExportOrder(filters CasesListFilters) string {
	orderDir := "DESC"
	if strings.EqualFold(filters.Order, "asc") {
		orderDir = "ASC"
	}
	if filters.Sort == "next_follow_up" {
		return fmt.Sprintf("ORDER BY %s %s NULLS LAST", decisionNextFollowUpExpr, orderDir)
	}
	return fmt.Sprintf("ORDER BY vc.victim_case_creation_date %s", orderDir)
}

func (r *caseDecisionsRepository) ListForExport(ctx context.Context, filters CasesListFilters, limit int) ([]CaseDecisionExportRow, error) {
	if limit <= 0 {
		limit = 1
	}
	whereSQL, args := buildCasesListWhere(filters)
	fromSQL := casesListBaseFrom
	if strings.TrimSpace(filters.AssignedDepartmentID) != "" {
		fromSQL += casesListDepartmentJoins
	}
	dataSQL := fmt.Sprintf(
		"SELECT %s %s %s %s LIMIT %d",
		decisionExportSelect, fromSQL, whereSQL, decisionExportOrder(filters), limit,
	)
	var rows []CaseDecisionExportRow
	if err := r.db.WithContext(ctx).Raw(dataSQL, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []CaseDecisionExportRow{}
	}
	return rows, nil
}

func (r *caseDecisionsRepository) ListActiveOperators(ctx context.Context) ([]CaseDecisionAgentRow, error) {
	var rows []CaseDecisionAgentRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT TRIM(em.e_mail_data) AS email,
		       TRIM(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')) AS full_name,
		       COALESCE(gu.general_user_team, '') AS team
		FROM security.general_user gu
		JOIN security.general_user_profile gup
		       ON gup.general_user_profile_id = gu.general_user_general_user_profile
		JOIN security.email em
		       ON em.e_mail_general_user_profile = gup.general_user_profile_id
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role r ON r.role_id = rr.role_id
		WHERE r.role_code = 'ro'
		  AND gu.general_user_status = 'e'
		  AND TRIM(COALESCE(em.e_mail_data, '')) <> ''
		ORDER BY full_name ASC, email ASC
	`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []CaseDecisionAgentRow{}
	}
	return rows, nil
}

func (r *caseDecisionsRepository) LoadCurrent(ctx context.Context, caseICodes []string) ([]CaseDecisionCurrentRow, error) {
	if len(caseICodes) == 0 {
		return []CaseDecisionCurrentRow{}, nil
	}
	var rows []CaseDecisionCurrentRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT victim_case_i_code AS i_code,
		       COALESCE(victim_case_status, '') AS status,
		       COALESCE(agent_id, '') AS agent_id,
		       COALESCE(victim_case_victim_doc_number, '') AS doc_number
		FROM salvia.victim_case
		WHERE victim_case_i_code IN ?
	`, caseICodes).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []CaseDecisionCurrentRow{}
	}
	return rows, nil
}

func (r *caseDecisionsRepository) FindAgentsByEmails(ctx context.Context, emails []string) ([]CaseDecisionAgentRecord, error) {
	if len(emails) == 0 {
		return []CaseDecisionAgentRecord{}, nil
	}
	var rows []CaseDecisionAgentRecord
	err := r.db.WithContext(ctx).Raw(`
		SELECT gu.general_user_i_code AS i_code,
		       TRIM(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')) AS full_name,
		       COALESCE(gu.general_user_team, '') AS team,
		       COALESCE(gu.general_user_status, '') AS status,
		       lower(trim(em.e_mail_data)) AS email
		FROM security.general_user gu
		LEFT JOIN security.general_user_profile gup
		       ON gup.general_user_profile_id = gu.general_user_general_user_profile
		JOIN security.email em
		       ON em.e_mail_general_user_profile = gup.general_user_profile_id
		WHERE lower(trim(em.e_mail_data)) IN ?
	`, emails).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []CaseDecisionAgentRecord{}
	}
	return rows, nil
}
