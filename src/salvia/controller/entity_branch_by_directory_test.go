package controller

import (
	"testing"

	"bitsflow/internal/models"
	salvia_config "bitsflow/salvia/config"
)

// La migración de sedes excluye las alcaldías a propósito, pero el Directorio sí
// tiene que poder resolverlas: son el caso que más se va a usar.
func TestEntidadDeTipoDirectorioResuelveAlcaldias(t *testing.T) {
	if got := entidadDeTipoDirectorio(models.DirectoryTypeAlcaldia); got != entidadAlcaldias {
		t.Errorf("el tipo AL debería resolver a %q y dio %q", entidadAlcaldias, got)
	}
	if _, estaEnLaMigracion := entidadPorTipoDirectorio[models.DirectoryTypeAlcaldia]; estaEnLaMigracion {
		t.Error("AL no debe estar en el mapa de la migración: duplicaría las 1121 sedes")
	}
}

// Los tipos que la migración sí mapea tienen que resolver igual acá, o el
// formulario del Directorio no encontraría la sede que la migración creó.
func TestEntidadDeTipoDirectorioCoincideConLaMigracion(t *testing.T) {
	for tipo, nombre := range entidadPorTipoDirectorio {
		if got := entidadDeTipoDirectorio(tipo); got != nombre {
			t.Errorf("el tipo %q resuelve a %q acá y a %q en la migración", tipo, got, nombre)
		}
	}
}

// Un tipo sin entidad detrás (hospitales, personerías) no tiene sede, y el
// handler lo responde como 404 con motivo en vez de fallar al guardar.
func TestEntidadDeTipoDirectorioSinEntidadDevuelveVacio(t *testing.T) {
	for _, tipo := range []string{models.DirectoryTypeCasaJusticia, models.DirectoryTypePersoneria, "OT"} {
		if got := entidadDeTipoDirectorio(tipo); got != "" {
			t.Errorf("el tipo %q no debería resolver a ninguna entidad y dio %q", tipo, got)
		}
	}
}

// El nombre que resuelve el tipo tiene que existir en el catálogo, porque de ahí
// sale el entity_name con el que se busca la sede.
func TestEntidadResueltaExisteEnElCatalogo(t *testing.T) {
	delCatalogo := make(map[string]bool, len(salvia_config.EntidadesAcciones))
	for _, e := range salvia_config.EntidadesAcciones {
		delCatalogo[e.Nombre] = true
	}
	tipos := []string{models.DirectoryTypeAlcaldia}
	for tipo := range entidadPorTipoDirectorio {
		tipos = append(tipos, tipo)
	}
	for _, tipo := range tipos {
		nombre := entidadDeTipoDirectorio(tipo)
		if !delCatalogo[nombre] {
			t.Errorf("el tipo %q resuelve a %q, que no está en el catálogo", tipo, nombre)
		}
	}
}
