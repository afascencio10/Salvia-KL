package service

import (
	"bitsflow/internal/repository"
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// ErrInvalidAgentReportDimension la variable de columnas no es una de las permitidas.
var ErrInvalidAgentReportDimension = errors.New("variable no válida")

// AgentReportInput parámetros de GET /api/v1/reporte-agentes.
type AgentReportInput struct {
	Dimension                            string
	FilterRiesgo                         string
	FilterEquipo                         string
	FilterEstadoCaso                     string
	FilterFechaRegistroDesde             string
	FilterFechaRegistroHasta             string
	FilterFechaUltimoSeguimientoDesde    string
	FilterFechaUltimoSeguimientoHasta    string
	FilterFechaSeguimientoEjecutadoDesde string
	FilterFechaSeguimientoEjecutadoHasta string
	FilterIntentos3x3                    string
	FilterSinAsignar                     string
}

// AgentReportColumn una columna del catálogo de la variable elegida.
type AgentReportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// AgentReportRow una fila de agente con el conteo por columna.
type AgentReportRow struct {
	AgentID   string         `json:"agentId"`
	AgentName string         `json:"agentName"`
	Team      string         `json:"team"`
	Counts    map[string]int `json:"counts"`
	Total     int            `json:"total"`
}

// AgentReportGroup agentes de un mismo equipo, con la suma del grupo.
type AgentReportGroup struct {
	Team   string           `json:"team"`
	Label  string           `json:"label"`
	Rows   []AgentReportRow `json:"rows"`
	Counts map[string]int   `json:"counts"`
	Total  int              `json:"total"`
}

// AgentReportUnassigned fila de casos sin agente o con agente de seguimiento inactivo.
type AgentReportUnassigned struct {
	Counts map[string]int `json:"counts"`
	Total  int            `json:"total"`
}

// AgentReportResponse matriz lista para pintar.
type AgentReportResponse struct {
	Columns      []AgentReportColumn    `json:"columns"`
	Groups       []AgentReportGroup     `json:"groups"`
	Unassigned   *AgentReportUnassigned `json:"unassigned,omitempty"`
	ColumnTotals map[string]int         `json:"columnTotals"`
	GrandTotal   int                    `json:"grandTotal"`
}

// AgentReportService arma la matriz de casos por agente de seguimiento.
type AgentReportService interface {
	Report(ctx context.Context, input AgentReportInput) (AgentReportResponse, error)
}

type agentReportService struct {
	repo repository.CasesListRepository
}

func NewAgentReportService(repo repository.CasesListRepository) AgentReportService {
	return &agentReportService{repo: repo}
}

func (s *agentReportService) Report(ctx context.Context, input AgentReportInput) (AgentReportResponse, error) {
	dimension, err := normalizeAgentReportDimension(input.Dimension)
	if err != nil {
		return AgentReportResponse{}, err
	}

	filters := repository.AgentReportFilters{
		Dimension:                         dimension,
		FilterRiesgo:                      input.FilterRiesgo,
		FilterEquipo:                      input.FilterEquipo,
		FilterEstadoCaso:                  input.FilterEstadoCaso,
		FilterFechaRegistroDesde:          input.FilterFechaRegistroDesde,
		FilterFechaRegistroHasta:          input.FilterFechaRegistroHasta,
		FilterFechaUltimoSeguimientoDesde: input.FilterFechaUltimoSeguimientoDesde,
		FilterFechaUltimoSeguimientoHasta: input.FilterFechaUltimoSeguimientoHasta,
		FilterIntentos3x3:                 input.FilterIntentos3x3,
	}
	if dimension == "seguimientos" {
		filters.FilterFechaSeguimientoEjecutadoDesde = input.FilterFechaSeguimientoEjecutadoDesde
		filters.FilterFechaSeguimientoEjecutadoHasta = input.FilterFechaSeguimientoEjecutadoHasta
	}
	agg, err := s.repo.AggregateByAgent(ctx, filters)
	if err != nil {
		return AgentReportResponse{}, err
	}

	showAgents, showUnassigned := agentReportSinAsignarVisibility(input.FilterSinAsignar)
	return buildAgentReport(dimension, showAgents, showUnassigned, agg), nil
}

func normalizeAgentReportDimension(dimension string) (string, error) {
	dimension = strings.TrimSpace(dimension)
	if dimension == "" {
		return "estado_caso", nil
	}
	switch dimension {
	case "estado_caso", "riesgo", "seguimientos", "equipo", "intentos_3x3":
		return dimension, nil
	default:
		return "", ErrInvalidAgentReportDimension
	}
}

// agentReportSinAsignarVisibility interpreta el filtro. Vacío y "todos" muestran ambas partes.
func agentReportSinAsignarVisibility(value string) (showAgents, showUnassigned bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "si", "solo_sin_asignar":
		return false, true
	case "no", "solo_asignados":
		return true, false
	default:
		return true, true
	}
}

func buildAgentReport(dimension string, showAgents, showUnassigned bool, agg repository.AgentReportAggregate) AgentReportResponse {
	agents := append([]repository.AgentReportAgent(nil), agg.Agents...)
	for i := range agents {
		agents[i].AgentName = strings.TrimSpace(agents[i].AgentName)
		if agents[i].AgentName == "" {
			agents[i].AgentName = agents[i].AgentID
		}
		agents[i].Team = strings.TrimSpace(agents[i].Team)
	}
	sort.Slice(agents, func(i, j int) bool {
		ni := strings.ToLower(agents[i].AgentName)
		nj := strings.ToLower(agents[j].AgentName)
		if ni == nj {
			return agents[i].AgentID < agents[j].AgentID
		}
		return ni < nj
	})

	seenAgent := map[string]bool{}
	unique := make([]repository.AgentReportAgent, 0, len(agents))
	for _, agent := range agents {
		if agent.AgentID == "" || seenAgent[agent.AgentID] {
			continue
		}
		seenAgent[agent.AgentID] = true
		unique = append(unique, agent)
	}

	byAgent := map[string]map[string]int{}
	for _, count := range agg.Counts {
		if !seenAgent[count.AgentID] {
			continue
		}
		bucket := normalizeAgentReportBucket(dimension, count.Bucket)
		if byAgent[count.AgentID] == nil {
			byAgent[count.AgentID] = map[string]int{}
		}
		byAgent[count.AgentID][bucket] += int(count.Count)
	}

	unassignedByBucket := map[string]int{}
	for _, count := range agg.Unassigned {
		bucket := normalizeAgentReportBucket(dimension, count.Bucket)
		unassignedByBucket[bucket] += int(count.Count)
	}

	sources := []map[string]int{}
	if showAgents {
		for _, counts := range byAgent {
			sources = append(sources, counts)
		}
	}
	if showUnassigned {
		sources = append(sources, unassignedByBucket)
	}
	columns := agentReportColumns(dimension, sources)

	groups := []AgentReportGroup{}
	if showAgents {
		groups = groupAgentsByTeam(unique, columns, byAgent)
	}

	var unassigned *AgentReportUnassigned
	if showUnassigned {
		counts, total := countsForColumns(columns, unassignedByBucket)
		unassigned = &AgentReportUnassigned{Counts: counts, Total: total}
	}

	columnTotals := map[string]int{}
	for _, col := range columns {
		columnTotals[col.Key] = 0
	}
	grand := 0
	for _, group := range groups {
		for key, n := range group.Counts {
			columnTotals[key] += n
		}
		grand += group.Total
	}
	if unassigned != nil {
		for key, n := range unassigned.Counts {
			columnTotals[key] += n
		}
		grand += unassigned.Total
	}

	return AgentReportResponse{
		Columns:      columns,
		Groups:       groups,
		Unassigned:   unassigned,
		ColumnTotals: columnTotals,
		GrandTotal:   grand,
	}
}

func groupAgentsByTeam(agents []repository.AgentReportAgent, columns []AgentReportColumn, byAgent map[string]map[string]int) []AgentReportGroup {
	order := []string{}
	byTeam := map[string][]AgentReportRow{}
	rawTeam := map[string]string{}
	for _, agent := range agents {
		key := strings.ToLower(agent.Team)
		if _, ok := byTeam[key]; !ok {
			order = append(order, key)
			rawTeam[key] = agent.Team
		}
		counts, total := countsForColumns(columns, byAgent[agent.AgentID])
		byTeam[key] = append(byTeam[key], AgentReportRow{
			AgentID:   agent.AgentID,
			AgentName: agent.AgentName,
			Team:      agent.Team,
			Counts:    counts,
			Total:     total,
		})
	}

	groups := make([]AgentReportGroup, 0, len(order))
	for _, key := range order {
		rows := byTeam[key]
		counts := map[string]int{}
		total := 0
		for _, col := range columns {
			sum := 0
			for _, row := range rows {
				sum += row.Counts[col.Key]
			}
			counts[col.Key] = sum
			total += sum
		}
		groups = append(groups, AgentReportGroup{
			Team:   rawTeam[key],
			Label:  agentTeamLabel(rawTeam[key]),
			Rows:   rows,
			Counts: counts,
			Total:  total,
		})
	}
	sort.SliceStable(groups, func(i, j int) bool {
		ri, si := agentTeamRank(groups[i].Team)
		rj, sj := agentTeamRank(groups[j].Team)
		if ri != rj {
			return ri < rj
		}
		return si < sj
	})
	return groups
}

func agentTeamLabel(team string) string {
	switch strings.ToLower(strings.TrimSpace(team)) {
	case "riesgo bajo":
		return "Equipo de seguimiento general"
	case "riesgo alto":
		return "Equipo de seguimiento de riesgo"
	case "":
		return "Sin equipo"
	default:
		return strings.TrimSpace(team)
	}
}

func agentTeamRank(team string) (int, string) {
	switch strings.ToLower(strings.TrimSpace(team)) {
	case "riesgo bajo":
		return 0, ""
	case "riesgo alto":
		return 1, ""
	case "hombres":
		return 2, ""
	case "":
		return 4, ""
	default:
		return 3, strings.ToLower(strings.TrimSpace(team))
	}
}

func countsForColumns(columns []AgentReportColumn, source map[string]int) (map[string]int, int) {
	counts := map[string]int{}
	total := 0
	for _, col := range columns {
		n := source[col.Key]
		counts[col.Key] = n
		total += n
	}
	return counts, total
}

func normalizeAgentReportBucket(dimension, bucket string) string {
	if dimension == "equipo" && strings.TrimSpace(bucket) == "" {
		return "sin_equipo"
	}
	return bucket
}

func agentReportColumns(dimension string, sources []map[string]int) []AgentReportColumn {
	catalog := agentReportCatalog(dimension)
	known := map[string]bool{}
	for _, col := range catalog {
		known[col.Key] = true
	}

	extraSeen := map[string]bool{}
	var extras []string
	for _, counts := range sources {
		for key := range counts {
			if known[key] || extraSeen[key] {
				continue
			}
			extraSeen[key] = true
			extras = append(extras, key)
		}
	}
	sort.Strings(extras)

	if dimension == "equipo" || dimension == "intentos_3x3" {
		// La última columna del catálogo queda después de los valores que no están en él.
		head := catalog[:len(catalog)-1]
		cols := append([]AgentReportColumn{}, head...)
		for _, key := range extras {
			cols = append(cols, AgentReportColumn{Key: key, Label: key})
		}
		return append(cols, catalog[len(catalog)-1])
	}

	cols := append([]AgentReportColumn{}, catalog...)
	for _, key := range extras {
		cols = append(cols, AgentReportColumn{Key: key, Label: key})
	}
	return cols
}

func agentReportCatalog(dimension string) []AgentReportColumn {
	switch dimension {
	case "riesgo":
		return []AgentReportColumn{
			{Key: "bajo", Label: "Bajo"},
			{Key: "moderado", Label: "Moderado"},
			{Key: "alto", Label: "Alto"},
			{Key: "extremo", Label: "Extremo"},
			{Key: "desconocido", Label: "Sin dato"},
		}
	case "seguimientos":
		cols := make([]AgentReportColumn, 0, 12)
		for i := 0; i <= 10; i++ {
			label := strconv.Itoa(i)
			cols = append(cols, AgentReportColumn{Key: label, Label: label})
		}
		return append(cols, AgentReportColumn{Key: "11+", Label: "11 o más"})
	case "intentos_3x3":
		cols := make([]AgentReportColumn, 0, 11)
		for i := 0; i <= 9; i++ {
			label := strconv.Itoa(i)
			cols = append(cols, AgentReportColumn{Key: label, Label: label})
		}
		return append(cols, AgentReportColumn{Key: "sin", Label: "Sin seguimiento abierto"})
	case "equipo":
		return []AgentReportColumn{
			{Key: "Riesgo bajo", Label: "Equipo de seguimiento general"},
			{Key: "Riesgo alto", Label: "Equipo de seguimiento de riesgo"},
			{Key: "Hombres", Label: "Hombres"},
			{Key: "sin_equipo", Label: "Sin equipo"},
		}
	default:
		return []AgentReportColumn{
			{Key: "ra", Label: "Activo"},
			{Key: "is", Label: "Con novedad"},
			{Key: "cd", Label: "Cerrado"},
			{Key: "ex", Label: "Vencido"},
			{Key: "r", Label: "Por aprobar"},
			{Key: "fc", Label: "Recontacto"},
			{Key: "bo", Label: "Borrador"},
			{Key: "in", Label: "Iniciado"},
			{Key: "te", Label: "Terminado"},
			{Key: "c", Label: "Completado"},
			{Key: "iv", Label: "Inválido"},
		}
	}
}
