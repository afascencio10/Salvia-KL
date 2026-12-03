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
		return r.conDirectorio(ctx, id)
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
			return r.conDirectorio(ctx, id)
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
	return r.conDirectorio(ctx, id)
}

// conDirectorio deja el registro del Directorio de la sede. Si no se puede
// crear, la sede ya quedó guardada y el seguimiento sigue.
func (r *gormOtraSede) conDirectorio(ctx context.Context, id int64) (int64, error) {
	if _, err := r.crearDirectorioSiFalta(ctx, id); err != nil {
		log.Printf("[WARN] no se pudo crear el directorio de la sede %d: %v", id, err)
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

// datosSedeDirectorio es lo que se conoce de la sede al armar el directorio.
// CityICode y DepartmentID ya vienen resueltos; camposDeSedeParaDirectorio
// decide cuáles se guardan según el alcance del DIVIPOLA.
type datosSedeDirectorio struct {
	Nombre       string
	Direccion    string
	Town         string
	SectorCodigo string
	CityICode    string
	DepartmentID *uint64
}

// camposDirectorioSede es la fila que se inserta en salvia.directories.
type camposDirectorioSede struct {
	Name         string
	Address      string
	Type         string
	Sector       *string
	CityICode    string
	DepartmentID *uint64
	TownICode    *string
}

// camposDeSedeParaDirectorio copia nombre y dirección, pone el tipo Otra y
// deja el territorio según el alcance. Nacional no lleva municipio ni
// departamento. Departamental solo lleva el departamento. Municipal lleva
// el municipio, su departamento y el DIVIPOLA.
func camposDeSedeParaDirectorio(in datosSedeDirectorio) camposDirectorioSede {
	out := camposDirectorioSede{
		Name:    strings.TrimSpace(in.Nombre),
		Address: strings.TrimSpace(in.Direccion),
		Type:    models.DirectoryTypeOtra,
	}
	if out.Address == "" {
		out.Address = direccionSinRegistrarSede
	}
	if sector, ok := models.SectorEntidadADirectorio(in.SectorCodigo); ok {
		out.Sector = &sector
	}
	switch {
	case models.EsDivipolaNacional(in.Town):
	case models.EsDivipolaDepartamental(in.Town):
		out.DepartmentID = in.DepartmentID
	default:
		out.CityICode = strings.TrimSpace(in.CityICode)
		out.DepartmentID = in.DepartmentID
		if town := strings.TrimSpace(in.Town); town != "" {
			out.TownICode = &town
		}
	}
	return out
}

// AsegurarDirectoriosDeSedesOtra deja city_id opcional, el índice de
// entity_branch_id, y un directorio por cada sede «Otra» que todavía no lo
// tiene. Devuelve cuántos directorios creó.
func AsegurarDirectoriosDeSedesOtra(db *gorm.DB) (int, error) {
	if err := asegurarEsquemaDirectorioSede(db); err != nil {
		return 0, err
	}
	return (&gormOtraSede{db: db}).backfillDirectorios(context.Background())
}

func asegurarEsquemaDirectorioSede(db *gorm.DB) error {
	sentencias := []string{
		`ALTER TABLE salvia.directories ADD COLUMN IF NOT EXISTS entity_branch_id BIGINT`,
		`ALTER TABLE salvia.directories ALTER COLUMN city_id DROP NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ux_directories_entity_branch_id ON salvia.directories (entity_branch_id)`,
	}
	for _, sql := range sentencias {
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("esquema del directorio para sedes Otra: %w", err)
		}
	}
	return nil
}

func (r *gormOtraSede) backfillDirectorios(ctx context.Context) (int, error) {
	var ids []int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT eb.entity_branch_id
		FROM salvia.entity_branch eb
		WHERE eb.entity_branch_i_code LIKE 'gs-%'
		  AND NOT EXISTS (
		      SELECT 1 FROM salvia.directories d
		      WHERE d.entity_branch_id = eb.entity_branch_id
		  )`).Scan(&ids).Error
	if err != nil {
		return 0, fmt.Errorf("listar sedes Otra sin directorio: %w", err)
	}
	creadas := 0
	var primero error
	for _, id := range ids {
		ok, err := r.crearDirectorioSiFalta(ctx, id)
		if err != nil {
			log.Printf("[WARN] no se pudo crear el directorio de la sede %d: %v", id, err)
			if primero == nil {
				primero = err
			}
			continue
		}
		if ok {
			creadas++
		}
	}
	return creadas, primero
}

type filaSedeDirectorio struct {
	Nombre    string `gorm:"column:entity_branch_name"`
	Direccion string `gorm:"column:entity_branch_address"`
	Town      string `gorm:"column:town"`
	Sector    string `gorm:"column:entity_sector"`
}

func (r *gormOtraSede) leerSedeParaDirectorio(ctx context.Context, branchID int64) (filaSedeDirectorio, error) {
	var fila filaSedeDirectorio
	err := r.db.WithContext(ctx).Raw(`
		SELECT eb.entity_branch_name, eb.entity_branch_address,
		       COALESCE(eb.entity_branch_town_code, '') AS town,
		       COALESCE(e.entity_sector, '') AS entity_sector
		FROM salvia.entity_branch eb
		JOIN salvia.entity e ON e.entity_id = eb.entity_id
		WHERE eb.entity_branch_id = ?`, branchID).Scan(&fila).Error
	if err != nil {
		return fila, fmt.Errorf("leer la sede %d: %w", branchID, err)
	}
	if strings.TrimSpace(fila.Nombre) == "" {
		return fila, fmt.Errorf("la sede %d no está", branchID)
	}
	return fila, nil
}

// territorioResuelto busca el municipio de un DIVIPOLA municipal o el
// departamento de uno departamental. Si no lo encuentra, avisa y el
// directorio se crea igual, sin ese dato.
func (r *gormOtraSede) territorioResuelto(ctx context.Context, town string) (string, *uint64, error) {
	if models.EsDivipolaNacional(town) {
		return "", nil, nil
	}
	if models.EsDivipolaDepartamental(town) {
		codigo := models.DivipolaDepartamento(town)
		var id uint64
		err := r.db.WithContext(ctx).Raw(`
			SELECT department_id FROM security.department
			WHERE lpad(btrim(department_code), 2, '0') = ?
			LIMIT 1`, codigo).Scan(&id).Error
		if err != nil {
			return "", nil, fmt.Errorf("leer el departamento %s: %w", codigo, err)
		}
		if id == 0 {
			return "", nil, fmt.Errorf("el departamento %s no está en security.department", codigo)
		}
		return "", &id, nil
	}
	var row struct {
		CityICode    string `gorm:"column:city_i_code"`
		DepartmentID uint64 `gorm:"column:department_id"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.city_i_code, c.department_id
		FROM security.town t
		JOIN security.city c ON c.city_id = t.city_id
		WHERE t.town_code = ?
		LIMIT 1`, strings.TrimSpace(town)).Scan(&row).Error
	if err != nil {
		return "", nil, fmt.Errorf("leer el municipio del DIVIPOLA %s: %w", town, err)
	}
	if strings.TrimSpace(row.CityICode) == "" {
		return "", nil, fmt.Errorf("el DIVIPOLA %s no tiene municipio", town)
	}
	if row.DepartmentID == 0 {
		return row.CityICode, nil, nil
	}
	dep := row.DepartmentID
	return row.CityICode, &dep, nil
}

// crearDirectorioSiFalta inserta el directorio de la sede. Si ya existe,
// no lo toca: una edición hecha en el Directorio se conserva.
func (r *gormOtraSede) crearDirectorioSiFalta(ctx context.Context, branchID int64) (bool, error) {
	var ya int64
	if err := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM salvia.directories WHERE entity_branch_id = ?`, branchID,
	).Scan(&ya).Error; err != nil {
		return false, fmt.Errorf("buscar el directorio de la sede %d: %w", branchID, err)
	}
	if ya > 0 {
		return false, nil
	}
	fila, err := r.leerSedeParaDirectorio(ctx, branchID)
	if err != nil {
		return false, err
	}
	city, dep, warn := r.territorioResuelto(ctx, fila.Town)
	if warn != nil {
		log.Printf("[WARN] directorio de la sede %d: %v", branchID, warn)
	}
	campos := camposDeSedeParaDirectorio(datosSedeDirectorio{
		Nombre:       fila.Nombre,
		Direccion:    fila.Direccion,
		Town:         fila.Town,
		SectorCodigo: fila.Sector,
		CityICode:    city,
		DepartmentID: dep,
	})
	res := r.db.WithContext(ctx).Exec(`
		INSERT INTO salvia.directories
			(id, city_id, department_id, town_i_code, creation_date, update_date,
			 name, address, type, sector, active, entity_branch_id)
		VALUES (gen_random_uuid()::text, NULLIF(?, ''), ?, NULLIF(?, ''), now(), now(),
		        ?, ?, ?, NULLIF(?, ''), true, ?)
		ON CONFLICT (entity_branch_id) DO NOTHING`,
		campos.CityICode, campos.DepartmentID, valorTown(campos.TownICode),
		campos.Name, campos.Address, campos.Type, campos.Sector, branchID,
	)
	if res.Error != nil {
		return false, fmt.Errorf("crear el directorio de %s: %w", campos.Name, res.Error)
	}
	return res.RowsAffected > 0, nil
}

func valorTown(town *string) string {
	if town == nil {
		return ""
	}
	return *town
}
