package service

import (
	"bitsflow/internal/repository"
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// ErrInvalidAgentReportDimension la variable de columnas no es una de las cuatro permitidas.
var ErrInvalidAgentReportDimension = errors.New("variable no válida")

// AgentReportInput parámetros de GET /api/v1/reporte-agentes.
type AgentReportInput struct {
	Dimension                         string
	FilterRiesgo                      string
	FilterEquipo                      string
	FilterEstadoCaso                  string
	FilterFechaRegistroDesde          string
	FilterFechaRegistroHasta          string
	FilterFechaUltimoSeguimientoDesde string
	FilterFechaUltimoSeguimientoHasta string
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

// AgentReportResponse matriz lista para pintar.
type AgentReportResponse struct {
	Columns              []AgentReportColumn `json:"columns"`
	Rows                 []AgentReportRow    `json:"rows"`
	ColumnTotals         map[string]int      `json:"columnTotals"`
	GrandTotal           int                 `json:"grandTotal"`
	CasosSinAgenteActivo int64               `json:"casosSinAgenteActivo"`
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

	agg, err := s.repo.AggregateByAgent(ctx, repository.AgentReportFilters{
		Dimension:                         dimension,
		FilterRiesgo:                      input.FilterRiesgo,
		FilterEquipo:                      input.FilterEquipo,
		FilterEstadoCaso:                  input.FilterEstadoCaso,
		FilterFechaRegistroDesde:          input.FilterFechaRegistroDesde,
		FilterFechaRegistroHasta:          input.FilterFechaRegistroHasta,
		FilterFechaUltimoSeguimientoDesde: input.FilterFechaUltimoSeguimientoDesde,
		FilterFechaUltimoSeguimientoHasta: input.FilterFechaUltimoSeguimientoHasta,
	})
	if err != nil {
		return AgentReportResponse{}, err
	}

	return buildAgentReport(dimension, agg), nil
}

func normalizeAgentReportDimension(dimension string) (string, error) {
	dimension = strings.TrimSpace(dimension)
	if dimension == "" {
		return "estado_caso", nil
	}
	switch dimension {
	case "estado_caso", "riesgo", "seguimientos", "equipo":
		return dimension, nil
	default:
		return "", ErrInvalidAgentReportDimension
	}
}

func buildAgentReport(dimension string, agg repository.AgentReportAggregate) AgentReportResponse {
	agents := append([]repository.AgentReportAgent(nil), agg.Agents...)
	for i := range agents {
		agents[i].AgentName = strings.TrimSpace(agents[i].AgentName)
		if agents[i].AgentName == "" {
			agents[i].AgentName = agents[i].AgentID
		}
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

	columns := agentReportColumns(dimension, byAgent)
	columnTotals := map[string]int{}
	for _, col := range columns {
		columnTotals[col.Key] = 0
	}

	rows := make([]AgentReportRow, len(unique))
	grand := 0
	for i, agent := range unique {
		counts := map[string]int{}
		total := 0
		for _, col := range columns {
			n := byAgent[agent.AgentID][col.Key]
			counts[col.Key] = n
			total += n
			columnTotals[col.Key] += n
		}
		grand += total
		rows[i] = AgentReportRow{
			AgentID:   agent.AgentID,
			AgentName: agent.AgentName,
			Team:      agent.Team,
			Counts:    counts,
			Total:     total,
		}
	}

	return AgentReportResponse{
		Columns:              columns,
		Rows:                 rows,
		ColumnTotals:         columnTotals,
		GrandTotal:           grand,
		CasosSinAgenteActivo: agg.CasosSinAgenteActivo,
	}
}

func normalizeAgentReportBucket(dimension, bucket string) string {
	if dimension == "equipo" && strings.TrimSpace(bucket) == "" {
		return "sin_equipo"
	}
	return bucket
}

func agentReportColumns(dimension string, byAgent map[string]map[string]int) []AgentReportColumn {
	catalog := agentReportCatalog(dimension)
	known := map[string]bool{}
	for _, col := range catalog {
		known[col.Key] = true
	}

	extraSeen := map[string]bool{}
	var extras []string
	for _, counts := range byAgent {
		for key := range counts {
			if known[key] || extraSeen[key] {
				continue
			}
			extraSeen[key] = true
			extras = append(extras, key)
		}
	}
	sort.Strings(extras)

	if dimension == "equipo" {
		// Sin equipo queda al final, después de los equipos que no están en el catálogo.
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
