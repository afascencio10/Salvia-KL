package service

import (
	"bitsflow/internal/repository"
	"context"
	"errors"
	"testing"
)

type fakeAgentReportRepo struct {
	agg     repository.AgentReportAggregate
	err     error
	got     repository.AgentReportFilters
	called  bool
	listErr error
}

func (f *fakeAgentReportRepo) List(ctx context.Context, filters repository.CasesListFilters) (repository.CasesListResult, error) {
	return repository.CasesListResult{}, f.listErr
}

func (f *fakeAgentReportRepo) AggregateByAgent(ctx context.Context, filters repository.AgentReportFilters) (repository.AgentReportAggregate, error) {
	f.called = true
	f.got = filters
	return f.agg, f.err
}

func TestAgentReportMatriz(t *testing.T) {
	repo := &fakeAgentReportRepo{
		agg: repository.AgentReportAggregate{
			Agents: []repository.AgentReportAgent{
				{AgentID: "b", AgentName: "Beatriz López", Team: "Riesgo alto"},
				{AgentID: "a", AgentName: "ana pérez", Team: "Riesgo bajo"},
				{AgentID: "a", AgentName: "ana pérez", Team: "Riesgo bajo"},
				{AgentID: "c", AgentName: "", Team: ""},
			},
			Counts: []repository.AgentReportCount{
				{AgentID: "a", Bucket: "ra", Count: 2},
				{AgentID: "a", Bucket: "cd", Count: 1},
				{AgentID: "b", Bucket: "zz", Count: 4},
				{AgentID: "inactivo", Bucket: "ra", Count: 9},
			},
			Unassigned: []repository.AgentReportBucketCount{
				{Bucket: "ra", Count: 9},
			},
		},
	}

	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "estado_caso"})
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Groups) != 3 {
		t.Fatalf("grupos = %d, quiere seguimiento general, de riesgo y sin equipo", len(resp.Groups))
	}
	if resp.Groups[0].Label != "Equipo de seguimiento general" || resp.Groups[0].Rows[0].AgentID != "a" {
		t.Fatalf("primer grupo: %+v", resp.Groups[0])
	}
	if resp.Groups[1].Label != "Equipo de seguimiento de riesgo" || resp.Groups[1].Rows[0].AgentID != "b" {
		t.Fatalf("segundo grupo: %+v", resp.Groups[1])
	}
	if resp.Groups[2].Label != "Sin equipo" || resp.Groups[2].Rows[0].AgentName != "c" {
		t.Fatalf("sin equipo: %+v", resp.Groups[2])
	}
	ana := resp.Groups[0].Rows[0]
	if ana.Total != 3 || ana.Counts["ra"] != 2 || ana.Counts["cd"] != 1 || ana.Counts["iv"] != 0 {
		t.Fatalf("conteos de ana: %+v", ana)
	}
	if resp.Groups[0].Total != 3 || resp.Groups[0].Counts["ra"] != 2 {
		t.Fatalf("suma del grupo: %+v", resp.Groups[0])
	}
	if resp.Groups[1].Rows[0].Counts["zz"] != 4 || resp.Columns[len(resp.Columns)-1].Key != "zz" {
		t.Fatalf("el código fuera de catálogo debe sumar una columna: %+v", resp.Columns)
	}
	if resp.Unassigned == nil || resp.Unassigned.Total != 9 || resp.Unassigned.Counts["ra"] != 9 {
		t.Fatalf("sin asignar: %+v", resp.Unassigned)
	}
	if resp.GrandTotal != 16 || resp.ColumnTotals["ra"] != 11 || resp.ColumnTotals["zz"] != 4 {
		t.Fatalf("totales grand=%d columnas=%v", resp.GrandTotal, resp.ColumnTotals)
	}
	for _, group := range resp.Groups {
		for _, row := range group.Rows {
			if row.AgentID == "inactivo" {
				t.Fatal("un agente que no está en la lista activa no ocupa fila")
			}
		}
	}
}

func TestAgentReportEquipoColumnas(t *testing.T) {
	repo := &fakeAgentReportRepo{
		agg: repository.AgentReportAggregate{
			Agents: []repository.AgentReportAgent{{AgentID: "a", AgentName: "Ana", Team: "Hombres"}},
			Counts: []repository.AgentReportCount{
				{AgentID: "a", Bucket: "", Count: 1},
				{AgentID: "a", Bucket: "Otro equipo", Count: 2},
			},
		},
	}

	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "equipo"})
	if err != nil {
		t.Fatal(err)
	}
	row := resp.Groups[0].Rows[0]
	if row.Counts["sin_equipo"] != 1 || row.Counts["Otro equipo"] != 2 || row.Total != 3 {
		t.Fatalf("conteos de equipo: %+v", row)
	}
	last := resp.Columns[len(resp.Columns)-1]
	if last.Key != "sin_equipo" || last.Label != "Sin equipo" {
		t.Fatalf("Sin equipo debe ir al final: %+v", resp.Columns)
	}
	if resp.Columns[3].Key != "Otro equipo" {
		t.Fatalf("el equipo extra va antes de Sin equipo: %+v", resp.Columns)
	}
}

func TestAgentReportSeguimientosCatalogo(t *testing.T) {
	repo := &fakeAgentReportRepo{
		agg: repository.AgentReportAggregate{
			Agents: []repository.AgentReportAgent{{AgentID: "a", AgentName: "Ana"}},
			Counts: []repository.AgentReportCount{{AgentID: "a", Bucket: "11+", Count: 2}},
		},
	}
	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "seguimientos"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Columns) != 12 || resp.Columns[0].Key != "0" || resp.Columns[11].Label != "11 o más" {
		t.Fatalf("columnas de seguimientos: %+v", resp.Columns)
	}
	if resp.Groups[0].Rows[0].Total != 2 || resp.GrandTotal != 2 {
		t.Fatalf("total = %d grand = %d", resp.Groups[0].Rows[0].Total, resp.GrandTotal)
	}
}

func TestAgentReportOrdenDeGrupos(t *testing.T) {
	repo := &fakeAgentReportRepo{
		agg: repository.AgentReportAggregate{
			Agents: []repository.AgentReportAgent{
				{AgentID: "z", AgentName: "Zoe", Team: ""},
				{AgentID: "h", AgentName: "Hugo", Team: "Hombres"},
				{AgentID: "o", AgentName: "Olga", Team: "Otro"},
				{AgentID: "a", AgentName: "Ana", Team: "Riesgo alto"},
				{AgentID: "b", AgentName: "Beto", Team: "Riesgo bajo"},
			},
		},
	}
	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "estado_caso"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Equipo de seguimiento general",
		"Equipo de seguimiento de riesgo",
		"Hombres",
		"Otro",
		"Sin equipo",
	}
	if len(resp.Groups) != len(want) {
		t.Fatalf("grupos = %d", len(resp.Groups))
	}
	for i, label := range want {
		if resp.Groups[i].Label != label {
			t.Fatalf("grupo %d = %s, quiere %s", i, resp.Groups[i].Label, label)
		}
	}
}

func TestAgentReportFiltroSinAsignar(t *testing.T) {
	agg := repository.AgentReportAggregate{
		Agents: []repository.AgentReportAgent{{AgentID: "a", AgentName: "Ana", Team: "Riesgo bajo"}},
		Counts: []repository.AgentReportCount{{AgentID: "a", Bucket: "ra", Count: 2}},
		Unassigned: []repository.AgentReportBucketCount{
			{Bucket: "ra", Count: 3},
			{Bucket: "qq", Count: 1},
		},
	}
	svc := NewAgentReportService(&fakeAgentReportRepo{agg: agg})

	todos, err := svc.Report(context.Background(), AgentReportInput{Dimension: "estado_caso"})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos.Groups) != 1 || todos.Unassigned == nil || todos.GrandTotal != 6 || todos.Columns[len(todos.Columns)-1].Key != "qq" {
		t.Fatalf("todos: grupos=%d sin=%v grand=%d cols=%+v", len(todos.Groups), todos.Unassigned, todos.GrandTotal, todos.Columns)
	}

	soloSin, err := svc.Report(context.Background(), AgentReportInput{Dimension: "estado_caso", FilterSinAsignar: "si"})
	if err != nil {
		t.Fatal(err)
	}
	if len(soloSin.Groups) != 0 || soloSin.Unassigned == nil || soloSin.Unassigned.Total != 4 || soloSin.GrandTotal != 4 {
		t.Fatalf("solo sin asignar: %+v", soloSin)
	}

	soloAsignados, err := svc.Report(context.Background(), AgentReportInput{Dimension: "estado_caso", FilterSinAsignar: "no"})
	if err != nil {
		t.Fatal(err)
	}
	if len(soloAsignados.Groups) != 1 || soloAsignados.Unassigned != nil || soloAsignados.GrandTotal != 2 {
		t.Fatalf("solo asignados: grupos=%d sin=%v grand=%d", len(soloAsignados.Groups), soloAsignados.Unassigned, soloAsignados.GrandTotal)
	}
	for _, col := range soloAsignados.Columns {
		if col.Key == "qq" {
			t.Fatal("un cubo que solo está en sin asignar no se pinta cuando esa fila está oculta")
		}
	}
}

func TestAgentReportIntentos3x3Columnas(t *testing.T) {
	repo := &fakeAgentReportRepo{
		agg: repository.AgentReportAggregate{
			Agents: []repository.AgentReportAgent{{AgentID: "a", AgentName: "Ana", Team: "Hombres"}},
			Counts: []repository.AgentReportCount{
				{AgentID: "a", Bucket: "2", Count: 1},
				{AgentID: "a", Bucket: "12", Count: 4},
				{AgentID: "a", Bucket: "sin", Count: 3},
			},
		},
	}
	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "intentos_3x3"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Columns) != 12 || resp.Columns[0].Key != "0" || resp.Columns[9].Key != "9" {
		t.Fatalf("catálogo 0 a 9: %+v", resp.Columns)
	}
	if resp.Columns[10].Key != "12" || resp.Columns[11].Key != "sin" || resp.Columns[11].Label != "Sin seguimiento abierto" {
		t.Fatalf("un attempts mayor a 9 va antes de Sin seguimiento abierto: %+v", resp.Columns)
	}
	row := resp.Groups[0].Rows[0]
	if row.Counts["2"] != 1 || row.Counts["12"] != 4 || row.Counts["sin"] != 3 || row.Total != 8 {
		t.Fatalf("conteos: %+v", row)
	}
}

func TestAgentReportRangoSeguimientosSoloEnEsaVariable(t *testing.T) {
	repo := &fakeAgentReportRepo{}
	svc := NewAgentReportService(repo)
	_, err := svc.Report(context.Background(), AgentReportInput{
		Dimension:                            "estado_caso",
		FilterFechaSeguimientoEjecutadoDesde: "2026-01-01",
		FilterFechaSeguimientoEjecutadoHasta: "2026-01-31",
		FilterIntentos3x3:                    "lt3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.got.FilterFechaSeguimientoEjecutadoDesde != "" || repo.got.FilterFechaSeguimientoEjecutadoHasta != "" {
		t.Fatalf("el rango no se reenvía si la variable no es seguimientos: %+v", repo.got)
	}
	if repo.got.FilterIntentos3x3 != "lt3" {
		t.Fatalf("el filtro 3x3 sí se reenvía: %+v", repo.got)
	}

	_, err = svc.Report(context.Background(), AgentReportInput{
		Dimension:                            "seguimientos",
		FilterFechaSeguimientoEjecutadoDesde: "2026-01-01",
		FilterFechaSeguimientoEjecutadoHasta: "2026-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.got.Dimension != "seguimientos" || repo.got.FilterFechaSeguimientoEjecutadoDesde != "2026-01-01" || repo.got.FilterFechaSeguimientoEjecutadoHasta != "2026-01-31" {
		t.Fatalf("el rango se reenvía con seguimientos: %+v", repo.got)
	}
}

func TestAgentReportDimensionVaciaYFiltros(t *testing.T) {
	repo := &fakeAgentReportRepo{}
	_, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{
		FilterEstadoCaso:         "ra",
		FilterFechaRegistroDesde: "2026-01-01",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !repo.called || repo.got.Dimension != "estado_caso" || repo.got.FilterEstadoCaso != "ra" || repo.got.FilterFechaRegistroDesde != "2026-01-01" {
		t.Fatalf("filtros reenviados: %+v", repo.got)
	}
}

func TestAgentReportDimensionInvalida(t *testing.T) {
	repo := &fakeAgentReportRepo{}
	_, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "departamento"})
	if !errors.Is(err, ErrInvalidAgentReportDimension) {
		t.Fatalf("err = %v", err)
	}
	if repo.called {
		t.Fatal("una variable inválida no consulta la base")
	}
}
