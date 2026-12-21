package controller

import (
	"strings"
	"testing"
)

const testCaseUUID = "01a1eb12-2826-773b-89ef-6c9b2c971b18"

func validAlert() imminentAlertInput {
	return imminentAlertInput{
		CaseID: testCaseUUID, Scenario: "Riesgo para la vida",
		SupervisorID: "sv-1", SupervisorName: "Ana Supervisora",
		ActivatorID: "op-1", ActivatorName: "Luis Agente", ActivatorRole: "Agente integral",
		Criteria: map[string][]string{"generales": {"Privación de libertad"}},
	}
}

func TestImminentAlertValidate(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*imminentAlertInput)
		want string
	}{
		{"valida", func(*imminentAlertInput) {}, ""},
		{"sin caso", func(in *imminentAlertInput) { in.CaseID = "" }, "seleccione el caso"},
		{"caso que no es uuid", func(in *imminentAlertInput) { in.CaseID = "abc" }, "seleccione el caso"},
		{"sin escenario", func(in *imminentAlertInput) { in.Scenario = "  " }, "escenario"},
		{"sin supervisor", func(in *imminentAlertInput) { in.SupervisorID = "" }, "supervisor"},
		{"sin agente activador", func(in *imminentAlertInput) { in.ActivatorName = " " }, "agente activador"},
		{"sin criterios", func(in *imminentAlertInput) { in.Criteria = nil }, "criterio"},
	}
	for _, c := range cases {
		in := validAlert()
		c.mut(&in)
		got := in.validate()
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: validate() = %q, quería algo con %q", c.name, got, c.want)
		}
	}
}

func TestImminentAlertRespuestas(t *testing.T) {
	in := validAlert()
	in.Observation = "Está sola"
	rs := in.respuestas()
	porClave := map[string]interface{}{}
	for _, r := range rs {
		porClave[r.Clave] = r.Respuesta
	}
	if porClave["situacion"] != "Riesgo para la vida" || porClave["observacion"] != "Está sola" {
		t.Errorf("respuestas() no guarda situación u observación: %+v", rs)
	}
	if porClave["agenteActivador"] != "Luis Agente · Agente integral" {
		t.Errorf("agente activador = %v", porClave["agenteActivador"])
	}
	if l, ok := porClave["criterios_generales"].([]string); !ok || len(l) != 1 {
		t.Errorf("criterios generales = %v", porClave["criterios_generales"])
	}
}
