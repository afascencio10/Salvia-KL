package controller

import (
	"bitsflow/internal/models"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Ventana (antes/después de completed_at de la comité) para emparejar derivados
// de mesas técnicas ANTERIORES al guardado explícito de form_data.derivados.
// Los efectos de la comité se crean segundos después de marcarla Done.
const (
	mesaDerivadoVentanaAntes   = 5 * time.Second
	mesaDerivadoVentanaDespues = 60 * time.Second
)

var entityLetterStateLabels = map[string]string{
	models.EntityLetterStatePorProyectar:       "Por proyectar",
	models.EntityLetterStateParaRevisar:        "Para revisar",
	models.EntityLetterStateEnCorreccion:       "En corrección",
	models.EntityLetterStateAprobacionJuridica: "En aprobación jurídica",
	models.EntityLetterStateParaRadicar:        "Para radicar",
	models.EntityLetterStateRadicado:           "Radicado",
	models.EntityLetterStateRespondido:         "Respuesta de entidad",
}

var mecanismoScopeLabels = map[string]string{
	models.ArticulatingMechanismScopeMunicipal:     "Municipal",
	models.ArticulatingMechanismScopeDepartamental: "Departamental",
	models.ArticulatingMechanismScopeNacional:      "Nacional",
}

// mesaTecnicaDerivado es una línea ya resuelta (nombres y estados legibles) de
// lo que una mesa técnica derivó. Solo lectura.
type mesaTecnicaDerivado struct {
	Tipo        string `json:"tipo"` // activar_enlace | mecanismo_articulador | oficio
	Titulo      string `json:"titulo"`
	Encontrado  bool   `json:"encontrado"`
	Vinculo     string `json:"vinculo,omitempty"` // exacto | aproximado
	Destino     string `json:"destino,omitempty"`
	Barrera     string `json:"barrera,omitempty"`
	Estado      string `json:"estado,omitempty"`
	EstadoLabel string `json:"estadoLabel,omitempty"`
	Resumen     string `json:"resumen,omitempty"`
	Nivel       string `json:"nivel,omitempty"`
	Ubicacion   string `json:"ubicacion,omitempty"`
	Nota        string `json:"nota,omitempty"`
}

type mesaTecnicaItem struct {
	ID            string                `json:"id"`
	CompletedAt   *time.Time            `json:"completedAt,omitempty"`
	GestionadaPor string                `json:"gestionadaPor"`
	Analisis      string                `json:"analisis,omitempty"`
	Derivados     []mesaTecnicaDerivado `json:"derivados"`
}

func mesaStr(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return strings.TrimSpace(v)
}

// mesaEnVentana indica si created cae en la ventana posterior a la comité.
func mesaEnVentana(created time.Time, completedAt *time.Time) bool {
	if completedAt == nil {
		return false
	}
	return !created.Before(completedAt.Add(-mesaDerivadoVentanaAntes)) &&
		!created.After(completedAt.Add(mesaDerivadoVentanaDespues))
}

// MesaTecnicaDerivados — GET /api/v1/casos/:id/mesa-tecnica-derivados
//
// Solo lectura. Mismo control de acceso que el detalle del caso
// (requireCaseDetailAccess → permiso "get_case_detail_sv"). Devuelve, por cada
// tarea comite_caso en Done del caso (más reciente primero), lo que derivó la
// mesa técnica (solicitud al enlace, mecanismo articulador, oficio) con su estado
// actual. Las recomendaciones al agente NO se incluyen: ya tienen su apartado.
//
// Vínculo comité → derivado:
//   - Enlace sin barrera: articulacion_territorial con form_data.comiteTaskId.
//   - Mecanismo / oficio / enlace con barrera: ids en form_data.derivados de la
//     comité (se guardan desde que existe este endpoint); para mesas anteriores
//     se empareja por caso + destino + cercanía de fecha, solo si es inequívoco.
func (c *CaseTaskController) MesaTecnicaDerivados(ctx *gin.Context) {
	if requireCaseDetailAccess(ctx) == nil {
		return
	}
	// Mismos roles que el listado de tareas del caso: et, en, mc y mn no leen el análisis interno.
	if requireSessionRole(ctx, misTareasRolesExcludingEntidadMecanismo) == nil {
		return
	}
	caseID := strings.TrimSpace(ctx.Param("id"))
	if caseID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id de caso requerido"})
		return
	}
	reqCtx := ctx.Request.Context()

	tasks, err := c.svc.ListByCaseID(reqCtx, caseID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
		return
	}

	var comites []models.CaseTask
	for _, t := range tasks {
		if t.Type == "comite_caso" && t.Status == models.CaseTaskStatusDone && len(t.FormData) > 0 {
			comites = append(comites, t)
		}
	}
	if len(comites) == 0 {
		ctx.JSON(http.StatusOK, []mesaTecnicaItem{})
		return
	}
	sort.SliceStable(comites, func(i, j int) bool {
		a, b := comites[i].CompletedAt, comites[j].CompletedAt
		if a == nil || b == nil {
			return a != nil
		}
		return a.After(*b)
	})

	db := c.svc.GetDB().WithContext(reqCtx)

	var mechs []models.CaseArticulatingMechanism
	if err := db.Where("case_id = ?", caseID).Find(&mechs).Error; err != nil {
		mechs = nil
	}
	mechByID := map[string]models.CaseArticulatingMechanism{}
	for _, m := range mechs {
		mechByID[m.ID] = m
	}
	comentarios := map[string]int{}
	if len(mechs) > 0 {
		ids := make([]string, 0, len(mechs))
		for _, m := range mechs {
			ids = append(ids, m.ID)
		}
		var rows []struct {
			MechanismID string
			Total       int
		}
		db.Model(&models.CaseArticulatingMechanismComment{}).
			Select("mechanism_id, COUNT(*) AS total").
			Where("mechanism_id IN ?", ids).
			Group("mechanism_id").Scan(&rows)
		for _, r := range rows {
			comentarios[r.MechanismID] = r.Total
		}
	}
	gestionesMec := map[string]int{}
	for _, t := range tasks {
		if t.Type == models.CaseTaskTypeGestionMecanismo && t.Status == models.CaseTaskStatusDone &&
			t.CaseArticulatingMechanismID != nil {
			gestionesMec[*t.CaseArticulatingMechanismID]++
		}
	}

	tasksByID := map[string]models.CaseTask{}
	for _, t := range tasks {
		tasksByID[t.ID] = t
	}

	// Oficios del caso (estado actual).
	var letters []models.EntityLetter
	if err := db.Where("case_id = ?", caseID).Find(&letters).Error; err != nil {
		letters = nil
	}
	letterByID := map[string]models.EntityLetter{}
	for _, l := range letters {
		letterByID[l.ID] = l
	}

	nameCache := map[string]string{}
	nombre := func(icode string) string {
		if icode == "" {
			return ""
		}
		if n, ok := nameCache[icode]; ok {
			return n
		}
		n := strings.TrimSpace(c.lookupUserName(icode))
		nameCache[icode] = n
		return n
	}
	barreraLabel := func(barrierID string) string {
		if barrierID == "" {
			return ""
		}
		var row struct {
			Sector      string
			Description string
		}
		db.Raw(`SELECT COALESCE(sector, '') AS sector, COALESCE(description, '') AS description
			FROM salvia.barrier_v2 WHERE id = ?`, barrierID).Scan(&row)
		label := strings.TrimSpace(row.Sector)
		if d := strings.TrimSpace(row.Description); d != "" {
			if label != "" {
				label += " — "
			}
			label += d
		}
		if label == "" {
			return "Barrera del caso"
		}
		return label
	}

	// Una tarea derivada solo se asigna a una mesa técnica una vez.
	usado := map[string]bool{}

	out := make([]mesaTecnicaItem, 0, len(comites))
	for _, ct := range comites {
		var fd map[string]interface{}
		if err := json.Unmarshal(ct.FormData, &fd); err != nil {
			continue
		}
		decisiones := map[string]bool{}
		if arr, ok := fd["decisiones"].([]interface{}); ok {
			for _, d := range arr {
				if s, ok := d.(string); ok {
					decisiones[s] = true
				}
			}
		}
		vinculos, _ := fd["derivados"].(map[string]interface{})

		item := mesaTecnicaItem{
			ID:            ct.ID,
			CompletedAt:   ct.CompletedAt,
			GestionadaPor: nombre(ct.AssignedUserID),
			Analisis:      mesaStr(fd, "analisisMesaTecnica"),
			Derivados:     []mesaTecnicaDerivado{},
		}

		// ── Solicitud al enlace ───────────────────────────────────────────────
		if decisiones["activar_enlace"] {
			d := mesaTecnicaDerivado{Tipo: "activar_enlace", Titulo: "Solicitud al enlace"}
			enlaceID := mesaStr(fd, "enlaceId")
			d.Destino = mesaStr(fd, "enlaceNombre")
			if n := nombre(enlaceID); n != "" {
				d.Destino = n
			}
			barrierID := ""
			if ct.BarrierID != nil {
				barrierID = *ct.BarrierID
			}
			if barrierID == "" {
				barrierID = mesaStr(fd, "barrierId")
			}
			if barrierID != "" {
				d.Barrera = barreraLabel(barrierID)
			}

			var art *models.CaseTask
			// 1) Exacto: sin barrera guarda comiteTaskId; con barrera, el id guardado.
			for i := range tasks {
				t := tasks[i]
				if t.Type != models.CaseTaskTypeArticulacionTerritorial || usado[t.ID] {
					continue
				}
				var tfd map[string]interface{}
				if len(t.FormData) > 0 {
					_ = json.Unmarshal(t.FormData, &tfd)
				}
				if mesaStr(tfd, "comiteTaskId") == ct.ID {
					art = &tasks[i]
					d.Vinculo = "exacto"
					break
				}
			}
			if art == nil && vinculos != nil {
				if id, _ := vinculos["articulacionTaskId"].(string); id != "" {
					if t, ok := tasksByID[id]; ok && !usado[t.ID] {
						tt := t
						art = &tt
						d.Vinculo = "exacto"
					}
				}
			}
			// 2) Aproximado (solo con barrera, mesas anteriores): misma barrera,
			// mismo enlace, creada justo después de la comité y sin otra candidata.
			if art == nil && barrierID != "" && enlaceID != "" {
				var cand []int
				for i := range tasks {
					t := tasks[i]
					if t.Type != models.CaseTaskTypeArticulacionTerritorial || usado[t.ID] ||
						t.BarrierID == nil || *t.BarrierID != barrierID || t.AssignedUserID != enlaceID ||
						!mesaEnVentana(t.CreatedAt, ct.CompletedAt) {
						continue
					}
					var tfd map[string]interface{}
					if len(t.FormData) > 0 {
						_ = json.Unmarshal(t.FormData, &tfd)
					}
					if mesaStr(tfd, "comiteTaskId") != "" {
						continue
					}
					cand = append(cand, i)
				}
				if len(cand) == 1 {
					art = &tasks[cand[0]]
					d.Vinculo = "aproximado"
				}
			}

			if art == nil {
				d.Nota = "Sin registro"
			} else {
				usado[art.ID] = true
				d.Encontrado = true
				if art.Status == models.CaseTaskStatusDone && art.BarrierID == nil {
					d.Estado, d.EstadoLabel = "respondida", "Respondida"
					if art.Result != nil {
						d.Resumen = strings.TrimSpace(*art.Result)
					}
				} else if art.Status == models.CaseTaskStatusDone {
					// Con barrera: la ToDo inicial se cierra sin texto y la respuesta es
					// una gestión Done posterior sobre la misma barrera.
					d.Estado, d.EstadoLabel = "respondida", "Respondida"
					var resp *models.CaseTask
					for i := range tasks {
						t := tasks[i]
						if t.Type == models.CaseTaskTypeArticulacionTerritorial && t.ID != art.ID &&
							t.Status == models.CaseTaskStatusDone && t.Result != nil &&
							t.BarrierID != nil && art.BarrierID != nil && *t.BarrierID == *art.BarrierID &&
							!t.CreatedAt.Before(art.CreatedAt) {
							if resp == nil || t.CreatedAt.Before(resp.CreatedAt) {
								resp = &tasks[i]
							}
						}
					}
					if resp != nil && resp.Result != nil {
						d.Resumen = strings.TrimSpace(*resp.Result)
					} else if art.Result != nil {
						d.Resumen = strings.TrimSpace(*art.Result)
					}
				} else {
					d.Estado, d.EstadoLabel = "pendiente", "Pendiente de respuesta"
				}
			}
			item.Derivados = append(item.Derivados, d)
		}

		// ── Mecanismo articulador ─────────────────────────────────────────────
		if decisiones["mecanismo_articulador"] {
			d := mesaTecnicaDerivado{Tipo: "mecanismo_articulador", Titulo: "Mecanismo articulador"}
			mcID := mesaStr(fd, "assignedUserId")
			d.Destino = nombre(mcID)
			d.Nivel = mesaStr(fd, "nivelMecanismoTexto")
			if d.Nivel == "" {
				d.Nivel = mecanismoScopeLabels[mesaStr(fd, "nivelMecanismo")]
			}

			var mech *models.CaseArticulatingMechanism
			if vinculos != nil {
				if id, _ := vinculos["mecanismoId"].(string); id != "" {
					if m, ok := mechByID[id]; ok {
						mm := m
						mech = &mm
						d.Vinculo = "exacto"
					}
				}
			}
			if mech == nil && mcID != "" {
				var cand []models.CaseArticulatingMechanism
				for _, m := range mechs {
					if m.AssignedUserID == mcID && !usado["mec:"+m.ID] && mesaEnVentana(m.CreatedAt, ct.CompletedAt) {
						cand = append(cand, m)
					}
				}
				if len(cand) == 1 {
					mech = &cand[0]
					d.Vinculo = "aproximado"
				}
			}

			if mech == nil {
				d.Nota = "Sin registro"
			} else {
				usado["mec:"+mech.ID] = true
				d.Encontrado = true
				if mech.AssignedUserName != "" {
					d.Destino = mech.AssignedUserName
				}
				if l := mecanismoScopeLabels[mech.Scope]; l != "" {
					d.Nivel = l
				}
				var partes []string
				for _, p := range []*string{mech.DepartmentName, mech.CityName, mech.TownName} {
					if p != nil && strings.TrimSpace(*p) != "" {
						partes = append(partes, strings.TrimSpace(*p))
					}
				}
				d.Ubicacion = strings.Join(partes, " / ")
				if gestionesMec[mech.ID] > 0 || comentarios[mech.ID] > 0 {
					d.Estado, d.EstadoLabel = "con_gestion", "Con gestión registrada"
				} else {
					d.Estado, d.EstadoLabel = "activo", "Activo"
				}
			}
			item.Derivados = append(item.Derivados, d)
		}

		// ── Oficio ────────────────────────────────────────────────────────────
		if decisiones["oficio"] {
			d := mesaTecnicaDerivado{Tipo: "oficio", Titulo: "Oficio"}
			var letter *models.EntityLetter
			if vinculos != nil {
				if id, _ := vinculos["entityLetterId"].(string); id != "" {
					if l, ok := letterByID[id]; ok {
						ll := l
						letter = &ll
						d.Vinculo = "exacto"
					}
				}
			}
			// Mesas anteriores: no hay referencia directa comité → oficio. Solo se
			// acepta la tarea proyectar_oficio de la comité si es la única en la
			// ventana de tiempo; si no, se informa sin estado.
			if letter == nil {
				var cand []models.CaseTask
				for _, t := range tasks {
					if t.Type == "proyectar_oficio" && t.EntityLetterID != nil && mesaEnVentana(t.CreatedAt, ct.CompletedAt) &&
						strings.Contains(t.Description, "Decisión de comité") && !usado["of:"+t.ID] {
						cand = append(cand, t)
					}
				}
				if len(cand) == 1 {
					if l, ok := letterByID[*cand[0].EntityLetterID]; ok {
						ll := l
						letter = &ll
						d.Vinculo = "aproximado"
						usado["of:"+cand[0].ID] = true
					}
				}
			}
			if letter == nil {
				d.Nota = "Oficio generado (ver sección de oficios)"
			} else {
				d.Encontrado = true
				d.Estado = letter.State
				d.EstadoLabel = entityLetterStateLabels[letter.State]
				if d.EstadoLabel == "" {
					d.EstadoLabel = letter.State
				}
				if letter.NumeroRadicado != nil && strings.TrimSpace(*letter.NumeroRadicado) != "" {
					d.Resumen = "Radicado " + strings.TrimSpace(*letter.NumeroRadicado)
				}
			}
			item.Derivados = append(item.Derivados, d)
		}

		out = append(out, item)
	}

	ctx.JSON(http.StatusOK, out)
}
