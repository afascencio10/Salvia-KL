package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	legacydb "bitsflow/common/db"
	"bitsflow/common/utils"
	salvia_config "bitsflow/salvia/config"
	"bitsflow/salvia/service"
	security_ctrl "bitsflow/security/controllers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// usuarioEntidadInput son los datos del usuario tal como llegan del formulario
// del Directorio. La ubicación y la sede no vienen: salen del registro.
type usuarioEntidadInput struct {
	Names          string `json:"names"`
	LastNames      string `json:"lastNames"`
	Login          string `json:"login"`
	Pass           string `json:"pass"`
	Pass2          string `json:"pass2"`
	Gender         string `json:"gender"`
	DocType        string `json:"docType"`
	DocNumber      string `json:"docNumber"`
	EmailStr       string `json:"emailStr"`
	PhoneNumberStr string `json:"phoneNumberStr"`
	// SoloAcceso: llegan nombres, apellidos, correo, login y contraseña; el resto del perfil se arma en el servidor.
	SoloAcceso bool `json:"soloAcceso"`
}

// conPerfilDeSede completa el perfil que SetGeneralUser exige cuando solo llegó el
// acceso. Documento y teléfono salen del login porque deben ser únicos. Se
// corrigen luego desde la pantalla de usuarios.
func (u usuarioEntidadInput) conPerfilDeSede() usuarioEntidadInput {
	login := strings.TrimSpace(u.Login)
	u.Gender = "ot"
	u.DocType = "sn"
	u.DocNumber = recortaTexto("SN-"+login, 32)
	// phone_number_data mide 16 en la base (el DAO dice 128): "SIN-" + 10 hex de la huella del login.
	huella := sha256.Sum256([]byte(strings.ToLower(login)))
	u.PhoneNumberStr = "SIN-" + hex.EncodeToString(huella[:])[:10]
	return u
}

// faltantes devuelve las etiquetas de lo que SetGeneralUser exige y no llegó.
// Se revisa antes de crear nada para no dar de alta y deshacer por un campo vacío.
func (u usuarioEntidadInput) faltantes() []string {
	campos := []struct{ etiqueta, valor string }{
		{"Nombres", u.Names}, {"Apellidos", u.LastNames}, {"Nombre de usuario", u.Login},
		{"Contraseña", u.Pass}, {"Correo de notificaciones", u.EmailStr},
	}
	if !u.SoloAcceso {
		campos = []struct{ etiqueta, valor string }{
			{"Nombres", u.Names}, {"Apellidos", u.LastNames}, {"Nombre de usuario", u.Login},
			{"Género", u.Gender}, {"Contraseña", u.Pass}, {"Tipo de documento", u.DocType},
			{"Número de documento", u.DocNumber}, {"Correo de notificaciones", u.EmailStr},
			{"Teléfono", u.PhoneNumberStr},
		}
	}
	var faltan []string
	for _, c := range campos {
		if strings.TrimSpace(c.valor) == "" {
			faltan = append(faltan, c.etiqueta)
		}
	}
	return faltan
}

// payloadUsuarioEntidad arma el cuerpo que espera SetGeneralUser, el mismo que
// manda la pantalla de crear usuario. lang es obligatorio y solo existe español.
func payloadUsuarioEntidad(u usuarioEntidadInput, rolICode, townCode, sedeICode string) (string, error) {
	cuerpo := map[string]interface{}{
		"user": map[string]interface{}{
			"login": strings.TrimSpace(u.Login), "pass": u.Pass, "pass2": u.Pass2,
			"lang": "sp", "roleIds": []string{rolICode}, "team": "",
		},
		"profile": map[string]interface{}{
			"names": strings.TrimSpace(u.Names), "lastNames": strings.TrimSpace(u.LastNames),
			"gender": u.Gender, "docType": u.DocType, "docNumber": strings.TrimSpace(u.DocNumber),
			"emailStr": strings.TrimSpace(u.EmailStr), "phoneNumberStr": strings.TrimSpace(u.PhoneNumberStr),
			"townSelected": townCode, "branchSelected": sedeICode,
		},
	}
	b, err := json.Marshal(cuerpo)
	return string(b), err
}

func errorJSON(msg string) []byte {
	b, _ := json.Marshal(gin.H{"error": msg})
	return b
}

// altaDeps son los pasos que tocan la base. Van como funciones para poder probar
// el orden y la compensación sin una base de datos.
type altaDeps struct {
	crearDirectorio func(ctx context.Context, in service.CreateDirectoryInput) (id string, status int, msg string)
	asegurarSede    func(ctx context.Context, directoryID string) (sede sedeResuelta, creada bool, status int, msg string)
	rolEntidad      func(ctx context.Context) string
	crearUsuario    func(payload string) (status int, body string)
	deshacer        func(ctx context.Context, directoryID string, borrarDirectorio bool, sedeICode string, borrarSede bool)
}

// altaUsuarioEntidad crea el usuario de una entidad del Directorio. Con "nuevo"
// crea además el registro del directorio; sin él, el registro ya existe.
//
// SetGeneralUser valida y escribe en una sola llamada y no tiene modo de prueba,
// así que lo que dependa de ella (contraseña débil, usuario repetido) solo se
// descubre al final. Por eso el registro y la sede se crean primero y, si el
// usuario falla, se borran: solo lo que creó esta petición, nunca lo que ya estaba.
//
// Devuelve el código HTTP y el cuerpo JSON de la respuesta.
func altaUsuarioEntidad(ctx context.Context, d altaDeps, directoryID string, nuevo *service.CreateDirectoryInput, u usuarioEntidadInput) (int, []byte) {
	if faltan := u.faltantes(); len(faltan) > 0 {
		return http.StatusBadRequest, errorJSON("Falta diligenciar: " + strings.Join(faltan, ", ") + ".")
	}
	if u.Pass != u.Pass2 {
		return http.StatusBadRequest, errorJSON("Las contraseñas no coinciden.")
	}
	// La columna mide 16: sin esto el usuario recibe un error de base de datos sin sentido.
	if !u.SoloAcceso {
		for _, tel := range strings.Split(u.PhoneNumberStr, ",") {
			if len([]rune(strings.TrimSpace(tel))) > 16 {
				return http.StatusBadRequest, errorJSON("Cada teléfono admite máximo 16 caracteres.")
			}
		}
	}
	rol := d.rolEntidad(ctx)
	if rol == "" {
		return http.StatusInternalServerError, errorJSON("no existe el rol entidad en la base")
	}

	creoDirectorio := false
	if nuevo != nil {
		tipo := strings.ToUpper(strings.TrimSpace(nuevo.Type))
		if entidadDeTipoDirectorio(tipo) == "" {
			return http.StatusBadRequest, errorJSON("Ese tipo de entidad no admite usuario: desmarca la opción de crearlo.")
		}
		id, status, msg := d.crearDirectorio(ctx, *nuevo)
		if status != 0 {
			return status, errorJSON(msg)
		}
		directoryID, creoDirectorio = id, true
	}

	sede, creada, status, msg := d.asegurarSede(ctx, directoryID)
	if status != 0 {
		d.deshacer(ctx, directoryID, creoDirectorio, "", false)
		return status, errorJSON(msg)
	}

	if u.SoloAcceso {
		u = u.conPerfilDeSede()
	}
	payload, err := payloadUsuarioEntidad(u, rol, sede.TownCode, sede.ICode)
	if err != nil {
		d.deshacer(ctx, directoryID, creoDirectorio, sede.ICode, creada)
		return http.StatusInternalServerError, errorJSON("no se pudo armar el usuario")
	}

	code, body := d.crearUsuario(payload)
	if code != http.StatusOK {
		d.deshacer(ctx, directoryID, creoDirectorio, sede.ICode, creada)
		// Los errores de validación vienen en JSON; los internos, como texto plano.
		if !json.Valid([]byte(body)) {
			return code, errorJSON(body)
		}
		return code, []byte(body)
	}

	resp, _ := json.Marshal(gin.H{
		"directoryId": directoryID, "branchICode": sede.ICode, "branchName": sede.BranchName,
		"entityName": sede.EntityName, "login": strings.TrimSpace(u.Login), "sedeCreada": creada,
	})
	return http.StatusCreated, resp
}

// DirectoryEntityUserController crea usuarios de entidad desde el Directorio.
//
// Va por el servidor y no por /seguridad/usuarios porque esa ruta exige
// set_general_user, que solo tienen admin y operador departamental: el
// supervisor, que también debe poder, no podría llamarla.
type DirectoryEntityUserController struct {
	db        *gorm.DB
	svc       service.DirectoryService
	clientCfg legacydb.DBClientConfig
	serverCfg legacydb.DBServerConfig
}

func NewDirectoryEntityUserController(db *gorm.DB, svc service.DirectoryService) *DirectoryEntityUserController {
	return &DirectoryEntityUserController{
		db: db, svc: svc,
		clientCfg: utils.LoadDBCLientConfig(),
		serverCfg: legacydb.DBServerConfig{PoolSize: legacydb.DefaultPoolSize},
	}
}

func (c *DirectoryEntityUserController) RegisterRoutes(rg *gin.RouterGroup) {
	// Rutas propias y no /directories/:id/user: ese segmento chocaría con las
	// estáticas del grupo /directories en Gin.
	rg.POST("/directory-entity-with-user", c.CreateWithUser)
	rg.POST("/directory-entity-user", c.CreateForEntry)
}

func (c *DirectoryEntityUserController) deps(s utils.CommonSession) altaDeps {
	return altaDeps{
		crearDirectorio: func(ctx context.Context, in service.CreateDirectoryInput) (string, int, string) {
			r, err := c.svc.Create(ctx, in)
			if err != nil {
				status, msg := directoryErrorStatus(err)
				return "", status, msg
			}
			return r.ID, 0, ""
		},
		asegurarSede: func(ctx context.Context, directoryID string) (sedeResuelta, bool, int, string) {
			sede, status, msg := resolverSedeDeDirectorio(c.db.WithContext(ctx), directoryID)
			if status != 0 || sede.Existe {
				return sede, false, status, msg
			}
			if err := crearSedeDeDirectorio(c.db.WithContext(ctx), sede); err != nil {
				log.Printf("[ERROR] alta-usuario-entidad: crear sede id=%q error=%v", directoryID, err)
				return sede, false, http.StatusInternalServerError, "no se pudo crear la sede de la entidad"
			}
			return sede, true, 0, ""
		},
		rolEntidad: func(ctx context.Context) string { return rolEntidadICode(c.db.WithContext(ctx)) },
		crearUsuario: func(payload string) (int, string) {
			return security_ctrl.SetGeneralUser(payload, s, &legacydb.ConnData{}, c.clientCfg, c.serverCfg)
		},
		deshacer: func(ctx context.Context, directoryID string, borrarDirectorio bool, sedeICode string, borrarSede bool) {
			db := c.db.WithContext(ctx)
			if borrarSede && sedeICode != "" {
				if err := db.Exec(`DELETE FROM salvia.entity_branch WHERE entity_branch_i_code = ?`, sedeICode).Error; err != nil {
					log.Printf("[ERROR] alta-usuario-entidad: no se pudo deshacer la sede %q: %v", sedeICode, err)
				}
			}
			if borrarDirectorio {
				if err := db.Exec(`DELETE FROM salvia.directories WHERE id = ?`, directoryID).Error; err != nil {
					log.Printf("[ERROR] alta-usuario-entidad: no se pudo deshacer el registro %q: %v", directoryID, err)
				}
			}
		},
	}
}

// sesionConPermiso exige el permiso de crear usuario desde el Directorio. Quien
// además agrega la entidad necesita también el de agregar entidades.
func sesionConPermiso(ctx *gin.Context, tambienAgrega bool) *utils.CommonSession {
	s := requireSessionRole(ctx, salvia_config.PermissionsByRole["set_usuario_entidad_directorio"])
	if s == nil {
		return nil
	}
	if tambienAgrega && !salvia_config.PermissionsByRole["set_directorio_entidad"][s.CurrentRole] {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "su rol no tiene permiso para agregar entidades"})
		return nil
	}
	return s
}

// CreateWithUser agrega una entidad al Directorio y crea su usuario en un solo paso.
//
//	POST /api/v1/directory-entity-with-user   { "directory": {...}, "user": {...} }
func (c *DirectoryEntityUserController) CreateWithUser(ctx *gin.Context) {
	s := sesionConPermiso(ctx, true)
	if s == nil {
		return
	}
	var body struct {
		Directory service.CreateDirectoryInput `json:"directory"`
		User      usuarioEntidadInput          `json:"user"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	status, resp := altaUsuarioEntidad(ctx.Request.Context(), c.deps(*s), "", &body.Directory, body.User)
	ctx.Data(status, "application/json; charset=utf-8", resp)
}

// CreateForEntry crea el usuario de una entidad que ya está en el Directorio.
//
//	POST /api/v1/directory-entity-user   { "directoryId": "...", "user": {...} }
func (c *DirectoryEntityUserController) CreateForEntry(ctx *gin.Context) {
	s := sesionConPermiso(ctx, false)
	if s == nil {
		return
	}
	var body struct {
		DirectoryID string              `json:"directoryId"`
		User        usuarioEntidadInput `json:"user"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.DirectoryID) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "body inválido: falta directoryId"})
		return
	}
	status, resp := altaUsuarioEntidad(ctx.Request.Context(), c.deps(*s), strings.TrimSpace(body.DirectoryID), nil, body.User)
	ctx.Data(status, "application/json; charset=utf-8", resp)
}
