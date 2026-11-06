package controller

import (
	"log"
	"net/http"
	"strings"

	"bitsflow/internal/models"

	"github.com/gin-gonic/gin"
)

// entidadDeTipoDirectorio traduce el tipo del Directorio al nombre de la entidad
// en la hoja 4. Incluye las alcaldías, que la migración de sedes sí excluye: allá
// se saltan para no duplicar las 1121 que ya existen, pero acá hay que poder
// encontrarlas.
func entidadDeTipoDirectorio(tipo string) string {
	if tipo == models.DirectoryTypeAlcaldia {
		return entidadAlcaldias
	}
	return entidadPorTipoDirectorio[tipo]
}

// Las columnas van con etiqueta explícita, como en entityBranchOption: GORM
// deriva "i_code" del campo ICode y no casaría con el alias del SELECT.
// ListTiposConUsuario devuelve los tipos del Directorio a los que se les puede
// crear usuario, para que la pantalla no ofrezca el botón en una clínica o una
// línea de emergencia y el usuario se entere apenas al hacer clic.
//
// Va por API y no por la plantilla porque el mapa vive en este paquete y el
// facade no lo puede importar sin crear un ciclo.
//
//	GET /api/v1/directory-user-types
func (c *EntityBranchAPIController) ListTiposConUsuario(ctx *gin.Context) {
	tipos := make([]string, 0, len(entidadPorTipoDirectorio)+1)
	tipos = append(tipos, models.DirectoryTypeAlcaldia)
	for tipo := range entidadPorTipoDirectorio {
		tipos = append(tipos, tipo)
	}
	ctx.JSON(http.StatusOK, tipos)
}

type sedeDeDirectorio struct {
	ICode       string `gorm:"column:icode"       json:"icode"`
	BranchName  string `gorm:"column:branch_name" json:"branchName"`
	EntityName  string `gorm:"column:entity_name" json:"entityName"`
	TownCode    string `gorm:"column:town_code"   json:"townCode"`
	RoleEtICode string `gorm:"-"                  json:"roleEtICode"`
}

// GetByDirectory resuelve qué sede de salvia.entity_branch corresponde a un
// registro del Directorio de Entidades, para poder crear ahí el usuario de esa
// entidad. Devuelve además el icode del rol entidad, que el formulario necesita.
//
// Resuelve por dos caminos porque las sedes no vienen todas de la misma fuente:
// las 152 que salieron del Directorio llevan el id del registro como icode, pero
// las 1121 alcaldías se generaron aparte y hay que buscarlas por entidad y
// municipio.
//
//	GET /api/v1/entity-branch-by-directory?directoryId={id}
func (c *EntityBranchAPIController) GetByDirectory(ctx *gin.Context) {
	directoryID := strings.TrimSpace(ctx.Query("directoryId"))
	if directoryID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el parámetro 'directoryId' es requerido"})
		return
	}
	db := c.db.WithContext(ctx.Request.Context())

	const selectSede = `SELECT eb.entity_branch_i_code AS icode, eb.entity_branch_name AS branch_name,
	                           e.entity_name AS entity_name, eb.entity_branch_town_code AS town_code
	                    FROM salvia.entity_branch eb
	                    JOIN salvia.entity e ON e.entity_id = eb.entity_id `

	var sede sedeDeDirectorio
	err := db.Raw(selectSede+`WHERE eb.entity_branch_i_code = ?`, directoryID).Scan(&sede).Error
	if err != nil {
		log.Printf("[ERROR] entity-branches/by-directory: id=%q error=%v", directoryID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	if sede.ICode == "" {
		type filaDirectorio struct {
			Tipo     string `gorm:"column:type"`
			TownCode string `gorm:"column:town_code"`
		}
		var fila filaDirectorio
		err = db.Raw(`
			SELECT d.type,
			       COALESCE(NULLIF(TRIM(d.town_i_code), ''),
			                (SELECT MIN(t.town_code) FROM security.town t WHERE t.city_id = c.city_id)) AS town_code
			FROM salvia.directories d
			JOIN security.city c ON c.city_i_code = d.city_id
			WHERE d.id = ?`, directoryID).Scan(&fila).Error
		if err != nil {
			log.Printf("[ERROR] entity-branches/by-directory: id=%q error=%v", directoryID, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		if fila.Tipo == "" {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "no existe ese registro en el Directorio de Entidades"})
			return
		}

		nombreEntidad := entidadDeTipoDirectorio(fila.Tipo)
		if nombreEntidad == "" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "el tipo " + models.DirectoryTypeLabels[fila.Tipo] + " no corresponde a ninguna entidad, así que no se le puede crear usuario",
			})
			return
		}
		if alias, ok := nombreEnBase[nombreEntidad]; ok {
			nombreEntidad = alias
		}
		if strings.TrimSpace(fila.TownCode) == "" {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "el registro no tiene municipio resuelto"})
			return
		}

		err = db.Raw(selectSede+`WHERE e.entity_name = ? AND LEFT(eb.entity_branch_town_code, 5) = LEFT(?, 5)
		                         ORDER BY eb.entity_branch_name ASC LIMIT 1`, nombreEntidad, fila.TownCode).
			Scan(&sede).Error
		if err != nil {
			log.Printf("[ERROR] entity-branches/by-directory: id=%q error=%v", directoryID, err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		if sede.ICode == "" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "no hay sede de " + nombreEntidad + " registrada en ese municipio",
			})
			return
		}
	}

	db.Raw(`SELECT role_i_code FROM security.role WHERE role_code = 'et' LIMIT 1`).Scan(&sede.RoleEtICode)
	if sede.RoleEtICode == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no existe el rol entidad en la base"})
		return
	}

	ctx.JSON(http.StatusOK, sede)
}
