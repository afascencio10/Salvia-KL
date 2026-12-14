package controller

import (
	"log"
	"net/http"
	"strings"

	"bitsflow/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

// ListConUsuario devuelve los ids del Directorio cuya sede ya tiene usuario, para
// que la pantalla no ofrezca crear otro.
//
//	GET /api/v1/directory-with-user
func (c *EntityBranchAPIController) ListConUsuario(ctx *gin.Context) {
	ids := []string{}
	err := c.db.WithContext(ctx.Request.Context()).Raw(`
		SELECT eb.entity_branch_i_code FROM salvia.entity_branch eb
		JOIN salvia.entity_branch_contact bc ON bc.entity_branch_id = eb.entity_branch_id
		WHERE EXISTS (SELECT 1 FROM security.general_user gu WHERE gu.entity_branch_id = eb.entity_branch_id)`).Scan(&ids).Error
	if err != nil {
		log.Printf("[ERROR] directory-with-user: error=%v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}
	ctx.JSON(http.StatusOK, ids)
}

// sedeResuelta es la sede que corresponde a un registro del Directorio, exista
// ya en salvia.entity_branch o haya que crearla.
type sedeResuelta struct {
	ICode      string
	BranchName string
	EntityName string
	EntityID   int64
	TownCode   string
	Address    string
	Latitude   *float64
	Longitude  *float64
	Existe     bool
}

// resolverSedeDeDirectorio busca la sede de un registro del Directorio sin
// escribir nada. El id del registro es el icode de la sede, así que la sede
// siempre existe. Devuelve un código HTTP distinto de cero y un mensaje cuando no
// se puede resolver.
func resolverSedeDeDirectorio(db *gorm.DB, directoryID string) (sedeResuelta, int, string) {
	var fila struct {
		ICode      string   `gorm:"column:icode"`
		BranchName string   `gorm:"column:branch_name"`
		TownCode   string   `gorm:"column:town_code"`
		Address    string   `gorm:"column:address"`
		Latitude   *float64 `gorm:"column:latitude"`
		Longitude  *float64 `gorm:"column:longitude"`
		EntityID   int64    `gorm:"column:entity_id"`
		EntityName string   `gorm:"column:entity_name"`
		Tipo       string   `gorm:"column:type"`
	}
	err := db.Raw(`
		SELECT eb.entity_branch_i_code AS icode, eb.entity_branch_name AS branch_name,
		       COALESCE(eb.entity_branch_town_code, '') AS town_code, eb.entity_branch_address AS address,
		       eb.entity_branch_latitude AS latitude, eb.entity_branch_longitude AS longitude,
		       e.entity_id, e.entity_name, bc.type
		FROM salvia.entity_branch eb
		JOIN salvia.entity e ON e.entity_id = eb.entity_id
		JOIN salvia.entity_branch_contact bc ON bc.entity_branch_id = eb.entity_branch_id
		WHERE eb.entity_branch_i_code = ?`, directoryID).Scan(&fila).Error
	if err != nil {
		log.Printf("[ERROR] sede-de-directorio: id=%q error=%v", directoryID, err)
		return sedeResuelta{}, http.StatusInternalServerError, "error interno del servidor"
	}
	if fila.ICode == "" {
		return sedeResuelta{}, http.StatusNotFound, "no existe ese registro en el Directorio de Entidades"
	}
	tipo := strings.ToUpper(strings.TrimSpace(fila.Tipo))
	if entidadDeTipoDirectorio(tipo) == "" {
		return sedeResuelta{}, http.StatusNotFound,
			"el tipo " + models.DirectoryTypeLabels[tipo] + " no corresponde a ninguna entidad, así que no se le puede crear usuario"
	}
	return sedeResuelta{
		ICode: fila.ICode, BranchName: fila.BranchName, EntityName: fila.EntityName, EntityID: fila.EntityID,
		TownCode: fila.TownCode, Address: fila.Address, Latitude: fila.Latitude, Longitude: fila.Longitude, Existe: true,
	}, 0, ""
}

// rolEntidadICode devuelve el icode del rol entidad, o vacío si no existe.
func rolEntidadICode(db *gorm.DB) string {
	var icode string
	db.Raw(`SELECT role_i_code FROM security.role WHERE role_code = 'et' LIMIT 1`).Scan(&icode)
	return icode
}

// sedeDeDirectorio es lo que la pantalla necesita para mostrar y confirmar la
// sede antes de crear el usuario.
type sedeDeDirectorio struct {
	ICode       string `json:"icode"`
	BranchName  string `json:"branchName"`
	EntityName  string `json:"entityName"`
	TownCode    string `json:"townCode"`
	RoleEtICode string `json:"roleEtICode"`
	SeCreara    bool   `json:"seCreara"`
}

// GetByDirectory resuelve qué sede corresponde a un registro del Directorio de
// Entidades, para poder crear ahí el usuario de esa entidad. No escribe nada:
// "seCreara" avisa cuando la sede todavía no existe y se creará junto con el
// usuario. Devuelve además el icode del rol entidad.
//
//	GET /api/v1/entity-branch-by-directory?directoryId={id}
func (c *EntityBranchAPIController) GetByDirectory(ctx *gin.Context) {
	directoryID := strings.TrimSpace(ctx.Query("directoryId"))
	if directoryID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el parámetro 'directoryId' es requerido"})
		return
	}
	db := c.db.WithContext(ctx.Request.Context())

	sede, status, msg := resolverSedeDeDirectorio(db, directoryID)
	if status != 0 {
		ctx.JSON(status, gin.H{"error": msg})
		return
	}
	rol := rolEntidadICode(db)
	if rol == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no existe el rol entidad en la base"})
		return
	}

	ctx.JSON(http.StatusOK, sedeDeDirectorio{
		ICode: sede.ICode, BranchName: sede.BranchName, EntityName: sede.EntityName,
		TownCode: sede.TownCode, RoleEtICode: rol, SeCreara: !sede.Existe,
	})
}
