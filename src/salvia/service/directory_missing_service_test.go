package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"bitsflow/internal/models"
	"bitsflow/internal/repository"
)

type capturaDirRepo struct {
	repository.DirectoryRepository
	filtros  repository.DirectoryFilters
	llamadas int
	items    []models.Directory
}

func (f *capturaDirRepo) FindByFilters(_ context.Context, fl repository.DirectoryFilters, _, _ int) ([]models.Directory, int64, error) {
	f.filtros = fl
	f.llamadas++
	return f.items, int64(len(f.items)), nil
}

type locVacio struct{ repository.LocationRepository }

func (locVacio) FindCitiesByICodes(context.Context, []string) (map[string]models.CityICodeLight, error) {
	return map[string]models.CityICodeLight{}, nil
}

func (locVacio) FindMunicipalityCodesByCityICodes(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func TestListPasaLosFaltantesNormalizadosAlRepositorio(t *testing.T) {
	repo := &capturaDirRepo{}
	svc := NewDirectoryService(repo, locVacio{})

	_, err := svc.List(context.Background(), DirectoryListFilters{Missing: []string{"any", " GEO "}}, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"phone", "email", "hours", "geo"}
	if !reflect.DeepEqual(repo.filtros.Missing, want) {
		t.Errorf("el repositorio recibió %v, esperaba %v", repo.filtros.Missing, want)
	}
}

// Un filtro mal escrito no debe devolver el listado completo como si se hubiera
// aplicado: se rechaza antes de consultar.
func TestListRechazaFaltantesDesconocidosSinTocarLaBase(t *testing.T) {
	repo := &capturaDirRepo{}
	svc := NewDirectoryService(repo, locVacio{})

	_, err := svc.List(context.Background(), DirectoryListFilters{Missing: []string{"correo"}}, 0, 20)
	if !errors.Is(err, ErrDirectoryInvalidInput) {
		t.Fatalf("esperaba ErrDirectoryInvalidInput y dio %v", err)
	}
	if repo.llamadas != 0 {
		t.Errorf("el repositorio se consultó %d veces con un filtro inválido", repo.llamadas)
	}
}

func TestListDiceQueLeFaltaACadaRegistro(t *testing.T) {
	phone := "6015550000"
	repo := &capturaDirRepo{items: []models.Directory{{ID: "a", Name: "Solo teléfono", Phone: &phone}}}
	svc := NewDirectoryService(repo, locVacio{})

	res, err := svc.List(context.Background(), DirectoryListFilters{}, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"email", "hours", "geo", "sector"}
	if got := res.Items[0].Missing; !reflect.DeepEqual(got, want) {
		t.Errorf("faltantes %v, esperaba %v", got, want)
	}
}

// Sin filtro de faltantes el listado se comporta como siempre.
func TestListSinFaltantesNoFiltra(t *testing.T) {
	repo := &capturaDirRepo{}
	svc := NewDirectoryService(repo, locVacio{})

	if _, err := svc.List(context.Background(), DirectoryListFilters{}, 0, 20); err != nil {
		t.Fatal(err)
	}
	if len(repo.filtros.Missing) != 0 {
		t.Errorf("sin ?missing no debe haber filtro y llegó %v", repo.filtros.Missing)
	}
}

func TestListPasaSoloDeshabilitadasAlRepositorio(t *testing.T) {
	repo := &capturaDirRepo{}
	svc := NewDirectoryService(repo, locVacio{})

	if _, err := svc.List(context.Background(), DirectoryListFilters{OnlyInactive: true}, 0, 20); err != nil {
		t.Fatal(err)
	}
	if !repo.filtros.OnlyInactive {
		t.Error("el repositorio no recibió OnlyInactive")
	}
}
