package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bitsflow/common/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// POST /casos/:id/entidades con cuerpo vacío: quien pasa las dos guardias (acceso
// al detalle y rol de escritura) recibe el 400 de validación del cuerpo, sin que
// llegue a ejecutarse el servicio.
func postEntidadAlCaso(sessionID string) int {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("default_session", cookie.NewStore([]byte("test"))))
	router.Use(func(ctx *gin.Context) {
		if sessionID != "" {
			sessions.Default(ctx).Set("userData", sessionID)
		}
		ctx.Next()
	})
	(&EntityCaseController{}).RegisterRoutes(router.Group("/api/v1"))

	request := httptest.NewRequest(http.MethodPost, "/api/v1/casos/abc/entidades", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestAgregarEntidadAlCasoPorRol(t *testing.T) {
	casos := []struct {
		rol      string
		esperado int
	}{
		{"sv", http.StatusBadRequest},
		{"op", http.StatusBadRequest},
		{"ro", http.StatusBadRequest},
		{"ad", http.StatusBadRequest},
		// Ven el detalle pero no escriben: observadores y entidad.
		{"us", http.StatusForbidden},
		{"no", http.StatusForbidden},
		{"et", http.StatusForbidden},
		{"ps", http.StatusForbidden},
	}
	for _, caso := range casos {
		sid := "sid-entcase-" + caso.rol
		utils.AddCommonSession(sid, &utils.CommonSession{UserICode: "u-" + caso.rol, CurrentRole: caso.rol})
		t.Run(caso.rol, func(t *testing.T) {
			if code := postEntidadAlCaso(sid); code != caso.esperado {
				t.Errorf("rol %s → %d, esperaba %d", caso.rol, code, caso.esperado)
			}
		})
	}
}

func TestAgregarEntidadAlCasoRechazaAnonimo(t *testing.T) {
	if code := postEntidadAlCaso(""); code != http.StatusUnauthorized {
		t.Errorf("anónimo → %d, esperaba 401", code)
	}
}
