package controller

import (
	"bitsflow/internal/models"
	"bitsflow/salvia/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// entityBranchOption es el DTO mínimo para el dropdown de entidades en el modal proyectar.
type entityBranchOption struct {
	ID    int64  `gorm:"column:entity_branch_id"     json:"id"`
	ICode string `gorm:"column:entity_branch_i_code" json:"icode"`
	Name  string `gorm:"column:entity_branch_name"   json:"name"`
}

// EntityBranchAPIController expone entity_branch como API REST en /api/v1.
type EntityBranchAPIController struct {
	db *gorm.DB
}

func NewEntityBranchAPIController(db *gorm.DB) *EntityBranchAPIController {
	return &EntityBranchAPIController{db: db}
}

func (c *EntityBranchAPIController) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/entity-branches", c.ListByTownCode)
	rg.GET("/entity-branches/:branchId/contact", c.GetContact)
	rg.GET("/entity-branches/:branchId/obligations", c.ListObligationsByBranch)
	rg.GET("/entity-branches/:branchId/usuarios-entidad", c.CountEntityUsers)
	// Ruta aparte y no /entity-branches/by-directory/:id: ese segmento chocaría
	// con el :branchId de la ruta de arriba.
	rg.GET("/entity-branch-by-directory", c.GetByDirectory)
	rg.GET("/directory-user-types", c.ListTiposConUsuario)
	rg.GET("/directory-with-user", c.ListConUsuario)
	// GET /api/v1/competences ya existía en form_controller.go
	// (FormController.ListCompetences, mismo salvia_config.CompetenceOptions)
	// -- registrarlo otra vez acá tumbaba el servidor al arrancar ("handlers
	// are already registered for path '/api/v1/competences'", Gin no admite
	// una ruta duplicada). Encontrado al reiniciar el server para correr las
	// pruebas de Playwright de esta ronda -- ningún test unitario/smoke de
	// servicio lo iba a atrapar porque ninguno pasa por el router real de
	// Gin. El frontend de V3 sigue llamando el mismo path sin cambios: la
	// respuesta es idéntica (mismo CompetenceOptions, con institutions=nil).
}

// branchContactSQL junta la sede con su contacto (salvia.entity_branch_contact),
// que es donde el Directorio guarda teléfono, correo y horario. Una sede
// deshabilitada en el Directorio no devuelve contacto.
const branchContactSQL = `
SELECT eb.entity_branch_name AS branch_name,
       COALESCE(e.entity_name, '') AS organization,
       COALESCE(eb.entity_branch_address, '') AS address,
       COALESCE((SELECT t.town_name FROM security.town t WHERE t.town_code = eb.entity_branch_town_code LIMIT 1), '') AS town,
       COALESCE(d.phone, '') AS phone,
       COALESCE(d.email, '') AS email,
       COALESCE(d.opening_hours, '') AS opening_hours
FROM salvia.entity_branch eb
LEFT JOIN salvia.entity e ON e.entity_id = eb.entity_id
LEFT JOIN salvia.entity_branch_contact d ON d.entity_branch_id = eb.entity_branch_id AND d.active
WHERE eb.entity_branch_id = ?`

type branchContact struct {
	BranchName   string `gorm:"column:branch_name" json:"branchName"`
	Organization string `gorm:"column:organization" json:"organization"`
	Address      string `gorm:"column:address" json:"address"`
	Town         string `gorm:"column:town" json:"town"`
	Phone        string `gorm:"column:phone" json:"phone"`
	Email        string `gorm:"column:email" json:"email"`
	OpeningHours string `gorm:"column:opening_hours" json:"openingHours"`
}

// GetContact devuelve la información de contacto de una sede.
//
//	GET /api/v1/entity-branches/:branchId/contact
func (c *EntityBranchAPIController) GetContact(ctx *gin.Context) {
	if requireSession(ctx) == nil {
		return
	}
	id, err := strconv.ParseInt(ctx.Param("branchId"), 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "branchId inválido"})
		return
	}
	var contacto branchContact
	if err := c.db.WithContext(ctx.Request.Context()).Raw(branchContactSQL, id).Scan(&contacto).Error; err != nil {
		log.Printf("[ERROR] entity-branch contact: id=%d error=%v", id, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	if contacto.BranchName == "" {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "sede no encontrada"})
		return
	}
	ctx.JSON(http.StatusOK, contacto)
}

// CountEntityUsers cuenta los usuarios de Mi Salvia ligados a la sede.
//
//	GET /api/v1/entity-branches/:branchId/usuarios-entidad
func (c *EntityBranchAPIController) CountEntityUsers(ctx *gin.Context) {
	branchID, err := strconv.ParseInt(ctx.Param("branchId"), 10, 64)
	if err != nil || branchID <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "branchId inválido"})
		return
	}
	n, err := service.NewGormEntityUsers(c.db).CountByBranch(ctx.Request.Context(), branchID)
	if err != nil {
		log.Printf("[ERROR] entity-branches/usuarios-entidad: branchId=%d error=%v", branchID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"count": n})
}

// obligationOption es el DTO de una opción del checklist de obligaciones.
type obligationOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ListObligationsByBranch devuelve el catálogo de obligaciones de la organización
// dueña de la sede indicada (resuelve branch → entity_id internamente), con la
// opción "Otra" siempre agregada al final.
//
//	GET /api/v1/entity-branches/:branchId/obligations
func (c *EntityBranchAPIController) ListObligationsByBranch(ctx *gin.Context) {
	branchID := ctx.Param("branchId")
	if branchID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el parámetro 'branchId' es requerido"})
		return
	}

	type obligationRow struct {
		ID    string `gorm:"column:id"`
		Label string `gorm:"column:label"`
	}
	rows := make([]obligationRow, 0)
	err := c.db.WithContext(ctx.Request.Context()).
		Raw(`SELECT eo.id, eo.label
			FROM salvia.entity_obligation eo
			JOIN salvia.entity_branch eb ON eb.entity_id = eo.entity_id
			WHERE eb.entity_branch_id = ? AND eo.deleted_at IS NULL
			ORDER BY eo."order" ASC`, branchID).
		Scan(&rows).Error
	if err != nil {
		log.Printf("[ERROR] entity-branches/obligations: branchId=%q error=%v", branchID, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	options := make([]obligationOption, 0, len(rows)+1)
	for _, r := range rows {
		options = append(options, obligationOption{Value: r.ID, Label: r.Label})
	}
	options = append(options, obligationOption{Value: "otra", Label: "Otra"})

	ctx.JSON(http.StatusOK, options)
}

// ListByTownCode devuelve las sedes del municipio indicado, ordenadas por nombre.
// Soporta filtro opcional por sector de barrera (se mapea al código de entity_sector).
//
// Compara a nivel de municipio (los 5 primeros dígitos del DIVIPOLA): las sedes se
// registran en la cabecera y el formulario pide el centro poblado, así que exigir el
// código completo dejaba el desplegable vacío en todo centro poblado que no fuera ...000.
//
//	GET /api/v1/entity-branches?town_code={townCode}&sector={sector}
func (c *EntityBranchAPIController) ListByTownCode(ctx *gin.Context) {
	townCode := ctx.Query("town_code")
	if townCode == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el parámetro 'town_code' es requerido"})
		return
	}

	// El sector del formulario (y el de otras_instituciones del modal de
	// entidades) se traduce al código de entity.entity_sector. Un sector
	// desconocido no filtra: así no se esconden sedes por un valor nuevo.
	barrierSector := ctx.Query("sector")
	entitySectorCode := models.SectorFormAEntitySector(barrierSector)

	municipio := models.DivipolaMunicipio(townCode)
	log.Printf("[DEBUG] entity-branches: town_code=%q municipio=%q barrierSector=%q entitySectorCode=%q", townCode, municipio, barrierSector, entitySectorCode)

	// Los niveles son excluyentes: se piden las entidades del alcance que se
	// consultó, no la suma de los tres. El nivel viene en la forma del propio
	// código — ver models.DivipolaDepartamental.
	var dondeAplica string
	args := []interface{}{}
	switch {
	case models.EsDivipolaNacional(townCode):
		dondeAplica = `COALESCE(eb.entity_branch_town_code, '') = ''`
	case models.EsDivipolaDepartamental(townCode):
		dondeAplica = `eb.entity_branch_town_code = ?`
		args = append(args, townCode)
	default:
		dondeAplica = `LEFT(eb.entity_branch_town_code, 5) = ?`
		args = append(args, municipio)
	}

	branches := make([]entityBranchOption, 0)
	consulta := `SELECT DISTINCT ON (eb.entity_branch_name)
			eb.entity_branch_id, eb.entity_branch_i_code, eb.entity_branch_name
		FROM salvia.entity_branch eb
		JOIN salvia.entity e ON e.entity_id = eb.entity_id
		WHERE NOT EXISTS (SELECT 1 FROM salvia.entity_branch_contact bc
		                  WHERE bc.entity_branch_id = eb.entity_branch_id AND NOT bc.active)
		  AND ` + dondeAplica
	if entitySectorCode != "" {
		consulta += ` AND e.entity_sector = ?`
		args = append(args, entitySectorCode)
	}
	consulta += ` ORDER BY eb.entity_branch_name ASC, eb.entity_branch_id ASC`

	err := c.db.WithContext(ctx.Request.Context()).Raw(consulta, args...).Scan(&branches).Error
	if err != nil {
		log.Printf("[ERROR] entity-branches: town_code=%q error=%v", townCode, err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	log.Printf("[DEBUG] entity-branches: town_code=%q sector=%q results=%d", townCode, barrierSector, len(branches))
	ctx.JSON(http.StatusOK, branches)
}
