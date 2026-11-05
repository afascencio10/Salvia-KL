package salvia_config

import "testing"

func TestReporteAgentesSoloSupervisor(t *testing.T) {
	roles := PermissionsByRole["get_reporte_agentes"]
	if !roles["sv"] {
		t.Fatal("el supervisor debe poder abrir el reporte por agentes")
	}
	for role := range roles {
		if role != "sv" {
			t.Fatalf("el rol %s no debe tener get_reporte_agentes", role)
		}
	}
	for _, role := range []string{"ad", "op", "ro", "en"} {
		if roles[role] {
			t.Fatalf("el rol %s no debe tener get_reporte_agentes", role)
		}
	}
}
