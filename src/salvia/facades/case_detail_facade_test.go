package salvia_facades

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bitsflow/common/utils"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func llamarDetalleDelCaso(sessionID string) int {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("default_session", cookie.NewStore([]byte("test"))))
	router.Use(func(ctx *gin.Context) {
		sessions.Default(ctx).Set("userData", sessionID)
		ctx.Next()
	})
	// Sin :id el handler redirige después de pasar la guardia de permiso: así se
	// distingue "pasó" (307) de "rechazado" (401) sin renderizar la plantilla.
	router.GET("/salvia/caso", CaseDetailGET)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/salvia/caso", nil))
	return recorder.Code
}

// Con el rol admin el detalle del caso daba 401: no estaba en get_case_detail_sv.
func TestDetalleDelCasoDejaPasarAlAdmin(t *testing.T) {
	utils.AddCommonSession("sid-detalle-ad", &utils.CommonSession{UserICode: "u-ad", CurrentRole: "ad", Lang: "sp"})

	if code := llamarDetalleDelCaso("sid-detalle-ad"); code == http.StatusUnauthorized {
		t.Fatalf("el admin recibió 401 en el detalle del caso")
	}
}

// Un rol fuera del mapa sigue rechazado: abrirle el detalle al admin no abrió la
// guardia para todos.
func TestDetalleDelCasoSigueRechazandoRolesAjenos(t *testing.T) {
	utils.AddCommonSession("sid-detalle-zz", &utils.CommonSession{UserICode: "u-zz", CurrentRole: "zz", Lang: "sp"})

	if code := llamarDetalleDelCaso("sid-detalle-zz"); code != http.StatusUnauthorized {
		t.Fatalf("un rol ausente del mapa debe recibir 401 y recibió %d", code)
	}
}
