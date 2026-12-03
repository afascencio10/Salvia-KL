package models

import "strings"

// EntidadGenerica es la organización comodín de un sector del formulario.
// Las sedes que la persona escribe en «Otra ¿cuál?» cuelgan de esta fila,
// no de una entidad del catálogo.
type EntidadGenerica struct {
	SectorForm string
	SectorCode string
	ICode      string
	Nombre     string
}

// EntidadesGenericas es una fila por opción de «Sector de la entidad»
// en Identificación de entidades, más Otras instituciones del modal de
// Gestión institucional. he, js, pt y os ya los usan entidades reales:
// la genérica es otra fila, no las reemplaza.
func EntidadesGenericas() []EntidadGenerica {
	return []EntidadGenerica{
		{SectorForm: "salud", SectorCode: "he", ICode: "generica-salud", Nombre: "Entidad genérica — Salud"},
		{SectorForm: "justicia", SectorCode: "js", ICode: "generica-justicia", Nombre: "Entidad genérica — Justicia"},
		{SectorForm: "proteccion", SectorCode: "pt", ICode: "generica-proteccion", Nombre: "Entidad genérica — Protección"},
		{SectorForm: "educacion", SectorCode: "ed", ICode: "generica-educacion", Nombre: "Entidad genérica — Educación"},
		{SectorForm: "ministerio", SectorCode: "mp", ICode: "generica-ministerio", Nombre: "Entidad genérica — Ministerio Público"},
		{SectorForm: "territorial", SectorCode: "tr", ICode: "generica-territorial", Nombre: "Entidad genérica — Entidad territorial"},
		{SectorForm: "osc", SectorCode: "oc", ICode: "generica-osc", Nombre: "Entidad genérica — OSC"},
		{SectorForm: "clave", SectorCode: "cl", ICode: "generica-clave", Nombre: "Entidad genérica — Entidades clave"},
		{SectorForm: "otra", SectorCode: "ot", ICode: "generica-otra", Nombre: "Entidad genérica — Otra"},
		{SectorForm: "otras_instituciones", SectorCode: "os", ICode: "generica-os", Nombre: "Entidad genérica — Otras instituciones"},
	}
}

// EntidadGenericaPorSector devuelve la genérica del valor que guarda el formulario.
func EntidadGenericaPorSector(sectorForm string) (EntidadGenerica, bool) {
	sectorForm = strings.TrimSpace(sectorForm)
	for _, g := range EntidadesGenericas() {
		if g.SectorForm == sectorForm {
			return g, true
		}
	}
	return EntidadGenerica{}, false
}

// SectorFormAEntitySector traduce el valor del formulario o del modal al
// código de salvia.entity.entity_sector.
func SectorFormAEntitySector(sectorForm string) string {
	if g, ok := EntidadGenericaPorSector(sectorForm); ok {
		return g.SectorCode
	}
	return ""
}

// SectorEntidadADirectorio traduce el código de salvia.entity.entity_sector
// al sector del Directorio, cuando existe uno equivalente. Territorial, OSC,
// entidades clave, Otra y otras instituciones no tienen sector en el directorio.
func SectorEntidadADirectorio(sectorEntidad string) (string, bool) {
	switch strings.TrimSpace(sectorEntidad) {
	case "he":
		return DirectorySectorSalud, true
	case "js":
		return DirectorySectorJusticia, true
	case "pt":
		return DirectorySectorProteccion, true
	case "ed":
		return DirectorySectorEducacion, true
	case "mp":
		return DirectorySectorMinisterioPublico, true
	default:
		return "", false
	}
}
