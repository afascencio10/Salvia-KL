package models

import "strings"

// EntidadPorTipoDirectorio relaciona los tipos del Directorio con el nombre de la
// entidad en la hoja 4. Solo los que corresponden sin ambigüedad.
//
// Los demás tipos (hospitales, personerías, centros zonales, CAIVAS, líneas de
// emergencia…) cuelgan de la entidad genérica de su sector hasta que el equipo
// confirme su entidad. AL tampoco está: las alcaldías ya tienen sede en los 1121
// municipios y el directorio solo les aporta el contacto.
var EntidadPorTipoDirectorio = map[string]string{
	"FI": "Fiscalía General de la Nación (FGN)",
	"CF": "Comisarías de Familia",
	"PN": "Policía Nacional de Colombia",
	"IP": "Inspecciones de Policía",
	"JZ": "Jueces de Control de Garantías/Civil Municipal o Promiscuo/Familia/Tutela",
	"IC": "Instituto Colombiano de Bienestar Familiar (ICBF)",
	"SS": "Secretarías de Salud (Dptal./Distrital/Municipal)",
	"SE": "Secretarías de Educación",
	"SG": "Secretarias de la Mujer",
	"GO": "Gobernaciones",
}

// NombreEntidadEnBase: el Excel renombró entidades que llevan años en la base. Sin
// este puente se crearía un duplicado de cada una.
var NombreEntidadEnBase = map[string]string{
	"Comisarías de Familia":                                                                                        "Comisaría de Familia",
	"Fiscalía General de la Nación (FGN)":                                                                          "Fiscalía General de la Nación",
	"Instituto Colombiano de Bienestar Familiar (ICBF)":                                                            "Instituto Colombiano de Bienestar Familiar",
	"Instituto Nacional de Medicina Legal y Ciencias Forenses (INMLCF)":                                            "Instituto Nacional de Medicina Legal y Ciencias Forenses",
	"Instituciones Prestadoras de Servicios de Salud (IPS)":                                                        "IPS",
	"Instituciones Prestadoras de Servicios de Salud (IPS) (Clínicas, Hospitales, Consultorios, Centros de Salud)": "IPS",
	"Policía Nacional de Colombia":                                                                                 "Policía Nacional",
}

// NombreAlcaldias es la entidad que agrupa las sedes de las alcaldías.
const NombreAlcaldias = "Alcaldías"

var sinTilde = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"Á", "a", "É", "e", "Í", "i", "Ó", "o", "Ú", "u", "Ü", "u", "Ñ", "n",
)

// ClaveNombre deja solo letras y dígitos sin tildes, para comparar el nombre del
// Excel contra el que ya está en la base pese a mayúsculas, acentos o puntuación.
func ClaveNombre(nombre string) string {
	var b strings.Builder
	for _, r := range sinTilde.Replace(strings.ToLower(strings.TrimSpace(nombre))) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// GenericaDelSector es el icode de la entidad genérica de un sector del
// Directorio; los sectores sin equivalente (justicia propia, atención
// humanitaria…) van a "Otra".
func GenericaDelSector(sector string) string {
	for _, g := range EntidadesGenericas() {
		if s, ok := SectorEntidadADirectorio(g.SectorCode); ok && s == sector {
			return g.ICode
		}
	}
	return "generica-otra"
}

// SectorDeTipoDirectorio: Personería, Defensoría y Procuraduría son el Ministerio
// Público sin importar el sector que traiga el archivo; el resto conserva el suyo.
func SectorDeTipoDirectorio(tipo string, sector *string) *string {
	switch tipo {
	case DirectoryTypePersoneria, DirectoryTypeDefensoriaPueblo, DirectoryTypeProcuraduria:
		mp := DirectorySectorMinisterioPublico
		return &mp
	}
	return sector
}
