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
