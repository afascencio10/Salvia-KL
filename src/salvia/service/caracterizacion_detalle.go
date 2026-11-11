package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"bitsflow/internal/models"
	salvia_config "bitsflow/salvia/config"
)

// ─────────────────────────────────────────────────────────────────────────────
// Entrevista de caracterización: detalle de la remisión y timeline de cambios.
//
//  1. Columna emergency_measure_referral.characterization_submission_id: se
//     escribe en el init y al cerrar la entrevista (caracterizado) y se lee con
//     submissionCaracterizacionDeRemision (cae al form_data de la última tarea
//     si la columna está vacía).
//  2. Bloque de solo lectura del detalle: CaracterizacionReader arma las
//     secciones con etiquetas legibles a partir de GetFormSubmissionStructured.
//  3. Foto de respuestas (form_data.answersSnapshot): permite listar, en el
//     timeline, las preguntas que cambiaron entre dos guardados de la entrevista.
// ─────────────────────────────────────────────────────────────────────────────

// formSubmissionStructuredReader es la parte del FormService que se usa aquí.
type formSubmissionStructuredReader interface {
	GetFormSubmissionStructured(ctx context.Context, formID, submissionID string) (*FormSubmissionStructured, error)
}

// ── Enlace remisión <-> submission ───────────────────────────────────────────

// guardarSubmissionEnRemision escribe la columna characterization_submission_id
// de la remisión (UPDATE acotado por id). Sirve dentro o fuera de una transacción.
func guardarSubmissionEnRemision(db *gorm.DB, refID, submissionID string) error {
	refID = strings.TrimSpace(refID)
	submissionID = strings.TrimSpace(submissionID)
	if refID == "" || submissionID == "" {
		return nil
	}
	return db.Exec(`
		UPDATE salvia.emergency_measure_referral
		   SET characterization_submission_id = ?
		 WHERE id::text = ?
		   AND deleted_at IS NULL
	`, submissionID, refID).Error
}

// submissionCaracterizacionDeRemision es el helper ÚNICO de lectura: devuelve el
// submission de la caracterización de la remisión o "" si no tiene. Usa la
// columna y, si está vacía (remisiones caracterizadas antes de que existiera),
// cae al form_data.submissionId de la última tarea entrevista_caracterizacion.
func submissionCaracterizacionDeRemision(ctx context.Context, db *gorm.DB, refID string) string {
	refID = strings.TrimSpace(refID)
	if db == nil || refID == "" {
		return ""
	}
	db = db.WithContext(ctx)
	var col string
	if err := db.Raw(`
		SELECT COALESCE(BTRIM(characterization_submission_id), '')
		  FROM salvia.emergency_measure_referral
		 WHERE id::text = ?
		   AND deleted_at IS NULL
	`, refID).Scan(&col).Error; err != nil {
		log.Printf("[submissionCaracterizacionDeRemision] WARN: no se pudo leer la columna: %v", err)
	}
	if submissionCaracterizacionValido(db, col) {
		return strings.TrimSpace(col)
	}
	var fallback string
	if err := db.Raw(`
		SELECT COALESCE(form_data->>'submissionId', '')
		  FROM salvia.case_task
		 WHERE emergency_measure_referral_id::text = ?
		   AND type = ?
		   AND deleted_at IS NULL
		   AND jsonb_typeof(form_data) = 'object'
		   AND COALESCE(BTRIM(form_data->>'submissionId'), '') <> ''
		 ORDER BY created_at DESC
		 LIMIT 1
	`, refID, "entrevista_caracterizacion").Scan(&fallback).Error; err != nil {
		log.Printf("[submissionCaracterizacionDeRemision] WARN: no se pudo leer el form_data de la entrevista: %v", err)
		return ""
	}
	if submissionCaracterizacionValido(db, fallback) {
		return strings.TrimSpace(fallback)
	}
	return ""
}

// ── Lectura aplanada del submission ──────────────────────────────────────────

type caracterizacionPreguntaLeida struct {
	ID       string
	Etiqueta string
	Tipo     string
	Path     string
	Opciones map[string]string // value -> label (opciones inline)
	Valor    string            // valor normalizado (no legible)
}

type caracterizacionBloqueLeido struct {
	OrdenForm int
	ID        string
	Pregunta  *caracterizacionPreguntaLeida
	Grupo     string
	Item      string
	Entradas  [][]caracterizacionPreguntaLeida
}

type caracterizacionSeccionLeida struct {
	Nombre  string
	Bloques []caracterizacionBloqueLeido
}

// caracterizacionLeida contiene SOLO lo visible y respondido (secciones) y los
// nombres/orden de TODAS las preguntas y grupos (para nombrar cambios).
type caracterizacionLeida struct {
	Secciones []caracterizacionSeccionLeida
	Nombres   map[string]string // question_id -> question.description
	Grupos    map[string]string // repeater_group_id -> nombre del grupo
	Orden     map[string]int    // question_id / repeater_group_id -> posición en el formulario
}

// normalizarValorCaracterizacion deja el valor en una forma comparable.
func normalizarValorCaracterizacion(tipo, v string) string {
	v = strings.TrimSpace(v)
	switch tipo {
	case "multiple":
		partes := []string{}
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				partes = append(partes, p)
			}
		}
		sort.Strings(partes)
		return strings.Join(partes, ",")
	case "boolean":
		return strings.ToLower(v)
	}
	return v
}

func nuevaPreguntaLeida(q QuestionStructure, answer *models.Answer) (caracterizacionPreguntaLeida, bool) {
	if q.QuestionTypeID == "info" || answer == nil {
		return caracterizacionPreguntaLeida{}, false
	}
	valor := normalizarValorCaracterizacion(q.QuestionTypeID, answer.Value)
	if valor == "" {
		return caracterizacionPreguntaLeida{}, false
	}
	p := caracterizacionPreguntaLeida{
		ID:       q.ID,
		Etiqueta: strings.TrimSpace(q.Description),
		Tipo:     q.QuestionTypeID,
		Valor:    valor,
	}
	if q.StateOptionsPath != nil {
		p.Path = strings.TrimSpace(*q.StateOptionsPath)
	}
	if len(q.Options) > 0 {
		p.Opciones = make(map[string]string, len(q.Options))
		for _, o := range q.Options {
			p.Opciones[o.Value] = o.Label
		}
	}
	return p, true
}

// aplanarCaracterizacion recorre el árbol estructurado y conserva solo las
// preguntas visibles con respuesta, en el orden del formulario.
func aplanarCaracterizacion(fs *FormSubmissionStructured) *caracterizacionLeida {
	out := &caracterizacionLeida{
		Nombres: map[string]string{},
		Grupos:  map[string]string{},
		Orden:   map[string]int{},
	}
	if fs == nil {
		return out
	}
	pos := 0
	for _, sec := range fs.Sections {
		bloques := []caracterizacionBloqueLeido{}
		for _, q := range sec.Questions {
			out.Nombres[q.ID] = strings.TrimSpace(q.Description)
			if !sec.SubmissionVisible || !q.SubmissionVisible {
				bloques = append(bloques, caracterizacionBloqueLeido{OrdenForm: q.Order, ID: q.ID})
				continue
			}
			b := caracterizacionBloqueLeido{OrdenForm: q.Order, ID: q.ID}
			if p, ok := nuevaPreguntaLeida(q.QuestionStructure, q.Answer); ok {
				b.Pregunta = &p
			}
			bloques = append(bloques, b)
		}
		for _, r := range sec.Repeaters {
			out.Grupos[r.ID] = strings.TrimSpace(r.Name)
			b := caracterizacionBloqueLeido{OrdenForm: r.Order, ID: r.ID, Grupo: strings.TrimSpace(r.Name)}
			if r.ItemName != nil {
				b.Item = strings.TrimSpace(*r.ItemName)
			}
			if sec.SubmissionVisible && r.SubmissionVisible {
				entries := append([]RepeaterEntryStructured(nil), r.Entries...)
				sort.SliceStable(entries, func(i, j int) bool { return entries[i].Iteration < entries[j].Iteration })
				for _, e := range entries {
					respuestas := []caracterizacionPreguntaLeida{}
					for _, eq := range e.Questions {
						out.Nombres[eq.ID] = strings.TrimSpace(eq.Description)
						if !eq.SubmissionVisible {
							continue
						}
						if p, ok := nuevaPreguntaLeida(eq.QuestionStructure, eq.Answer); ok {
							respuestas = append(respuestas, p)
						}
					}
					if len(respuestas) > 0 {
						b.Entradas = append(b.Entradas, respuestas)
					}
				}
			}
			bloques = append(bloques, b)
		}
		sort.SliceStable(bloques, func(i, j int) bool { return bloques[i].OrdenForm < bloques[j].OrdenForm })
		visibles := []caracterizacionBloqueLeido{}
		for _, b := range bloques {
			pos++
			out.Orden[b.ID] = pos
			if b.Pregunta != nil || len(b.Entradas) > 0 {
				visibles = append(visibles, b)
			}
		}
		if len(visibles) > 0 {
			out.Secciones = append(out.Secciones, caracterizacionSeccionLeida{Nombre: strings.TrimSpace(sec.Name), Bloques: visibles})
		}
	}
	return out
}

// leerCaracterizacion lee el submission por el motor de formularios.
func leerCaracterizacion(ctx context.Context, forms formSubmissionStructuredReader, submissionID string) (*caracterizacionLeida, error) {
	if forms == nil {
		return nil, fmt.Errorf("leer caracterización: sin servicio de formularios")
	}
	fs, err := forms.GetFormSubmissionStructured(ctx, caracterizacionFormID, strings.TrimSpace(submissionID))
	if err != nil {
		return nil, fmt.Errorf("leer caracterización: %w", err)
	}
	return aplanarCaracterizacion(fs), nil
}

// ── Foto de respuestas y detección de cambios ────────────────────────────────

// fotoRespuestasCaracterizacion es la foto guardada en form_data.answersSnapshot:
//   - Preguntas: question_id -> valor normalizado (solo visibles y respondidas;
//     las preguntas dentro de repetibles NO van aquí).
//   - Grupos: repeater_group_id -> huella SHA-256 del contenido de todas sus
//     entradas (insensible al orden de las entradas y al id de cada entrada).
type fotoRespuestasCaracterizacion struct {
	V         int               `json:"v"`
	Preguntas map[string]string `json:"preguntas"`
	Grupos    map[string]string `json:"grupos"`
}

func huellaEntradasCaracterizacion(entradas [][]caracterizacionPreguntaLeida) string {
	lineas := make([]string, 0, len(entradas))
	for _, e := range entradas {
		pares := make([]string, 0, len(e))
		for _, p := range e {
			pares = append(pares, p.ID+"="+p.Valor)
		}
		sort.Strings(pares)
		lineas = append(lineas, strings.Join(pares, "\x1f"))
	}
	sort.Strings(lineas)
	sum := sha256.Sum256([]byte(strings.Join(lineas, "\x1e")))
	return hex.EncodeToString(sum[:])
}

func fotoDeCaracterizacion(l *caracterizacionLeida) *fotoRespuestasCaracterizacion {
	foto := &fotoRespuestasCaracterizacion{V: 1, Preguntas: map[string]string{}, Grupos: map[string]string{}}
	for _, sec := range l.Secciones {
		for _, b := range sec.Bloques {
			if b.Pregunta != nil {
				foto.Preguntas[b.Pregunta.ID] = b.Pregunta.Valor
			} else if len(b.Entradas) > 0 {
				foto.Grupos[b.ID] = huellaEntradasCaracterizacion(b.Entradas)
			}
		}
	}
	return foto
}

// fotoDeFormData extrae answersSnapshot de un form_data (nil si no existe).
func fotoDeFormData(raw []byte) *fotoRespuestasCaracterizacion {
	if len(raw) == 0 {
		return nil
	}
	var wrapper struct {
		Snapshot *fotoRespuestasCaracterizacion `json:"answersSnapshot"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil || wrapper.Snapshot == nil {
		return nil
	}
	if wrapper.Snapshot.Preguntas == nil {
		wrapper.Snapshot.Preguntas = map[string]string{}
	}
	if wrapper.Snapshot.Grupos == nil {
		wrapper.Snapshot.Grupos = map[string]string{}
	}
	return wrapper.Snapshot
}

func idsDistintos(a, b map[string]string) []string {
	ids := []string{}
	for id, va := range a {
		if vb, ok := b[id]; !ok || vb != va {
			ids = append(ids, id)
		}
	}
	for id := range b {
		if _, ok := a[id]; !ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func nombresEnOrden(ids []string, nombres map[string]string, orden map[string]int) []string {
	sort.Slice(ids, func(i, j int) bool {
		oi, oj := orden[ids[i]], orden[ids[j]]
		if oi != oj {
			return oi < oj
		}
		return ids[i] < ids[j]
	})
	out := []string{}
	visto := map[string]bool{}
	for _, id := range ids {
		n := strings.TrimSpace(nombres[id])
		if n == "" || visto[n] {
			continue
		}
		visto[n] = true
		out = append(out, n)
	}
	return out
}

// cambiosCaracterizacion compara dos fotos y devuelve los NOMBRES de las
// preguntas modificadas (question.description) y de los grupos repetibles
// modificados (repeater_group.name), en el orden del formulario. Una pregunta
// que se respondió o se vació cuenta como modificada. Nunca devuelve valores.
func cambiosCaracterizacion(prev, cur *fotoRespuestasCaracterizacion, l *caracterizacionLeida) (preguntas, grupos []string) {
	preguntas = nombresEnOrden(idsDistintos(prev.Preguntas, cur.Preguntas), l.Nombres, l.Orden)
	grupos = nombresEnOrden(idsDistintos(prev.Grupos, cur.Grupos), l.Grupos, l.Orden)
	return preguntas, grupos
}

func entrecomillar(nombres []string) string {
	q := make([]string, len(nombres))
	for i, n := range nombres {
		q[i] = "«" + n + "»"
	}
	return strings.Join(q, ", ")
}

// Textos del timeline al guardar la entrevista (rama caracterizado).
const (
	descCaracterizacionCompletada = "Se completó la entrevista de caracterización. La remisión pasa a revisión de caracterización."
	descCaracterizacionSinCambios = "El Agente de Medidas volvió a guardar la entrevista de caracterización tras la devolución sin modificar ninguna pregunta. La remisión pasa a revisión de caracterización."
	descCaracterizacionEditada    = "El Agente de Medidas corrigió la entrevista de caracterización tras la devolución. La remisión pasa a revisión de caracterización."
	descCaracterizacionIndeterm   = "El Agente de Medidas volvió a guardar la entrevista de caracterización tras la devolución. No fue posible determinar qué preguntas cambiaron. La remisión pasa a revisión de caracterización."
)

// eventoCaracterizacionGuardada decide el evento de timeline al guardar la
// entrevista. yaGuardadaAntes indica que existe una entrevista Done previa de la
// remisión (es decir, hubo devolución). Función pura.
func eventoCaracterizacionGuardada(yaGuardadaAntes bool, prev, cur *fotoRespuestasCaracterizacion, l *caracterizacionLeida) (eventType, timelineType, descripcion string) {
	if !yaGuardadaAntes {
		return models.TimelineEventCaracterizacionCompletada, models.TimelineTypeCaracterizacionCompletada, descCaracterizacionCompletada
	}
	if prev == nil || cur == nil || l == nil {
		return models.TimelineEventCaracterizacionEditada, models.TimelineTypeCaracterizacionEditada, descCaracterizacionIndeterm
	}
	preguntas, grupos := cambiosCaracterizacion(prev, cur, l)
	if len(preguntas) == 0 && len(grupos) == 0 {
		return models.TimelineEventCaracterizacionEditada, models.TimelineTypeCaracterizacionSinCambios, descCaracterizacionSinCambios
	}
	desc := descCaracterizacionEditada
	if len(preguntas) > 0 {
		desc += " Preguntas modificadas: " + entrecomillar(preguntas) + "."
	}
	if len(grupos) > 0 {
		desc += " Grupos modificados: " + entrecomillar(grupos) + "."
	}
	return models.TimelineEventCaracterizacionEditada, models.TimelineTypeCaracterizacionEditada, desc
}

// ── Detalle de solo lectura para la pantalla de la remisión ──────────────────

// CaracterizacionRespuesta es una pregunta respondida con su valor legible.
type CaracterizacionRespuesta struct {
	Etiqueta string `json:"etiqueta"`
	Valor    string `json:"valor"`
}

// CaracterizacionEntrada es una fila de un repetible (miembro, beneficiario...).
type CaracterizacionEntrada struct {
	Titulo     string                     `json:"titulo"`
	Respuestas []CaracterizacionRespuesta `json:"respuestas"`
}

// CaracterizacionBloque es una pregunta suelta (Tipo "pregunta") o un repetible
// (Tipo "grupo") dentro de una sección.
type CaracterizacionBloque struct {
	Tipo     string                   `json:"tipo"`
	Etiqueta string                   `json:"etiqueta"`
	Valor    string                   `json:"valor,omitempty"`
	Entradas []CaracterizacionEntrada `json:"entradas,omitempty"`
}

// CaracterizacionSeccion agrupa las respuestas de una sección del formulario.
type CaracterizacionSeccion struct {
	Nombre  string                  `json:"nombre"`
	Bloques []CaracterizacionBloque `json:"bloques"`
}

// CaracterizacionDetalle es la última versión guardada de la entrevista.
type CaracterizacionDetalle struct {
	SubmissionID string                   `json:"submissionId"`
	Secciones    []CaracterizacionSeccion `json:"secciones"`
}

// CaracterizacionReader entrega la entrevista de una remisión para el detalle.
// Devuelve nil, nil si la remisión no tiene caracterización.
type CaracterizacionReader interface {
	PorRemision(ctx context.Context, referralID string) (*CaracterizacionDetalle, error)
}

type caracterizacionReader struct {
	db    *gorm.DB
	forms formSubmissionStructuredReader
}

// NewCaracterizacionReader crea el lector del detalle. Lee siempre el submission
// vigente, por lo que refleja las correcciones hechas tras una devolución.
func NewCaracterizacionReader(db *gorm.DB, forms FormService) CaracterizacionReader {
	return &caracterizacionReader{db: db, forms: forms}
}

func (r *caracterizacionReader) PorRemision(ctx context.Context, referralID string) (*CaracterizacionDetalle, error) {
	sid := submissionCaracterizacionDeRemision(ctx, r.db, referralID)
	if sid == "" {
		return nil, nil
	}
	leida, err := leerCaracterizacion(ctx, r.forms, sid)
	if err != nil {
		return nil, err
	}
	et := cargarEtiquetasCaracterizacion(ctx, r.db, leida)
	return &CaracterizacionDetalle{SubmissionID: sid, Secciones: construirSeccionesCaracterizacion(leida, et)}, nil
}

// caracterizacionEtiquetas resuelve valores guardados a texto legible.
type caracterizacionEtiquetas struct {
	enums    map[string]map[string]string // categoría -> i_code -> etiqueta
	deptos   map[string]string            // department_id -> nombre
	ciudades map[string]string            // city_id -> nombre
}

// Rutas de opciones (question.state_options_path) que se resuelven por catálogo.
const (
	pathDepartamentos = "departments"
	pathCiudades      = "geo.residencia.cities"
	prefijoPathEnums  = "enums."
)

// cargarEtiquetasCaracterizacion carga solo lo necesario. Un fallo de lectura
// no aborta: el valor sin resolver se muestra tal cual guardado.
func cargarEtiquetasCaracterizacion(ctx context.Context, db *gorm.DB, l *caracterizacionLeida) *caracterizacionEtiquetas {
	et := &caracterizacionEtiquetas{
		enums:    map[string]map[string]string{},
		deptos:   map[string]string{},
		ciudades: map[string]string{},
	}
	if db == nil {
		return et
	}
	db = db.WithContext(ctx)
	categorias := map[string]bool{}
	idsCiudad := map[string]bool{}
	var usaDeptos bool
	visitar := func(p caracterizacionPreguntaLeida) {
		switch {
		case strings.HasPrefix(p.Path, prefijoPathEnums):
			categorias[strings.TrimPrefix(p.Path, prefijoPathEnums)] = true
		case p.Path == pathDepartamentos:
			usaDeptos = true
		case p.Path == pathCiudades:
			idsCiudad[p.Valor] = true
		}
	}
	for _, sec := range l.Secciones {
		for _, b := range sec.Bloques {
			if b.Pregunta != nil {
				visitar(*b.Pregunta)
			}
			for _, e := range b.Entradas {
				for _, p := range e {
					visitar(p)
				}
			}
		}
	}

	if len(categorias) > 0 {
		type fila struct {
			Category string `gorm:"column:category"`
			ICode    string `gorm:"column:icode"`
			Code     string `gorm:"column:code"`
			Name     string `gorm:"column:name"`
		}
		var filas []fila
		if err := db.Raw(`
			SELECT victim_case_form2_enums_category AS category,
			       victim_case_form2_enums_i_code::text AS icode,
			       victim_case_form2_enums_code AS code,
			       COALESCE(victim_case_form2_enums_name, '') AS name
			  FROM salvia.victim_case_form2_enums
		`).Scan(&filas).Error; err != nil {
			log.Printf("[cargarEtiquetasCaracterizacion] WARN: enums: %v", err)
		}
		for _, f := range filas {
			if !categorias[f.Category] {
				continue
			}
			// Misma etiqueta que el dropdown: Locale["sp"][categoría_código].
			etiqueta := salvia_config.Locale["sp"][f.Category+"_"+f.Code]
			if strings.TrimSpace(etiqueta) == "" {
				etiqueta = f.Name
			}
			if et.enums[f.Category] == nil {
				et.enums[f.Category] = map[string]string{}
			}
			et.enums[f.Category][f.ICode] = etiqueta
		}
	}

	if usaDeptos {
		type fila struct {
			ID   string `gorm:"column:id"`
			Name string `gorm:"column:name"`
		}
		var filas []fila
		if err := db.Raw(`SELECT department_id::text AS id, department_name AS name FROM security.department`).Scan(&filas).Error; err != nil {
			log.Printf("[cargarEtiquetasCaracterizacion] WARN: departamentos: %v", err)
		}
		for _, f := range filas {
			et.deptos[f.ID] = f.Name
		}
	}

	if len(idsCiudad) > 0 {
		ids := make([]string, 0, len(idsCiudad))
		for id := range idsCiudad {
			ids = append(ids, id)
		}
		type fila struct {
			ID   string `gorm:"column:id"`
			Name string `gorm:"column:name"`
		}
		var filas []fila
		if err := db.Raw(`SELECT city_id::text AS id, city_name AS name FROM security.city WHERE city_id::text IN ?`, ids).Scan(&filas).Error; err != nil {
			log.Printf("[cargarEtiquetasCaracterizacion] WARN: ciudades: %v", err)
		}
		for _, f := range filas {
			et.ciudades[f.ID] = f.Name
		}
	}
	return et
}

func formatearFechaCaracterizacion(tipo, v string) string {
	switch tipo {
	case "date":
		if len(v) >= 10 {
			if t, err := time.Parse("2006-01-02", v[:10]); err == nil {
				return t.Format("02/01/2006")
			}
		}
	case "datetime":
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02T15:04:05"} {
			if t, err := time.Parse(layout, v); err == nil {
				return t.Format("02/01/2006 15:04")
			}
		}
	}
	return v
}

// valorLegibleCaracterizacion devuelve la etiqueta que ve la persona, nunca el
// código ni el i_code. Si un valor no se puede resolver se muestra tal cual.
func (et *caracterizacionEtiquetas) valorLegible(p caracterizacionPreguntaLeida) string {
	resolver := func(v string) string {
		switch {
		case strings.HasPrefix(p.Path, prefijoPathEnums):
			if e, ok := et.enums[strings.TrimPrefix(p.Path, prefijoPathEnums)][v]; ok {
				return e
			}
		case p.Path == pathDepartamentos:
			if e, ok := et.deptos[v]; ok {
				return e
			}
		case p.Path == pathCiudades:
			if e, ok := et.ciudades[v]; ok {
				return e
			}
		}
		if e, ok := p.Opciones[v]; ok {
			return e
		}
		return v
	}
	switch p.Tipo {
	case "boolean":
		if p.Valor == "true" {
			return "Sí"
		}
		if p.Valor == "false" {
			return "No"
		}
		return p.Valor
	case "multiple":
		partes := strings.Split(p.Valor, ",")
		out := make([]string, 0, len(partes))
		for _, v := range partes {
			out = append(out, resolver(v))
		}
		return strings.Join(out, ", ")
	case "date", "datetime":
		return formatearFechaCaracterizacion(p.Tipo, p.Valor)
	}
	return resolver(p.Valor)
}

func construirSeccionesCaracterizacion(l *caracterizacionLeida, et *caracterizacionEtiquetas) []CaracterizacionSeccion {
	out := make([]CaracterizacionSeccion, 0, len(l.Secciones))
	for _, sec := range l.Secciones {
		s := CaracterizacionSeccion{Nombre: sec.Nombre, Bloques: make([]CaracterizacionBloque, 0, len(sec.Bloques))}
		for _, b := range sec.Bloques {
			if b.Pregunta != nil {
				s.Bloques = append(s.Bloques, CaracterizacionBloque{
					Tipo:     "pregunta",
					Etiqueta: b.Pregunta.Etiqueta,
					Valor:    et.valorLegible(*b.Pregunta),
				})
				continue
			}
			grupo := CaracterizacionBloque{Tipo: "grupo", Etiqueta: b.Grupo, Entradas: make([]CaracterizacionEntrada, 0, len(b.Entradas))}
			item := b.Item
			if item == "" {
				item = "Elemento"
			}
			for i, e := range b.Entradas {
				entrada := CaracterizacionEntrada{
					Titulo:     fmt.Sprintf("%s %d", item, i+1),
					Respuestas: make([]CaracterizacionRespuesta, 0, len(e)),
				}
				for _, p := range e {
					entrada.Respuestas = append(entrada.Respuestas, CaracterizacionRespuesta{Etiqueta: p.Etiqueta, Valor: et.valorLegible(p)})
				}
				grupo.Entradas = append(grupo.Entradas, entrada)
			}
			s.Bloques = append(s.Bloques, grupo)
		}
		out = append(out, s)
	}
	return out
}
