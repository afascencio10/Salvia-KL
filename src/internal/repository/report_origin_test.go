package repository

import (
	"strings"
	"testing"
)

func TestReportOriginLabel(t *testing.T) {
	cases := []struct {
		name                         string
		role, roleName, user, entity string
		want                         string
	}{
		{"sin rol es externo", "", "", "", "", "Externo"},
		{"rol con espacios vacío es externo", "  ", "", "Ana", "", "Externo"},
		{"enlace con persona", "en", "", "Juan Pérez", "", "Enlace territorial - Juan Pérez"},
		{"entidad con sede y persona", "et", "", "Ana Ruiz", "Fiscalía Seccional Cali", "Entidad - Fiscalía Seccional Cali - Ana Ruiz"},
		{"entidad sin sede", "et", "", "Ana Ruiz", "", "Entidad - Ana Ruiz"},
		{"sede solo para entidad", "en", "", "Juan", "Comisaría 1", "Enlace territorial - Juan"},
		{"rol desconocido usa role_name", "xx", "Rol Nuevo", "Leo", "", "Rol Nuevo - Leo"},
		{"rol desconocido sin nombre usa código", "xx", "", "", "", "xx"},
		{"sin persona", "op", "", "", "", "Agente integral"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ReportOriginLabel(c.role, c.roleName, c.user, c.entity); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestReportOriginFilterClause(t *testing.T) {
	clause, args, ok := reportOriginFilterClause("Externo")
	if !ok || !strings.Contains(clause, "IS NULL") || len(args) != 0 {
		t.Fatalf("externo: %q %v %v", clause, args, ok)
	}
	clause, args, ok = reportOriginFilterClause("et")
	if !ok || !strings.Contains(clause, "= ?") || len(args) != 1 || args[0] != "et" {
		t.Fatalf("et: %q %v %v", clause, args, ok)
	}
	if _, _, ok = reportOriginFilterClause("et'; DROP"); ok {
		t.Fatal("un valor que no es código no debe filtrar")
	}
	where, args := buildVictimContactsListWhere(VictimContactsListFilters{FilterOrigenReporte: "en"})
	if !strings.Contains(where, reportOriginRoleExpr+" = ?") || len(args) != 1 || args[0] != "en" {
		t.Fatalf("el listado debe filtrar por origen: %s %v", where, args)
	}
}
