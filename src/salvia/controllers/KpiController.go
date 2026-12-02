// Package salvia_ctrl — KpiController: agrega métricas del embudo (Salvia_KPIs_v1).
// Una sola consulta por carga (cada viaje a la BD cuesta ~150 ms) y caché en memoria de 5 minutos.
package salvia_ctrl

import (
	common_controllers "bitsflow/common/controllers"
	"bitsflow/common/db"
	salvia_daos "bitsflow/salvia/dao"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Cache simple en memoria por clave from|to. TTL 5 minutos.
type kpiCacheEntry struct {
	body      string
	expiresAt time.Time
}

var (
	kpiCache    = sync.Map{}
	kpiCacheTTL = 5 * time.Minute
)

// kpiRaw es lo que devuelve la consulta única, antes de armar FunnelMetrics.
type kpiRaw struct {
	Status         map[string]struct{ T, A int } `json:"status"`
	CriticalAlerts int                           `json:"criticalAlerts"`
	AvgRisk        float64                       `json:"avgRisk"`
	Severity       map[string]int                `json:"severity"`
	Entries        struct {
		Total, Effective, Visited, NotVisited, Received int
	} `json:"entries"`
	AvgIter  float64        `json:"avgIter"`
	Sector   map[string]int `json:"sector"`
	Barriers []struct {
		Name, Sector string
		C            int
	} `json:"barriers"`
	Delta struct{ Improved, Worsened, Unchanged int } `json:"delta"`
	// Las tablas de feminicidio no existen en todos los ambientes: solo se consultan si están.
	HasImmediate bool `json:"hasImmediate"`
	HasNeeds     bool `json:"hasNeeds"`
}

// validKpiDate acepta vacío o YYYY-MM-DD: las fechas se concatenan en el SQL.
func validKpiDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// GetFunnelKPIs arma las métricas de los 5 niveles del embudo.
// from/to en formato YYYY-MM-DD; si vacíos, sin filtro temporal.
func GetFunnelKPIs(from, to string, connData *db.ConnData, dbClientConfig db.DBClientConfig, dbServerConfig db.DBServerConfig) (int, string) {
	if !validKpiDate(from) || !validKpiDate(to) {
		return http.StatusBadRequest, `{"error":"fecha inválida, use YYYY-MM-DD"}`
	}

	// Cache lookup.
	cacheKey := from + "|" + to
	if v, ok := kpiCache.Load(cacheKey); ok {
		if entry, ok := v.(kpiCacheEntry); ok && time.Now().Before(entry.expiresAt) {
			return http.StatusOK, entry.body
		}
	}

	if connData.ConnID == "" {
		defer db.ReleaseConnection(connData)
	}

	pc := common_controllers.PersistenceController{}
	pc.Setup(connData, &dbClientConfig, &dbServerConfig)
	if pc.Error != nil {
		return http.StatusInternalServerError, pc.Error.Error()
	}

	metrics := salvia_daos.FunnelMetrics{
		Range: salvia_daos.DateRange{From: from, To: to},
	}
	if err := loadFunnelMetrics(&pc, from, to, &metrics); err != nil {
		log.Printf("[KPIs] no se pudieron calcular las métricas: %v", err)
		return http.StatusInternalServerError, `{"error":"no se pudieron calcular las métricas"}`
	}

	body, err := json.Marshal(metrics)
	if err != nil {
		return http.StatusInternalServerError, err.Error()
	}

	kpiCache.Store(cacheKey, kpiCacheEntry{
		body:      string(body),
		expiresAt: time.Now().Add(kpiCacheTTL),
	})

	return http.StatusOK, string(body)
}

func dateFilter(col, from, to string) string {
	clause := ""
	if from != "" {
		clause += fmt.Sprintf(" AND %s >= '%s'", col, from)
	}
	if to != "" {
		clause += fmt.Sprintf(" AND %s <= '%s'", col, to)
	}
	return clause
}

// kpiQuery devuelve todas las métricas en un solo JSON.
func kpiQuery(from, to string) string {
	return `SELECT json_build_object(
	'status', (SELECT COALESCE(json_object_agg(st, json_build_object('t', t, 'a', a)), '{}'::json) FROM (
		SELECT COALESCE(vc.victim_case_status, 'sin_estado') AS st, COUNT(*)::int AS t,
			COUNT(o.victim_case_id)::int AS a
		FROM salvia.victim_case vc
		LEFT JOIN (SELECT DISTINCT victim_case_id FROM salvia.rel_case_owner_victim_case) o ON o.victim_case_id = vc.victim_case_id
		WHERE TRUE` + dateFilter("vc.victim_case_creation_date", from, to) + ` GROUP BY 1) s),
	'criticalAlerts', (SELECT COUNT(*)::int FROM salvia.alert WHERE alert_priority = 1` + dateFilter("alert_creation_date", from, to) + `),
	'avgRisk', (SELECT COALESCE(AVG(victim_case_form2_risk_score)::float, 0) FROM salvia.victim_case_form2 WHERE TRUE` + dateFilter("victim_case_form2_creation_date", from, to) + `),
	'severity', (SELECT COALESCE(json_object_agg(lvl, c), '{}'::json) FROM (
		SELECT COALESCE(follow_up_risk_level::text, 'sin_dato') AS lvl, COUNT(*)::int AS c FROM (
			SELECT DISTINCT ON (f.follow_up_id) f.follow_up_risk_level FROM salvia.follow_up f
			WHERE TRUE` + dateFilter("f.follow_up_creation_date", from, to) + `
			ORDER BY f.follow_up_id, f.follow_up_creation_date ASC) sub GROUP BY 1) s),
	'entries', (SELECT json_build_object(
			'total', COUNT(*),
			'effective', COUNT(*) FILTER (WHERE follow_up_entry_was_done = '1'),
			'visited', COUNT(*) FILTER (WHERE follow_up_entry_person_visited_entity = '1'),
			'notVisited', COUNT(*) FILTER (WHERE follow_up_entry_person_visited_entity = '0'),
			'received', COUNT(*) FILTER (WHERE follow_up_entry_received_attention = '1'))
		FROM salvia.follow_up_entry WHERE TRUE` + dateFilter("follow_up_entry_creation_date", from, to) + `),
	'avgIter', (SELECT COALESCE(AVG(c)::float, 0) FROM (
		SELECT COUNT(*) AS c FROM salvia.follow_up_entry WHERE TRUE` + dateFilter("follow_up_entry_creation_date", from, to) + ` GROUP BY follow_up_id) s),
	'sector', (SELECT COALESCE(json_object_agg(sec, c), '{}'::json) FROM (
		SELECT COALESCE(follow_up_entry_sector::text, 'sin_sector') AS sec, COUNT(*)::int AS c FROM salvia.follow_up_entry
		WHERE follow_up_entry_received_attention = '1'` + dateFilter("follow_up_entry_creation_date", from, to) + ` GROUP BY 1) s),
	'barriers', (SELECT COALESCE(json_agg(json_build_object('name', n, 'sector', sn, 'c', c) ORDER BY c DESC), '[]'::json) FROM (
		SELECT COALESCE(b.barrier_name, '') AS n, COALESCE(sb.sector_barrier_name, '') AS sn, COUNT(*)::int AS c
		FROM salvia.rel_barrier_follow_up_entry rbfe
		JOIN salvia.barrier b ON b.barrier_id = rbfe.rel_barrier_follow_up_entry_barrier
		JOIN salvia.sector_barrier sb ON sb.sector_barrier_id = b.sector_barrier_id
		LEFT JOIN salvia.follow_up_entry fe ON fe.follow_up_entry_id = rbfe.rel_barrier_follow_up_entry_follow_up_entry
		WHERE TRUE` + dateFilter("fe.follow_up_entry_creation_date", from, to) + ` GROUP BY 1, 2) s),
	'delta', (WITH ranked AS (
			SELECT victim_case_form2_victim_case AS case_id,
				COALESCE(victim_case_form2_risk_score, 0) AS score,
				ROW_NUMBER() OVER (PARTITION BY victim_case_form2_victim_case ORDER BY victim_case_form2_creation_date ASC) AS rn_asc,
				ROW_NUMBER() OVER (PARTITION BY victim_case_form2_victim_case ORDER BY victim_case_form2_creation_date DESC) AS rn_desc
			FROM salvia.victim_case_form2 WHERE TRUE` + dateFilter("victim_case_form2_creation_date", from, to) + `
		), first_last AS (
			SELECT MAX(CASE WHEN rn_asc = 1 THEN score END) AS first_score, MAX(CASE WHEN rn_desc = 1 THEN score END) AS last_score
			FROM ranked GROUP BY case_id
		)
		SELECT json_build_object(
			'improved', COUNT(*) FILTER (WHERE last_score < first_score),
			'worsened', COUNT(*) FILTER (WHERE last_score > first_score),
			'unchanged', COUNT(*) FILTER (WHERE last_score = first_score))
		FROM first_last),
	'hasImmediate', to_regclass('salvia.feminicide_risk_form1') IS NOT NULL,
	'hasNeeds', to_regclass('salvia.feminicide_form1') IS NOT NULL
)::text`
}

// loadFunnelMetrics ejecuta la consulta única y arma los 5 niveles del embudo.
func loadFunnelMetrics(pc *common_controllers.PersistenceController, from, to string, m *salvia_daos.FunnelMetrics) error {
	pc.Query(context.Background(), kpiQuery(from, to))
	if pc.Error != nil || pc.Rows == nil {
		return fmt.Errorf("consulta de métricas: %v", pc.Error)
	}
	var js string
	if pc.Next() {
		pc.ScanRow(&js)
	}
	pc.Rows.Close()
	if pc.Error != nil {
		return pc.Error
	}
	if err := pc.Rows.Err(); err != nil {
		return err
	}
	var raw kpiRaw
	if err := json.Unmarshal([]byte(js), &raw); err != nil {
		return fmt.Errorf("respuesta de métricas: %w", err)
	}

	// Nivel 1 + 5 (casos por estado y asignación).
	m.Level5.CasesByStatus = map[string]int{}
	total, assigned, effective := 0, 0, 0
	for st, v := range raw.Status {
		m.Level5.CasesByStatus[st] = v.T
		total += v.T
		assigned += v.A
		if st == "c" || st == "cd" {
			effective += v.T
		}
	}
	m.Level1.TotalCases = total
	m.Level1.AssignedCases = assigned
	m.Level1.PendingCases = total - assigned
	if total > 0 {
		m.Level1.PendingRatio = float64(m.Level1.PendingCases) / float64(total)
		m.Level5.EffectiveClosureRate = float64(effective) / float64(total)
	}
	m.Level1.CriticalAlerts = raw.CriticalAlerts
	m.Level1.AvgRiskScore = raw.AvgRisk
	m.Level1.SeverityIngress = raw.Severity
	if m.Level1.SeverityIngress == nil {
		m.Level1.SeverityIngress = map[string]int{}
	}

	// Nivel 2 + 3 (follow_up_entry).
	m.Level2.TotalFollowUpEntries = raw.Entries.Total
	m.Level2.EffectiveEntries = raw.Entries.Effective
	m.Level2.AvgIterationsPerCase = raw.AvgIter
	m.Level3.AttendedInstitution = raw.Entries.Visited
	m.Level3.NotAttendedInstitution = raw.Entries.NotVisited
	m.Level3.ReceivedAttention = raw.Entries.Received
	m.Level3.AttentionBySector = raw.Sector
	if m.Level3.AttentionBySector == nil {
		m.Level3.AttentionBySector = map[string]int{}
	}
	if raw.Entries.Total > 0 {
		m.Level2.EffectivenessRatio = float64(raw.Entries.Effective) / float64(raw.Entries.Total)
	}
	if visited := raw.Entries.Visited + raw.Entries.NotVisited; visited > 0 {
		m.Level3.InstitutionalAttendanceRate = float64(raw.Entries.Visited) / float64(visited)
	}
	if raw.Entries.Visited > 0 {
		m.Level3.EffectiveAttentionRate = float64(raw.Entries.Received) / float64(raw.Entries.Visited)
	}

	// Nivel 4 (barreras, ya ordenadas de mayor a menor).
	m.Level4.BarriersBySector = map[string]int{}
	m.Level4.CriticalNeedsCount = map[string]int{}
	m.Level4.TopBarriers = []salvia_daos.BarrierCount{}
	for i, b := range raw.Barriers {
		if i < 10 {
			m.Level4.TopBarriers = append(m.Level4.TopBarriers, salvia_daos.BarrierCount{BarrierName: b.Name, SectorName: b.Sector, Count: b.C})
		}
		m.Level4.BarriersBySector[b.Sector] += b.C
		m.Level4.TotalBarriers += b.C
	}

	// Delta de riesgo (Nivel 5).
	m.Level5.RiskDelta.CasesWithImprovement = raw.Delta.Improved
	m.Level5.RiskDelta.CasesWithWorsening = raw.Delta.Worsened
	m.Level5.RiskDelta.CasesUnchanged = raw.Delta.Unchanged

	if raw.HasImmediate {
		queryImmediateActions(pc, m)
	}
	if raw.HasNeeds {
		queryCriticalNeeds(pc, m)
	}
	return nil
}

// queryImmediateActions: medidas que requieren gestión inmediata (urgent_emotional_crisis).
func queryImmediateActions(pc *common_controllers.PersistenceController, m *salvia_daos.FunnelMetrics) {
	pc.Query(context.Background(), `SELECT COUNT(*) FROM salvia.feminicide_risk_form1
		WHERE feminicide_risk_form1_victim_urgent_emotional_crisis IS NOT NULL
		AND feminicide_risk_form1_victim_urgent_emotional_crisis > 0`)
	if pc.Rows != nil && pc.Next() {
		pc.ScanRow(&m.Level1.ImmediateActions)
		pc.Rows.Close()
	}
}

// queryCriticalNeeds: necesidades críticas (feminicide_form1).
func queryCriticalNeeds(pc *common_controllers.PersistenceController, m *salvia_daos.FunnelMetrics) {
	pc.Query(context.Background(), `SELECT
		COUNT(*) FILTER (WHERE feminicide_form1_transport_difficulty IS NOT NULL AND feminicide_form1_transport_difficulty > 0),
		COUNT(*) FILTER (WHERE feminicide_form1_food_access_frequency IS NOT NULL AND feminicide_form1_food_access_frequency > 0),
		COUNT(*) FILTER (WHERE feminicide_form1_transport_subsidy_received IS NOT NULL)
		FROM salvia.feminicide_form1`)
	if pc.Rows != nil && pc.Next() {
		var transp, aliment, subsidio int
		pc.ScanRow(&transp, &aliment, &subsidio)
		m.Level4.CriticalNeedsCount["transporte"] = transp
		m.Level4.CriticalNeedsCount["alimentacion"] = aliment
		m.Level4.CriticalNeedsCount["subsidio_transporte"] = subsidio
		pc.Rows.Close()
	}
}
