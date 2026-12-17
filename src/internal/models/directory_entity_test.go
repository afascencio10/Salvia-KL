package models

import "testing"

// El archivo trae a Personerías y Defensorías con sector Protección o vacío; el
// formulario las busca en Ministerio Público.
func TestSectorDeTipoDirectorio(t *testing.T) {
	pr := DirectorySectorProteccion
	for _, tipo := range []string{DirectoryTypePersoneria, DirectoryTypeDefensoriaPueblo, DirectoryTypeProcuraduria} {
		if got := SectorDeTipoDirectorio(tipo, &pr); got == nil || *got != DirectorySectorMinisterioPublico {
			t.Errorf("%s debería quedar en Ministerio Público y quedó %v", tipo, got)
		}
		if got := SectorDeTipoDirectorio(tipo, nil); got == nil || *got != DirectorySectorMinisterioPublico {
			t.Errorf("%s sin sector debería quedar en Ministerio Público", tipo)
		}
	}
	if got := SectorDeTipoDirectorio(DirectoryTypeHospital, &pr); got != &pr {
		t.Error("un hospital conserva su sector")
	}
}

func TestMismaSede(t *testing.T) {
	casos := []struct {
		a, b string
		want bool
	}{
		{"Hospital San Rafael", "HOSPITAL SAN RAFAEL", true},
		{"Hospital Cesar Uribe Piedrahita", "ESE HOSPITAL CESAR URIBE PIEDRAHITA", true},
		{"HOSPITAL SAN ANTONIO", "EMPRESA SOCIAL DEL ESTADO HOSPITAL SAN ANTONIO", true},
		{"Clinica Leticia", "FUNDACION CLINICA LETICIA", true},
		// Con varias comisarías en el municipio, quien llama exige que haya una sola coincidencia.
		{"Comisaría de Familia", "Comisaría de Familia de Usme", true},
		{"Hospital San Juan", "Hospital San Pedro", false},
		{"Mallamas", "MALLAMAS IPS SAS", false},
	}
	for _, c := range casos {
		if got := MismaSede(c.a, c.b); got != c.want {
			t.Errorf("MismaSede(%q, %q) = %v, esperaba %v", c.a, c.b, got, c.want)
		}
	}
}
