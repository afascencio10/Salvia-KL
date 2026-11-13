package models

import (
	"fmt"
	"strings"
)

// Qué datos de un registro del Directorio cuentan como "completos". Cada dato lleva
// juntas su condición SQL y su regla en Go: el filtro del listado y la lista de
// faltantes de cada tarjeta salen de esta misma tabla y no se pueden desfasar.
type directoryMissingCheck struct {
	key     string
	sql     string
	missing func(Directory) bool
}

func blankString(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

var directoryMissingChecks = []directoryMissingCheck{
	{"phone", "(phone IS NULL OR TRIM(phone) = '')", func(d Directory) bool { return blankString(d.Phone) }},
	{"email", "(email IS NULL OR TRIM(email) = '')", func(d Directory) bool { return blankString(d.Email) }},
	{"hours", "(opening_hours IS NULL OR TRIM(opening_hours) = '')", func(d Directory) bool { return blankString(d.OpeningHours) }},
	{"geo", "(latitude IS NULL OR longitude IS NULL)", func(d Directory) bool { return d.Latitude == nil || d.Longitude == nil }},
	{"sector", "(sector IS NULL OR TRIM(sector) = '')", func(d Directory) bool { return blankString(d.Sector) }},
}

// DirectoryMissingAny es el grupo "falta cualquier dato de contacto". El sector no
// entra: es una clasificación y casi ningún registro del Mapeo de actores la trae,
// así que el grupo marcaría todo el listado.
const DirectoryMissingAny = "any"

var directoryMissingAnyKeys = []string{"phone", "email", "hours", "geo"}

// MissingFields devuelve las claves de los datos que le faltan al registro.
func (d Directory) MissingFields() []string {
	var faltan []string
	for _, c := range directoryMissingChecks {
		if c.missing(d) {
			faltan = append(faltan, c.key)
		}
	}
	return faltan
}

// NormalizeDirectoryMissing valida las claves pedidas, expande el grupo "any" y
// quita repetidas. Una clave desconocida es un error: ignorarla devolvería el
// listado completo sin avisar que el filtro no se aplicó.
func NormalizeDirectoryMissing(keys []string) ([]string, error) {
	vistas := map[string]bool{}
	var out []string
	agregar := func(k string) {
		if !vistas[k] {
			vistas[k] = true
			out = append(out, k)
		}
	}
	for _, raw := range keys {
		k := strings.ToLower(strings.TrimSpace(raw))
		switch {
		case k == "":
			continue
		case k == DirectoryMissingAny:
			for _, g := range directoryMissingAnyKeys {
				agregar(g)
			}
		case directoryMissingSQL(k) != "":
			agregar(k)
		default:
			return nil, fmt.Errorf("dato desconocido %q en el filtro de faltantes", raw)
		}
	}
	return out, nil
}

func directoryMissingSQL(key string) string {
	for _, c := range directoryMissingChecks {
		if c.key == key {
			return c.sql
		}
	}
	return ""
}

// DirectoryMissingSQL arma la condición "le falta alguno de estos datos". Devuelve
// cadena vacía cuando no se pidió ninguno.
func DirectoryMissingSQL(keys []string) (string, error) {
	norm, err := NormalizeDirectoryMissing(keys)
	if err != nil || len(norm) == 0 {
		return "", err
	}
	partes := make([]string, len(norm))
	for i, k := range norm {
		partes[i] = directoryMissingSQL(k)
	}
	return "(" + strings.Join(partes, " OR ") + ")", nil
}
