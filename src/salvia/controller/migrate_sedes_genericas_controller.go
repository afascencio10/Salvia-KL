package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"bitsflow/internal/models"
	salvia_config "bitsflow/salvia/config"

	"github.com/gin-gonic/gin"
)

type sedeGenericaOmitida struct {
	Entidad string `json:"entidad"`
	Motivo  string `json:"motivo"`
}

type sedesGenericasResult struct {
	NacionalesCreadas         int                   `json:"nacionalesCreadas"`
	NacionalesYaExistian      int                   `json:"nacionalesYaExistian"`
	DepartamentalesCreadas    int                   `json:"departamentalesCreadas"`
	DepartamentalesYaExistian int                   `json:"departamentalesYaExistian"`
	Omitidas                  []sedeGenericaOmitida `json:"omitidas,omitempty"`
	Errores                   []string              `json:"errores,omitempty"`
	DryRun                    bool                  `json:"dryRun"`
}

// errSedeYaExiste distingue "ya estaba" de un fallo real al insertar.
var errSedeYaExiste = errors.New("la sede ya existe")

// icodeSedeGenerica arma un identificador estable por entidad y territorio, para
// que volver a correr la migración reconozca lo que ya creó.
func icodeSedeGenerica(entityID int64, sufijo string) string {
	return "Generica" + sufijo + "-" + strconv.FormatInt(entityID, 10)
}

// MigrateSedesGenericas crea las sedes de alcance nacional y departamental que
// la hoja 4 declara en su columna "Alcance territorial".
//
// Hasta ahora toda sede era municipal, así que entidades como las gobernaciones
// o los ministerios no se podían seleccionar en ningún municipio. El alcance se
// guarda en la forma del propio DIVIPOLA — ver models.DivipolaDepartamental — y
// no en una columna nueva.
//
// Es idempotente: el icode se deriva de la entidad y el territorio.
//
//	POST /api/v1/admin/migrate/sedes-genericas?dry_run=true
func (c *MigrateController) MigrateSedesGenericas(ctx *gin.Context) {
	dryRun := ctx.Query("dry_run") == "true"
	res := sedesGenericasResult{DryRun: dryRun}
	db := c.db.WithContext(ctx.Request.Context())

	type entidadFila struct {
		EntityID   int64  `gorm:"column:entity_id"`
		EntityName string `gorm:"column:entity_name"`
	}
	var existentes []entidadFila
	if err := db.Raw(`SELECT entity_id, entity_name FROM salvia.entity`).Scan(&existentes).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error listando entidades: " + err.Error()})
		return
	}
	idPorClave := make(map[string]int64, len(existentes))
	for _, e := range existentes {
		idPorClave[claveNombre(e.EntityName)] = e.EntityID
	}

	type departamentoFila struct {
		Code string `gorm:"column:department_code"`
		Name string `gorm:"column:department_name"`
	}
	var departamentos []departamentoFila
	if err := db.Raw(`SELECT department_code, department_name FROM security.department
	                  ORDER BY department_name`).Scan(&departamentos).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error listando departamentos: " + err.Error()})
		return
	}

	crear := func(icode, nombre, townCode string, entityID int64) error {
		var existe int64
		db.Raw(`SELECT COUNT(*) FROM salvia.entity_branch WHERE entity_branch_i_code = ?`, icode).Scan(&existe)
		if existe > 0 {
			return errSedeYaExiste
		}
		if dryRun {
			return nil
		}
		return db.Exec(`
			INSERT INTO salvia.entity_branch
				(entity_branch_i_code, entity_branch_creation_date, entity_branch_update_date,
				 entity_branch_name, entity_branch_description, entity_branch_address,
				 entity_branch_town_code, entity_id, entity_branch_source)
			VALUES (?, now(), now(), ?, ?, ?, ?, ?, 's')`,
			icode, nombre, nombre, direccionSinRegistrar, townCode, entityID).Error
	}

	for _, entidad := range salvia_config.EntidadesAcciones {
		niveles, _ := salvia_config.NivelesDeAlcance(entidad.AlcanceExcel)
		if len(niveles) == 0 {
			res.Omitidas = append(res.Omitidas, sedeGenericaOmitida{
				Entidad: entidad.Nombre,
				Motivo:  "su alcance \"" + entidad.AlcanceExcel + "\" no es un nivel del DIVIPOLA",
			})
			continue
		}

		clave := claveNombre(entidad.Nombre)
		if alias, ok := nombreEnBase[entidad.Nombre]; ok {
			clave = claveNombre(alias)
		}
		entityID, hay := idPorClave[clave]
		if !hay {
			res.Omitidas = append(res.Omitidas, sedeGenericaOmitida{
				Entidad: entidad.Nombre,
				Motivo:  "la entidad no existe: corre antes entidades-acciones",
			})
			continue
		}

		for _, nivel := range niveles {
			switch nivel {
			case salvia_config.AlcanceNacional:
				err := crear(icodeSedeGenerica(entityID, "Nacional"),
					entidad.Nombre+" (nacional)", models.DivipolaNacional, entityID)
				switch {
				case err == errSedeYaExiste:
					res.NacionalesYaExistian++
				case err != nil:
					res.Errores = append(res.Errores, entidad.Nombre+" nacional: "+err.Error())
				default:
					res.NacionalesCreadas++
				}

			case salvia_config.AlcanceDepartamental:
				for _, d := range departamentos {
					code := strings.TrimSpace(d.Code)
					if code == "" {
						continue
					}
					err := crear(icodeSedeGenerica(entityID, "Dep"+code),
						entidad.Nombre+" - "+d.Name, models.DivipolaDepartamental(code), entityID)
					switch {
					case err == errSedeYaExiste:
						res.DepartamentalesYaExistian++
					case err != nil:
						res.Errores = append(res.Errores, entidad.Nombre+" "+d.Name+": "+err.Error())
					default:
						res.DepartamentalesCreadas++
					}
				}
			}
			// El nivel municipal no se genera acá: una entidad municipal tiene
			// sedes concretas, no una genérica por municipio.
		}
	}

	ctx.JSON(http.StatusOK, res)
}
