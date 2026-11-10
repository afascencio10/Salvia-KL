package repository

import (
	"strings"
	"testing"
)

func TestAgentReportBucketExpr(t *testing.T) {
	estado, ok := agentReportBucketExpr("estado_caso")
	if !ok || estado != caseStatusSelect {
		t.Fatalf("estado_caso debe reutilizar caseStatusSelect")
	}

	riesgo, ok := agentReportBucketExpr("riesgo")
	if !ok || riesgo != riskStatusSelect {
		t.Fatalf("riesgo debe reutilizar riskStatusSelect")
	}

	seg, ok := agentReportBucketExpr("seguimientos")
	if !ok || !strings.Contains(seg, "11+") || !strings.Contains(seg, "REALIZADO") {
		t.Fatalf("seguimientos debe contar REALIZADO y separar 11+: %s", seg)
	}

	equipo, ok := agentReportBucketExpr("equipo")
	if !ok || !strings.Contains(equipo, "Riesgo bajo") || !strings.Contains(equipo, "Riesgo alto") || !strings.Contains(equipo, "Hombres") {
		t.Fatalf("equipo debe normalizar los equipos conocidos: %s", equipo)
	}

	if _, ok := agentReportBucketExpr("departamento"); ok {
		t.Fatal("una variable desconocida no tiene cubo")
	}
	if !strings.Contains(agentReportUnassignedPredicate, "general_user_status <> 'e'") || !strings.Contains(agentReportUnassignedPredicate, "role_code = 'ro'") {
		t.Fatal("sin asignar debe incluir al agente de seguimiento inactivo")
	}
}
