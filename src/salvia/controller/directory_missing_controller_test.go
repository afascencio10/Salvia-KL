package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"bitsflow/salvia/service"

	"github.com/gin-gonic/gin"
)

type capturaFiltrosSvc struct {
	service.DirectoryService
	filtros service.DirectoryListFilters
}

func (f *capturaFiltrosSvc) List(_ context.Context, fl service.DirectoryListFilters, _, _ int) (*service.DirectoryListResponse, error) {
	f.filtros = fl
	return &service.DirectoryListResponse{}, nil
}

func listarConFaltantes(query string) (*capturaFiltrosSvc, int) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	svc := &capturaFiltrosSvc{}
	NewDirectoryController(svc).RegisterRoutes(router.Group("/api/v1"))

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/directories"+query, nil))
	return svc, recorder.Code
}

func TestListadoLeeElParametroMissing(t *testing.T) {
	svc, code := listarConFaltantes("?missing=geo,email")
	if code != http.StatusOK {
		t.Fatalf("→ %d, esperaba 200", code)
	}
	if want := []string{"geo", "email"}; !reflect.DeepEqual(svc.filtros.Missing, want) {
		t.Errorf("el servicio recibió %v, esperaba %v", svc.filtros.Missing, want)
	}
}

func TestListadoSinMissingNoLoPide(t *testing.T) {
	svc, _ := listarConFaltantes("?type=FI")
	if len(svc.filtros.Missing) != 0 {
		t.Errorf("sin ?missing no debe haber filtro y llegó %v", svc.filtros.Missing)
	}
}
