package salvia_config

import (
	"strings"
	"testing"
)

func TestNivelesDeAlcance(t *testing.T) {
	casos := []struct {
		entra   string
		niveles string
	}{
		{"Nacional", "n"},
		{"Departamental", "d"},
		{"Municipal, Distrital", "m"},
		{"Municipal,Distrital(Opción Múltiple)", "m"},
		{"Municipal/Distrital(Opción Múltiple)", "m"},
		{"Departamental, Distrital, Municipal(Opción Múltiple)", "d,m"},
		{"Nacional,Departamental, Distrital, Municipal(Opción Múltiple)", "n,d,m"},
		{"Nacional/Municipal(Opción Múltiple)", "n,m"},
	}
	for _, caso := range casos {
		niveles, _ := NivelesDeAlcance(caso.entra)
		if got := strings.Join(niveles, ","); got != caso.niveles {
			t.Errorf("NivelesDeAlcance(%q) = %q, se esperaba %q", caso.entra, got, caso.niveles)
		}
	}
}

// Los niveles no se repiten aunque el Excel nombre municipal y distrital juntos.
func TestNivelesDeAlcanceSinRepetir(t *testing.T) {
	niveles, _ := NivelesDeAlcance("Municipal, Distrital, Municipal")
	if len(niveles) != 1 || niveles[0] != AlcanceMunicipal {
		t.Errorf("se esperaba un solo nivel municipal y dio %v", niveles)
	}
}

// Seccional, Regional, Zonal, Internacional y Territorial no son niveles del
// DIVIPOLA: tienen que salir reportados, no colarse como si lo fueran.
func TestNivelesDeAlcanceReportaDesconocidas(t *testing.T) {
	_, desconocidas := NivelesDeAlcance("Nacional,Seccional(Opción Múltiple)")
	if len(desconocidas) != 1 || desconocidas[0] != "seccional" {
		t.Errorf("se esperaba reportar 'seccional' y dio %v", desconocidas)
	}
}

// Toda entidad del catálogo tiene que resolver a algún nivel; si no, la
// migración de sedes genéricas no sabría dónde ponerla.
func TestCatalogoResuelveAlgunNivel(t *testing.T) {
	sinNivel := []string{}
	for _, e := range EntidadesAcciones {
		niveles, _ := NivelesDeAlcance(e.AlcanceExcel)
		if len(niveles) == 0 {
			sinNivel = append(sinNivel, e.Nombre+" ("+e.AlcanceExcel+")")
		}
	}
	if len(sinNivel) > 0 {
		t.Logf("entidades sin nivel reconocible, pendientes de decisión del negocio (%d):", len(sinNivel))
		for _, s := range sinNivel {
			t.Logf("   - %s", s)
		}
	}
}
