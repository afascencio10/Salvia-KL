package repository

import (
	"strings"
	"testing"
)

func TestAgentReportBucketExpr(t *testing.T) {
	estado, _, ok := agentReportBucketExpr("estado_caso", "", "")
	if !ok || estado != caseStatusSelect {
		t.Fatalf("estado_caso debe reutilizar caseStatusSelect")
	}

	riesgo, _, ok := agentReportBucketExpr("riesgo", "", "")
	if !ok || riesgo != riskStatusSelect {
		t.Fatalf("riesgo debe reutilizar riskStatusSelect")
	}

	seg, segArgs, ok := agentReportBucketExpr("seguimientos", "", "")
	if !ok || !strings.Contains(seg, "11+") || !strings.Contains(seg, "REALIZADO") || len(segArgs) != 0 {
		t.Fatalf("seguimientos debe contar REALIZADO y separar 11+: %s", seg)
	}

	rango, rangoArgs, ok := agentReportBucketExpr("seguimientos", "2026-01-01", "no-es-fecha")
	if !ok || !strings.Contains(rango, ">= ?::date") || !strings.Contains(rango, "America/Bogota") || len(rangoArgs) != 2 {
		t.Fatalf("un solo extremo válido entra en el conteo, y dos veces porque el conteo se usa dos veces: %s args=%v", rango, rangoArgs)
	}
	if rangoArgs[0] != "2026-01-01" || rangoArgs[1] != "2026-01-01" {
		t.Fatalf("el día válido se repite por cada uso del conteo: %v", rangoArgs)
	}

	invertido, invertidoArgs, ok := agentReportBucketExpr("seguimientos", "2026-03-01", "2026-01-01")
	if !ok || !strings.Contains(invertido, "BETWEEN ?::date AND ?::date") || len(invertidoArgs) != 4 {
		t.Fatalf("un rango invertido sigue siendo BETWEEN y no devuelve seguimientos: %s", invertido)
	}

	intentos, _, ok := agentReportBucketExpr("intentos_3x3", "", "")
	if !ok || !strings.Contains(intentos, "fu.attempts") || !strings.Contains(intentos, "'sin'") || !strings.Contains(intentos, "PENDIENTE") {
		t.Fatalf("intentos 3x3 debe usar el seguimiento abierto: %s", intentos)
	}

	equipo, _, ok := agentReportBucketExpr("equipo", "", "")
	if !ok || !strings.Contains(equipo, "Riesgo bajo") || !strings.Contains(equipo, "Riesgo alto") || !strings.Contains(equipo, "Hombres") {
		t.Fatalf("equipo debe normalizar los equipos conocidos: %s", equipo)
	}

	if _, _, ok := agentReportBucketExpr("departamento", "", ""); ok {
		t.Fatal("una variable desconocida no tiene cubo")
	}
	if agentReportIntentos3x3Clause("lt3") == "" || !strings.Contains(agentReportIntentos3x3Clause("lt3"), "< 3") {
		t.Fatal("menos de 3 exige un seguimiento abierto con attempts menor a 3")
	}
	if !strings.Contains(agentReportIntentos3x3Clause("3a8"), "BETWEEN 3 AND 8") {
		t.Fatal("de 3 a 8")
	}
	if !strings.Contains(agentReportIntentos3x3Clause("gte9"), ">= 9") {
		t.Fatal("9 o más")
	}
	if !strings.Contains(agentReportIntentos3x3Clause("sin"), "IS NULL") {
		t.Fatal("sin seguimiento abierto")
	}
	if agentReportIntentos3x3Clause("") != "" || agentReportIntentos3x3Clause("todos") != "" {
		t.Fatal("sin filtro de 3x3 no agrega cláusula")
	}
	if !strings.Contains(agentReportUnassignedPredicate, "general_user_status <> 'e'") || !strings.Contains(agentReportUnassignedPredicate, "role_code = 'ro'") {
		t.Fatal("sin asignar debe incluir al agente de seguimiento inactivo")
	}
}
