// Package salvia_facades — DirectorioEntidadesFacade: renderiza pantalla del Directorio de Entidades.
package salvia_facades

import (
	common_config "bitsflow/common/config"
	common_facades "bitsflow/common/facades"
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"encoding/json"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// jsonParaPlantilla serializa un catálogo para incrustarlo entre comillas en la
// plantilla. Un catálogo que no serialice devuelve "{}" en vez de romper la
// pantalla entera: sin él solo se queda vacío un desplegable.
func jsonParaPlantilla(catalogo map[string]string) string {
	b, err := json.Marshal(catalogo)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// DirectorioEntidadesGET renderiza la pantalla del Directorio de Entidades.
func DirectorioEntidadesGET(c *gin.Context) {
	session := sessions.Default(c)
	sessionID, _ := session.Get("userData").(string)
	s, err := utils.GetCommonSession(sessionID)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, "/static/landing.html")
		return
	}
	if !utils.CheckPermission(salvia_config.PermissionsByRole, "get_directorio_entidades", s.CurrentRole, c) {
		return
	}

	common_facades.SetHeaderNoCache(c)

	var menu map[string][]map[string]string
	if s != nil {
		menu = s.CurrentMenu
	}

	common_facades.RenderTemplate(c, "DirectorioEntidades", "salvia", "directorio_entidades/", salvia_config.HTML_Templates, "directorio_entidades", utils.GetFullHtmlTemplates(), utils.DEFAULT_VIEW, utils.DEFAULT_PANIC_TEMPLATE,
		map[string]interface{}{
			"windowTitle":      "Directorio de Entidades",
			"currentUser":      s.Names + " " + s.LastNames,
			"currentUserICode": s.UserICode,
			"currentRole":      s.CurrentRole,
			"locale":           salvia_config.Locale,
			"lang":             s.Lang,
			"menu":             menu,
			// Catálogos del formulario de crear usuario de entidad, los mismos
			// que usa la pantalla de usuarios. Van como texto JSON para que en la
			// plantilla queden entre comillas: una acción {{ }} suelta dentro del
			// <script> deja el archivo marcado como error en el editor.
			"genderJSON":               jsonParaPlantilla(common_config.GENDER_IDENTITY),
			"docTypeJSON":              jsonParaPlantilla(common_config.DOCUMENT_TYPE),
			"puedeCrearUsuarioEntidad": salvia_config.PermissionsByRole["set_usuario_entidad_directorio"][s.CurrentRole],
		}, utils.GetFullHtmlFuncMap())
}
