package models

import "strings"

// DepartmentLight es una proyección de solo lectura de security.department.
type DepartmentLight struct {
	DepartmentId   uint64 `gorm:"column:department_id;primaryKey"`
	DepartmentName string `gorm:"column:department_name"`
	DepartmentCode string `gorm:"column:department_code"`
}

func (DepartmentLight) TableName() string { return "security.department" }

// CityLight es una proyección de solo lectura de security.city.
type CityLight struct {
	CityId       uint64 `gorm:"column:city_id;primaryKey"`
	CityICode    string `gorm:"column:city_i_code"`
	CityName     string `gorm:"column:city_name"`
	DepartmentId uint64 `gorm:"column:department_id"`
}

func (CityLight) TableName() string { return "security.city" }

// CityICodeLight proyecta city_i_code, city_name y department_id para resolver ciudades en directorios.
type CityICodeLight struct {
	CityICode    string `gorm:"column:city_i_code"`
	CityName     string `gorm:"column:city_name"`
	DepartmentId uint64 `gorm:"column:department_id"`
}

func (CityICodeLight) TableName() string { return "security.city" }

// DivipolaMunicipio recorta un DIVIPOLA de centro poblado (8 dígitos) al del
// municipio: departamento (2) + municipio (3).
func DivipolaMunicipio(code string) string {
	if len(code) < 5 {
		return code
	}
	return code[:5]
}

// DivipolaCabecera devuelve el DIVIPOLA de la cabecera del municipio al que
// pertenece el código dado. Cadena vacía si no alcanza para un municipio.
func DivipolaCabecera(code string) string {
	if len(code) < 5 {
		return ""
	}
	return code[:5] + "000"
}

// Una sede guarda su alcance en la forma de su propio DIVIPOLA, sin columna
// aparte: el código ya trae los tres niveles (DD departamento + MMM municipio +
// CCC centro poblado).
//
//	nacional      ""          sin territorio
//	departamental "05000000"  departamento y el resto en ceros
//	municipal     "05079000"  el código completo, como siempre
//
// El centinela departamental no puede chocar con un municipio real porque 000
// no es un código de municipio válido.
const DivipolaNacional = ""

// DivipolaDepartamental arma el código de una sede departamental a partir del
// código de dos dígitos del departamento.
func DivipolaDepartamental(departmentCode string) string {
	if len(departmentCode) < 2 {
		return ""
	}
	return departmentCode[:2] + "000000"
}

// DivipolaConsultaNacional es lo que el frontend manda para pedir las entidades
// nacionales: la API exige un town_code, así que no puede ir vacío.
const DivipolaConsultaNacional = "00000000"

// EsDivipolaNacional reconoce tanto el código vacío con el que se guardan las
// sedes nacionales como el centinela con el que se consultan.
func EsDivipolaNacional(code string) bool {
	code = strings.TrimSpace(code)
	return code == DivipolaNacional || code == DivipolaConsultaNacional
}

// EsDivipolaDepartamental distingue una sede departamental de una municipal. No
// cuenta el centinela nacional, que tiene la misma forma: hay que preguntar por
// lo nacional primero.
func EsDivipolaDepartamental(code string) bool {
	return len(code) == 8 && code[2:] == "000000" && code != DivipolaConsultaNacional
}

// DivipolaDepartamento devuelve los dos dígitos del departamento.
func DivipolaDepartamento(code string) string {
	if len(code) < 2 {
		return ""
	}
	return code[:2]
}

// LocationOption es el formato { label, value } que consume stateOptionsPath en dinamic-form.
type LocationOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// DepartmentLocationOption extiende LocationOption con el código DANE de dos
// dígitos, que el frontend necesita para pedir las entidades de alcance
// departamental. El campo es adicional: quien solo lea label y value no cambia.
type DepartmentLocationOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Code  string `json:"code"`
}

// CityLocationOption extiende LocationOption con el departamento para filtrado en el frontend.
type CityLocationOption struct {
	Label        string `json:"label"`
	Value        string `json:"value"`
	ICode        string `json:"iCode"`
	DepartmentId uint64 `json:"departmentId"`
}
