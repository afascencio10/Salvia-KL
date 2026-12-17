package repository

import (
	"bitsflow/internal/models"
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// DirectoryFilters agrupa los criterios opcionales del listado de entidades.
type DirectoryFilters struct {
	CityICode       string
	Type            string
	Sector          string
	DepartmentID    *uint64
	NameQuery       string
	IncludeInactive bool
	// OnlyInactive lista solo las deshabilitadas; manda sobre IncludeInactive.
	OnlyInactive bool
	// Missing son las claves de datos que le faltan al registro (models.DirectoryMissingSQL).
	Missing []string
}

type DirectoryRepository interface {
	Repository[models.Directory]
	FindByFilters(ctx context.Context, filters DirectoryFilters, page, limit int) ([]models.Directory, int64, error)
	SetActive(ctx context.Context, id string, active bool) error
	// FindAll devuelve todos los directorios, activos e inactivos.
	FindAll(ctx context.Context) ([]models.Directory, error)
}

// El Directorio ya no tiene tabla propia: cada registro es una sede de
// salvia.entity_branch con su contacto en salvia.entity_branch_contact. id es el
// icode de la sede, así que el contrato de /api/v1/directories no cambia. Sin
// fila de contacto la sede no es del Directorio. Los filtros y el orden trabajan
// sobre estos alias, igual que sobre la tabla anterior.
const directoryView = `(
	SELECT eb.entity_branch_i_code AS id, eb.entity_branch_id AS entity_branch_id,
	       ci.city_i_code AS city_id,
	       COALESCE(ci.department_id, dep.department_id) AS department_id,
	       NULLIF(eb.entity_branch_town_code, '') AS town_i_code,
	       eb.entity_branch_creation_date AS creation_date, eb.entity_branch_update_date AS update_date,
	       eb.entity_branch_name AS name, eb.entity_branch_address AS address,
	       c.phone, c.email, c.opening_hours, c.type, c.sector,
	       eb.entity_branch_latitude AS latitude, eb.entity_branch_longitude AS longitude, c.active
	FROM salvia.entity_branch_contact c
	JOIN salvia.entity_branch eb ON eb.entity_branch_id = c.entity_branch_id
	LEFT JOIN LATERAL (
		SELECT cy.city_i_code, cy.department_id
		FROM security.town t JOIN security.city cy ON cy.city_id = t.city_id
		WHERE t.town_code = eb.entity_branch_town_code LIMIT 1
	) ci ON true
	LEFT JOIN security.department dep
	       ON ci.city_i_code IS NULL AND eb.entity_branch_town_code <> ''
	      AND lpad(btrim(dep.department_code), 2, '0') = LEFT(eb.entity_branch_town_code, 2)
) AS d`

// maxTextoSede es el ancho de entity_branch_name y entity_branch_address.
const maxTextoSede = 254

const direccionSinRegistrar = "Sin dirección registrada"

// ErrDirectorioSinEntidad: no hay a qué entidad colgar la sede del registro.
var ErrDirectorioSinEntidad = errors.New("no existe la entidad a la que pertenece el registro")

type directoryRepository struct {
	repository[models.Directory]
	db *gorm.DB
}

func NewDirectoryRepository(db *gorm.DB) DirectoryRepository {
	return &directoryRepository{
		repository: repository[models.Directory]{db: db},
		db:         db,
	}
}

func (r *directoryRepository) FindByFilters(ctx context.Context, f DirectoryFilters, page, limit int) ([]models.Directory, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page < 0 {
		page = 0
	}

	query := r.db.WithContext(ctx).Table(directoryView)
	if f.OnlyInactive {
		query = query.Where("active = ?", false)
	} else if !f.IncludeInactive {
		query = query.Where("active = ?", true)
	}
	if f.CityICode != "" {
		query = query.Where("city_id = ?", f.CityICode)
	}
	if f.Type != "" {
		query = query.Where("type = ?", f.Type)
	}
	if f.Sector != "" {
		query = query.Where("sector = ?", f.Sector)
	}
	if f.DepartmentID != nil {
		cond, args := departmentFilterSQL(*f.DepartmentID)
		query = query.Where(cond, args...)
	}
	if q := strings.TrimSpace(f.NameQuery); q != "" {
		query = query.Where("name ILIKE ?", "%"+q+"%")
	}
	if len(f.Missing) > 0 {
		cond, err := models.DirectoryMissingSQL(f.Missing)
		if err != nil {
			return nil, 0, err
		}
		query = query.Where(cond)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.Directory
	err := query.
		Order("name ASC, id ASC").
		Offset(page * limit).
		Limit(limit).
		Find(&items).Error
	return items, total, err
}

// departmentFilterSQL arma la condición de "filtrar por departamento" del Directorio.
//
// El departamento sale del municipio de la sede y, en las departamentales, del
// prefijo de su DIVIPOLA (ver directoryView). Aun así se conserva el respaldo por
// municipio: si el departamento viene vacío pero el municipio existe, se cuenta.
//
// La condición va entre paréntesis a propósito: lleva un OR y se encadena con AND
// al resto de los filtros, así que sin ellos el OR se los tragaría.
func departmentFilterSQL(departmentID uint64) (string, []interface{}) {
	return "(department_id = ? OR (department_id IS NULL AND city_id IN " +
			"(SELECT city_i_code FROM security.city WHERE department_id = ?)))",
		[]interface{}{departmentID, departmentID}
}

func (r *directoryRepository) FindAll(ctx context.Context) ([]models.Directory, error) {
	var items []models.Directory
	err := r.db.WithContext(ctx).Table(directoryView).Find(&items).Error
	return items, err
}

func (r *directoryRepository) FindByID(ctx context.Context, id string) (*models.Directory, error) {
	var d models.Directory
	if err := r.db.WithContext(ctx).Table(directoryView).Where("id = ?", id).Take(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// AmpliarPool sube el pool mientras dura una carga masiva; la función devuelta lo deja en 2,
// el tamaño de internal/db.NewGormDB.
func (r *directoryRepository) AmpliarPool(n int) func() {
	sqlDB, err := r.db.DB()
	if err != nil {
		return func() {}
	}
	sqlDB.SetMaxOpenConns(n)
	sqlDB.SetMaxIdleConns(n)
	return func() {
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(2)
	}
}

func (r *directoryRepository) SetActive(ctx context.Context, id string, active bool) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE salvia.entity_branch_contact SET active = ?
		WHERE entity_branch_id = (SELECT entity_branch_id FROM salvia.entity_branch WHERE entity_branch_i_code = ?)`,
		active, id).Error
}

// recortaTexto deja el texto dentro del ancho de la columna, cortando por runas
// para no partir una tilde por la mitad.
func recortaTexto(texto string, max int) string {
	texto = strings.TrimSpace(texto)
	if r := []rune(texto); len(r) > max {
		return strings.TrimSpace(string(r[:max]))
	}
	return texto
}

// townDeRegistro devuelve el DIVIPOLA de la sede: el centro poblado si pertenece al
// municipio, si no la menor localidad del municipio; solo con departamento, el
// código departamental; sin nada, nacional.
func townDeRegistro(tx *gorm.DB, d *models.Directory) (string, error) {
	var town string
	if d.CityID != "" {
		if d.TownICode != nil && strings.TrimSpace(*d.TownICode) != "" {
			if err := tx.Raw(`
				SELECT t.town_code FROM security.town t JOIN security.city c ON c.city_id = t.city_id
				WHERE t.town_code = ? AND c.city_i_code = ?`, strings.TrimSpace(*d.TownICode), d.CityID).Scan(&town).Error; err != nil {
				return "", err
			}
		}
		if town == "" {
			if err := tx.Raw(`
				SELECT MIN(t.town_code) FROM security.town t JOIN security.city c ON c.city_id = t.city_id
				WHERE c.city_i_code = ?`, d.CityID).Scan(&town).Error; err != nil {
				return "", err
			}
		}
		if town == "" {
			return "", fmt.Errorf("el municipio %s no tiene centro poblado", d.CityID)
		}
		return town, nil
	}
	if d.DepartmentID != nil {
		var code string
		if err := tx.Raw(`SELECT lpad(btrim(department_code), 2, '0') FROM security.department WHERE department_id = ?`, *d.DepartmentID).Scan(&code).Error; err != nil {
			return "", err
		}
		return models.DivipolaDepartamental(code), nil
	}
	return models.DivipolaNacional, nil
}

// entidadDeRegistro es la entidad de la que cuelga la sede: la del tipo cuando es
// inequívoca y, si no, la genérica de su sector.
func entidadDeRegistro(tx *gorm.DB, d *models.Directory) (int64, error) {
	var entidades []struct {
		ID    int64  `gorm:"column:entity_id"`
		Name  string `gorm:"column:entity_name"`
		ICode string `gorm:"column:entity_i_code"`
	}
	if err := tx.Raw(`SELECT entity_id, entity_name, entity_i_code FROM salvia.entity`).Scan(&entidades).Error; err != nil {
		return 0, err
	}
	nombre, porNombre := models.EntidadPorTipoDirectorio[d.Type]
	if d.Type == models.DirectoryTypeAlcaldia {
		nombre, porNombre = models.NombreAlcaldias, true
	}
	if alias, ok := models.NombreEntidadEnBase[nombre]; ok {
		nombre = alias
	}
	sector := ""
	if d.Sector != nil {
		sector = strings.ToUpper(strings.TrimSpace(*d.Sector))
	}
	icode := models.GenericaDelSector(sector)
	for _, e := range entidades {
		if (porNombre && models.ClaveNombre(e.Name) == models.ClaveNombre(nombre)) || (!porNombre && e.ICode == icode) {
			return e.ID, nil
		}
	}
	return 0, ErrDirectorioSinEntidad
}

// sedeReutilizable busca, entre las sedes de la entidad en el mismo municipio que aún no
// están en el Directorio, la que tiene el mismo nombre. Solo vale si hay una sola: con
// varias candidatas (11 comisarías en Cali) no se sabe cuál es y se crea la sede nueva.
func sedeReutilizable(tx *gorm.DB, entityID int64, town, nombre string) (int64, string, error) {
	if len(town) < 5 {
		return 0, "", nil
	}
	var candidatas []struct {
		ID    int64  `gorm:"column:id"`
		ICode string `gorm:"column:icode"`
		Name  string `gorm:"column:name"`
	}
	err := tx.Raw(`
		SELECT eb.entity_branch_id AS id, eb.entity_branch_i_code AS icode, eb.entity_branch_name AS name
		FROM salvia.entity_branch eb
		LEFT JOIN salvia.entity_branch_contact c ON c.entity_branch_id = eb.entity_branch_id
		WHERE eb.entity_id = ? AND LEFT(eb.entity_branch_town_code, 5) = ? AND c.entity_branch_id IS NULL`,
		entityID, town[:5]).Scan(&candidatas).Error
	if err != nil {
		return 0, "", err
	}
	var id int64
	var icode string
	n := 0
	for _, c := range candidatas {
		if models.MismaSede(nombre, c.Name) {
			id, icode = c.ID, c.ICode
			n++
		}
	}
	if n != 1 {
		return 0, "", nil
	}
	return id, icode, nil
}

const upsertContacto = `
	INSERT INTO salvia.entity_branch_contact (entity_branch_id, phone, email, opening_hours, type, sector, active)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (entity_branch_id) DO UPDATE SET
		phone = COALESCE(salvia.entity_branch_contact.phone, EXCLUDED.phone),
		email = COALESCE(salvia.entity_branch_contact.email, EXCLUDED.email),
		opening_hours = COALESCE(salvia.entity_branch_contact.opening_hours, EXCLUDED.opening_hours),
		sector = COALESCE(salvia.entity_branch_contact.sector, EXCLUDED.sector)
	RETURNING active`

// Create crea la sede y su contacto. Una alcaldía no crea sede: ya hay una por
// municipio y el registro le aporta el contacto que le falte.
func (r *directoryRepository) Create(ctx context.Context, d *models.Directory) error {
	d.Sector = models.SectorDeTipoDirectorio(d.Type, d.Sector)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		town, err := townDeRegistro(tx, d)
		if err != nil {
			return err
		}
		var id int64
		var icode string
		if d.Type == models.DirectoryTypeAlcaldia && town != "" {
			var row struct {
				ID    int64  `gorm:"column:entity_branch_id"`
				ICode string `gorm:"column:entity_branch_i_code"`
			}
			if err := tx.Raw(`
				SELECT eb.entity_branch_id, eb.entity_branch_i_code FROM salvia.entity_branch eb
				JOIN salvia.entity e ON e.entity_id = eb.entity_id
				WHERE e.entity_name = ? AND LEFT(eb.entity_branch_town_code, 5) = LEFT(?, 5)
				ORDER BY eb.entity_branch_id LIMIT 1`, models.NombreAlcaldias, town).Scan(&row).Error; err != nil {
				return err
			}
			id, icode = row.ID, row.ICode
		}
		var entityID int64
		if id == 0 {
			if entityID, err = entidadDeRegistro(tx, d); err != nil {
				return err
			}
			if id, icode, err = sedeReutilizable(tx, entityID, town, d.Name); err != nil {
				return err
			}
		}
		if id == 0 {
			direccion := recortaTexto(d.Address, maxTextoSede)
			if direccion == "" {
				direccion = direccionSinRegistrar
			}
			nombre := recortaTexto(d.Name, maxTextoSede)
			if err := tx.Raw(`
				INSERT INTO salvia.entity_branch
					(entity_branch_i_code, entity_branch_creation_date, entity_branch_update_date,
					 entity_branch_name, entity_branch_description, entity_branch_address,
					 entity_branch_latitude, entity_branch_longitude,
					 entity_branch_town_code, entity_id, entity_branch_source)
				VALUES (COALESCE(NULLIF(?, ''), gen_random_uuid()::text), now(), now(), ?, ?, ?, ?, ?, ?, ?, 's')
				RETURNING entity_branch_id, entity_branch_i_code`,
				d.ID, nombre, nombre, direccion, d.Latitude, d.Longitude, town, entityID).Row().Scan(&id, &icode); err != nil {
				return err
			}
		}
		// En una alcaldía que ya tenía contacto, active queda como estaba: se devuelve tal cual.
		if err := tx.Raw(upsertContacto, id, d.Phone, d.Email, d.OpeningHours, d.Type, d.Sector, d.Active).Row().Scan(&d.Active); err != nil {
			return err
		}
		d.ID, d.EntityBranchID = icode, &id
		return nil
	})
}

// Update guarda los datos de la sede y su contacto. No cambia la entidad de la sede.
func (r *directoryRepository) Update(ctx context.Context, d *models.Directory) error {
	d.Sector = models.SectorDeTipoDirectorio(d.Type, d.Sector)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		town, err := townDeRegistro(tx, d)
		if err != nil {
			return err
		}
		direccion := recortaTexto(d.Address, maxTextoSede)
		if direccion == "" {
			direccion = direccionSinRegistrar
		}
		nombre := recortaTexto(d.Name, maxTextoSede)
		var id int64
		// La sede de una alcaldía es compartida por todos sus registros: solo se les toca el contacto.
		if d.Type == models.DirectoryTypeAlcaldia {
			if err := tx.Raw(`SELECT entity_branch_id FROM salvia.entity_branch WHERE entity_branch_i_code = ?`, d.ID).Scan(&id).Error; err != nil {
				return err
			}
		} else if err := tx.Raw(`
			UPDATE salvia.entity_branch SET
				entity_branch_name = ?, entity_branch_address = ?,
				entity_branch_latitude = ?, entity_branch_longitude = ?,
				entity_branch_town_code = ?, entity_branch_update_date = now()
			WHERE entity_branch_i_code = ?
			RETURNING entity_branch_id`,
			nombre, direccion, d.Latitude, d.Longitude, town, d.ID).Scan(&id).Error; err != nil {
			return err
		}
		if id == 0 {
			return gorm.ErrRecordNotFound
		}
		// Acá sí se pisa el contacto: es la edición del registro, no una carga.
		return tx.Exec(`
			UPDATE salvia.entity_branch_contact
			SET phone = ?, email = ?, opening_hours = ?, type = ?, sector = ?, active = ?
			WHERE entity_branch_id = ?`,
			d.Phone, d.Email, d.OpeningHours, d.Type, d.Sector, d.Active, id).Error
	})
}
