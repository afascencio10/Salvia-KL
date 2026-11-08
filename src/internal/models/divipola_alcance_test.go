package models

import "testing"

func TestDivipolaDepartamental(t *testing.T) {
	casos := []struct{ entra, sale string }{
		{"05", "05000000"},
		{"91", "91000000"},
		{"05001000", "05000000"}, // tolera que le pasen un código completo
		{"5", ""},
		{"", ""},
	}
	for _, caso := range casos {
		if got := DivipolaDepartamental(caso.entra); got != caso.sale {
			t.Errorf("DivipolaDepartamental(%q) = %q, se esperaba %q", caso.entra, got, caso.sale)
		}
	}
}

// El centinela departamental no puede confundirse con un municipio real: por eso
// se usa 000 de municipio, que el DIVIPOLA no asigna.
func TestEsDivipolaDepartamentalNoChocaConMunicipios(t *testing.T) {
	if !EsDivipolaDepartamental("05000000") {
		t.Error("05000000 debería reconocerse como departamental")
	}
	for _, municipal := range []string{"05001000", "91001000", "76001000", "05079000", "11001000"} {
		if EsDivipolaDepartamental(municipal) {
			t.Errorf("%s es un municipio y no debería contar como departamental", municipal)
		}
	}
}

// La cabecera de un municipio termina en 000 igual que el centinela, así que la
// diferencia tiene que estar en los dígitos del municipio, no en los últimos.
func TestEsDivipolaDepartamentalDistingueCabeceras(t *testing.T) {
	if EsDivipolaDepartamental(DivipolaCabecera("05001234")) {
		t.Error("la cabecera de un municipio no es una sede departamental")
	}
	if !EsDivipolaDepartamental(DivipolaDepartamental("05")) {
		t.Error("lo que genera DivipolaDepartamental debe reconocerse como tal")
	}
}

func TestDivipolaDepartamento(t *testing.T) {
	if got := DivipolaDepartamento("05079000"); got != "05" {
		t.Errorf("se esperaba 05 y dio %q", got)
	}
	if got := DivipolaDepartamento("5"); got != "" {
		t.Errorf("un código corto no tiene departamento y dio %q", got)
	}
}

// Una sede nacional no pertenece a ningún territorio.
func TestDivipolaNacionalEsVacio(t *testing.T) {
	if DivipolaNacional != "" {
		t.Errorf("el alcance nacional debe ser cadena vacía y es %q", DivipolaNacional)
	}
	if EsDivipolaDepartamental(DivipolaNacional) {
		t.Error("lo nacional no debe contar como departamental")
	}
}

// El centinela con el que se consulta lo nacional tiene la misma forma que uno
// departamental, así que el orden de las preguntas importa.
func TestEsDivipolaNacionalNoSeConfundeConDepartamental(t *testing.T) {
	if !EsDivipolaNacional(DivipolaConsultaNacional) {
		t.Error("el centinela de consulta debe reconocerse como nacional")
	}
	if !EsDivipolaNacional(DivipolaNacional) {
		t.Error("el código vacío con el que se guarda debe reconocerse como nacional")
	}
	if EsDivipolaDepartamental(DivipolaConsultaNacional) {
		t.Error("el centinela nacional no debe contar como departamental")
	}
	if !EsDivipolaDepartamental("05000000") {
		t.Error("un departamento real sigue siendo departamental")
	}
	for _, municipal := range []string{"05079000", "91001000"} {
		if EsDivipolaNacional(municipal) {
			t.Errorf("%s es municipal y no debe contar como nacional", municipal)
		}
	}
}
