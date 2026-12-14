package service

import (
	"bitsflow/internal/models"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm"
)

const (
	nivelNacional             = "__nacional__"
	nivelDepartamental        = "__departamental__"
	direccionSinRegistrarSede = "Sin dirección registrada"
)

// OtraSedeInput es lo que el formulario de identificación respondió cuando
// la entidad es «Otra». Departamento vale __nacional__ o el id del
// departamento. Municipio vale __departamental__ o el id de la ciudad.
// Ciudad es el DIVIPOLA del centro poblado.
type OtraSedeInput struct {
	Sector       string
	Nombre       string
	Departamento string
	Municipio    string
	Ciudad       string
}

// OtraSedeResolver encuentra o crea la sede colgada de la entidad genérica
// del sector. El mismo nombre, sector y territorio devuelve la sede que ya está.
type OtraSedeResolver interface {
	FindOrCreate(ctx context.Context, in OtraSedeInput) (int64, error)
}

type gormOtraSede struct {
	db *gorm.DB
}

func NewGormOtraSede(db *gorm.DB) OtraSedeResolver {
	return &gormOtraSede{db: db}
}

// territorioDeOtra arma el DIVIPOLA que se guarda en la sede.
// Nacional queda vacío. Departamental es el código del departamento y seis ceros.
// Municipal es el DIVIPOLA de la ciudad que eligió la persona.
func territorioDeOtra(departamento, municipio, ciudad, codigoDepartamento string) (string, error) {
	if departamento == nivelNacional {
		return models.DivipolaNacional, nil
	}
	if municipio == nivelDepartamental {
		codigoDepartamento = strings.TrimSpace(codigoDepartamento)
		if len(codigoDepartamento) == 1 {
			codigoDepartamento = "0" + codigoDepartamento
		}
		town := models.DivipolaDepartamental(codigoDepartamento)
		if town == "" {
			return "", fmt.Errorf("el departamento %s no tiene código DANE", departamento)
		}
		return town, nil
	}
	ciudad = strings.TrimSpace(ciudad)
	if ciudad == "" {
		return "", fmt.Errorf("falta la ciudad de la sede")
	}
	return ciudad, nil
}

func nombreSede(nombre string) string {
	nombre = strings.Join(strings.Fields(strings.TrimSpace(nombre)), " ")
	return recortarRunas(nombre, 254)
}

func nombreSedeClave(nombre string) string {
	return strings.ToLower(nombreSede(nombre))
}

func recortarRunas(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// icodeSedeOtra cabe en entity_branch_i_code (varchar 36) y no cambia si se
// vuelve a guardar el mismo nombre en el mismo territorio.
func icodeSedeOtra(entityICode, town, nombre string) string {
	sum := sha256.Sum256([]byte(entityICode + "\n" + town + "\n" + nombreSedeClave(nombre)))
	return "gs-" + hex.EncodeToString(sum[:16])
}

func (r *gormOtraSede) FindOrCreate(ctx context.Context, in OtraSedeInput) (int64, error) {
	generica, ok := models.EntidadGenericaPorSector(in.Sector)
	if !ok {
		return 0, fmt.Errorf("sector %q sin entidad genérica", in.Sector)
	}
	nombre := nombreSede(in.Nombre)
	if nombre == "" {
		return 0, fmt.Errorf("falta el nombre de la sede")
	}

	codigo := ""
	if in.Departamento != nivelNacional && in.Municipio == nivelDepartamental {
		var err error
		codigo, err = r.codigoDepartamento(ctx, in.Departamento)
		if err != nil {
			return 0, err
		}
	}
	town, err := territorioDeOtra(in.Departamento, in.Municipio, in.Ciudad, codigo)
	if err != nil {
		return 0, err
	}

	var entityID int64
	if err := r.db.WithContext(ctx).Raw(
		`SELECT entity_id FROM salvia.entity WHERE entity_i_code = ?`, generica.ICode,
	).Scan(&entityID).Error; err != nil {
		return 0, fmt.Errorf("buscar la entidad genérica %s: %w", generica.ICode, err)
	}
	if entityID == 0 {
		return 0, fmt.Errorf("no está la entidad genérica %s", generica.ICode)
	}

	icode := icodeSedeOtra(generica.ICode, town, nombre)
	if id, err := r.buscarSede(ctx, icode, entityID, nombre, town); err != nil {
		return 0, err
	} else if id > 0 {
		return id, nil
	}

	err = r.db.WithContext(ctx).Exec(`
		INSERT INTO salvia.entity_branch
			(entity_branch_i_code, entity_branch_creation_date, entity_branch_update_date,
			 entity_branch_name, entity_branch_description, entity_branch_address,
			 entity_branch_town_code, entity_id, entity_branch_source)
		VALUES (?, now(), now(), ?, ?, ?, ?, ?, 's')`,
		icode, nombre, recortarRunas(nombre, 512), direccionSinRegistrarSede, town, entityID,
	).Error
	if err != nil {
		if id, qErr := r.buscarSede(ctx, icode, entityID, nombre, town); qErr == nil && id > 0 {
			return id, nil
		}
		return 0, fmt.Errorf("crear la sede %s: %w", nombre, err)
	}
	id, err := r.buscarSede(ctx, icode, entityID, nombre, town)
	if err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, fmt.Errorf("la sede %s no quedó creada", nombre)
	}
	return r.conDirectorio(ctx, id, generica.SectorCode)
}

// conDirectorio mete la sede nueva al Directorio: su contacto, con tipo Otra y el
// sector de la entidad genérica. Si no se puede, la sede ya quedó guardada y el
// seguimiento sigue.
func (r *gormOtraSede) conDirectorio(ctx context.Context, id int64, sectorEntidad string) (int64, error) {
	var sector *string
	if s, ok := models.SectorEntidadADirectorio(sectorEntidad); ok {
		sector = &s
	}
	err := r.db.WithContext(ctx).Exec(`
		INSERT INTO salvia.entity_branch_contact (entity_branch_id, type, sector, active)
		VALUES (?, ?, ?, true)
		ON CONFLICT (entity_branch_id) DO NOTHING`, id, models.DirectoryTypeOtra, sector).Error
	if err != nil {
		log.Printf("[WARN] no se pudo agregar la sede %d al directorio: %v", id, err)
	}
	return id, nil
}

func (r *gormOtraSede) codigoDepartamento(ctx context.Context, departmentID string) (string, error) {
	var code string
	err := r.db.WithContext(ctx).Raw(
		`SELECT department_code FROM security.department WHERE department_id::text = ?`,
		strings.TrimSpace(departmentID),
	).Scan(&code).Error
	if err != nil {
		return "", fmt.Errorf("leer el código del departamento %s: %w", departmentID, err)
	}
	return strings.TrimSpace(code), nil
}

func (r *gormOtraSede) buscarSede(ctx context.Context, icode string, entityID int64, nombre, town string) (int64, error) {
	var id int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT entity_branch_id FROM salvia.entity_branch
		WHERE entity_branch_i_code = ?
		   OR (
		        entity_id = ?
		        AND lower(btrim(entity_branch_name)) = lower(?)
		        AND COALESCE(entity_branch_town_code, '') = ?
		   )
		ORDER BY CASE WHEN entity_branch_i_code = ? THEN 0 ELSE 1 END
		LIMIT 1`, icode, entityID, nombre, town, icode).Scan(&id).Error
	if err != nil {
		return 0, fmt.Errorf("buscar la sede %s: %w", nombre, err)
	}
	return id, nil
}
