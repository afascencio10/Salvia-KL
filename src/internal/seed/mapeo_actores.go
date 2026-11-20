package seed

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"bitsflow/internal/models"

	"gorm.io/gorm"
)

// Los CSV son los del paquete «BD consolidada mapeo de actores». Para cargar uno
// nuevo o una versión corregida: reemplazar el archivo (o agregarlo y listarlo en
// mapeoCategorias) y desplegar. El arranque lo detecta por su huella.
//
//go:embed mapeo_actores/*.csv
var mapeoFS embed.FS

type mapeoCategoria struct {
	categoria string
	archivo   string
	nombre    []string // primera columna con texto; vacío si la hoja no tiene un nombre único
	municipio string
	telefono  string
	correo    string
}

// Rutas de atención territorial no está: ya vive en el Directorio de Entidades.
var mapeoCategorias = []mapeoCategoria{
	{"cooperacion", "cooperacion.csv", []string{"nombre_de_la_agencia_organizacion_internacional"},
		"municipio_municipios_de_accion", "contacto_entidad_telefono_fijo_celular", "e_mail_del_punto_focal_de"},
	{"osc_obc", "osc_obc.csv", []string{"nombre_de_la_organizacion"},
		"municipio_municipios_de_accion", "contacto_entidad_telefono_fijo_celular", "e_mail_del_punto_focal_de"},
	{"estabilizacion", "estabilizacion.csv", []string{"nombre_del_programa_oferta"},
		"municipio_localidad", "contacto_telefono", "contacto_correo"},
	{"medidas_emergencia", "medidas_emergencia.csv", nil,
		"municipio_localidad", "contacto_telefono", "contacto_correo"},
}

// parseMapeo convierte un CSV del paquete en filas listas para guardar.
func parseMapeo(c mapeoCategoria, raw []byte) ([]models.MapeoActor, error) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: leyendo el encabezado: %w", c.archivo, err)
	}
	var filas []models.MapeoActor
	for n := 2; ; n++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: fila %d: %w", c.archivo, n, err)
		}
		datos := map[string]string{}
		for i, h := range header {
			if i < len(rec) && h != "id" && strings.TrimSpace(rec[i]) != "" {
				datos[h] = strings.TrimSpace(rec[i])
			}
		}
		fila, err := strconv.Atoi(datos["fila_excel"])
		if err != nil || datos["archivo_origen"] == "" {
			return nil, fmt.Errorf("%s: fila %d sin archivo_origen o fila_excel", c.archivo, n)
		}
		nombre := ""
		for _, col := range c.nombre {
			if nombre = datos[col]; nombre != "" {
				break
			}
		}
		js, err := json.Marshal(datos)
		if err != nil {
			return nil, err
		}
		filas = append(filas, models.MapeoActor{
			Categoria: c.categoria, ArchivoOrigen: datos["archivo_origen"], HojaOrigen: datos["hoja_origen"],
			FilaExcel: fila, Departamento: datos["departamento_carpeta"], Municipio: datos[c.municipio],
			Nombre: nombre, Telefono: datos[c.telefono], Correo: datos[c.correo], Datos: string(js),
		})
	}
	return filas, nil
}

// EnsureMapeoActores carga al arrancar los CSV del Mapeo de actores en
// salvia.mapeo_actores. Idempotente: un archivo que no cambió (misma huella en
// salvia.data_load) no se toca, y uno corregido actualiza sus filas por su fila de
// origen. Devuelve cuántas filas escribió.
func EnsureMapeoActores(db *gorm.DB) (int, error) {
	total := 0
	for _, c := range mapeoCategorias {
		raw, err := mapeoFS.ReadFile("mapeo_actores/" + c.archivo)
		if err != nil {
			return total, err
		}
		suma := sha256.Sum256(raw)
		huella := hex.EncodeToString(suma[:])

		var igual int64
		if err := db.Raw(`SELECT COUNT(*) FROM salvia.data_load WHERE nombre = ? AND checksum = ?`,
			"mapeo_actores_"+c.categoria, huella).Scan(&igual).Error; err != nil {
			return total, fmt.Errorf("consultando la carga de %s: %w", c.categoria, err)
		}
		if igual > 0 {
			continue
		}

		filas, err := parseMapeo(c, raw)
		if err != nil {
			return total, err
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			for ini := 0; ini < len(filas); ini += 200 {
				fin := min(ini+200, len(filas))
				marcas := make([]string, 0, fin-ini)
				args := make([]interface{}, 0, (fin-ini)*10)
				for _, f := range filas[ini:fin] {
					marcas = append(marcas, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb)")
					args = append(args, f.Categoria, f.ArchivoOrigen, f.HojaOrigen, f.FilaExcel, f.Departamento,
						f.Municipio, f.Nombre, f.Telefono, f.Correo, f.Datos)
				}
				if err := tx.Exec(`INSERT INTO salvia.mapeo_actores
					(categoria, archivo_origen, hoja_origen, fila_excel, departamento, municipio, nombre, telefono, correo, datos)
					VALUES `+strings.Join(marcas, ", ")+`
					ON CONFLICT (categoria, archivo_origen, hoja_origen, fila_excel) DO UPDATE SET
						departamento = EXCLUDED.departamento, municipio = EXCLUDED.municipio, nombre = EXCLUDED.nombre,
						telefono = EXCLUDED.telefono, correo = EXCLUDED.correo, datos = EXCLUDED.datos, updated_at = now()`,
					args...).Error; err != nil {
					return err
				}
			}
			return tx.Exec(`INSERT INTO salvia.data_load (nombre, checksum, filas, aplicado_en) VALUES (?, ?, ?, now())
				ON CONFLICT (nombre) DO UPDATE SET checksum = EXCLUDED.checksum, filas = EXCLUDED.filas, aplicado_en = now()`,
				"mapeo_actores_"+c.categoria, huella, len(filas)).Error
		})
		if err != nil {
			return total, fmt.Errorf("cargando %s: %w", c.categoria, err)
		}
		total += len(filas)
	}
	return total, nil
}
