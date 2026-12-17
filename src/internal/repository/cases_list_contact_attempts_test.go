package repository

import (
	"database/sql"
	"strings"
	"testing"
)

func TestContactAttemptsPtr(t *testing.T) {
	if got := contactAttemptsPtr(sql.NullInt64{}); got != nil {
		t.Fatalf("NULL debe quedar nil, obtuvo %v", *got)
	}

	got := contactAttemptsPtr(sql.NullInt64{Int64: 0, Valid: true})
	if got == nil || *got != 0 {
		t.Fatalf("0 intentos debe ser puntero a 0, obtuvo %v", got)
	}

	got = contactAttemptsPtr(sql.NullInt64{Int64: 9, Valid: true})
	if got == nil || *got != 9 {
		t.Fatalf("9 intentos debe ser puntero a 9, obtuvo %v", got)
	}
}

func TestCurrentContactAttemptsSubquery(t *testing.T) {
	sqlText := currentContactAttemptsSubquery
	for _, fragment := range []string{
		"fu.attempts",
		"fu.status IN ('PENDIENTE', 'REPROGRAMADO')",
		"fu.deleted_at IS NULL",
		// Con varios abiertos cuenta solo el más reciente (no suma ni toma el más antiguo).
		"ORDER BY fu.scheduled_date DESC, fu.created_at DESC",
		"LIMIT 1",
	} {
		if !strings.Contains(sqlText, fragment) {
			t.Fatalf("la subconsulta no contiene %q:\n%s", fragment, sqlText)
		}
	}
	if strings.Contains(sqlText, "REALIZADO") {
		t.Fatal("los intentos 3x3 no deben contar seguimientos REALIZADO")
	}
	if strings.Contains(sqlText, "scheduled_date AT TIME ZONE") {
		t.Fatal("el seguimiento en curso incluye fechas vencidas; no debe filtrar por fecha futura")
	}
	if !strings.Contains(completedFollowUpsCountSubquery, "fu.status = 'REALIZADO'") {
		t.Fatal("seguimientos ejecutados debe seguir contando solo REALIZADO")
	}
}

func TestEmptyCaseStatusBindsToActive(t *testing.T) {
	if !strings.Contains(caseStatusSelect, "THEN 'ra'") {
		t.Fatalf("el listado debe presentar el estado vacío como ra:\n%s", caseStatusSelect)
	}
	if !strings.Contains(caseStatusSelect, "btrim(vc.victim_case_status) = ''") {
		t.Fatal("el bind debe cubrir el estado en blanco")
	}

	if strings.Contains(caseStatusSelect, "'bo'") || strings.Contains(caseStatusSelect, "'in'") || strings.Contains(caseStatusSelect, "'te'") {
		t.Fatalf("el SELECT no reescribe bo, in ni te:\n%s", caseStatusSelect)
	}

	where, args := buildCasesListWhere(CasesListFilters{FilterEstadoCaso: "ra"})
	if !strings.Contains(where, "btrim(vc.victim_case_status) = ''") {
		t.Fatalf("filtrar Activo debe incluir el estado vacío:\n%s", where)
	}
	if strings.Contains(where, "'bo'") || strings.Contains(where, "'in'") || strings.Contains(where, "'te'") {
		t.Fatalf("sin agrupar, Activo no debe arrastrar bo/in/te:\n%s", where)
	}
	if len(args) != 1 || args[0] != "ra" {
		t.Fatalf("el filtro Activo debe comparar contra ra, obtuvo %#v", args)
	}

	where, args = buildCasesListWhere(CasesListFilters{FilterEstadoCaso: "ra", GroupFormStatusesWithActive: true})
	if !strings.Contains(where, "btrim(vc.victim_case_status) = ''") {
		t.Fatalf("filtrar Activo agrupado debe incluir el estado vacío:\n%s", where)
	}
	if !strings.Contains(where, "'te'") {
		t.Fatalf("filtrar Activo agrupado debe incluir te:\n%s", where)
	}
	if strings.Contains(where, "'bo'") || strings.Contains(where, "'in'") {
		t.Fatalf("filtrar Activo agrupado no debe arrastrar bo ni in:\n%s", where)
	}
	if len(args) != 1 || args[0] != "ra" {
		t.Fatalf("el filtro Activo agrupado debe comparar contra ra, obtuvo %#v", args)
	}

	where, args = buildCasesListWhere(CasesListFilters{FilterEstadoCaso: "in", GroupFormStatusesWithActive: true})
	if strings.Contains(where, "btrim(vc.victim_case_status)") || strings.Contains(where, "'bo'") {
		t.Fatalf("Iniciado no debe arrastrar vacíos ni otros estados de formulario:\n%s", where)
	}
	if !strings.Contains(where, "vc.victim_case_status = ?") || len(args) != 1 || args[0] != "in" {
		t.Fatalf("Iniciado debe ser igualdad exacta, where=%s args=%#v", where, args)
	}

	where, args = buildCasesListWhere(CasesListFilters{FilterEstadoCaso: "cd", GroupFormStatusesWithActive: true})
	if strings.Contains(where, "btrim(vc.victim_case_status)") || strings.Contains(where, "'bo'") {
		t.Fatalf("otro estado no debe arrastrar los vacíos:\n%s", where)
	}
	if !strings.Contains(where, "vc.victim_case_status = ?") || len(args) != 1 || args[0] != "cd" {
		t.Fatalf("Cerrado debe seguir siendo igualdad exacta, where=%s args=%#v", where, args)
	}
}

func TestBuildCasesListWhereDateFilters(t *testing.T) {
	where, args := buildCasesListWhere(CasesListFilters{
		FilterFechaRegistroDesde:          "2026-11-01",
		FilterFechaRegistroHasta:          "2026-11-04",
		FilterFechaUltimoSeguimientoDesde: "2026-10-01",
		FilterFechaUltimoSeguimientoHasta: "2026-10-15",
	})
	if !strings.Contains(where, registrationDateExpr+" BETWEEN ?::date AND ?::date") {
		t.Fatalf("el rango de registro debe ser BETWEEN:\n%s", where)
	}
	if !strings.Contains(where, lastExecutedFollowUpDateExpr+" BETWEEN ?::date AND ?::date") {
		t.Fatalf("el rango de seguimiento debe reutilizar la subconsulta:\n%s", where)
	}
	if len(args) != 4 || args[0] != "2026-11-01" || args[1] != "2026-11-04" || args[2] != "2026-10-01" || args[3] != "2026-10-15" {
		t.Fatalf("los extremos válidos deben viajar como args, obtuvo %#v", args)
	}

	where, args = buildCasesListWhere(CasesListFilters{FilterFechaRegistroDesde: "2026-11-01"})
	if !strings.Contains(where, registrationDateExpr+" >= ?::date") || strings.Contains(where, "BETWEEN") {
		t.Fatalf("solo desde debe ser >=:\n%s", where)
	}
	if len(args) != 1 || args[0] != "2026-11-01" {
		t.Fatalf("solo desde debe bindear un arg, obtuvo %#v", args)
	}

	where, args = buildCasesListWhere(CasesListFilters{FilterFechaUltimoSeguimientoHasta: "2026-10-15"})
	if !strings.Contains(where, lastExecutedFollowUpDateExpr+" <= ?::date") || strings.Contains(where, "BETWEEN") {
		t.Fatalf("solo hasta debe ser <=:\n%s", where)
	}
	if len(args) != 1 || args[0] != "2026-10-15" {
		t.Fatalf("solo hasta debe bindear un arg, obtuvo %#v", args)
	}

	where, args = buildCasesListWhere(CasesListFilters{
		FilterFechaRegistroDesde:          "04/11/2026",
		FilterFechaUltimoSeguimientoHasta: "2026-02-31",
	})
	if strings.Contains(where, "victim_case_creation_date AT TIME ZONE") || strings.Contains(where, "completed_at") {
		t.Fatalf("un día inválido no debe entrar al WHERE:\n%s", where)
	}
	if len(args) != 0 {
		t.Fatalf("un día inválido no debe bindear args, obtuvo %#v", args)
	}
}

func TestBuildCasesListWhereSinAsignar(t *testing.T) {
	where, _ := buildCasesListWhere(CasesListFilters{FilterSinAsignar: "si"})
	if !strings.Contains(where, caseWithoutAgentPredicate) || strings.Contains(where, "general_user_status <> 'e'") {
		t.Fatalf("sin asignar debe exigir solo agent_id vacío:\n%s", where)
	}

	where, _ = buildCasesListWhere(CasesListFilters{FilterAgenteInactivo: "si"})
	if !strings.Contains(where, caseInactiveFollowUpAgentPredicate) || strings.Contains(where, "vc.agent_id IS NULL") {
		t.Fatalf("agente inactivo debe exigir solo el rol ro inactivo:\n%s", where)
	}

	where, _ = buildCasesListWhere(CasesListFilters{FilterSinAsignar: "si", FilterAgenteInactivo: "si"})
	if !strings.Contains(where, agentReportUnassignedPredicate) {
		t.Fatalf("los dos filtros juntos deben unirse con OR:\n%s", where)
	}

	where, _ = buildCasesListWhere(CasesListFilters{})
	if strings.Contains(where, "vc.agent_id IS NULL") || strings.Contains(where, "general_user_status <> 'e'") {
		t.Fatalf("sin filtro no debe acotar la asignación:\n%s", where)
	}

	where, _ = buildCasesListWhere(CasesListFilters{FilterSinAsignar: "no", FilterAgenteInactivo: "no"})
	if strings.Contains(where, caseWithoutAgentPredicate) || strings.Contains(where, caseInactiveFollowUpAgentPredicate) {
		t.Fatalf("otro valor no debe aplicar el predicado:\n%s", where)
	}
}
