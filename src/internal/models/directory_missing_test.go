package models

import (
	"reflect"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func TestMissingFields(t *testing.T) {
	lat, lng := 4.2, -69.9
	casos := []struct {
		nombre string
		dir    Directory
		faltan []string
	}{
		{"completo", Directory{Phone: ptr("1"), Email: ptr("a@b"), OpeningHours: ptr("8-5"), Sector: ptr("JU"), Latitude: &lat, Longitude: &lng}, nil},
		{"vacío", Directory{}, []string{"phone", "email", "hours", "geo", "sector"}},
		// Un valor de solo espacios es un dato faltante, no un dato.
		{"solo espacios", Directory{Phone: ptr("  "), Email: ptr(""), OpeningHours: ptr("8-5"), Sector: ptr("JU"), Latitude: &lat, Longitude: &lng}, []string{"phone", "email"}},
		// Con una sola de las dos coordenadas el punto no se puede dibujar.
		{"una sola coordenada", Directory{Phone: ptr("1"), Email: ptr("a@b"), OpeningHours: ptr("8-5"), Sector: ptr("JU"), Latitude: &lat}, []string{"geo"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := c.dir.MissingFields(); !reflect.DeepEqual(got, c.faltan) {
				t.Errorf("MissingFields() = %v, esperaba %v", got, c.faltan)
			}
		})
	}
}

func TestNormalizeDirectoryMissing(t *testing.T) {
	got, err := NormalizeDirectoryMissing([]string{" GEO ", "any", "email", ""})
	if err != nil {
		t.Fatal(err)
	}
	// "any" se expande, no repite lo ya pedido y no incluye el sector.
	want := []string{"geo", "phone", "email", "hours"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("normalizó a %v, esperaba %v", got, want)
	}
}

// Una clave mal escrita no puede pasar en silencio: devolvería el listado sin filtrar.
func TestNormalizeDirectoryMissingRechazaClavesDesconocidas(t *testing.T) {
	if _, err := NormalizeDirectoryMissing([]string{"correo"}); err == nil {
		t.Error("esperaba error por una clave desconocida")
	}
}

func TestDirectoryMissingSQL(t *testing.T) {
	if sql, err := DirectoryMissingSQL(nil); sql != "" || err != nil {
		t.Errorf("sin claves no hay filtro, y dio %q, %v", sql, err)
	}

	sql, err := DirectoryMissingSQL([]string{"geo", "email"})
	if err != nil {
		t.Fatal(err)
	}
	want := "((latitude IS NULL OR longitude IS NULL) OR (email IS NULL OR TRIM(email) = ''))"
	if sql != want {
		t.Errorf("SQL = %s\nesperaba %s", sql, want)
	}

	// Toda condición usa solo columnas reales de salvia.directories.
	todo, _ := DirectoryMissingSQL([]string{"phone", "email", "hours", "geo", "sector"})
	for _, col := range []string{"phone", "email", "opening_hours", "latitude", "longitude", "sector"} {
		if !strings.Contains(todo, col) {
			t.Errorf("la condición completa no menciona la columna %s", col)
		}
	}
}

// Cada clave debe tener su condición SQL y su regla en Go: si una se agrega a medias,
// el filtro y las tarjetas dirían cosas distintas.
func TestCadaClaveTieneSQLYRegla(t *testing.T) {
	for _, c := range directoryMissingChecks {
		if c.sql == "" || c.missing == nil {
			t.Errorf("la clave %q está incompleta", c.key)
		}
	}
}
