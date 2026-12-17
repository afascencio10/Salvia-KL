package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Sedes con código uuid o gs-…, las creadas desde el Directorio o desde «Otra», que nadie usa:
// sin casos, momentos ni oficios. Las del registro nacional (IPS, comisarías…) tienen otros
// códigos y las que ya están en uso se conservan; las dos pierden solo el contacto.
const sedesPropiasDelDirectorio = `(eb.entity_branch_i_code ~ '^[0-9a-f]{8}-[0-9a-f]{4}-' OR eb.entity_branch_i_code LIKE 'gs-%')
	AND NOT EXISTS (SELECT 1 FROM salvia.case_owner x WHERE x.entity_branch_id = eb.entity_branch_id)
	AND NOT EXISTS (SELECT 1 FROM salvia.moment x WHERE x.moment_entity_branch = eb.entity_branch_id)
	AND NOT EXISTS (SELECT 1 FROM salvia.entity_letter x WHERE x.entity_branch_id = eb.entity_branch_id)`

type borrarDirectorioResult struct {
	Aplicado            bool `json:"aplicado"`
	EnElDirectorio      int  `json:"enElDirectorio"`
	SedesABorrar        int  `json:"sedesABorrar"`
	SoloPierdenContacto int  `json:"soloPierdenContacto"` // en uso o del registro nacional
}

// BorrarDirectorioPrueba (POST /api/v1/admin/migrate/borrar-directorio-prueba) quita del
// Directorio las entidades de prueba: borra las sedes con contacto y código propio y deja sin
// contacto el resto. Simula por defecto; ?aplicar=true borra, tras guardar un respaldo en
// salvia.entity_branch_respaldo_20261214.
func (c *MigrateController) BorrarDirectorioPrueba(ctx *gin.Context) {
	aplicar := ctx.Query("aplicar") == "true"
	res := borrarDirectorioResult{Aplicado: aplicar}
	err := c.db.WithContext(ctx.Request.Context()).Transaction(func(db *gorm.DB) error {
		if err := db.Raw(`
			SELECT count(*) AS total,
			       count(*) FILTER (WHERE `+sedesPropiasDelDirectorio+`) AS a_borrar
			FROM salvia.entity_branch eb JOIN salvia.entity_branch_contact c USING (entity_branch_id)`).
			Row().Scan(&res.EnElDirectorio, &res.SedesABorrar); err != nil {
			return err
		}
		res.SoloPierdenContacto = res.EnElDirectorio - res.SedesABorrar
		if !aplicar {
			return nil
		}
		if err := db.Exec(`
			CREATE TABLE IF NOT EXISTS salvia.entity_branch_respaldo_20261214 AS
			SELECT eb.*, c.phone, c.email, c.opening_hours, c.type AS contact_type,
			       c.sector AS contact_sector, c.active AS contact_active
			FROM salvia.entity_branch eb JOIN salvia.entity_branch_contact c USING (entity_branch_id)`).Error; err != nil {
			return err
		}
		if err := db.Exec(`
			DELETE FROM salvia.entity_branch eb
			WHERE eb.entity_branch_id IN (SELECT entity_branch_id FROM salvia.entity_branch_contact)
			  AND ` + sedesPropiasDelDirectorio).Error; err != nil {
			return err
		}
		return db.Exec(`DELETE FROM salvia.entity_branch_contact`).Error
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se borró nada: " + err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}
