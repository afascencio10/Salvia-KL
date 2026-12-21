package repository

import (
	"bitsflow/internal/models"
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// casesListTimezone zona horaria para filtros de fecha calendario (E-09: casos nuevos = hoy).
const casesListTimezone = "America/Bogota"

// followUpScheduledDayExpr día calendario programado de un follow_up_v2 (columnas sin alias).
// El calendario automático guarda fechas sin hora a medianoche UTC (now.Truncate(24h));
// pasarlas a Bogotá las corre al día anterior. Por eso: medianoche UTC exacta = fecha sin
// hora → día UTC. Excepción: 19:00 en Bogotá también es medianoche UTC; si scheduled_time
// dice 19:00 es una hora real. Todo lo demás (creados/editados en hora Colombia) → día Bogotá.
// Debe coincidir con diaProgramado() de get_case_detail_sv.html.
const followUpScheduledDayExpr = `(CASE
    WHEN (scheduled_date AT TIME ZONE 'UTC')::time = TIME '00:00'
     AND COALESCE(scheduled_time, '') NOT LIKE '19:00%'
    THEN (scheduled_date AT TIME ZONE 'UTC')::date
    ELSE (scheduled_date AT TIME ZONE '` + casesListTimezone + `')::date
END)`

// FollowUpFuturoAbiertoSQL condición (columnas de follow_up_v2 sin alias) de un
// seguimiento no completado de hoy en adelante: lo único que se mueve al reasignar
// un caso. Excluye REALIZADO, CERRADO y VENCIDO, y los de fecha pasada aunque su
// estado aún diga PENDIENTE (vencidos por fecha, igual que el detalle del caso).
const FollowUpFuturoAbiertoSQL = `status NOT IN ('REALIZADO', 'CERRADO', 'VENCIDO', 'NO_COMPLETADO')
    AND deleted_at IS NULL
    AND ` + followUpScheduledDayExpr + ` >= (NOW() AT TIME ZONE '` + casesListTimezone + `')::date`

// CasesListFilters parámetros de consulta para el listado de casos del componente casos-component.
// Los filtros chip y dropdown son aditivos (combinables entre sí).
type CasesListFilters struct {
	FilterKey                    string
	FilterValue                  string
	ChipFilter                   string // Filtro chip aditivo (p. ej. casos_nuevos) combinable con FilterKey
	DropdownFilterKey            string // Legacy: un solo dropdown (filter_* preferido)
	DropdownFilterValue          string
	FilterRiesgo                 string // filter_riesgo (E-10)
	FilterEquipo                 string // filter_equipo (E-11)
	FilterSeguimientosEjecutados string // filter_seguimientos_ejecutados (E-12)
	FilterEstadoCaso             string // filter_estado_caso (E-13)
	// GroupFormStatusesWithActive hace que el filtro Activo (ra) incluya te.
	// bo e in se filtran aparte. El vacío sigue contando como Activo.
	// Lista de casos, Mis casos y el Excel de decisiones lo encienden.
	// El reporte por agentes lo deja en false para conservar sus columnas.
	GroupFormStatusesWithActive       bool
	FilterBarrerasActivas             string // filter_barreras_activas (E-16)
	FilterSinAsignar                  string // filter_sin_asignar=si: agent_id nulo o vacío
	FilterAgenteInactivo              string // filter_agente_inactivo=si: agente de seguimiento inactivo
	FilterFechaRegistroDesde          string // filter_fecha_registro_desde (E-17)
	FilterFechaRegistroHasta          string // filter_fecha_registro_hasta (E-17)
	FilterFechaUltimoSeguimientoDesde string // filter_fecha_ultimo_seguimiento_desde (E-17)
	FilterFechaUltimoSeguimientoHasta string // filter_fecha_ultimo_seguimiento_hasta (E-17)
	FilterFechaAlertaDesde            string // filter_fecha_alerta_desde: día de la alerta inminente más reciente
	FilterFechaAlertaHasta            string // filter_fecha_alerta_hasta
	FilterCantidadAlertas             string // filter_cantidad_alertas: 0, 1, 2, 3 o 4_mas
	AssignedDepartmentID              string // Scope servidor rol en (city.department_id); vacío = sin acotar
	Search                            string
	Sort                              string
	Order                             string
	Page                              int
	PageSize                          int
}

// CasesListResult respuesta paginada del listado de casos.
type CasesListResult struct {
	Cases    []models.CaseListItem
	Total    int64
	Page     int
	PageSize int
}

// CasesListRepository acceso a datos para GET /api/v1/cases/list
// y para la matriz de GET /api/v1/reporte-agentes.
type CasesListRepository interface {
	List(ctx context.Context, filters CasesListFilters) (CasesListResult, error)
	AggregateByAgent(ctx context.Context, filters AgentReportFilters) (AgentReportAggregate, error)
}

// AgentReportFilters acota los casos de la matriz y elige el cubo de las columnas.
// Los filtros se traducen con buildCasesListWhere, igual que Lista de casos.
type AgentReportFilters struct {
	Dimension                         string
	FilterRiesgo                      string
	FilterEquipo                      string
	FilterEstadoCaso                  string
	FilterFechaRegistroDesde          string
	FilterFechaRegistroHasta          string
	FilterFechaUltimoSeguimientoDesde string
	FilterFechaUltimoSeguimientoHasta string
	// Estas dos fechas no pasan a buildCasesListWhere: solo acotan el COUNT de seguimientos ejecutados.
	FilterFechaSeguimientoEjecutadoDesde string
	FilterFechaSeguimientoEjecutadoHasta string
	// FilterIntentos3x3 acota el reporte: lt3, 3a8, gte9 o sin.
	FilterIntentos3x3 string
}

// AgentReportAgent agente de seguimiento activo (rol ro, status e).
type AgentReportAgent struct {
	AgentID   string
	AgentName string
	Team      string
}

// AgentReportCount casos de un agente en un cubo de la variable elegida.
type AgentReportCount struct {
	AgentID string
	Bucket  string
	Count   int64
}

// AgentReportBucketCount casos sin asignar en un cubo de la variable elegida.
type AgentReportBucketCount struct {
	Bucket string
	Count  int64
}

// AgentReportAggregate filas de agentes y conteos por cubo, incluidos los sin asignar.
type AgentReportAggregate struct {
	Agents     []AgentReportAgent
	Counts     []AgentReportCount
	Unassigned []AgentReportBucketCount
}

type casesListRepository struct {
	db *gorm.DB
}

func NewCasesListRepository(db *gorm.DB) CasesListRepository {
	return &casesListRepository{db: db}
}

type caseListRow struct {
	ID                         int64         `gorm:"column:victim_case_id"`
	ICode                      string        `gorm:"column:victim_case_i_code"`
	Names                      string        `gorm:"column:victim_case_victim_names"`
	LastNames                  string        `gorm:"column:victim_case_victim_last_names"`
	DocNumber                  string        `gorm:"column:victim_case_victim_doc_number"`
	VictimPhone                string        `gorm:"column:victim_phone"`
	CreationDate               time.Time     `gorm:"column:victim_case_creation_date"`
	CreationDateCO             string        `gorm:"column:creation_date_co"`
	Status                     string        `gorm:"column:victim_case_status"`
	OwnerNames                 string        `gorm:"column:owner_names"`
	OwnerLastNames             string        `gorm:"column:owner_last_names"`
	OwnerTeam                  string        `gorm:"column:owner_team"`
	CaseTeam                   string        `gorm:"column:case_team"`
	RiskStatus                 *string       `gorm:"column:risk_status"`
	NextFollowUpDate           *time.Time    `gorm:"column:next_follow_up_date"`
	NextFollowUpDateCO         string        `gorm:"column:next_follow_up_date_co"`
	CompletedFollowUpsCount    int           `gorm:"column:completed_follow_ups_count"`
	LastExecutedFollowUpDateCO string        `gorm:"column:last_executed_follow_up_date_co"`
	CurrentContactAttempts     sql.NullInt64 `gorm:"column:current_contact_attempts"`
	LastUrgentAlertDateCO      string        `gorm:"column:last_urgent_alert_date_co"`
	UrgentAlertsCount          int           `gorm:"column:urgent_alerts_count"`
}

// contactAttemptsPtr distingue NULL (sin seguimiento abierto) de 0 intentos.
func contactAttemptsPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

// riskStatusSelect mapea victim_case_form2_risk_level (1-4) al slug usado por el frontend.
// Sin form2 o nivel ausente → 'desconocido' (E-10).
const riskStatusSelect = `
    CASE vf2.victim_case_form2_risk_level
        WHEN 1 THEN 'bajo'
        WHEN 2 THEN 'moderado'
        WHEN 3 THEN 'alto'
        WHEN 4 THEN 'extremo'
        ELSE 'desconocido'
    END
`

// victimPhoneSelect teléfono de la víctima: form2 del caso (copiado al crear) o form1 del contacto vinculado.
const victimPhoneSelect = `
    COALESCE(
        NULLIF(vf2.victim_case_form2_victim_phone::text, ''),
        (
            SELECT vcf1.victim_contact_form1_phone::text
            FROM salvia.victim_contact_form1 vcf1
            WHERE vcf1.victim_contact_form1_victim_contact = vc.victim_case_victim_contact
            ORDER BY vcf1.victim_contact_form1_id DESC
            LIMIT 1
        ),
        ''
    )
`

const casesListBaseFrom = `
FROM salvia.victim_case vc
LEFT JOIN security.general_user gu
       ON gu.general_user_i_code = vc.agent_id
LEFT JOIN security.general_user_profile gup
       ON gup.general_user_profile_id = gu.general_user_general_user_profile
LEFT JOIN salvia.victim_case_form2 vf2
       ON vf2.victim_case_form2_victim_case = vc.victim_case_id
`

const casesListSelectCols = `
    vc.victim_case_id,
    vc.victim_case_i_code,
    vc.victim_case_victim_names,
    vc.victim_case_victim_last_names,
    vc.victim_case_victim_doc_number,
    (` + victimPhoneSelect + `) AS victim_phone,
    vc.victim_case_creation_date,
    TO_CHAR(vc.victim_case_creation_date AT TIME ZONE '` + casesListTimezone + `', 'YYYY-MM-DD') AS creation_date_co,
    (` + caseStatusSelect + `) AS victim_case_status,
    COALESCE(gup.general_user_profile_names, '')      AS owner_names,
    COALESCE(gup.general_user_profile_last_names, '') AS owner_last_names,
    COALESCE(gu.general_user_team, '')              AS owner_team,
    COALESCE(vc.victim_case_team, '')               AS case_team,
    (` + riskStatusSelect + `) AS risk_status,
    (
        SELECT scheduled_date
        FROM salvia.follow_up_v2
        WHERE case_id = vc.victim_case_i_code
          AND status = 'PENDIENTE'
          AND deleted_at IS NULL
          AND ` + followUpScheduledDayExpr + ` >= (NOW() AT TIME ZONE '` + casesListTimezone + `')::date
        ORDER BY scheduled_date ASC
        LIMIT 1
    ) AS next_follow_up_date,
    (
        -- Día programado del próximo seguimiento (YYYY-MM-DD), con la misma regla
        -- que usa el detalle del caso (diaProgramado); el frontend lo pinta tal cual.
        SELECT TO_CHAR(` + followUpScheduledDayExpr + `, 'YYYY-MM-DD')
        FROM salvia.follow_up_v2
        WHERE case_id = vc.victim_case_i_code
          AND status = 'PENDIENTE'
          AND deleted_at IS NULL
          AND ` + followUpScheduledDayExpr + ` >= (NOW() AT TIME ZONE '` + casesListTimezone + `')::date
        ORDER BY scheduled_date ASC
        LIMIT 1
    ) AS next_follow_up_date_co,
    (` + completedFollowUpsCountSubquery + `) AS completed_follow_ups_count,
    (` + lastExecutedFollowUpDateCOSubquery + `) AS last_executed_follow_up_date_co,
    (` + currentContactAttemptsSubquery + `) AS current_contact_attempts,
    (` + lastUrgentAlertDateCOSubquery + `) AS last_urgent_alert_date_co,
    (` + urgentAlertsCountSubquery + `) AS urgent_alerts_count
`

// lastUrgentAlertDateCOSubquery día en Colombia (YYYY-MM-DD) de la alerta inminente más
// reciente del caso (salvia.urgent_alert). La columna y el filtro usan la misma expresión.
const lastUrgentAlertDateCOSubquery = `(
    SELECT TO_CHAR(ua.created_at AT TIME ZONE '` + casesListTimezone + `', 'YYYY-MM-DD')
    FROM salvia.urgent_alert ua
    WHERE ua.case_id = vc.victim_case_i_code
    ORDER BY ua.created_at DESC
    LIMIT 1
)`

// lastUrgentAlertDateExpr el mismo día como fecha, para el rango del filtro.
const lastUrgentAlertDateExpr = `(` + lastUrgentAlertDateCOSubquery + `)::date`

// urgentAlertsCountSubquery cantidad de alertas inminentes registradas en el caso.
const urgentAlertsCountSubquery = `(
    SELECT COUNT(*)::int
    FROM salvia.urgent_alert ua
    WHERE ua.case_id = vc.victim_case_i_code
)`

// completedFollowUpsCountSubquery conteo de follow_up_v2 REALIZADO por caso (E-01, E-12).
const completedFollowUpsCountSubquery = `(
    SELECT COUNT(*)::int
    FROM salvia.follow_up_v2 fu
    WHERE fu.case_id = vc.victim_case_i_code
      AND fu.status = 'REALIZADO'
      AND fu.deleted_at IS NULL
)`

// lastExecutedFollowUpDateCOSubquery día en Colombia (YYYY-MM-DD) del seguimiento
// REALIZADO más reciente, por completed_at. La columna y el filtro E-17 usan
// la misma expresión. NULL si no hay completed_at.
const lastExecutedFollowUpDateCOSubquery = `(
    SELECT TO_CHAR(fu.completed_at AT TIME ZONE '` + casesListTimezone + `', 'YYYY-MM-DD')
    FROM salvia.follow_up_v2 fu
    WHERE fu.case_id = vc.victim_case_i_code
      AND fu.status = 'REALIZADO'
      AND fu.deleted_at IS NULL
      AND fu.completed_at IS NOT NULL
    ORDER BY fu.completed_at DESC
    LIMIT 1
)`

// registrationDateExpr día de alta del caso en America/Bogota (E-17).
const registrationDateExpr = `(vc.victim_case_creation_date AT TIME ZONE '` + casesListTimezone + `')::date`

// lastExecutedFollowUpDateExpr mismo día de la columna, como fecha para el rango E-17.
const lastExecutedFollowUpDateExpr = `(` + lastExecutedFollowUpDateCOSubquery + `)::date`

// currentContactAttemptsSubquery attempts del seguimiento en curso: con varios
// seguimientos abiertos (PENDIENTE o REPROGRAMADO, incluidas fechas vencidas) toma
// solo el MÁS RECIENTE por fecha programada; no suma los de los demás. NULL si no hay.
// También lo usan el reporte de agentes y su filtro de intentos 3x3.
const currentContactAttemptsSubquery = `(
    SELECT fu.attempts
    FROM salvia.follow_up_v2 fu
    WHERE fu.case_id = vc.victim_case_i_code
      AND fu.status IN ('PENDIENTE', 'REPROGRAMADO')
      AND fu.deleted_at IS NULL
    ORDER BY fu.scheduled_date DESC, fu.created_at DESC
    LIMIT 1
)`

func (r *casesListRepository) List(ctx context.Context, filters CasesListFilters) (CasesListResult, error) {
	page := filters.Page
	if page < 1 {
		page = 1
	}
	pageSize := filters.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	whereSQL, args := buildCasesListWhere(filters)
	orderSQL := buildCasesListOrder(filters)
	fromSQL := casesListBaseFrom
	if strings.TrimSpace(filters.AssignedDepartmentID) != "" {
		fromSQL += casesListDepartmentJoins
	}

	countSQL := "SELECT COUNT(*) " + fromSQL + " " + whereSQL
	var total int64
	if err := r.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		return CasesListResult{}, err
	}

	offset := (page - 1) * pageSize
	dataSQL := fmt.Sprintf(
		"SELECT %s %s %s %s LIMIT %d OFFSET %d",
		casesListSelectCols, fromSQL, whereSQL, orderSQL, pageSize, offset,
	)

	var rows []caseListRow
	if err := r.db.WithContext(ctx).Raw(dataSQL, args...).Scan(&rows).Error; err != nil {
		return CasesListResult{}, err
	}

	caseICodes := make([]string, len(rows))
	for i, row := range rows {
		caseICodes[i] = row.ICode
	}
	openBarriersByCase, err := r.loadOpenBarriersByCaseIDs(ctx, caseICodes)
	if err != nil {
		return CasesListResult{}, err
	}

	items := make([]models.CaseListItem, len(rows))
	for i, row := range rows {
		barriers := openBarriersByCase[row.ICode]
		if barriers == nil {
			barriers = []models.OpenBarrierItem{}
		}
		items[i] = models.CaseListItem{
			ID:                         row.ID,
			ICode:                      row.ICode,
			Names:                      row.Names,
			LastNames:                  row.LastNames,
			DocNumber:                  row.DocNumber,
			VictimPhone:                row.VictimPhone,
			CreationDate:               row.CreationDate,
			CreationDateCO:             row.CreationDateCO,
			Status:                     row.Status,
			OwnerNames:                 row.OwnerNames,
			OwnerLastNames:             row.OwnerLastNames,
			OwnerTeam:                  row.OwnerTeam,
			CaseTeam:                   row.CaseTeam,
			RiskStatus:                 row.RiskStatus,
			NextFollowUpDate:           row.NextFollowUpDate,
			NextFollowUpDateCO:         row.NextFollowUpDateCO,
			CompletedFollowUpsCount:    row.CompletedFollowUpsCount,
			LastExecutedFollowUpDateCO: row.LastExecutedFollowUpDateCO,
			CurrentContactAttempts:     contactAttemptsPtr(row.CurrentContactAttempts),
			LastUrgentAlertDateCO:      row.LastUrgentAlertDateCO,
			UrgentAlertsCount:          row.UrgentAlertsCount,
			OpenBarriers:               barriers,
		}
	}

	return CasesListResult{
		Cases:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// loadOpenBarriersByCaseIDs carga barreras OPEN por victim_case_i_code (E-01).
func (r *casesListRepository) loadOpenBarriersByCaseIDs(ctx context.Context, caseICodes []string) (map[string][]models.OpenBarrierItem, error) {
	result := make(map[string][]models.OpenBarrierItem)
	if len(caseICodes) == 0 {
		return result, nil
	}

	var barriers []models.BarrierV2
	err := r.db.WithContext(ctx).
		Where("case_id IN ? AND status = ? AND deleted_at IS NULL", caseICodes, models.BarrierV2StatusOpen).
		Order("created_at ASC").
		Find(&barriers).Error
	if err != nil {
		return nil, err
	}

	for _, b := range barriers {
		result[b.CaseID] = append(result[b.CaseID], models.OpenBarrierItem{
			ID:     b.ID,
			Status: b.Status,
			Sector: b.Sector,
		})
	}
	return result, nil
}

// E-09: casos creados hoy y hasta 5 días calendario antes (zona Bogotá).
const casosNuevosRangeClause = `(vc.victim_case_creation_date AT TIME ZONE '` + casesListTimezone + `')::date BETWEEN (NOW() AT TIME ZONE '` + casesListTimezone + `')::date - INTERVAL '5 days' AND (NOW() AT TIME ZONE '` + casesListTimezone + `')::date`

const casesListDepartmentJoins = `
LEFT JOIN security.town t_dept
       ON t_dept.town_code = vc.victim_case_victim_town_code
LEFT JOIN security.city c_dept
       ON c_dept.city_id = t_dept.city_id
`

func buildCasesListWhere(filters CasesListFilters) (string, []interface{}) {
	clauses := []string{"1=1"}
	args := []interface{}{}

	if deptID := strings.TrimSpace(filters.AssignedDepartmentID); deptID != "" {
		clauses = append(clauses, "c_dept.department_id::text = ?")
		args = append(args, deptID)
	}

	casosNuevosActive := filters.ChipFilter == "casos_nuevos" || filters.FilterKey == "casos_nuevos"
	if casosNuevosActive {
		clauses = append(clauses, casosNuevosRangeClause)
	}

	if riskValue := casesListRiskFilterValue(filters); riskValue != "" {
		if level, ok := riskLevelFromFilterValue(riskValue); ok {
			clauses = append(clauses, "vf2.victim_case_form2_risk_level = ?")
			args = append(args, level)
		}
	}

	// E-11: equipo del caso; no combinable con scope agentId (Mis casos)
	if teamValue := casesListTeamFilterValue(filters); teamValue != "" && !casesListHasAgentScope(filters) {
		clauses = append(clauses, "vc.victim_case_team = ?")
		args = append(args, teamValue)
	}

	// E-12: igualdad exacta con el conteo de seguimientos REALIZADO
	if segValue := casesListSeguimientosFilterValue(filters); segValue != "" {
		if n, ok := seguimientosCountFromFilterValue(segValue); ok {
			clauses = append(clauses, completedFollowUpsCountSubquery+" = ?")
			args = append(args, n)
		}
	}

	// E-13: estado del caso (código victim_case_status).
	// Activo también incluye el estado vacío: se lee como ra, sin escribirlo.
	// Con GroupFormStatusesWithActive, Activo suma te (se muestra como Activo).
	// bo e in quedan como igualdad exacta.
	if estadoCode := casesListEstadoCasoFilterValue(filters); estadoCode != "" {
		if isValidCaseStatusCode(estadoCode) {
			if estadoCode == activeCaseStatusCode {
				match := activeCaseStatusMatch
				if filters.GroupFormStatusesWithActive {
					match = activeCaseStatusWithFormMatch
				}
				clauses = append(clauses, "("+match+")")
				args = append(args, estadoCode)
			} else {
				clauses = append(clauses, "vc.victim_case_status = ?")
				args = append(args, estadoCode)
			}
		}
	}

	// E-17: rango desde/hasta del día de registro y del último seguimiento REALIZADO.
	// Un valor que no sea YYYY-MM-DD válido se ignora. Sin extremos, no hay cláusula.
	clauses, args = appendCalendarRange(clauses, args, registrationDateExpr, filters.FilterFechaRegistroDesde, filters.FilterFechaRegistroHasta)
	clauses, args = appendCalendarRange(clauses, args, lastExecutedFollowUpDateExpr, filters.FilterFechaUltimoSeguimientoDesde, filters.FilterFechaUltimoSeguimientoHasta)

	// Alertas inminentes: rango del día de la alerta más reciente y cantidad de alertas.
	clauses, args = appendCalendarRange(clauses, args, lastUrgentAlertDateExpr, filters.FilterFechaAlertaDesde, filters.FilterFechaAlertaHasta)
	switch strings.TrimSpace(filters.FilterCantidadAlertas) {
	case "0", "1", "2", "3":
		n, _ := strconv.Atoi(strings.TrimSpace(filters.FilterCantidadAlertas))
		clauses = append(clauses, urgentAlertsCountSubquery+" = ?")
		args = append(args, n)
	case "4_mas":
		clauses = append(clauses, urgentAlertsCountSubquery+" >= 4")
	}

	// Casos sin agente y casos de un agente de seguimiento inactivo.
	// Si los dos filtros están activos, se unen con OR.
	withoutAgent := strings.TrimSpace(filters.FilterSinAsignar) == "si"
	inactiveAgent := strings.TrimSpace(filters.FilterAgenteInactivo) == "si"
	switch {
	case withoutAgent && inactiveAgent:
		clauses = append(clauses, agentReportUnassignedPredicate)
	case withoutAgent:
		clauses = append(clauses, caseWithoutAgentPredicate)
	case inactiveAgent:
		clauses = append(clauses, caseInactiveFollowUpAgentPredicate)
	}

	// E-16: casos con al menos una barrera en el status indicado (p. ej. OPEN)
	if barrerasStatus := casesListBarrerasActivasFilterValue(filters); barrerasStatus != "" {
		if status, ok := barrierV2StatusFromFilterValue(barrerasStatus); ok {
			clauses = append(clauses, barriersByStatusExistClause)
			args = append(args, status)
		}
	}

	switch filters.FilterKey {
	case "casos_nuevos":
		// Ya aplicado arriba (chip o filter_key legacy)
	case "riesgo":
		// Ya aplicado arriba
	case "equipo":
		// Ya aplicado arriba
	case "seguimientos_ejecutados":
		// Ya aplicado arriba
	case "estado_caso":
		// Ya aplicado arriba (E-13)
	case "barreras_activas":
		// Ya aplicado arriba (E-16)
	case "persona_asignada":
		if filters.FilterValue != "" {
			clauses = append(clauses, "vc.agent_id = ?")
			args = append(args, filters.FilterValue)
		}
	}

	search := strings.TrimSpace(filters.Search)
	if search != "" {
		pattern := "%" + search + "%"
		clauses = append(clauses, `(
            vc.victim_case_victim_doc_number ILIKE ?
            OR vc.victim_case_victim_names ILIKE ?
            OR vc.victim_case_victim_last_names ILIKE ?
            OR (vc.victim_case_victim_names || ' ' || vc.victim_case_victim_last_names) ILIKE ?
            OR vf2.victim_case_form2_victim_phone::text ILIKE ?
            OR EXISTS (
                SELECT 1
                FROM salvia.victim_contact_form1 vcf1
                WHERE vcf1.victim_contact_form1_victim_contact = vc.victim_case_victim_contact
                  AND vcf1.victim_contact_form1_phone::text ILIKE ?
            )
            OR EXISTS (
                SELECT 1
                FROM salvia.victim_case_form1 vcf1b
                WHERE vcf1b.victim_case_form1_victim_case = vc.victim_case_id
                  AND vcf1b.victim_case_form1_victim_phone::text ILIKE ?
            )
        )`)
		args = append(args, pattern, pattern, pattern, pattern, pattern, pattern, pattern)
	}

	return "WHERE " + strings.Join(clauses, " AND "), args
}

func buildCasesListOrder(filters CasesListFilters) string {
	orderDir := "DESC"
	if strings.EqualFold(filters.Order, "asc") {
		orderDir = "ASC"
	}

	switch filters.Sort {
	case "next_follow_up":
		return fmt.Sprintf("ORDER BY next_follow_up_date %s NULLS LAST", orderDir)
	default:
		return fmt.Sprintf("ORDER BY vc.victim_case_creation_date %s", orderDir)
	}
}

// casesListTeamFilterValue obtiene el valor del filtro equipo (combinable salvo Mis casos).
func casesListTeamFilterValue(filters CasesListFilters) string {
	if filters.FilterEquipo != "" {
		return filters.FilterEquipo
	}
	if filters.DropdownFilterKey == "equipo" && filters.DropdownFilterValue != "" {
		return filters.DropdownFilterValue
	}
	if filters.FilterKey == "equipo" && filters.FilterValue != "" {
		return filters.FilterValue
	}
	return ""
}

// casesListHasAgentScope indica si la consulta está acotada a un agente (Mis casos).
func casesListHasAgentScope(filters CasesListFilters) bool {
	return filters.FilterKey == "persona_asignada" && filters.FilterValue != ""
}

// casesListRiskFilterValue obtiene el valor del filtro riesgo (combinable con otros dropdowns).
func casesListRiskFilterValue(filters CasesListFilters) string {
	if filters.FilterRiesgo != "" {
		return filters.FilterRiesgo
	}
	if filters.DropdownFilterKey == "riesgo" && filters.DropdownFilterValue != "" {
		return filters.DropdownFilterValue
	}
	if filters.FilterKey == "riesgo" && filters.FilterValue != "" {
		return filters.FilterValue
	}
	return ""
}

// casesListSeguimientosFilterValue obtiene el valor del filtro E-12 (0–10).
func casesListSeguimientosFilterValue(filters CasesListFilters) string {
	if filters.FilterSeguimientosEjecutados != "" {
		return filters.FilterSeguimientosEjecutados
	}
	if filters.DropdownFilterKey == "seguimientos_ejecutados" && filters.DropdownFilterValue != "" {
		return filters.DropdownFilterValue
	}
	if filters.FilterKey == "seguimientos_ejecutados" && filters.FilterValue != "" {
		return filters.FilterValue
	}
	return ""
}

// activeCaseStatusCode es Activo. Un caso sin estado se presenta y se filtra como este código.
const activeCaseStatusCode = "ra"

// emptyCaseStatusSQL es un victim_case_status NULL o en blanco.
const emptyCaseStatusSQL = `(vc.victim_case_status IS NULL OR btrim(vc.victim_case_status) = '')`

// caseStatusSelect devuelve ra cuando el estado guardado está vacío.
const caseStatusSelect = `CASE WHEN ` + emptyCaseStatusSQL + ` THEN '` + activeCaseStatusCode + `' ELSE vc.victim_case_status END`

// activeCaseStatusMatch es el filtro Activo: ra guardado o estado vacío.
const activeCaseStatusMatch = `vc.victim_case_status = ? OR ` + emptyCaseStatusSQL

// activeCaseStatusWithFormMatch es Activo en Lista de casos y en el Excel:
// ra, estado vacío, o te (Terminado), que la tabla muestra como Activo.
// bo e in no entran: se filtran y se muestran con su propio nombre.
const activeCaseStatusWithFormMatch = activeCaseStatusMatch + ` OR vc.victim_case_status IN ('te')`

// validCaseStatusCodes códigos victim_case_status permitidos en filtro E-13.
var validCaseStatusCodes = map[string]bool{
	"ra": true, "is": true, "cd": true, "ex": true, "r": true, "fc": true,
	"bo": true, "in": true, "te": true, "c": true, "iv": true,
}

func isValidCaseStatusCode(code string) bool {
	return validCaseStatusCodes[strings.TrimSpace(code)]
}

// casesListEstadoCasoFilterValue obtiene el código de estado del filtro E-13.
func casesListEstadoCasoFilterValue(filters CasesListFilters) string {
	if filters.FilterEstadoCaso != "" {
		return filters.FilterEstadoCaso
	}
	if filters.DropdownFilterKey == "estado_caso" && filters.DropdownFilterValue != "" {
		return filters.DropdownFilterValue
	}
	if filters.FilterKey == "estado_caso" && filters.FilterValue != "" {
		return filters.FilterValue
	}
	return ""
}

// barriersByStatusExistClause filtra casos con barrera_v2 en el status dado (E-16).
const barriersByStatusExistClause = `EXISTS (
    SELECT 1
    FROM salvia.barrier_v2 b
    WHERE b.case_id = vc.victim_case_i_code
      AND b.status = ?
      AND b.deleted_at IS NULL
)`

// validBarrierV2FilterStatuses valores UI permitidos en filter_barreras_activas → status BD.
// Ampliar al agregar opciones al dropdown.
var validBarrierV2FilterStatuses = map[string]string{
	models.BarrierV2StatusOpen: models.BarrierV2StatusOpen,
}

func barrierV2StatusFromFilterValue(value string) (string, bool) {
	code := strings.TrimSpace(value)
	if status, ok := validBarrierV2FilterStatuses[code]; ok {
		return status, true
	}
	return "", false
}

// casesListBarrerasActivasFilterValue obtiene el valor del filtro E-16.
func casesListBarrerasActivasFilterValue(filters CasesListFilters) string {
	if filters.FilterBarrerasActivas != "" {
		return filters.FilterBarrerasActivas
	}
	if filters.DropdownFilterKey == "barreras_activas" && filters.DropdownFilterValue != "" {
		return filters.DropdownFilterValue
	}
	if filters.FilterKey == "barreras_activas" && filters.FilterValue != "" {
		return filters.FilterValue
	}
	return ""
}

// calendarDateFromFilterValue acepta solo un día calendario YYYY-MM-DD (E-17).
func calendarDateFromFilterValue(value string) (string, bool) {
	day := strings.TrimSpace(value)
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return "", false
	}
	return day, true
}

// appendCalendarRange agrega BETWEEN, >= o <= según los extremos válidos.
func appendCalendarRange(clauses []string, args []interface{}, expr, desde, hasta string) ([]string, []interface{}) {
	from, fromOK := calendarDateFromFilterValue(desde)
	to, toOK := calendarDateFromFilterValue(hasta)
	switch {
	case fromOK && toOK:
		clauses = append(clauses, expr+" BETWEEN ?::date AND ?::date")
		args = append(args, from, to)
	case fromOK:
		clauses = append(clauses, expr+" >= ?::date")
		args = append(args, from)
	case toOK:
		clauses = append(clauses, expr+" <= ?::date")
		args = append(args, to)
	}
	return clauses, args
}

// seguimientosCountFromFilterValue valida el entero 0–10 del dropdown E-12.
func seguimientosCountFromFilterValue(value string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 || n > 10 {
		return 0, false
	}
	return n, true
}

// riskLevelFromFilterValue traduce el valor del filtro UI al entero 1-4 de victim_case_form2_risk_level.
// Escala: 1=Bajo, 2=Moderado, 3=Alto, 4=Extremo (HU-027).
func riskLevelFromFilterValue(value string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bajo", "1":
		return 1, true
	case "medio", "moderado", "2":
		return 2, true
	case "alto", "3":
		return 3, true
	case "extremo", "4":
		return 4, true
	default:
		return 0, false
	}
}
