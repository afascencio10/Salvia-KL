package controller

import (
	"strings"
	"testing"
)

const testCaseUUID = "01a1eb12-2826-773b-89ef-6c9b2c971b18"

func validAlert() imminentAlertInput {
	return imminentAlertInput{
		CaseID: testCaseUUID, Destination: "medidas", Medidas: []string{"alojamiento"},
		Scenario: "Riesgo para la vida", Criteria: map[string][]string{"generales": {"Privación de libertad"}},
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
		{"destino inválido", func(in *imminentAlertInput) { in.Destination = "otro" }, "destino"},
		{"sin escenario", func(in *imminentAlertInput) { in.Scenario = "  " }, "escenario"},
		{"medidas sin medida", func(in *imminentAlertInput) { in.Medidas = nil }, "al menos una medida"},
		{"medida inválida", func(in *imminentAlertInput) { in.Medidas = []string{"cohete"} }, "medida inválida"},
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

func TestImminentAlertPsicosocialIgnoraMedidas(t *testing.T) {
	in := validAlert()
	in.Destination = "psicosocial"
	in.Medidas = []string{"cohete"} // no aplica a Psicosocial: no debe invalidar la alerta
	if msg := in.validate(); msg != "" {
		t.Fatalf("validate() = %q", msg)
	}
	if in.Medidas != nil {
		t.Errorf("Medidas debía quedar vacío para Psicosocial, quedó %v", in.Medidas)
	}
}

func TestImminentAlertDetalle(t *testing.T) {
	in := validAlert()
	in.Observation = "Está sola"
	d := in.detalle()
	for _, want := range []string{"Riesgo para la vida", "Privación de libertad", "Está sola"} {
		if !strings.Contains(d, want) {
			t.Errorf("detalle() no incluye %q: %s", want, d)
		}
	}
}
