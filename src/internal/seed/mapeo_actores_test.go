package seed

import "testing"

// Los CSV embebidos deben leerse completos y cada fila traer su llave de origen:
// sin ella el arranque no podría actualizar sin duplicar.
func TestMapeoActoresLeeLosCSVEmbebidos(t *testing.T) {
	esperadas := map[string]int{"cooperacion": 142, "osc_obc": 746, "estabilizacion": 305, "medidas_emergencia": 177}
	for _, c := range mapeoCategorias {
		raw, err := mapeoFS.ReadFile("mapeo_actores/" + c.archivo)
		if err != nil {
			t.Fatal(err)
		}
		filas, err := parseMapeo(c, raw)
		if err != nil {
			t.Fatal(err)
		}
		if len(filas) != esperadas[c.categoria] {
			t.Errorf("%s: %d filas, esperaba %d", c.categoria, len(filas), esperadas[c.categoria])
		}
		llaves := map[[3]string]bool{}
		for _, f := range filas {
			k := [3]string{f.ArchivoOrigen, f.HojaOrigen, string(rune(f.FilaExcel))}
			if llaves[k] {
				t.Fatalf("%s: llave de origen repetida %v", c.categoria, k)
			}
			llaves[k] = true
			if f.Departamento == "" || (len(c.nombre) > 0 && f.Nombre == "") {
				t.Fatalf("%s: fila %d sin departamento o sin nombre", c.categoria, f.FilaExcel)
			}
		}
	}
}
