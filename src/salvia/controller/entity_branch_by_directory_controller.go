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
// que la pantalla no ofrezca crear otro. Las alcaldías se cruzan por municipio,
// igual que en resolverSedeDeDirectorio.
//
//	GET /api/v1/directory-with-user
func (c *EntityBranchAPIController) ListConUsuario(ctx *gin.Context) {
	ids := []string{}
	err := c.db.WithContext(ctx.Request.Context()).Raw(`
		SELECT d.id FROM salvia.directories d
		WHERE d.type <> ? AND EXISTS (
			SELECT 1 FROM salvia.entity_branch eb
			JOIN security.general_user gu ON gu.entity_branch_id = eb.entity_branch_id
			WHERE eb.entity_branch_i_code = d.id)
		UNION
		SELECT d.id FROM salvia.directories d
		JOIN security.city c ON c.city_i_code = d.city_id
		WHERE d.type = ? AND EXISTS (
			SELECT 1 FROM salvia.entity_branch eb
			JOIN salvia.entity e ON e.entity_id = eb.entity_id AND e.entity_name = ?
			JOIN security.general_user gu ON gu.entity_branch_id = eb.entity_branch_id
			WHERE LEFT(eb.entity_branch_town_code, 5) = LEFT(COALESCE(NULLIF(TRIM(d.town_i_code), ''),
				(SELECT MIN(t.town_code) FROM security.town t WHERE t.city_id = c.city_id)), 5))`,
		models.DirectoryTypeAlcaldia, models.DirectoryTypeAlcaldia, entidadAlcaldias).Scan(&ids).Error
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

type filaSede struct {
	ICode      string `gorm:"column:icode"`
	BranchName string `gorm:"column:branch_name"`
	TownCode   string `gorm:"column:town_code"`
}

// resolverSedeDeDirectorio busca la sede de un registro del Directorio sin
// escribir nada. Devuelve un código HTTP distinto de cero y un mensaje cuando no
// se puede resolver.
//
// Las alcaldías se buscan por entidad y municipio: sus 1121 sedes se generaron
// aparte y no llevan el id del registro. Para el resto la sede es la que tiene
// por icode el id del registro; si todavía no existe se devuelve la que habría que
// crear, y no la de otra oficina de la misma entidad en ese municipio: ligar a un
// usuario a una sede ajena es peor que no poder crearlo.
func resolverSedeDeDirectorio(db *gorm.DB, directoryID string) (sedeResuelta, int, string) {
	type filaDirectorio struct {
		Nombre    string   `gorm:"column:name"`
		Address   string   `gorm:"column:address"`
		Tipo      string   `gorm:"column:type"`
		TownCode  string   `gorm:"column:town_code"`
		Latitude  *float64 `gorm:"column:latitude"`
		Longitude *float64 `gorm:"column:longitude"`
	}
	var fila filaDirectorio
	err := db.Raw(`
		SELECT d.name, d.address, d.type, d.latitude, d.longitude,
		       COALESCE(NULLIF(TRIM(d.town_i_code), ''),
		                (SELECT MIN(t.town_code) FROM security.town t WHERE t.city_id = c.city_id)) AS town_code
		FROM salvia.directories d
		JOIN security.city c ON c.city_i_code = d.city_id
		WHERE d.id = ?`, directoryID).Scan(&fila).Error
	if err != nil {
		log.Printf("[ERROR] sede-de-directorio: id=%q error=%v", directoryID, err)
		return sedeResuelta{}, http.StatusInternalServerError, "error interno del servidor"
	}
	if fila.Tipo == "" {
		return sedeResuelta{}, http.StatusNotFound, "no existe ese registro en el Directorio de Entidades"
	}

	tipo := strings.ToUpper(strings.TrimSpace(fila.Tipo))
	nombreEntidad := entidadDeTipoDirectorio(tipo)
	if nombreEntidad == "" {
		return sedeResuelta{}, http.StatusNotFound,
			"el tipo " + models.DirectoryTypeLabels[tipo] + " no corresponde a ninguna entidad, así que no se le puede crear usuario"
	}
	if alias, ok := nombreEnBase[nombreEntidad]; ok {
		nombreEntidad = alias
	}
	if strings.TrimSpace(fila.TownCode) == "" {
		return sedeResuelta{}, http.StatusNotFound, "el registro no tiene municipio resuelto"
	}

	type filaEntidad struct {
		EntityID   int64  `gorm:"column:entity_id"`
		EntityName string `gorm:"column:entity_name"`
	}
	var entidades []filaEntidad
	if err := db.Raw(`SELECT entity_id, entity_name FROM salvia.entity`).Scan(&entidades).Error; err != nil {
		log.Printf("[ERROR] sede-de-directorio: id=%q error=%v", directoryID, err)
		return sedeResuelta{}, http.StatusInternalServerError, "error interno del servidor"
	}
	sede := sedeResuelta{
		TownCode:  fila.TownCode,
		Address:   fila.Address,
		Latitude:  fila.Latitude,
		Longitude: fila.Longitude,
	}
	for _, e := range entidades {
		if claveNombre(e.EntityName) == claveNombre(nombreEntidad) {
			sede.EntityID, sede.EntityName = e.EntityID, e.EntityName
			break
		}
	}
	if sede.EntityID == 0 {
		return sedeResuelta{}, http.StatusNotFound,
			"la entidad " + nombreEntidad + " no existe en la base: falta correr la migración entidades-acciones"
	}

	var existente filaSede
	const selectSede = `SELECT eb.entity_branch_i_code AS icode, eb.entity_branch_name AS branch_name,
	                           eb.entity_branch_town_code AS town_code
	                    FROM salvia.entity_branch eb `
	if tipo == models.DirectoryTypeAlcaldia {
		err = db.Raw(selectSede+`WHERE eb.entity_id = ? AND LEFT(eb.entity_branch_town_code, 5) = LEFT(?, 5)
		                         ORDER BY eb.entity_branch_name ASC LIMIT 1`, sede.EntityID, fila.TownCode).Scan(&existente).Error
	} else {
		err = db.Raw(selectSede+`WHERE eb.entity_branch_i_code = ?`, directoryID).Scan(&existente).Error
	}
	if err != nil {
		log.Printf("[ERROR] sede-de-directorio: id=%q error=%v", directoryID, err)
		return sedeResuelta{}, http.StatusInternalServerError, "error interno del servidor"
	}

	switch {
	case existente.ICode != "":
		sede.ICode, sede.BranchName, sede.TownCode, sede.Existe = existente.ICode, existente.BranchName, existente.TownCode, true
	case tipo == models.DirectoryTypeAlcaldia:
		return sedeResuelta{}, http.StatusNotFound, "no hay sede de " + sede.EntityName + " registrada en ese municipio"
	default:
		sede.ICode = directoryID
		sede.BranchName = recortaTexto(fila.Nombre, maxTextoSede)
	}
	return sede, 0, ""
}

// crearSedeDeDirectorio inserta la sede de un registro que todavía no la tiene,
// con el id del registro como icode: es el mismo contrato de la migración de sedes
// del Directorio, así que volver a correrla la reconoce y no la duplica.
func crearSedeDeDirectorio(db *gorm.DB, sede sedeResuelta) error {
	direccion := recortaTexto(sede.Address, maxTextoSede)
	if direccion == "" {
		direccion = direccionSinRegistrar
	}
	return db.Exec(`
		INSERT INTO salvia.entity_branch
			(entity_branch_i_code, entity_branch_creation_date, entity_branch_update_date,
			 entity_branch_name, entity_branch_description, entity_branch_address,
			 entity_branch_latitude, entity_branch_longitude,
			 entity_branch_town_code, entity_id, entity_branch_source)
		VALUES (?, now(), now(), ?, ?, ?, ?, ?, ?, ?, 's')`,
		sede.ICode, sede.BranchName, sede.BranchName, direccion,
		sede.Latitude, sede.Longitude, sede.TownCode, sede.EntityID).Error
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
