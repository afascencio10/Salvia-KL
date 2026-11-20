package seed

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"regexp"

	"bitsflow/internal/models"

	"gorm.io/gorm"
)

// Una migración es un archivo AAAAMMDD_tema.sql, idempotente (IF NOT EXISTS,
// WHERE NOT EXISTS). EnsureMigraciones las aplica al arrancar, en orden de nombre.
var (
	nombreMigracion = regexp.MustCompile(`^\d{8}_.+\.sql$`)
	comentarioSQL   = regexp.MustCompile(`(?m)--.*$`)
	// El archivo trae su propio BEGIN/COMMIT para psql; aquí lo reemplaza la
	// transacción de GORM, así que se quitan solo las líneas que son únicamente eso.
	controlTx = regexp.MustCompile(`(?im)^[ \t]*(BEGIN|COMMIT)[ \t]*;[ \t]*\r?$`)
	// Nada que borre se aplica solo: eso se corre a mano, con respaldo.
	destructivo = regexp.MustCompile(`(?i)\b(DROP|TRUNCATE|DELETE\s+FROM)\b`)
)

// lockMigraciones evita que dos instancias que arrancan a la vez apliquen lo mismo.
const lockMigraciones = 7482011

// preparaMigracion valida el archivo y devuelve el SQL listo para ejecutar.
func preparaMigracion(nombre, sql string) (string, error) {
	if destructivo.MatchString(comentarioSQL.ReplaceAllString(sql, "")) {
		return "", fmt.Errorf("%s: trae DROP, TRUNCATE o DELETE; esa migración se corre a mano", nombre)
	}
	return controlTx.ReplaceAllString(sql, ""), nil
}

// EnsureMigraciones aplica las migraciones de dir que todavía no se hayan
// aplicado con ese contenido (huella en salvia.data_load). Cada archivo corre en
// una sola transacción: o queda completo o no cambia nada. Con un tope de 5 s para
// conseguir un bloqueo y 2 min por sentencia, una tabla ocupada hace fallar la
// migración (se reintenta en el próximo arranque) en vez de frenar la aplicación.
// Si falla una, no se aplican las siguientes: pueden depender de ella.
// Devuelve los nombres de las que aplicó.
func EnsureMigraciones(db *gorm.DB, fsys fs.FS, dir string) ([]string, error) {
	entradas, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	// Corre antes que el AutoMigrate del arranque, así que crea su propio registro.
	if err := db.AutoMigrate(&models.DataLoad{}); err != nil {
		return nil, fmt.Errorf("creando salvia.data_load: %w", err)
	}
	var aplicadas []string
	for _, e := range entradas {
		if e.IsDir() || !nombreMigracion.MatchString(e.Name()) {
			continue
		}
		raw, err := fs.ReadFile(fsys, dir+"/"+e.Name())
		if err != nil {
			return aplicadas, err
		}
		sql, err := preparaMigracion(e.Name(), string(raw))
		if err != nil {
			return aplicadas, err
		}
		suma := sha256.Sum256(raw)
		huella := hex.EncodeToString(suma[:])
		clave := "migracion_" + e.Name()

		hecha := false
		err = db.Transaction(func(tx *gorm.DB) error {
			var libre bool
			if err := tx.Raw(`SELECT pg_try_advisory_xact_lock(?)`, lockMigraciones).Scan(&libre).Error; err != nil {
				return err
			}
			if !libre {
				return nil // otra instancia la está aplicando
			}
			var igual int64
			if err := tx.Raw(`SELECT COUNT(*) FROM salvia.data_load WHERE nombre = ? AND checksum = ?`, clave, huella).
				Scan(&igual).Error; err != nil {
				return err
			}
			if igual > 0 {
				return nil
			}
			if err := tx.Exec(`SET LOCAL lock_timeout = '5s'`).Error; err != nil {
				return err
			}
			if err := tx.Exec(`SET LOCAL statement_timeout = '120s'`).Error; err != nil {
				return err
			}
			if err := tx.Exec(sql).Error; err != nil {
				return err
			}
			hecha = true
			return tx.Exec(`INSERT INTO salvia.data_load (nombre, checksum, filas, aplicado_en) VALUES (?, ?, 0, now())
				ON CONFLICT (nombre) DO UPDATE SET checksum = EXCLUDED.checksum, aplicado_en = now()`, clave, huella).Error
		})
		if err != nil {
			return aplicadas, fmt.Errorf("migración %s: %w", e.Name(), err)
		}
		if hecha {
			log.Printf("[INFO] migración %s aplicada", e.Name())
			aplicadas = append(aplicadas, e.Name())
		}
	}
	return aplicadas, nil
}
