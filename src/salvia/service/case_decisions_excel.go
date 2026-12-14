package service

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"bitsflow/internal/models"
	"bitsflow/internal/repository"

	"github.com/xuri/excelize/v2"
)

const (
	DecisionMaxRows = 5000

	decisionSheetCases  = "Casos"
	decisionSheetAgents = "Agentes"

	decisionColCaseID           = "ID caso"
	decisionColVictim           = "Víctima"
	decisionColDoc              = "Documento"
	decisionColRegistered       = "Fecha de registro"
	decisionColRisk             = "Nivel de riesgo"
	decisionColCompleted        = "Seguimientos realizados"
	decisionColLastFollow       = "Último seguimiento ejecutado"
	decisionColFacts            = "Hechos del caso"
	decisionColAgentName        = "Nombre agente"
	decisionColBarriers         = "Barreras activas"
	decisionColMeasures         = "Medidas de emergencia"
	decisionColAgentTeam        = "Equipo del agente"
	decisionColStatus           = "Estado"
	decisionColAgentEmail       = "Correo agente"
	decisionColEmailAlias       = "Correo"
	decisionUnassignedMark      = "sin asignar"
	decisionPlaceholderDoc      = "0000000000"
	decisionRegistrationMessage = "Este caso aún se encuentra en fase de registro, por lo cual no se puede actualizar desde este archivo."

	decisionSheetPassword = "salvia-decisiones"
	decisionErrorCap      = 100
)

// DecisionSheetRow es una fila de datos de la hoja Casos, ya leída.
type DecisionSheetRow struct {
	Row        int
	CaseID     string
	Document   string
	Status     string
	AgentEmail string
}

// DecisionCurrent es lo que hoy tiene el caso en la base.
type DecisionCurrent struct {
	Status    string
	AgentID   string
	DocNumber string
}

// DecisionAgent es un usuario dueño del correo escrito en el Excel.
type DecisionAgent struct {
	ICode    string
	FullName string
	Team     string
	Active   bool
}

// DecisionChange es una fila válida que sí modifica agente, estado o ambos.
type DecisionChange struct {
	Row        int
	CaseID     string
	Document   string
	StatusFrom string
	StatusTo   string
	AgentFrom  string
	AgentTo    string
	AgentName  string
	AgentTeam  string
	ClearAgent bool
}

// DecisionRowError es un rechazo de una fila. Row es el número de fila de Excel.
type DecisionRowError struct {
	Row      int    `json:"row"`
	CaseID   string `json:"idCaso,omitempty"`
	Document string `json:"documento,omitempty"`
	Message  string `json:"message"`
}

// DecisionPlan es el resultado de contrastar el Excel con la base, sin escribir.
type DecisionPlan struct {
	AgentChanges     int
	AgentsCleared    int
	StatusChanges    int
	ClosingToCerrado int
	Skipped          int
	Valid            int
	ErrorCount       int
	Errors           []DecisionRowError
	Changes          []DecisionChange
}

// DecisionPreview es la respuesta de POST /cases/decisions/preview.
type DecisionPreview struct {
	AgentChanges     int                `json:"agentChanges"`
	AgentsCleared    int                `json:"agentsCleared"`
	StatusChanges    int                `json:"statusChanges"`
	ClosingToCerrado int                `json:"closingToCerrado"`
	Skipped          int                `json:"skipped"`
	Valid            int                `json:"valid"`
	ErrorCount       int                `json:"errorCount"`
	Errors           []DecisionRowError `json:"errors"`
}

// DecisionApplyResult es la respuesta de POST /cases/decisions/apply.
type DecisionApplyResult struct {
	Updated    int                `json:"updated"`
	Skipped    int                `json:"skipped"`
	ErrorCount int                `json:"errorCount"`
	Errors     []DecisionRowError `json:"errors"`
}

// DecisionsFileError es un problema del archivo completo, no de una fila.
type DecisionsFileError struct {
	Message string
}

func (e *DecisionsFileError) Error() string { return e.Message }

var decisionCaseHeaders = []string{
	decisionColCaseID,
	decisionColVictim,
	decisionColDoc,
	decisionColRegistered,
	decisionColRisk,
	decisionColCompleted,
	decisionColLastFollow,
	decisionColFacts,
	decisionColAgentName,
	decisionColBarriers,
	decisionColMeasures,
	decisionColAgentTeam,
	decisionColStatus,
	decisionColAgentEmail,
}

var decisionEditableLabels = []string{
	"Activo",
	"Con novedad",
	"Cerrado",
	"Vencido",
	"Por aprobar",
	"Recontacto",
	"Completado",
	"Inválido",
}

var decisionStatusByKey = map[string]string{
	"ra":          "ra",
	"activo":      "ra",
	"is":          "is",
	"con novedad": "is",
	"cd":          "cd",
	"cerrado":     "cd",
	"ex":          "ex",
	"vencido":     "ex",
	"r":           "r",
	"por aprobar": "r",
	"fc":          "fc",
	"recontacto":  "fc",
	"c":           "c",
	"completado":  "c",
	"iv":          "iv",
	"invalido":    "iv",
	"bo":          "bo",
	"borrador":    "bo",
	"in":          "in",
	"iniciado":    "in",
	"te":          "te",
	"terminado":   "te",
}

func DecisionStatusLabel(code string) string {
	switch normalizeStoredStatus(code) {
	case "ra":
		return "Activo"
	case "is":
		return "Con novedad"
	case "cd":
		return "Cerrado"
	case "ex":
		return "Vencido"
	case "r":
		return "Por aprobar"
	case "fc":
		return "Recontacto"
	case "c":
		return "Completado"
	case "iv":
		return "Inválido"
	case "bo", "in", "te":
		return "Activo"
	default:
		code = strings.TrimSpace(code)
		if code == "" {
			return "Activo"
		}
		return code
	}
}

func normalizeStoredStatus(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return "ra"
	}
	return code
}

func isWorkflowStatus(code string) bool {
	switch code {
	case "bo", "in", "te":
		return true
	default:
		return false
	}
}

func parseDecisionStatus(raw string) (string, bool) {
	code, ok := decisionStatusByKey[foldDecisionKey(raw)]
	return code, ok
}

func foldDecisionKey(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 'á', 'à', 'ä':
			b.WriteRune('a')
		case 'é', 'è', 'ë':
			b.WriteRune('e')
		case 'í', 'ì', 'ï':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü':
			b.WriteRune('u')
		case 'ñ':
			b.WriteRune('n')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func decisionRiskLabel(slug string) string {
	switch strings.TrimSpace(strings.ToLower(slug)) {
	case "bajo":
		return "Bajo"
	case "moderado":
		return "Moderado"
	case "alto":
		return "Alto"
	case "extremo":
		return "Extremo"
	default:
		return ""
	}
}

func decisionBarrierSectorsLabel(raw string) string {
	return decisionJoinedLabels(raw, decisionBarrierSectorLabel)
}

func decisionBarrierSectorLabel(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "salud":
		return "Salud"
	case "justicia":
		return "Justicia"
	case "proteccion":
		return "Protección"
	case "otras_instituciones":
		return "Otras instituciones"
	case "barrera_transversal":
		return "Barrera Transversal"
	default:
		return strings.TrimSpace(code)
	}
}

func decisionMeasureTypesLabel(raw string) string {
	return decisionJoinedLabels(raw, models.EmergencyMeasureTypeLabel)
}

func decisionJoinedLabels(raw string, label func(string) string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, ", ")
	labels := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		labels = append(labels, label(part))
	}
	return strings.Join(labels, ", ")
}

func decisionAgentTeamLabel(team string) string {
	team = strings.TrimSpace(team)
	switch strings.ToLower(team) {
	case "":
		return ""
	case "riesgo bajo":
		return "Equipo de seguimiento general"
	case "riesgo alto":
		return "Equipo de seguimiento de riesgo"
	default:
		return team
	}
}

func normalizeDecisionEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func isDecisionUnassigned(value string) bool {
	return foldDecisionKey(value) == decisionUnassignedMark
}

func formatDecisionDate(iso string) string {
	iso = strings.TrimSpace(iso)
	if len(iso) < 10 {
		return ""
	}
	iso = iso[:10]
	if iso[4] != '-' || iso[7] != '-' {
		return ""
	}
	return iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
}

// BuildDecisionExcel arma la hoja Casos (ida y vuelta) y la hoja Agentes (solo consulta).
func BuildDecisionExcel(cases []repository.CaseDecisionExportRow, agents []repository.CaseDecisionAgentRow) (*excelize.File, error) {
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", decisionSheetCases)
	if _, err := f.NewSheet(decisionSheetAgents); err != nil {
		f.Close()
		return nil, err
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#1E293B"}, Pattern: 1},
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	lockedStyle, err := f.NewStyle(&excelize.Style{
		Protection: &excelize.Protection{Locked: true},
		NumFmt:     49,
	})
	if err != nil {
		f.Close()
		return nil, err
	}
	editableStyle, err := f.NewStyle(&excelize.Style{
		Protection: &excelize.Protection{Locked: false},
		NumFmt:     49,
		Fill:       excelize.Fill{Type: "pattern", Color: []string{"#ECFDF5"}, Pattern: 1},
	})
	if err != nil {
		f.Close()
		return nil, err
	}

	for i, header := range decisionCaseHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellStr(decisionSheetCases, cell, header); err != nil {
			f.Close()
			return nil, err
		}
	}
	headerEnd, _ := excelize.CoordinatesToCellName(len(decisionCaseHeaders), 1)
	if err := f.SetCellStyle(decisionSheetCases, "A1", headerEnd, headerStyle); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.SetRowHeight(decisionSheetCases, 1, 22); err != nil {
		f.Close()
		return nil, err
	}

	for i, row := range cases {
		excelRow := i + 2
		values := []string{
			row.ICode,
			strings.TrimSpace(row.VictimName),
			row.DocNumber,
			formatDecisionDate(row.CreationDateCO),
			decisionRiskLabel(row.RiskStatus),
			strconv.Itoa(row.CompletedFollowUps),
			formatDecisionDate(row.LastExecutedFollowUpDateCO),
			strings.TrimSpace(row.FactsDescription),
			strings.TrimSpace(row.AgentName),
			decisionBarrierSectorsLabel(row.ActiveBarrierSectors),
			decisionMeasureTypesLabel(row.ActiveMeasureTypes),
			decisionAgentTeamLabel(row.AgentTeam),
			DecisionStatusLabel(row.Status),
			strings.TrimSpace(row.AgentEmail),
		}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, excelRow)
			if err := f.SetCellStr(decisionSheetCases, cell, value); err != nil {
				f.Close()
				return nil, err
			}
		}
	}

	if len(cases) > 0 {
		last := len(cases) + 1
		lockedCols := len(decisionCaseHeaders) - 2
		statusCol := len(decisionCaseHeaders) - 1
		start, _ := excelize.CoordinatesToCellName(1, 2)
		lockedEnd, _ := excelize.CoordinatesToCellName(lockedCols, last)
		editStart, _ := excelize.CoordinatesToCellName(statusCol, 2)
		editEnd, _ := excelize.CoordinatesToCellName(len(decisionCaseHeaders), last)
		if err := f.SetCellStyle(decisionSheetCases, start, lockedEnd, lockedStyle); err != nil {
			f.Close()
			return nil, err
		}
		if err := f.SetCellStyle(decisionSheetCases, editStart, editEnd, editableStyle); err != nil {
			f.Close()
			return nil, err
		}
		statusLetter, _ := excelize.ColumnNumberToName(statusCol)
		dv := excelize.NewDataValidation(true)
		dv.Sqref = fmt.Sprintf("%s2:%s%d", statusLetter, statusLetter, last)
		if err := dv.SetDropList(decisionEditableLabels); err != nil {
			f.Close()
			return nil, err
		}
		dv.SetError(excelize.DataValidationErrorStyleStop, "Estado", "Elija un estado de la lista.")
		if err := f.AddDataValidation(decisionSheetCases, dv); err != nil {
			f.Close()
			return nil, err
		}
	}

	widths := []float64{38, 32, 18, 20, 16, 24, 30, 48, 32, 36, 40, 36, 18, 36}
	for i, width := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		if err := f.SetColWidth(decisionSheetCases, col, col, width); err != nil {
			f.Close()
			return nil, err
		}
	}

	agentHeaders := []string{"Correo", "Nombre", "Equipo"}
	for i, header := range agentHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellStr(decisionSheetAgents, cell, header); err != nil {
			f.Close()
			return nil, err
		}
	}
	if err := f.SetCellStyle(decisionSheetAgents, "A1", "C1", headerStyle); err != nil {
		f.Close()
		return nil, err
	}
	for i, agent := range agents {
		excelRow := i + 2
		values := []string{strings.TrimSpace(agent.Email), strings.TrimSpace(agent.FullName), agent.Team}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, excelRow)
			if err := f.SetCellStr(decisionSheetAgents, cell, value); err != nil {
				f.Close()
				return nil, err
			}
		}
	}
	if len(agents) > 0 {
		end, _ := excelize.CoordinatesToCellName(3, len(agents)+1)
		if err := f.SetCellStyle(decisionSheetAgents, "A2", end, lockedStyle); err != nil {
			f.Close()
			return nil, err
		}
	}
	_ = f.SetColWidth(decisionSheetAgents, "A", "A", 38)
	_ = f.SetColWidth(decisionSheetAgents, "B", "B", 36)
	_ = f.SetColWidth(decisionSheetAgents, "C", "C", 28)

	protection := &excelize.SheetProtectionOptions{
		Password:            decisionSheetPassword,
		SelectLockedCells:   true,
		SelectUnlockedCells: true,
	}
	if err := f.ProtectSheet(decisionSheetCases, protection); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.ProtectSheet(decisionSheetAgents, protection); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// ParseDecisionWorkbook lee la hoja Casos. Ignora el resto de columnas.
func ParseDecisionWorkbook(r io.Reader) ([]DecisionSheetRow, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, &DecisionsFileError{Message: "Archivo Excel inválido."}
	}
	defer f.Close()

	rows, err := f.GetRows(decisionSheetCases)
	if err != nil || len(rows) == 0 {
		return nil, &DecisionsFileError{Message: "No se encontró la hoja Casos."}
	}

	colCase, colStatus, colAgent, colDoc, ok := decisionHeaderIndexes(rows[0])
	if !ok {
		return nil, &DecisionsFileError{Message: "Faltan las columnas ID caso, Estado o Correo agente."}
	}

	parsed := make([]DecisionSheetRow, 0, len(rows)-1)
	for i, row := range rows[1:] {
		if decisionRowBlank(row) {
			continue
		}
		parsed = append(parsed, DecisionSheetRow{
			Row:        i + 2,
			CaseID:     decisionCell(row, colCase),
			Document:   decisionCell(row, colDoc),
			Status:     decisionCell(row, colStatus),
			AgentEmail: decisionCell(row, colAgent),
		})
		if len(parsed) > DecisionMaxRows {
			return nil, &DecisionsFileError{Message: "El archivo supera las 5000 filas. Divida la importación."}
		}
	}
	return parsed, nil
}

func decisionHeaderIndexes(header []string) (caseCol, statusCol, agentCol, docCol int, ok bool) {
	caseCol, statusCol, agentCol, docCol = -1, -1, -1, -1
	emailAlias := -1
	for i, cell := range header {
		switch foldDecisionKey(cell) {
		case foldDecisionKey(decisionColCaseID):
			caseCol = i
		case foldDecisionKey(decisionColStatus):
			statusCol = i
		case foldDecisionKey(decisionColAgentEmail):
			agentCol = i
		case foldDecisionKey(decisionColEmailAlias):
			emailAlias = i
		case foldDecisionKey(decisionColDoc):
			docCol = i
		}
	}
	if agentCol < 0 {
		agentCol = emailAlias
	}
	if caseCol < 0 || statusCol < 0 || agentCol < 0 {
		return 0, 0, 0, 0, false
	}
	return caseCol, statusCol, agentCol, docCol, true
}

func decisionCell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func decisionRowBlank(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// ClassifyDecisionRows contrasta el Excel con el estado actual. No escribe.
func ClassifyDecisionRows(rows []DecisionSheetRow, current map[string]DecisionCurrent, agents map[string][]DecisionAgent) DecisionPlan {
	idCount := make(map[string]int, len(rows))
	for _, row := range rows {
		if id := strings.TrimSpace(row.CaseID); id != "" {
			idCount[id]++
		}
	}

	plan := DecisionPlan{Errors: []DecisionRowError{}}
	for _, row := range rows {
		change, skipped, message := classifyDecisionRow(row, idCount, current, agents)
		switch {
		case message != "":
			caseID := strings.TrimSpace(row.CaseID)
			cur, found := current[caseID]
			plan.Errors = append(plan.Errors, DecisionRowError{
				Row:      row.Row,
				CaseID:   caseID,
				Document: decisionErrorDocument(found, cur.DocNumber, row.Document),
				Message:  message,
			})
		case skipped:
			plan.Skipped++
		case change != nil:
			if change.StatusTo != "" {
				plan.StatusChanges++
				if change.StatusTo == "cd" {
					plan.ClosingToCerrado++
				}
			}
			if change.AgentTo != "" || change.ClearAgent {
				plan.AgentChanges++
			}
			if change.ClearAgent {
				plan.AgentsCleared++
			}
			plan.Changes = append(plan.Changes, *change)
		}
	}
	plan.Valid = len(plan.Changes)
	plan.ErrorCount = len(plan.Errors)
	return plan
}

func classifyDecisionRow(row DecisionSheetRow, idCount map[string]int, current map[string]DecisionCurrent, agents map[string][]DecisionAgent) (*DecisionChange, bool, string) {
	caseID := strings.TrimSpace(row.CaseID)
	statusRaw := strings.TrimSpace(row.Status)
	email := normalizeDecisionEmail(row.AgentEmail)

	if caseID == "" {
		return nil, false, "Falta el ID caso."
	}
	if idCount[caseID] > 1 {
		return nil, false, "El ID caso está repetido en el archivo."
	}
	cur, found := current[caseID]
	if !found {
		return nil, false, "No se encontró el caso."
	}
	origin := normalizeStoredStatus(cur.Status)
	if isWorkflowStatus(origin) {
		return nil, false, decisionRegistrationMessage
	}
	if statusRaw == "" {
		return nil, false, "Falta el estado."
	}
	code, known := parseDecisionStatus(statusRaw)
	if !known {
		return nil, false, fmt.Sprintf("Estado no reconocido: %s.", statusRaw)
	}
	if isWorkflowStatus(code) {
		return nil, false, "Borrador, Iniciado y Terminado no se pueden asignar desde este archivo."
	}
	if email == "" {
		return nil, false, "Falta el correo del agente. Para quitarlo escriba sin asignar."
	}
	currentAgent := strings.TrimSpace(cur.AgentID)
	clearAgent := isDecisionUnassigned(email)
	var agent DecisionAgent
	if !clearAgent {
		var message string
		agent, message = resolveDecisionAgent(email, agents)
		if message != "" {
			return nil, false, message
		}
	}

	statusChanges := code != origin
	agentChanges := clearAgent && currentAgent != "" || !clearAgent && agent.ICode != currentAgent
	if !statusChanges && !agentChanges {
		return nil, true, ""
	}

	change := &DecisionChange{
		Row:      row.Row,
		CaseID:   caseID,
		Document: decisionErrorDocument(true, cur.DocNumber, row.Document),
	}
	if statusChanges {
		change.StatusFrom = origin
		change.StatusTo = code
	}
	if clearAgent && currentAgent != "" {
		change.AgentFrom = currentAgent
		change.ClearAgent = true
	} else if agentChanges {
		name := strings.TrimSpace(agent.FullName)
		if name == "" {
			name = strings.TrimSpace(row.AgentEmail)
		}
		change.AgentFrom = currentAgent
		change.AgentTo = agent.ICode
		change.AgentName = name
		change.AgentTeam = agent.Team
	}
	return change, false, ""
}

func decisionErrorDocument(found bool, stored, fromFile string) string {
	doc := strings.TrimSpace(fromFile)
	if found {
		doc = strings.TrimSpace(stored)
	}
	if doc == "" || doc == decisionPlaceholderDoc {
		return ""
	}
	return doc
}

func resolveDecisionAgent(email string, agents map[string][]DecisionAgent) (DecisionAgent, string) {
	matches := agents[email]
	var active []DecisionAgent
	for _, agent := range matches {
		if agent.Active {
			active = append(active, agent)
		}
	}
	switch len(active) {
	case 0:
		return DecisionAgent{}, "El correo no corresponde a un agente activo."
	case 1:
		return active[0], ""
	default:
		return DecisionAgent{}, "El correo corresponde a más de un agente activo."
	}
}

func (p DecisionPlan) preview() DecisionPreview {
	shown, count := capDecisionErrors(p.Errors)
	return DecisionPreview{
		AgentChanges:     p.AgentChanges,
		AgentsCleared:    p.AgentsCleared,
		StatusChanges:    p.StatusChanges,
		ClosingToCerrado: p.ClosingToCerrado,
		Skipped:          p.Skipped,
		Valid:            p.Valid,
		ErrorCount:       count,
		Errors:           shown,
	}
}

func capDecisionErrors(errs []DecisionRowError) ([]DecisionRowError, int) {
	count := len(errs)
	if errs == nil {
		return []DecisionRowError{}, 0
	}
	if len(errs) > decisionErrorCap {
		shown := make([]DecisionRowError, decisionErrorCap)
		copy(shown, errs[:decisionErrorCap])
		return shown, count
	}
	return errs, count
}

// parseDecisionBytes abre el xlsx ya cargado en memoria.
func parseDecisionBytes(file []byte) ([]DecisionSheetRow, error) {
	return ParseDecisionWorkbook(bytes.NewReader(file))
}
