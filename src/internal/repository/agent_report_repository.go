package repository

import (
	"context"
	"fmt"
	"strings"
)

// agentReportBucketExpr devuelve el cubo de la variable. Las expresiones de estado,
// riesgo y seguimientos son las mismas que pinta y filtra Lista de casos.
func agentReportBucketExpr(dimension string) (string, bool) {
	switch dimension {
	case "estado_caso":
		return caseStatusSelect, true
	case "riesgo":
		return riskStatusSelect, true
	case "seguimientos":
		return `CASE WHEN ` + completedFollowUpsCountSubquery + ` >= 11 THEN '11+' ELSE (` + completedFollowUpsCountSubquery + `)::text END`, true
	case "equipo":
		// Agrupa las variantes de mayúsculas que ya normaliza teamVariantsForQuery.
		return `CASE
            WHEN vc.victim_case_team IS NULL OR btrim(vc.victim_case_team) = '' THEN ''
            WHEN lower(btrim(vc.victim_case_team)) = 'riesgo bajo' THEN 'Riesgo bajo'
            WHEN lower(btrim(vc.victim_case_team)) = 'riesgo alto' THEN 'Riesgo alto'
            WHEN lower(btrim(vc.victim_case_team)) = 'hombres' THEN 'Hombres'
            ELSE btrim(vc.victim_case_team)
        END`, true
	default:
		return "", false
	}
}

func agentReportCaseFilters(filters AgentReportFilters) CasesListFilters {
	return CasesListFilters{
		FilterRiesgo:                      filters.FilterRiesgo,
		FilterEquipo:                      filters.FilterEquipo,
		FilterEstadoCaso:                  filters.FilterEstadoCaso,
		FilterFechaRegistroDesde:          filters.FilterFechaRegistroDesde,
		FilterFechaRegistroHasta:          filters.FilterFechaRegistroHasta,
		FilterFechaUltimoSeguimientoDesde: filters.FilterFechaUltimoSeguimientoDesde,
		FilterFechaUltimoSeguimientoHasta: filters.FilterFechaUltimoSeguimientoHasta,
	}
}

const agentReportActiveAgentsSQL = `
SELECT DISTINCT
    gu.general_user_i_code AS agent_id,
    btrim(COALESCE(gup.general_user_profile_names, '') || ' ' || COALESCE(gup.general_user_profile_last_names, '')) AS agent_name,
    COALESCE(gu.general_user_team, '') AS team
FROM security.general_user gu
JOIN security.general_user_profile gup
  ON gup.general_user_profile_id = gu.general_user_general_user_profile
JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
JOIN security.role r ON r.role_id = rr.role_id
WHERE r.role_code = 'ro'
  AND gu.general_user_status = 'e'
`

// caseWithoutAgentPredicate: el caso no tiene agent_id.
const caseWithoutAgentPredicate = `(vc.agent_id IS NULL OR btrim(vc.agent_id) = '')`

// caseInactiveFollowUpAgentPredicate: el agente es de seguimiento (ro) y no está activo.
const caseInactiveFollowUpAgentPredicate = `EXISTS (
    SELECT 1
    FROM security.general_user agu
    JOIN security.rel_role_general_user arr ON arr.general_user_id = agu.general_user_id
    JOIN security.role ar ON ar.role_id = arr.role_id
    WHERE agu.general_user_i_code = vc.agent_id
      AND agu.general_user_status <> 'e'
      AND ar.role_code = 'ro'
)`

// Un caso sin asignar no tiene agente, o su agente es de seguimiento y no está activo.
const agentReportUnassignedPredicate = `(` + caseWithoutAgentPredicate + ` OR ` + caseInactiveFollowUpAgentPredicate + `)`

type agentReportAgentRow struct {
	AgentID   string `gorm:"column:agent_id"`
	AgentName string `gorm:"column:agent_name"`
	Team      string `gorm:"column:team"`
}

type agentReportCountRow struct {
	AgentID string `gorm:"column:agent_id"`
	Bucket  string `gorm:"column:bucket"`
	N       int64  `gorm:"column:n"`
}

type agentReportBucketRow struct {
	Bucket string `gorm:"column:bucket"`
	N      int64  `gorm:"column:n"`
}

// AggregateByAgent agrupa los casos filtrados por agent_id y por el cubo de la dimensión.
func (r *casesListRepository) AggregateByAgent(ctx context.Context, filters AgentReportFilters) (AgentReportAggregate, error) {
	bucket, ok := agentReportBucketExpr(strings.TrimSpace(filters.Dimension))
	if !ok {
		return AgentReportAggregate{}, fmt.Errorf("variable no válida")
	}

	var agentRows []agentReportAgentRow
	if err := r.db.WithContext(ctx).Raw(agentReportActiveAgentsSQL).Scan(&agentRows).Error; err != nil {
		return AgentReportAggregate{}, err
	}

	whereSQL, args := buildCasesListWhere(agentReportCaseFilters(filters))
	countSQL := fmt.Sprintf(`
SELECT COALESCE(vc.agent_id, '') AS agent_id,
       (%s) AS bucket,
       COUNT(DISTINCT vc.victim_case_id) AS n
%s
%s
GROUP BY 1, 2
`, bucket, casesListBaseFrom, whereSQL)

	var countRows []agentReportCountRow
	if err := r.db.WithContext(ctx).Raw(countSQL, args...).Scan(&countRows).Error; err != nil {
		return AgentReportAggregate{}, err
	}

	sinSQL := fmt.Sprintf(`
SELECT (%s) AS bucket,
       COUNT(DISTINCT vc.victim_case_id) AS n
%s
%s
  AND %s
GROUP BY 1
`, bucket, casesListBaseFrom, whereSQL, agentReportUnassignedPredicate)

	var sinRows []agentReportBucketRow
	if err := r.db.WithContext(ctx).Raw(sinSQL, args...).Scan(&sinRows).Error; err != nil {
		return AgentReportAggregate{}, err
	}

	agents := make([]AgentReportAgent, len(agentRows))
	for i, row := range agentRows {
		agents[i] = AgentReportAgent{
			AgentID:   row.AgentID,
			AgentName: strings.TrimSpace(row.AgentName),
			Team:      row.Team,
		}
	}

	counts := make([]AgentReportCount, len(countRows))
	for i, row := range countRows {
		counts[i] = AgentReportCount{
			AgentID: row.AgentID,
			Bucket:  row.Bucket,
			Count:   row.N,
		}
	}

	unassigned := make([]AgentReportBucketCount, len(sinRows))
	for i, row := range sinRows {
		unassigned[i] = AgentReportBucketCount{
			Bucket: row.Bucket,
			Count:  row.N,
		}
	}

	return AgentReportAggregate{
		Agents:     agents,
		Counts:     counts,
		Unassigned: unassigned,
	}, nil
}
