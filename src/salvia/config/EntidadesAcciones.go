package salvia_config

// Volcado de las columnas B (Entidad) y E (Acciones Institucionales) de la hoja
// "4.EntidadesAcciones" — 38 entidades, 235 acciones.
//
// Va aparte de competences.json y no lo reemplaza: los códigos de ese catálogo
// llevan un hash del texto de la acción y quedan guardados en los casos ya
// registrados, así que regenerarlo dejaría esas competencias huérfanas. Este
// archivo alimenta salvia.entity_obligation, que guarda texto libre.
//
// Para actualizarlo se regenera con scripts/extract_entidades_acciones.py y se
// versiona el resultado.

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

//go:embed entidades_acciones.json
var entidadesAccionesFS embed.FS

// EntidadAcciones es una entidad del Excel con sus acciones institucionales.
type EntidadAcciones struct {
	Nombre       string   `json:"nombre"`
	SectorExcel  string   `json:"sectorExcel"`
	AlcanceExcel string   `json:"alcanceExcel"`
	Acciones     []string `json:"acciones"`
}

// Niveles territoriales que el sistema sabe representar como sede.
const (
	AlcanceNacional      = "n"
	AlcanceDepartamental = "d"
	AlcanceMunicipal     = "m"
)

var parentesisAlcance = regexp.MustCompile(`\([^)]*\)`)

var sinTildeAlcance = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
)

// nivelPorPalabra traduce cada pedazo del alcance del Excel. Distrital cuenta
// como municipal: en el DIVIPOLA un distrito es un municipio.
var nivelPorPalabra = map[string]string{
	"nacional":      AlcanceNacional,
	"departamental": AlcanceDepartamental,
	"distrital":     AlcanceMunicipal,
	"municipal":     AlcanceMunicipal,
}

// NivelesDeAlcance interpreta la columna "Alcance territorial", que es texto
// libre: el Excel trae 18 formas distintas de escribir cuatro niveles, con comas
// o barras, con o sin "(Opción Múltiple)".
//
// Devuelve los niveles reconocidos y las palabras que no corresponden a ninguno
// —Seccional, Regional, Zonal, Internacional, Territorial—, que el equipo tiene
// que mapear a mano porque no son niveles del DIVIPOLA.
func NivelesDeAlcance(alcance string) (niveles []string, desconocidas []string) {
	// El paréntesis se quita entero: dejar su contenido pegaba "(Opción
	// Múltiple)" a la palabra anterior y "municipal" dejaba de reconocerse.
	texto := parentesisAlcance.ReplaceAllString(sinTildeAlcance.Replace(strings.ToLower(alcance)), " ")
	vistos := map[string]bool{}
	for _, parte := range strings.FieldsFunc(texto, func(r rune) bool {
		return r == ',' || r == '/' || r == ';'
	}) {
		parte = strings.TrimSpace(parte)
		if parte == "" || parte == "opcion multiple" {
			continue
		}
		if nivel, ok := nivelPorPalabra[parte]; ok {
			if !vistos[nivel] {
				vistos[nivel] = true
				niveles = append(niveles, nivel)
			}
			continue
		}
		desconocidas = append(desconocidas, parte)
	}
	return niveles, desconocidas
}

// EntidadesAcciones son las entidades en el orden del Excel.
var EntidadesAcciones = loadEntidadesAcciones()

// Un JSON inválido revienta al arrancar, no en mitad de una migración.
func loadEntidadesAcciones() []EntidadAcciones {
	raw, err := entidadesAccionesFS.ReadFile("entidades_acciones.json")
	if err != nil {
		panic(fmt.Sprintf("salvia_config: leer entidades_acciones.json: %v", err))
	}
	var catalogo struct {
		Entidades []EntidadAcciones `json:"entidades"`
	}
	if err := json.Unmarshal(raw, &catalogo); err != nil {
		panic(fmt.Sprintf("salvia_config: entidades_acciones.json inválido: %v", err))
	}
	if len(catalogo.Entidades) == 0 {
		panic("salvia_config: entidades_acciones.json sin entidades")
	}
	return catalogo.Entidades
}
