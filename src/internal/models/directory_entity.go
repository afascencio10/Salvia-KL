package models

import "strings"

// EntidadPorTipoDirectorio relaciona los tipos del Directorio con el nombre de la
// entidad en la hoja 4.
//
// Los tipos que no están (personerías, casas de justicia, cabildos, UARIV, líneas de
// emergencia…) cuelgan de la entidad genérica de su sector: no tienen entidad propia
// con acciones. AL tampoco está: las alcaldías ya tienen sede en los 1121 municipios
// y el directorio solo les aporta el contacto.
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

	// La entidad IPS agrupa clínicas, hospitales y centros de salud (ver NombreEntidadEnBase).
	"IE": "Instituciones Prestadoras de Servicios de Salud (IPS)",
	"HO": "Instituciones Prestadoras de Servicios de Salud (IPS)",
	"CS": "Instituciones Prestadoras de Servicios de Salud (IPS)",
	"CP": "Instituciones Prestadoras de Servicios de Salud (IPS)",
	"IN": "Establecimientos educativos públicos y privados",
	"CT": "Centros Intégrate",
	"UN": "Unidad Nacional de Protección",
	// Los centros zonales son oficinas del ICBF; CAIVAS y CAVIF, de la Fiscalía.
	"CZ": "Instituto Colombiano de Bienestar Familiar (ICBF)",
	"CI": "Fiscalía General de la Nación (FGN)",
	"CV": "Fiscalía General de la Nación (FGN)",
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

// palabrasVacias no distinguen una sede de otra: "ESE Hospital X" y "Empresa Social
// del Estado Hospital X" son la misma.
var palabrasVacias = map[string]bool{
	"de": true, "del": true, "la": true, "las": true, "los": true, "el": true, "y": true, "en": true,
	"ese": true, "empresa": true, "social": true, "estado": true, "sas": true, "sa": true, "ltda": true,
}

func palabrasDeNombre(nombre string) map[string]bool {
	var b strings.Builder
	for _, r := range sinTilde.Replace(strings.ToLower(nombre)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	out := map[string]bool{}
	for _, w := range strings.Fields(b.String()) {
		if len(w) > 1 && !palabrasVacias[w] {
			out[w] = true
		}
	}
	return out
}

// MismaSede dice si dos nombres de sede, ya en el mismo municipio y entidad, son la
// misma: iguales, o uno trae todas las palabras del otro (mínimo dos, para que
// "Comisaría de Familia" no se confunda con cualquier comisaría).
func MismaSede(a, b string) bool {
	if ClaveNombre(a) == ClaveNombre(b) {
		return true
	}
	pa, pb := palabrasDeNombre(a), palabrasDeNombre(b)
	if len(pa) > len(pb) {
		pa, pb = pb, pa
	}
	if len(pa) < 2 {
		return false
	}
	for w := range pa {
		if !pb[w] {
			return false
		}
	}
	return true
}
