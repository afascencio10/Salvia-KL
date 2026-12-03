package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTerritorioDeOtra(t *testing.T) {
	nacional, err := territorioDeOtra("__nacional__", "", "05001000", "")
	assert.NoError(t, err)
	assert.Equal(t, "", nacional)

	departamental, err := territorioDeOtra("5", "__departamental__", "", "5")
	assert.NoError(t, err)
	assert.Equal(t, "05000000", departamental)

	departamental, err = territorioDeOtra("5", "__departamental__", "", "05")
	assert.NoError(t, err)
	assert.Equal(t, "05000000", departamental)

	_, err = territorioDeOtra("5", "__departamental__", "", "")
	assert.Error(t, err)

	municipal, err := territorioDeOtra("5", "05001", " 05001000 ", "")
	assert.NoError(t, err)
	assert.Equal(t, "05001000", municipal)

	_, err = territorioDeOtra("5", "05001", " ", "")
	assert.Error(t, err)
}

func TestDirectorioDeSedeMunicipal(t *testing.T) {
	dep := uint64(19)
	got := camposDeSedeParaDirectorio(datosSedeDirectorio{
		Nombre:       "FISCALIA DE PRUEBA",
		Direccion:    direccionSinRegistrarSede,
		Town:         "19256029",
		SectorCodigo: "he",
		CityICode:    "city-tambo",
		DepartmentID: &dep,
	})
	assert.Equal(t, "FISCALIA DE PRUEBA", got.Name)
	assert.Equal(t, direccionSinRegistrarSede, got.Address)
	assert.Equal(t, "OT", got.Type)
	if assert.NotNil(t, got.Sector) {
		assert.Equal(t, "SA", *got.Sector)
	}
	assert.Equal(t, "city-tambo", got.CityICode)
	if assert.NotNil(t, got.DepartmentID) {
		assert.Equal(t, dep, *got.DepartmentID)
	}
	if assert.NotNil(t, got.TownICode) {
		assert.Equal(t, "19256029", *got.TownICode)
	}
}

func TestDirectorioDeSedeDepartamental(t *testing.T) {
	dep := uint64(5)
	got := camposDeSedeParaDirectorio(datosSedeDirectorio{
		Nombre:       "Juzgado prueba departamental",
		Direccion:    "",
		Town:         "05000000",
		SectorCodigo: "js",
		CityICode:    "no-debe-usarse",
		DepartmentID: &dep,
	})
	assert.Equal(t, direccionSinRegistrarSede, got.Address)
	assert.Equal(t, "OT", got.Type)
	if assert.NotNil(t, got.Sector) {
		assert.Equal(t, "JU", *got.Sector)
	}
	assert.Empty(t, got.CityICode)
	assert.Nil(t, got.TownICode)
	if assert.NotNil(t, got.DepartmentID) {
		assert.Equal(t, dep, *got.DepartmentID)
	}
}

func TestDirectorioDeSedeNacional(t *testing.T) {
	dep := uint64(5)
	for _, town := range []string{"", "00000000"} {
		got := camposDeSedeParaDirectorio(datosSedeDirectorio{
			Nombre:       "IPS prueba nacional",
			Direccion:    direccionSinRegistrarSede,
			Town:         town,
			SectorCodigo: "he",
			CityICode:    "no-debe-usarse",
			DepartmentID: &dep,
		})
		assert.Equal(t, "OT", got.Type)
		if assert.NotNil(t, got.Sector) {
			assert.Equal(t, "SA", *got.Sector)
		}
		assert.Empty(t, got.CityICode)
		assert.Nil(t, got.DepartmentID)
		assert.Nil(t, got.TownICode)
	}
}

func TestDirectorioDeSedeSectorSinEquivalente(t *testing.T) {
	dep := uint64(11)
	got := camposDeSedeParaDirectorio(datosSedeDirectorio{
		Nombre:       "Entidad clave escrita",
		Direccion:    direccionSinRegistrarSede,
		Town:         "11001000",
		SectorCodigo: "cl",
		CityICode:    "city-bogota",
		DepartmentID: &dep,
	})
	assert.Nil(t, got.Sector)
	assert.Equal(t, "city-bogota", got.CityICode)
	assert.Equal(t, "OT", got.Type)
}

func TestIcodeSedeOtraCabeEn36(t *testing.T) {
	code := icodeSedeOtra("generica-salud", "05000000", "IPS del norte")
	assert.LessOrEqual(t, len(code), 36)
	assert.Equal(t, code, icodeSedeOtra("generica-salud", "05000000", "  IPS   del norte "))
	assert.NotEqual(t, code, icodeSedeOtra("generica-justicia", "05000000", "IPS del norte"))
}
