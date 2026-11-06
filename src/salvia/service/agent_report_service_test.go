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
			CasosSinAgenteActivo: 9,
		},
	}

	resp, err := NewAgentReportService(repo).Report(context.Background(), AgentReportInput{Dimension: "estado_caso"})
	if err != nil {
		t.Fatal(err)
	}

	if len(resp.Rows) != 3 {
		t.Fatalf("filas = %d, quiere 3 agentes activos sin duplicar", len(resp.Rows))
	}
	if resp.Rows[0].AgentID != "a" || resp.Rows[1].AgentID != "b" || resp.Rows[2].AgentName != "c" {
		t.Fatalf("orden de filas: %+v", resp.Rows)
	}
	if resp.Rows[0].Total != 3 || resp.Rows[0].Counts["ra"] != 2 || resp.Rows[0].Counts["cd"] != 1 || resp.Rows[0].Counts["iv"] != 0 {
		t.Fatalf("conteos de ana: %+v", resp.Rows[0])
	}
	if resp.Rows[1].Counts["zz"] != 4 || resp.Columns[len(resp.Columns)-1].Key != "zz" {
		t.Fatalf("el código fuera de catálogo debe sumar una columna: %+v", resp.Columns)
	}
	if resp.GrandTotal != 7 || resp.ColumnTotals["ra"] != 2 || resp.ColumnTotals["zz"] != 4 {
		t.Fatalf("totales grand=%d columnas=%v", resp.GrandTotal, resp.ColumnTotals)
	}
	if resp.CasosSinAgenteActivo != 9 {
		t.Fatalf("casos sin agente = %d", resp.CasosSinAgenteActivo)
	}
	for _, row := range resp.Rows {
		sum := 0
		for _, n := range row.Counts {
			sum += n
		}
		if sum != row.Total {
			t.Fatalf("el total de %s no es la suma de sus celdas", row.AgentID)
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
	if resp.Rows[0].Counts["sin_equipo"] != 1 || resp.Rows[0].Counts["Otro equipo"] != 2 || resp.Rows[0].Total != 3 {
		t.Fatalf("conteos de equipo: %+v", resp.Rows[0])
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
	if resp.Rows[0].Total != 2 || resp.GrandTotal != 2 {
		t.Fatalf("total = %d grand = %d", resp.Rows[0].Total, resp.GrandTotal)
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
