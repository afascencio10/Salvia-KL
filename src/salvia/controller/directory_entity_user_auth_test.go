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

func routerAltaUsuario(sessionID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("default_session", cookie.NewStore([]byte("test"))))
	router.Use(func(ctx *gin.Context) {
		if sessionID != "" {
			sessions.Default(ctx).Set("userData", sessionID)
		}
		ctx.Next()
	})
	// Sin base ni servicio: con el cuerpo vacío que mandan estas pruebas, las
	// rutas responden 400 por campos faltantes antes de tocar nada.
	(&DirectoryEntityUserController{}).RegisterRoutes(router.Group("/api/v1"))
	return router
}

var rutasAltaUsuario = []struct{ path, body string }{
	{"/api/v1/directory-entity-with-user", `{}`},
	{"/api/v1/directory-entity-user", `{"directoryId":"x","user":{}}`},
}

func llamarAltaUsuario(router *gin.Engine, path, body string) int {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Code
}

// Quien no está autenticado, o tiene un rol sin permiso, no llega al handler.
// Entidad en particular agrega entidades al Directorio pero no crea usuarios.
func TestAltaUsuarioRechazaRolesSinPermiso(t *testing.T) {
	utils.AddCommonSession("sid-alta-et", &utils.CommonSession{UserICode: "u-et", CurrentRole: "et"})
	utils.AddCommonSession("sid-alta-ps", &utils.CommonSession{UserICode: "u-ps", CurrentRole: "ps"})

	casos := []struct {
		nombre, sesion string
		esperado       int
	}{
		{"anónimo", "", http.StatusUnauthorized},
		{"entidad", "sid-alta-et", http.StatusForbidden},
		{"psicosocial", "sid-alta-ps", http.StatusForbidden},
	}
	for _, caso := range casos {
		for _, ruta := range rutasAltaUsuario {
			t.Run(caso.nombre+" "+ruta.path, func(t *testing.T) {
				if code := llamarAltaUsuario(routerAltaUsuario(caso.sesion), ruta.path, ruta.body); code != caso.esperado {
					t.Errorf("→ %d, esperaba %d", code, caso.esperado)
				}
			})
		}
	}
}

// Admin y supervisor pasan el guard: la respuesta es el 400 de validación, no un
// 401 ni un 403.
func TestAltaUsuarioPermiteAdminYSupervisor(t *testing.T) {
	utils.AddCommonSession("sid-alta-ad", &utils.CommonSession{UserICode: "u-ad", CurrentRole: "ad"})
	utils.AddCommonSession("sid-alta-sv", &utils.CommonSession{UserICode: "u-sv", CurrentRole: "sv"})

	for _, sesion := range []string{"sid-alta-ad", "sid-alta-sv"} {
		for _, ruta := range rutasAltaUsuario {
			t.Run(sesion+" "+ruta.path, func(t *testing.T) {
				if code := llamarAltaUsuario(routerAltaUsuario(sesion), ruta.path, ruta.body); code != http.StatusBadRequest {
					t.Errorf("→ %d, esperaba 400 (pasa el guard y falla la validación)", code)
				}
			})
		}
	}
}
