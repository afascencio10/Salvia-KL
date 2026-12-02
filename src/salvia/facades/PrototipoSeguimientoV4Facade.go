package salvia_facades

import (
	common_facades "bitsflow/common/facades"
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// PrototipoSeguimientoV4GET muestra el prototipo del formulario de seguimiento V.4.
// Cualquier usuario con sesión puede entrar: no consulta permisos por rol.
// La pantalla no escribe en base de datos.
func PrototipoSeguimientoV4GET(c *gin.Context) {
	renderPrototipo(c, "prototipo_seguimiento_v4", "follow_up_v2/", "Prototipo seguimiento V.4")
}

// PrototipoPsicosocialGET muestra el prototipo del formulario de atención
// psicosocial. Mismas reglas que el de seguimiento V.4: sin permisos por rol y
// sin escribir en base de datos.
func PrototipoPsicosocialGET(c *gin.Context) {
	renderPrototipo(c, "prototipo_psicosocial", "psicosocial/", "Prototipo atención psicosocial")
}

// PrototipoAlertaInminenteGET muestra el prototipo del detalle del caso con
// Alerta Inminente y detalle de remisiones. Mismas reglas: sin permisos por rol
// y sin escribir en base de datos.
func PrototipoAlertaInminenteGET(c *gin.Context) {
	renderPrototipo(c, "prototipo_alerta_inminente", "case_detail/", "Prototipo alerta inminente")
}

func renderPrototipo(c *gin.Context, plantilla, carpeta, titulo string) {
	session := sessions.Default(c)
	sessionID, ok := session.Get("userData").(string)
	if !ok || sessionID == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/static/landing.html")
		c.Abort()
		return
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/static/landing.html")
		c.Abort()
		return
	}

	common_facades.RenderTemplate(
		c,
		plantilla,
		"salvia",
		carpeta,
		salvia_config.HTML_Templates,
		plantilla,
		utils.GetFullHtmlTemplates(),
		utils.DEFAULT_VIEW,
		utils.DEFAULT_PANIC_TEMPLATE,
		map[string]interface{}{
			"windowTitle": titulo,
			"currentUser": s.Names + " " + s.LastNames,
			"locale":      salvia_config.Locale,
			"lang":        s.Lang,
			"userICode":   s.UserICode,
			"currentRole": s.CurrentRole,
			"userRole":    s.CurrentRole,
		},
		utils.GetFullHtmlFuncMap(),
	)
}
