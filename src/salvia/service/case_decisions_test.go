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
		"c-alt":   {Status: "ra", AgentID: "a1"},
		"c-bo":    {Status: "bo", AgentID: "a1", DocNumber: "1098765432"},
		"c-in":    {Status: "in", AgentID: "a1", DocNumber: decisionPlaceholderDoc},
		"c-te":    {Status: "te", AgentID: "a1", DocNumber: ""},
		"c-dest":  {Status: "ra", AgentID: "a2"},
		"c-dup":   {Status: "ra", AgentID: "a1"},
		"c-bad":   {Status: "ra", AgentID: "a1"},
		"c-noag":  {Status: "ra", AgentID: "a1"},
		"c-off":   {Status: "ra", AgentID: "a1"},
		"c-miss":  {Status: "ra", AgentID: "a1"},
		"c-blank": {Status: "ra", AgentID: "a2"},
		"c-amb":   {Status: "ra", AgentID: "a1"},
		"c-free":  {Status: "ra", AgentID: ""},
		"c-gap":   {Status: "ra", AgentID: "a1"},
	}
	ana := DecisionAgent{ICode: "a1", FullName: "Ana Ruiz", Team: "Riesgo bajo", Active: true}
	luis := DecisionAgent{ICode: "a2", FullName: "Luis Paz", Team: "Riesgo alto", Active: true}
	agents := map[string][]DecisionAgent{
		"ana@salvia.co":     {ana},
		"ana.alt@salvia.co": {ana},
		"luis@salvia.co":    {luis},
		"off@salvia.co":     {{ICode: "a3", FullName: "Inactivo", Team: "Hombres", Active: false}},
		"dos@salvia.co":     {ana, luis},
	}
	rows := []DecisionSheetRow{
		{Row: 2, CaseID: "c-same", Status: "Activo", AgentEmail: "Ana@Salvia.co"},
		{Row: 3, CaseID: "c-empty", Status: "Con novedad", AgentEmail: "ana@salvia.co"},
		{Row: 4, CaseID: "c-both", Status: "Cerrado", AgentEmail: "luis@salvia.co"},
		{Row: 5, CaseID: "c-code", Status: "cd", AgentEmail: "luis@salvia.co"},
		{Row: 6, CaseID: "c-alt", Status: "Activo", AgentEmail: "ana.alt@salvia.co"},
		{Row: 7, CaseID: "c-bo", Status: "Activo", AgentEmail: "ana@salvia.co", Document: "otro"},
		{Row: 21, CaseID: "c-in", Status: "Activo", AgentEmail: "ana@salvia.co", Document: "1098765432"},
		{Row: 22, CaseID: "c-te", Status: "Activo", AgentEmail: "ana@salvia.co", Document: "445566"},
		{Row: 8, CaseID: "c-dest", Status: "Borrador", AgentEmail: "luis@salvia.co"},
		{Row: 9, CaseID: "c-dup", Status: "Inválido", AgentEmail: "ana@salvia.co"},
		{Row: 10, CaseID: "c-dup", Status: "Inválido", AgentEmail: "ana@salvia.co"},
		{Row: 11, CaseID: "missing", Status: "Activo", AgentEmail: "ana@salvia.co", Document: "998877"},
		{Row: 12, CaseID: "c-bad", Status: "No existe", AgentEmail: "ana@salvia.co"},
		{Row: 13, CaseID: "c-noag", Status: "Activo", AgentEmail: "Sin asignar"},
		{Row: 14, CaseID: "c-off", Status: "Activo", AgentEmail: "off@salvia.co"},
		{Row: 15, CaseID: "c-miss", Status: "Activo", AgentEmail: "nadie@salvia.co"},
		{Row: 16, CaseID: "", Status: "Activo", AgentEmail: "ana@salvia.co"},
		{Row: 17, CaseID: "c-blank", Status: "", AgentEmail: "luis@salvia.co"},
		{Row: 18, CaseID: "c-amb", Status: "Activo", AgentEmail: "dos@salvia.co"},
		{Row: 19, CaseID: "c-free", Status: "Activo", AgentEmail: "sin asignar"},
		{Row: 20, CaseID: "c-gap", Status: "Activo", AgentEmail: ""},
	}

	plan := ClassifyDecisionRows(rows, current, agents)

	if plan.Skipped != 3 {
		t.Fatalf("omitidas = %d, se esperaba 3", plan.Skipped)
	}
	if plan.StatusChanges != 3 || plan.AgentChanges != 2 || plan.AgentsCleared != 1 || plan.ClosingToCerrado != 2 {
		t.Fatalf("cambios estado=%d agente=%d sin agente=%d cerrado=%d", plan.StatusChanges, plan.AgentChanges, plan.AgentsCleared, plan.ClosingToCerrado)
	}
	if plan.Valid != 4 {
		t.Fatalf("válidas = %d, se esperaba 4", plan.Valid)
	}
	if plan.ErrorCount != 14 {
		t.Fatalf("errores = %d, se esperaba 14 (%v)", plan.ErrorCount, messagesOf(plan.Errors))
	}
	if !errorMentions(plan.Errors, "Para quitarlo escriba sin asignar.") {
		t.Fatalf("la celda vacía no indica cómo quitar el agente: %v", messagesOf(plan.Errors))
	}
	draft, ok := errorByRow(plan.Errors, 7)
	if !ok || draft.Document != "1098765432" || draft.Message != decisionRegistrationMessage {
		t.Fatalf("borrador = %+v", draft)
	}
	started, ok := errorByRow(plan.Errors, 21)
	if !ok || started.Document != "" || started.Message != decisionRegistrationMessage {
		t.Fatalf("iniciado = %+v", started)
	}
	finished, ok := errorByRow(plan.Errors, 22)
	if !ok || finished.Document != "" || finished.Message != decisionRegistrationMessage {
		t.Fatalf("terminado = %+v", finished)
	}
	missing, ok := errorByRow(plan.Errors, 11)
	if !ok || missing.Document != "998877" {
		t.Fatalf("caso ausente = %+v", missing)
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
	if byRow[5].StatusTo != "cd" || byRow[5].AgentTo != "" || byRow[5].ClearAgent {
		t.Fatalf("fila 5: %+v", byRow[5])
	}
	if !byRow[13].ClearAgent || byRow[13].AgentTo != "" || byRow[13].AgentFrom != "a1" {
		t.Fatalf("fila 13: %+v", byRow[13])
	}
}

func TestBuildAndParseDecisionExcel(t *testing.T) {
	file, err := BuildDecisionExcel([]repository.CaseDecisionExportRow{
		{
			ICode:                      "caso-1",
			VictimName:                 "María López",
			DocNumber:                  "123",
			CreationDateCO:             "2026-03-01",
			RiskStatus:                 "alto",
			CompletedFollowUps:         3,
			LastExecutedFollowUpDateCO: "2026-04-15",
			FactsDescription:           "Hechos de prueba",
			Status:                     "ra",
			AgentEmail:                 "ana@salvia.co",
			AgentName:                  "Ana Ruiz",
			ActiveBarrierSectors:       "salud, justicia, proteccion, otras_instituciones, barrera_transversal",
			ActiveMeasureTypes:         "alojamiento, transporte",
			AgentTeam:                  "Riesgo bajo",
		},
		{
			ICode:            "caso-2",
			RiskStatus:       "desconocido",
			Status:           "ra",
			AgentEmail:       "",
			FactsDescription: "",
			AgentTeam:        "Equipo especial",
		},
		{
			ICode:                "caso-3",
			Status:               "bo",
			AgentEmail:           "ana@salvia.co",
			AgentName:            "Ana Ruiz",
			ActiveBarrierSectors: "Abierta",
			ActiveMeasureTypes:   "otras",
			AgentTeam:            "Hombres",
		},
	}, []repository.CaseDecisionAgentRow{
		{Email: "ana@salvia.co", FullName: "Ana Ruiz", Team: "Riesgo bajo"},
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
	if len(rows) != 3 {
		t.Fatalf("filas = %d", len(rows))
	}
	got := rows[0]
	if got.Row != 2 || got.CaseID != "caso-1" || got.Status != "Activo" || got.AgentEmail != "ana@salvia.co" {
		t.Fatalf("fila leída: %+v", got)
	}
	labels := map[string]string{"bo": "Borrador", "in": "Iniciado", "te": "Activo", "": "Activo"}
	for code, want := range labels {
		if label := DecisionStatusLabel(code); label != want {
			t.Fatalf("etiqueta de %q = %q", code, label)
		}
	}

	opened, err := excelize.OpenReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	victim, _ := opened.GetCellValue(decisionSheetCases, "B2")
	registered, _ := opened.GetCellValue(decisionSheetCases, "D2")
	risk, _ := opened.GetCellValue(decisionSheetCases, "E2")
	completed, _ := opened.GetCellValue(decisionSheetCases, "F2")
	last, _ := opened.GetCellValue(decisionSheetCases, "G2")
	facts, _ := opened.GetCellValue(decisionSheetCases, "H2")
	barriers, _ := opened.GetCellValue(decisionSheetCases, "J2")
	measures, _ := opened.GetCellValue(decisionSheetCases, "K2")
	team, _ := opened.GetCellValue(decisionSheetCases, "L2")
	blankRisk, _ := opened.GetCellValue(decisionSheetCases, "E3")
	blankBarriers, _ := opened.GetCellValue(decisionSheetCases, "J3")
	blankMeasures, _ := opened.GetCellValue(decisionSheetCases, "K3")
	customTeam, _ := opened.GetCellValue(decisionSheetCases, "L3")
	openWithoutSector, _ := opened.GetCellValue(decisionSheetCases, "J4")
	otherMeasures, _ := opened.GetCellValue(decisionSheetCases, "K4")
	hombres, _ := opened.GetCellValue(decisionSheetCases, "L4")
	if victim != "María López" || registered != "01/03/2026" || risk != "Alto" || completed != "3" || last != "15/04/2026" || facts != "Hechos de prueba" {
		t.Fatalf("contexto = %q %q %q %q %q %q", victim, registered, risk, completed, last, facts)
	}
	if barriers != "Salud, Justicia, Protección, Otras instituciones, Barrera Transversal" || measures != "Alojamiento, Transporte" || team != "Equipo de seguimiento general" {
		t.Fatalf("columnas nuevas = %q %q %q", barriers, measures, team)
	}
	if blankRisk != "" || blankBarriers != "" || blankMeasures != "" {
		t.Fatalf("vacíos = riesgo %q barreras %q medidas %q", blankRisk, blankBarriers, blankMeasures)
	}
	if customTeam != "Equipo especial" || openWithoutSector != "Abierta" || otherMeasures != "Otras medidas de emergencia" || hombres != "Hombres" {
		t.Fatalf("equipo y barreras sin sector = %q %q %q %q", customTeam, openWithoutSector, otherMeasures, hombres)
	}
	if decisionAgentTeamLabel("riesgo alto") != "Equipo de seguimiento de riesgo" || decisionAgentTeamLabel("  ") != "" {
		t.Fatal("etiqueta de equipo de riesgo o vacío")
	}
	catalog, _ := opened.GetCellValue(decisionSheetAgents, "A2")
	if catalog != "ana@salvia.co" {
		t.Fatalf("catálogo = %q", catalog)
	}
	formStatus, _ := opened.GetCellValue(decisionSheetCases, "M4")
	if formStatus != "Borrador" || rows[2].CaseID != "caso-3" || rows[2].Status != "Borrador" {
		t.Fatalf("borrador exportado = celda %q fila %+v", formStatus, rows[2])
	}

	reimport := ClassifyDecisionRows([]DecisionSheetRow{rows[2]}, map[string]DecisionCurrent{
		"caso-3": {Status: "bo", AgentID: "a1"},
	}, map[string][]DecisionAgent{
		"ana@salvia.co": {{ICode: "a1", FullName: "Ana Ruiz", Active: true}},
	})
	if reimport.Valid != 0 || reimport.StatusChanges != 0 || reimport.ErrorCount != 1 {
		t.Fatalf("reimportar un borrador no debe escribir: %+v", reimport)
	}
	if !errorMentions(reimport.Errors, "fase de registro") {
		t.Fatalf("rechazo = %v", messagesOf(reimport.Errors))
	}
}

func TestParseDecisionWorkbookAcceptsAnyColumnOrder(t *testing.T) {
	file := excelize.NewFile()
	file.SetSheetName("Sheet1", decisionSheetCases)
	headers := []string{"Estado", "Hechos del caso", "Correo", "ID caso"}
	values := []string{"Activo", "relato", "ANA@salvia.co", "caso-9"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = file.SetCellStr(decisionSheetCases, cell, header)
		valueCell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = file.SetCellStr(decisionSheetCases, valueCell, values[i])
	}
	buf, err := file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ParseDecisionWorkbook(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].CaseID != "caso-9" || rows[0].Status != "Activo" || rows[0].AgentEmail != "ANA@salvia.co" {
		t.Fatalf("fila leída: %+v", rows)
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
	_ = file.SetCellStr(decisionSheetCases, "B1", "ID agente")
	buf, err = file.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseDecisionWorkbook(strings.NewReader(buf.String())); err == nil {
		t.Fatal("un libro sin las columnas de decisión debe fallar")
	}
}

func errorByRow(errs []DecisionRowError, row int) (DecisionRowError, bool) {
	for _, err := range errs {
		if err.Row == row {
			return err, true
		}
	}
	return DecisionRowError{}, false
}

func errorMentions(errs []DecisionRowError, fragment string) bool {
	for _, err := range errs {
		if strings.Contains(err.Message, fragment) {
			return true
		}
	}
	return false
}

func messagesOf(errs []DecisionRowError) []string {
	out := make([]string, len(errs))
	for i, err := range errs {
		out[i] = err.Message
	}
	return out
}
