package repository

import (
	"bitsflow/common/utils"
	"bitsflow/internal/models"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrCityNotFound = errors.New("location: ciudad no encontrada")

// LocationRepository provee acceso de solo lectura a departamentos, ciudades y municipios.
type LocationRepository interface {
	GetDepartments(ctx context.Context) ([]models.DepartmentLocationOption, error)
	GetCities(ctx context.Context, departmentID *uint64) ([]models.CityLocationOption, error)
	GetTownsByCityID(ctx context.Context, cityID uint64) ([]models.LocationOption, error)
	FindBestCityMatchByName(ctx context.Context, cityName string) (*models.CityICodeLight, error)
	FindCityByICode(ctx context.Context, cityICode string) (*models.CityICodeLight, error)
	FindCityNamesByICodes(ctx context.Context, icodes []string) (map[string]string, error)
	FindCitiesByICodes(ctx context.Context, icodes []string) (map[string]models.CityICodeLight, error)
	FindMunicipalityCodesByCityICodes(ctx context.Context, icodes []string) (map[string]string, error)
}

type locationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) LocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) GetDepartments(ctx context.Context) ([]models.DepartmentLocationOption, error) {
	var rows []models.DepartmentLight
	if err := r.db.WithContext(ctx).
		Select("department_id, department_name, department_code").
		Order("department_name ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]models.DepartmentLocationOption, len(rows))
	for i, d := range rows {
		out[i] = models.DepartmentLocationOption{
			Label: d.DepartmentName,
			Value: fmt.Sprintf("%d", d.DepartmentId),
			Code:  d.DepartmentCode,
		}
	}
	return out, nil
}

func (r *locationRepository) GetCities(ctx context.Context, departmentID *uint64) ([]models.CityLocationOption, error) {
	var rows []models.CityLight
	query := r.db.WithContext(ctx).
		Select("city_id, city_i_code, city_name, department_id").
		Order("city_name ASC")

	if departmentID != nil {
		query = query.Where("department_id = ?", *departmentID)
	}

	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]models.CityLocationOption, len(rows))
	for i, c := range rows {
		out[i] = models.CityLocationOption{
			Label:        c.CityName,
			Value:        fmt.Sprintf("%d", c.CityId),
			ICode:        c.CityICode,
			DepartmentId: c.DepartmentId,
		}
	}
	return out, nil
}

func (r *locationRepository) GetTownsByCityID(ctx context.Context, cityID uint64) ([]models.LocationOption, error) {
	var rows []models.TownLight
	if err := r.db.WithContext(ctx).
		Select("town_id, town_name, town_code").
		Where("city_id = ?", cityID).
		Order("town_name ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]models.LocationOption, len(rows))
	for i, t := range rows {
		out[i] = models.LocationOption{
			Label: t.TownName,
			Value: t.TownCode,
		}
	}
	return out, nil
}

func (r *locationRepository) FindBestCityMatchByName(ctx context.Context, cityName string) (*models.CityICodeLight, error) {
	normalizedInput := utils.NormalizeLocationName(cityName)
	if normalizedInput == "" {
		return nil, ErrCityNotFound
	}

	var rows []models.CityICodeLight
	query := r.db.WithContext(ctx).Select("city_i_code, city_name, department_id")

	if len(normalizedInput) >= 3 {
		query = query.Where("city_name ILIKE ?", normalizedInput[:3]+"%")
	}

	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		if err := r.db.WithContext(ctx).
			Select("city_i_code, city_name, department_id").
			Find(&rows).Error; err != nil {
			return nil, err
		}
	}

	var best *models.CityICodeLight
	bestScore := 0
	bestNormLen := 0

	for i := range rows {
		normalizedCity := utils.NormalizeLocationName(rows[i].CityName)
		score := utils.ScoreCityNameMatch(normalizedInput, normalizedCity)
		if score == 0 {
			continue
		}

		normLen := len(normalizedCity)
		if score > bestScore || (score == bestScore && (best == nil || normLen < bestNormLen)) {
			copyRow := rows[i]
			best = &copyRow
			bestScore = score
			bestNormLen = normLen
		}
	}

	if best == nil {
		return nil, fmt.Errorf("%w: %s", ErrCityNotFound, cityName)
	}

	return best, nil
}

func (r *locationRepository) FindCityByICode(ctx context.Context, cityICode string) (*models.CityICodeLight, error) {
	var city models.CityICodeLight
	err := r.db.WithContext(ctx).
		Select("city_i_code, city_name, department_id").
		Where("city_i_code = ?", cityICode).
		First(&city).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCityNotFound
		}
		return nil, err
	}
	return &city, nil
}

func (r *locationRepository) FindCityNamesByICodes(ctx context.Context, icodes []string) (map[string]string, error) {
	out := make(map[string]string, len(icodes))
	if len(icodes) == 0 {
		return out, nil
	}

	var rows []models.CityICodeLight
	if err := r.db.WithContext(ctx).
		Select("city_i_code, city_name, department_id").
		Where("city_i_code IN ?", icodes).
		Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		out[row.CityICode] = row.CityName
	}
	return out, nil
}

// FindCitiesByICodes devuelve las filas completas (city_i_code, city_name, department_id) para los icodes dados.
func (r *locationRepository) FindCitiesByICodes(ctx context.Context, icodes []string) (map[string]models.CityICodeLight, error) {
	out := make(map[string]models.CityICodeLight, len(icodes))
	if len(icodes) == 0 {
		return out, nil
	}
	var rows []models.CityICodeLight
	if err := r.db.WithContext(ctx).
		Select("city_i_code, city_name, department_id").
		Where("city_i_code IN ?", icodes).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.CityICode] = row
	}
	return out, nil
}

// FindMunicipalityCodesByCityICodes devuelve el DIVIPOLA del municipio (5 dígitos)
// por city_i_code. El código DANE solo vive en security.town, así que el del
// municipio sale del menor de sus centros poblados: la cabecera termina en 000.
func (r *locationRepository) FindMunicipalityCodesByCityICodes(ctx context.Context, icodes []string) (map[string]string, error) {
	out := make(map[string]string, len(icodes))
	if len(icodes) == 0 {
		return out, nil
	}

	var rows []struct {
		CityICode string `gorm:"column:city_i_code"`
		TownCode  string `gorm:"column:town_code"`
	}
	if err := r.db.WithContext(ctx).
		Table("security.city AS c").
		Select("c.city_i_code AS city_i_code, MIN(t.town_code) AS town_code").
		Joins("JOIN security.town t ON t.city_id = c.city_id").
		Where("c.city_i_code IN ?", icodes).
		Group("c.city_i_code").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		if code := models.DivipolaMunicipio(row.TownCode); code != "" {
			out[row.CityICode] = code
		}
	}
	return out, nil
}
