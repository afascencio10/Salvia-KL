package service

import (
	"strings"
	"testing"

	"bitsflow/internal/repository"

	"github.com/xuri/excelize/v2"
)

func TestClassifyDecisionRows(t *testing.T) {
	current := map[string]DecisionCurrent{
		"c-same":  {Status: "ra", AgentID: "a1"},
		"c-empty": {Status: "", AgentID: "a1"},
		"c-both":  {Status: "is", AgentID: "a1"},
		"c-code":  {Status: "ra", AgentID: "a2"},
		"c-bo":    {Status: "bo", AgentID: "a1"},
		"c-dest":  {Status: "ra", AgentID: "a2"},
		"c-dup":   {Status: "ra", AgentID: "a1"},
		"c-bad":   {Status: "ra", AgentID: "a1"},
		"c-noag":  {Status: "ra", AgentID: "a1"},
		"c-off":   {Status: "ra", AgentID: "a1"},
		"c-miss":  {Status: "ra", AgentID: "a1"},
		"c-blank": {Status: "ra", AgentID: "a2"},
	}
	agents := map[string]DecisionAgent{
		"a1": {FullName: "Ana Ruiz", Team: "Riesgo bajo", Active: true},
		"a2": {FullName: "Luis Paz", Team: "Riesgo alto", Active: true},
		"a3": {FullName: "Inactivo", Team: "Hombres", Active: false},
	}
	rows := []DecisionSheetRow{
		{Row: 2, CaseID: "c-same", Status: "Activo", AgentID: "a1"},
		{Row: 3, CaseID: "c-empty", Status: "Con novedad", AgentID: "a1"},
		{Row: 4, CaseID: "c-both", Status: "Cerrado", AgentID: "a2"},
		{Row: 5, CaseID: "c-code", Status: "cd", AgentID: "a2"},
		{Row: 6, CaseID: "c-bo", Status: "Activo", AgentID: "a1"},
		{Row: 7, CaseID: "c-dest", Status: "Borrador", AgentID: "a2"},
		{Row: 8, CaseID: "c-dup", Status: "Inválido", AgentID: "a1"},
		{Row: 9, CaseID: "c-dup", Status: "Inválido", AgentID: "a1"},
		{Row: 10, CaseID: "missing", Status: "Activo", AgentID: "a1"},
		{Row: 11, CaseID: "c-bad", Status: "No existe", AgentID: "a1"},
		{Row: 12, CaseID: "c-noag", Status: "Activo", AgentID: ""},
		{Row: 13, CaseID: "c-off", Status: "Activo", AgentID: "a3"},
		{Row: 14, CaseID: "c-miss", Status: "Activo", AgentID: "nadie"},
		{Row: 15, CaseID: "", Status: "Activo", AgentID: "a1"},
		{Row: 16, CaseID: "c-blank", Status: "", AgentID: "a2"},
	}

	plan := ClassifyDecisionRows(rows, current, agents)

	if plan.Skipped != 1 {
		t.Fatalf("omitidas = %d, se esperaba 1", plan.Skipped)
	}
	if plan.StatusChanges != 3 || plan.AgentChanges != 1 || plan.ClosingToCerrado != 2 {
		t.Fatalf("cambios estado=%d agente=%d cerrado=%d", plan.StatusChanges, plan.AgentChanges, plan.ClosingToCerrado)
	}
	if plan.Valid != 3 {
		t.Fatalf("válidas = %d, se esperaba 3", plan.Valid)
	}
	if plan.ErrorCount != 11 {
		t.Fatalf("errores = %d, se esperaba 11 (%v)", plan.ErrorCount, messagesOf(plan.Errors))
	}

	byRow := map[int]DecisionChange{}
	for _, change := range plan.Changes {
		byRow[change.Row] = change
	}
	if byRow[3].StatusTo != "is" || byRow[3].AgentTo != "" {
		t.Fatalf("fila 3: %+v", byRow[3])
	}
	if byRow[4].StatusTo != "cd" || byRow[4].AgentTo != "a2" || byRow[4].AgentName != "Luis Paz" {
		t.Fatalf("fila 4: %+v", byRow[4])
	}
	if byRow[5].StatusTo != "cd" || byRow[5].AgentTo != "" {
		t.Fatalf("fila 5: %+v", byRow[5])
	}
}

func TestBuildAndParseDecisionExcel(t *testing.T) {
	file, err := BuildDecisionExcel([]repository.CaseDecisionExportRow{
		{
			ICode:                      "caso-1",
			VictimName:                 "María López",
			DocNumber:                  "123",
			CreationDateCO:             "2026-03-01",
			LastExecutedFollowUpDateCO: "2026-04-15",
			Status:                     "ra",
			AgentID:                    "ag-1",
			AgentName:                  "Ana Ruiz",
		},
	}, []repository.CaseDecisionAgentRow{
		{ICode: "ag-1", FullName: "Ana Ruiz", Team: "Riesgo bajo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	buf, err := file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseDecisionWorkbook(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("filas = %d", len(rows))
	}
	got := rows[0]
	if got.Row != 2 || got.CaseID != "caso-1" || got.Status != "Activo" || got.AgentID != "ag-1" {
		t.Fatalf("fila leída: %+v", got)
	}

	opened, err := excelize.OpenReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	victim, _ := opened.GetCellValue(decisionSheetCases, "B2")
	registered, _ := opened.GetCellValue(decisionSheetCases, "D2")
	last, _ := opened.GetCellValue(decisionSheetCases, "E2")
	if victim != "María López" || registered != "01/03/2026" || last != "15/04/2026" {
		t.Fatalf("contexto = %q %q %q", victim, registered, last)
	}
	catalog, _ := opened.GetCellValue(decisionSheetAgents, "A2")
	if catalog != "ag-1" {
		t.Fatalf("catálogo = %q", catalog)
	}
}

func TestParseDecisionWorkbookRejectsShape(t *testing.T) {
	file := excelize.NewFile()
	file.SetSheetName("Sheet1", "Otra")
	buf, err := file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseDecisionWorkbook(strings.NewReader(buf.String())); err == nil {
		t.Fatal("un libro sin la hoja Casos debe fallar")
	}

	file = excelize.NewFile()
	file.SetSheetName("Sheet1", decisionSheetCases)
	_ = file.SetCellStr(decisionSheetCases, "A1", "Víctima")
	buf, err = file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseDecisionWorkbook(strings.NewReader(buf.String())); err == nil {
		t.Fatal("un libro sin las columnas de decisión debe fallar")
	}
}

func messagesOf(errs []DecisionRowError) []string {
	out := make([]string, len(errs))
	for i, err := range errs {
		out[i] = err.Message
	}
	return out
}
