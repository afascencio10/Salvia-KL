// Package salvia_facades — ReporteAgentesFacade: pantalla Reporte por agentes (solo rol sv).
package salvia_facades

import (
	"net/http"

	common_facades "bitsflow/common/facades"
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// ReporteAgentesGET renderiza la matriz de casos por agente de seguimiento.
func ReporteAgentesGET(c *gin.Context) {
	session := sessions.Default(c)
	sessionID, ok := session.Get("userData").(string)
	if !ok || sessionID == "" {
		c.Redirect(http.StatusTemporaryRedirect, "/static/landing.html")
		return
	}
	s, err := utils.GetCommonSession(sessionID)
	if err != nil || s == nil {
		c.Redirect(http.StatusTemporaryRedirect, "/static/landing.html")
		return
	}
	if !utils.CheckPermission(salvia_config.PermissionsByRole, "get_reporte_agentes", s.CurrentRole, c) {
		return
	}

	common_facades.SetHeaderNoCache(c)

	var menu map[string][]map[string]string
	menu = s.CurrentMenu

	common_facades.RenderTemplate(c, "ReporteAgentes", "salvia", "reporte-agentes/", salvia_config.HTML_Templates, "reporte_agentes", utils.GetFullHtmlTemplates(), utils.DEFAULT_VIEW, utils.DEFAULT_PANIC_TEMPLATE,
		map[string]interface{}{
			"windowTitle": "Reporte por agentes",
			"currentUser": s.Names + " " + s.LastNames,
			"currentRole": s.CurrentRole,
			"nav_rules":   salvia_config.TranslateNavigationRule(s.Lang, salvia_config.NAVIGATION_RULES["get_victim_case"]),
			"locale":      salvia_config.Locale,
			"lang":        s.Lang,
			"menu":        menu,
		}, utils.GetFullHtmlFuncMap())
}
