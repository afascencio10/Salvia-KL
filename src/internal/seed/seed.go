// Package seed aplica al arrancar los datos sin los cuales la aplicación no
// funciona: definiciones de formularios dinámicos que el código abre por un UUID
// fijo. No son datos de ejemplo ni de prueba — si faltan, la pantalla que los usa
// se rompe.
//
// Por qué va en el arranque y no en un script aparte: el formulario de cierre
// psicosocial se aplicaba a mano y en algún ambiente nadie lo corrió, así que el
// cierre por imposibilidad de contacto fallaba con un 404. Un paso manual que hay
// que recordar en cada base termina olvidándose.
package seed

import (
	_ "embed"
	"fmt"
	"strings"

	"bitsflow/internal/models"

	"gorm.io/gorm"
)

//go:embed closure_form.sql
var closureFormSQL string

//go:embed seguimiento_v4_form.sql
var seguimientoV4FormSQL string

//go:embed caracterizacion_form.sql
var caracterizacionFormSQL string

//go:embed caracterizacion_sin_datos_caso.sql
var caracterizacionSinDatosCasoSQL string

//go:embed caracterizacion_resultado_enlaces.sql
var caracterizacionResultadoEnlacesSQL string

//go:embed caracterizacion_sin_estado_caso.sql
var caracterizacionSinEstadoCasoSQL string

//go:embed seguimiento_v4_medidas.sql
var seguimientoV4MedidasSQL string

//go:embed seguimiento_riesgo_inminente.sql
var seguimientoRiesgoInminenteSQL string

//go:embed seguimiento_v4_riesgo_inminente.sql
var seguimientoV4RiesgoInminenteSQL string

//go:embed seguimiento_v4_confirmar_bajo.sql
var seguimientoV4ConfirmarBajoSQL string

//go:embed seguimiento_v4_remision_plan.sql
var seguimientoV4RemisionPlanSQL string

//go:embed seguimiento_v4_extremo_barrera.sql
var seguimientoV4ExtremoBarreraSQL string

//go:embed seguimiento_v4_sin_institucion.sql
var seguimientoV4SinInstitucionSQL string

//go:embed seguimiento_v4_conclusion_acciones.sql
var seguimientoV4ConclusionAccionesSQL string

//go:embed seguimiento_v4_protectores.sql
var seguimientoV4ProtectoresSQL string

//go:embed seguimiento_v4_alcance.sql
var seguimientoV4AlcanceSQL string

//go:embed seguimiento_v4_entidades_sel.sql
var seguimientoV4EntidadesSelSQL string

//go:embed seguimiento_v4_sin_info_exclusion.sql
var seguimientoV4SinInfoExclusionSQL string

//go:embed seguimiento_v4_entidades_dic.sql
var seguimientoV4EntidadesDicSQL string

//go:embed seguimiento_v4_aprobacion.sql
var seguimientoV4AprobacionSQL string

//go:embed validation_tasks.sql
var validationTasksSQL string

// EnsureValidationTasks crea la case_task de validación en las remisiones
// psicosociales activas que no la tengan — sin ella, la pantalla de detalle no
// ofrece recepcionar ni devolver. Devuelve cuántas creó.
//
// Corre en cada arranque a propósito: en la vía del seguimiento la tarea se crea
// "best effort" y un fallo solo deja un WARN, así que esto es la red que recoge
// esos casos. Repara la condición, no una lista de remisiones; el archivo SQL
// explica qué deja fuera y por qué.
func EnsureValidationTasks(db *gorm.DB) (int64, error) {
	resultado := db.Exec(validationTasksSQL)
	if resultado.Error != nil {
		return 0, fmt.Errorf("reparando tareas de validación de remisiones: %w", resultado.Error)
	}
	return resultado.RowsAffected, nil
}

// EnsureClosureForm crea el formulario "Cierre de proceso psicosocial" si no está
// en la base, o lo revive si quedó borrado lógicamente. Devuelve true cuando tuvo
// que aplicarlo.
//
// En un arranque normal no escribe nada: comprueba primero y, si el formulario ya
// está activo, no toca la base. El SQL es idempotente de todos modos.
//
// formID lo pasa quien llama (service.ClosureFormID) para no repetir el UUID ni
// hacer que este paquete dependa de la capa de dominio.
func EnsureClosureForm(db *gorm.DB, formID string) (bool, error) {
	var activo int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`, formID,
	).Scan(&activo).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de cierre: %w", err)
	}
	if activo > 0 {
		return false, nil
	}

	if err := db.Exec(closureFormSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando el seed del formulario de cierre: %w", err)
	}

	// Se vuelve a comprobar: si el seed corrió pero el formulario sigue sin estar,
	// es que el UUID del código y el del archivo se separaron, y es mejor decirlo
	// al arrancar que dejar que falle cuando una profesional intente cerrar.
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`, formID,
	).Scan(&activo).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de cierre tras aplicarlo: %w", err)
	}
	if activo == 0 {
		return false, fmt.Errorf("el seed se aplicó pero el formulario %s sigue sin existir", formID)
	}

	return true, nil
}

// SeguimientoV4FormID es el formulario nuevo de seguimiento. No reemplaza al
// vigente (service.SeguimientoFormID) y no está registrado en OnEndFormSubmission,
// así que completarlo solo guarda respuestas.
const SeguimientoV4FormID = "c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f"

// SeguimientoV4FormDescription identifica esta versión del formulario. Si la fila
// ya existe con otro texto, el arranque vuelve a sembrar la definición.
const SeguimientoV4FormDescription = "Seguimiento V.4. Prototipo estable del 23 de octubre de 2026. Convive con el formulario vigente y todavía no ejecuta su lógica al completar."

// EnsureSeguimientoV4Form crea el formulario "Seguimiento V.4" si no está en la
// base, o reemplaza su definición cuando la descripción no es la de esta versión.
// Devuelve true cuando tuvo que aplicarlo. Si el formulario ya tiene envíos, el
// SQL aborta y no borra nada.
func EnsureSeguimientoV4Form(db *gorm.DB) (bool, error) {
	var actual string
	err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		SeguimientoV4FormID,
	).Scan(&actual).Error
	if err != nil {
		return false, fmt.Errorf("verificando el formulario de seguimiento V.4: %w", err)
	}
	if actual == SeguimientoV4FormDescription {
		return false, nil
	}

	if err := db.Exec(seguimientoV4FormSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando el seed del formulario de seguimiento V.4: %w", err)
	}

	if err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		SeguimientoV4FormID,
	).Scan(&actual).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de seguimiento V.4 tras aplicarlo: %w", err)
	}
	if actual != SeguimientoV4FormDescription {
		return false, fmt.Errorf("el seed se aplicó pero el formulario %s no quedó en la versión esperada", SeguimientoV4FormID)
	}

	return true, nil
}

// CaracterizacionFormID es el formulario dinámico "Entrevista de Caracterización"
// de Medidas de Emergencia. Coincide con constants.FormIDCaracterizacion y con la
// constante JS del frontend. No está registrado en OnEndFormSubmission, así que
// completarlo solo guarda respuestas (FASE 2b-1: sin precarga, sin enlace a la
// tarea y sin creación de medidas; eso es FASE 2b-2).
const CaracterizacionFormID = "f1a2c3d4-5e6f-4a1b-8c2d-3e4f5a6b7c8d"

// CaracterizacionFormDescription identifica esta versión del formulario. Si la
// fila ya existe con otro texto, el arranque vuelve a sembrar la definición.
const CaracterizacionFormDescription = "Entrevista de Caracterización de Medidas de Emergencia. FASE 2b-1 v3 del 2026: siembra la definición del formulario (8 secciones + resultado). No precarga answers, no enlaza el submission a la tarea ni crea medidas al completar."

// EnsureCaracterizacionForm crea el formulario "Entrevista de Caracterización" si
// no está en la base, o reemplaza su definición cuando la descripción no es la de
// esta versión. Devuelve true cuando tuvo que aplicarlo. Si el formulario ya tiene
// envíos, el SQL aborta y no borra nada. Copia de EnsureSeguimientoV4Form.
func EnsureCaracterizacionForm(db *gorm.DB) (bool, error) {
	var actual string
	err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		CaracterizacionFormID,
	).Scan(&actual).Error
	if err != nil {
		return false, fmt.Errorf("verificando el formulario de entrevista de caracterización: %w", err)
	}
	if actual == CaracterizacionFormDescription {
		return false, nil
	}

	if err := db.Exec(caracterizacionFormSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando el seed del formulario de entrevista de caracterización: %w", err)
	}

	if err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		CaracterizacionFormID,
	).Scan(&actual).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de entrevista de caracterización tras aplicarlo: %w", err)
	}
	if actual != CaracterizacionFormDescription {
		return false, fmt.Errorf("el seed se aplicó pero el formulario %s no quedó en la versión esperada", CaracterizacionFormID)
	}

	return true, nil
}

// caracterizacionPreguntaNombres es una de las preguntas que quita
// caracterizacion_sin_datos_caso.sql; sirve para saber si el cambio ya está.
const caracterizacionPreguntaNombres = "c0000001-0000-4000-8000-000000000101"

// EnsureCaracterizacionSinDatosCaso quita de la sección I de la caracterización
// las preguntas que ya están en el caso (identificación, perfil sociodemográfico
// y hechos victimizantes). Borrado lógico: las respuestas guardadas se conservan.
// Debe correr después de EnsureCaracterizacionForm, que al resembrar las vuelve a
// crear. Si el formulario no existe o ya están quitadas, no escribe nada.
// Devuelve true cuando las quitó.
func EnsureCaracterizacionSinDatosCaso(db *gorm.DB) (bool, error) {
	var activa int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		caracterizacionPreguntaNombres,
	).Scan(&activa).Error
	if err != nil {
		return false, fmt.Errorf("verificando las preguntas de datos del caso de la caracterización: %w", err)
	}
	if activa == 0 {
		return false, nil
	}

	if err := db.Exec(caracterizacionSinDatosCasoSQL).Error; err != nil {
		return false, fmt.Errorf("quitando las preguntas de datos del caso de la caracterización: %w", err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		caracterizacionPreguntaNombres,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando las preguntas de datos del caso tras quitarlas: %w", err)
	}
	if activa > 0 {
		return false, fmt.Errorf("las preguntas de datos del caso de la caracterización siguen activas")
	}
	return true, nil
}

// caracterizacionPreguntaEnlaceCR es una de las preguntas que agrega
// caracterizacion_resultado_enlaces.sql; sirve para saber si el cambio ya está.
const caracterizacionPreguntaEnlaceCR = "c0000001-0000-4000-8000-000000000907"

// EnsureCaracterizacionResultadoEnlaces separa en la sección Resultado la URL
// única de documentos en dos preguntas (remisión a Cruz Roja y declaración
// juramentada). Debe correr después de EnsureCaracterizacionForm. Si el
// formulario no existe o el cambio ya está, no escribe nada. Devuelve true
// cuando lo aplicó.
func EnsureCaracterizacionResultadoEnlaces(db *gorm.DB) (bool, error) {
	var form, activa int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`, CaracterizacionFormID,
	).Scan(&form).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de caracterización: %w", err)
	}
	if form == 0 {
		return false, nil
	}
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`, caracterizacionPreguntaEnlaceCR,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando los enlaces del resultado de la caracterización: %w", err)
	}
	if activa > 0 {
		return false, nil
	}

	if err := db.Exec(caracterizacionResultadoEnlacesSQL).Error; err != nil {
		return false, fmt.Errorf("separando los enlaces del resultado de la caracterización: %w", err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`, caracterizacionPreguntaEnlaceCR,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando los enlaces del resultado tras aplicarlos: %w", err)
	}
	if activa == 0 {
		return false, fmt.Errorf("los enlaces del resultado de la caracterización no quedaron creados")
	}
	return true, nil
}

// caracterizacionPreguntaEstadoCaso "Estado del caso: Caracterizado" de la sección
// Resultado. Se quita: el estado lo da completar la entrevista (AJU-9).
const caracterizacionPreguntaEstadoCaso = "c0000001-0000-4000-8000-000000000906"

// EnsureCaracterizacionSinEstadoCaso quita (borrado lógico) la pregunta "Estado del
// caso" de la entrevista de caracterización. Debe correr después de
// EnsureCaracterizacionForm y EnsureCaracterizacionResultadoEnlaces. Si la pregunta
// no está activa, no escribe nada. Devuelve true cuando la quitó.
func EnsureCaracterizacionSinEstadoCaso(db *gorm.DB) (bool, error) {
	var activa int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`, caracterizacionPreguntaEstadoCaso,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando la pregunta de estado del caso de la caracterización: %w", err)
	}
	if activa == 0 {
		return false, nil
	}
	if err := db.Exec(caracterizacionSinEstadoCasoSQL).Error; err != nil {
		return false, fmt.Errorf("quitando la pregunta de estado del caso de la caracterización: %w", err)
	}
	return true, nil
}

// EnsureSeguimientoV4Medidas agrega la sección «Seguimiento a medidas de emergencia»
// cuando el formulario ya existe y no se puede reemplazar porque tiene envíos.
// Si la sección ya está, o el formulario todavía no existe, no escribe nada.
// Devuelve true cuando insertó la sección.
func EnsureSeguimientoV4Medidas(db *gorm.DB) (bool, error) {
	const sectionID = "fc583234-5a64-45f1-aa9e-46e499fe6da4"
	var presente int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form_section WHERE id = ?`,
		sectionID,
	).Scan(&presente).Error
	if err != nil {
		return false, fmt.Errorf("verificando la sección de medidas de emergencia: %w", err)
	}
	if presente > 0 {
		return false, nil
	}

	if err := db.Exec(seguimientoV4MedidasSQL).Error; err != nil {
		return false, fmt.Errorf("agregando la sección de medidas de emergencia: %w", err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form_section WHERE id = ?`,
		sectionID,
	).Scan(&presente).Error; err != nil {
		return false, fmt.Errorf("verificando la sección de medidas de emergencia tras agregarla: %w", err)
	}
	// El SQL no inserta si el formulario V.4 todavía no existe. Eso no es un fallo:
	// quien crea el formulario ya incluye la sección.
	return presente > 0, nil
}

// EnsureSeguimientoRiesgoInminente agrega la pregunta booleana al seguimiento
// vigente, visible al elegir Medidas de Emergencia. Si la pregunta de medidas
// no está, no escribe nada.
func EnsureSeguimientoRiesgoInminente(db *gorm.DB) (bool, error) {
	const questionID = "b7e4c2a1-9f30-4c58-8d16-5a2e7b3c0d48"
	return ensureQuestion(db, questionID, seguimientoRiesgoInminenteSQL, "de riesgo inminente del seguimiento")
}

// EnsureSeguimientoV4RiesgoInminente agrega la pregunta booleana al seguimiento V.4,
// justo después de las medidas a las que remite. El UUID es el de la clave
// q:plan.riesgoInminente. Si la fila está borrada, el SQL la restaura. Si ya está
// activa, no escribe nada.
func EnsureSeguimientoV4RiesgoInminente(db *gorm.DB) (bool, error) {
	const questionID = "10164e84-0e54-4ebc-80f2-8143c90820e1"
	var activa int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&activa).Error
	if err != nil {
		return false, fmt.Errorf("verificando la pregunta de riesgo inminente del seguimiento V.4: %w", err)
	}
	if activa > 0 {
		return false, nil
	}

	if err := db.Exec(seguimientoV4RiesgoInminenteSQL).Error; err != nil {
		return false, fmt.Errorf("agregando la pregunta de riesgo inminente del seguimiento V.4: %w", err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando la pregunta de riesgo inminente del seguimiento V.4 tras agregarla: %w", err)
	}
	return activa > 0, nil
}

// EnsureSeguimientoV4ConfirmarBajo agrega el aviso y la confirmación de
// reasignación a riesgo bajo, justo después de los factores extremos. El UUID
// de la pregunta es el de q:risk.confirmarBajo. Si ya está activa, no mueve el
// orden y solo asegura la visibilidad.
func EnsureSeguimientoV4ConfirmarBajo(db *gorm.DB) (bool, error) {
	const questionID = "0a3f89a7-93af-490f-a5bf-5d9d6d1adbcd"
	var antes int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&antes).Error
	if err != nil {
		return false, fmt.Errorf("verificando la confirmación de riesgo bajo del seguimiento V.4: %w", err)
	}

	if err := db.Exec(seguimientoV4ConfirmarBajoSQL).Error; err != nil {
		return false, fmt.Errorf("agregando la confirmación de riesgo bajo del seguimiento V.4: %w", err)
	}

	var despues int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando la confirmación de riesgo bajo del seguimiento V.4 tras agregarla: %w", err)
	}
	return antes == 0 && despues > 0, nil
}

// EnsureSeguimientoV4RemisionPlan agrega el motivo de medidas, el aviso de
// aptitud psicosocial y el motivo de psicosocial. Si una pregunta ya está
// activa, no mueve el orden. El aviso lee formState.psicoRemisionState.
func EnsureSeguimientoV4RemisionPlan(db *gorm.DB) (bool, error) {
	const ids = "'a186dd5e-582a-4a08-b7e7-03e996ccecbc', '0815b8d9-465b-47ec-8a9f-89b6a087c298', '6f883e62-10a3-4647-9a1d-0ce0a2884bdf'"
	contar := `SELECT COUNT(*) FROM salvia.question WHERE id IN (` + ids + `) AND deleted_at IS NULL`
	var antes int64
	if err := db.Raw(contar).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando los motivos de remisión del seguimiento V.4: %w", err)
	}
	if err := db.Exec(seguimientoV4RemisionPlanSQL).Error; err != nil {
		return false, fmt.Errorf("agregando los motivos de remisión del seguimiento V.4: %w", err)
	}
	var despues int64
	if err := db.Raw(contar).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando los motivos de remisión del seguimiento V.4 tras agregarlos: %w", err)
	}
	return antes < despues, nil
}

// EnsureSeguimientoV4ExtremoBarrera agrega el aviso de medidas de emergencia,
// oculta departamento, municipio y vereda de la barrera nueva, y agrega
// Gestión administrativa - Llamada. Si el aviso ya está activo, no mueve el orden.
func EnsureSeguimientoV4ExtremoBarrera(db *gorm.DB) (bool, error) {
	const questionID = "b16284c9-344c-4f1e-b034-f35217359b8e"
	var antes int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&antes).Error
	if err != nil {
		return false, fmt.Errorf("verificando el aviso de medidas de emergencia del seguimiento V.4: %w", err)
	}
	if err := db.Exec(seguimientoV4ExtremoBarreraSQL).Error; err != nil {
		return false, fmt.Errorf("agregando el aviso de medidas de emergencia del seguimiento V.4: %w", err)
	}
	var despues int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando el aviso de medidas de emergencia del seguimiento V.4 tras agregarlo: %w", err)
	}
	return antes == 0 && despues > 0, nil
}

// EnsureSeguimientoV4SinInstitucion oculta «¿A qué institución acudió?» de la
// barrera nueva. La sede sigue en entity_branch_id. Las respuestas ya guardadas
// no se borran.
func EnsureSeguimientoV4SinInstitucion(db *gorm.DB) (bool, error) {
	const ids = "'41d098f8-4944-4ea0-a298-263e2e747aa3', 'a9ba47c7-94ba-4d36-ac5a-1510276ad861', '0c531625-e6ec-4669-97d5-afd1cf349758', '19531c57-621e-4b79-b6de-c5f25fab0194', '82e975bc-fcc5-497d-b145-305c330e5450', '2cc4e647-1405-4007-84ce-ad88792c7418'"
	contar := `SELECT COUNT(*) FROM salvia.question WHERE id IN (` + ids + `) AND deleted_at IS NULL`
	var antes int64
	if err := db.Raw(contar).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando la institución de la barrera nueva del seguimiento V.4: %w", err)
	}
	if err := db.Exec(seguimientoV4SinInstitucionSQL).Error; err != nil {
		return false, fmt.Errorf("ocultando la institución de la barrera nueva del seguimiento V.4: %w", err)
	}
	var despues int64
	if err := db.Raw(contar).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando la institución de la barrera nueva del seguimiento V.4 tras ocultarla: %w", err)
	}
	return antes > despues, nil
}

// EnsureSeguimientoV4ConclusionAcciones agrega el texto de las acciones
// desplegadas y el aviso de registrar las entidades destinatarias. Si una
// pregunta ya está activa, no mueve su orden.
func EnsureSeguimientoV4ConclusionAcciones(db *gorm.DB) (bool, error) {
	const ids = "'94eb1e7a-aaa1-4b29-99c7-ec60e888caa7', '0446659b-9f5b-45b3-b98e-56fb62b57ae6'"
	contar := `SELECT COUNT(*) FROM salvia.question WHERE id IN (` + ids + `) AND deleted_at IS NULL`
	var antes int64
	if err := db.Raw(contar).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando las acciones de la conclusión del seguimiento V.4: %w", err)
	}
	if err := db.Exec(seguimientoV4ConclusionAccionesSQL).Error; err != nil {
		return false, fmt.Errorf("agregando las acciones de la conclusión del seguimiento V.4: %w", err)
	}
	var despues int64
	if err := db.Raw(contar).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando las acciones de la conclusión del seguimiento V.4 tras agregarlas: %w", err)
	}
	return antes < despues, nil
}

// EnsureSeguimientoV4Protectores renombra la pregunta de factores protectores.
// Si el texto ya es el nuevo, no cambia nada.
func EnsureSeguimientoV4Protectores(db *gorm.DB) (bool, error) {
	res := db.Exec(seguimientoV4ProtectoresSQL)
	if res.Error != nil {
		return false, fmt.Errorf("renombrando los factores protectores del seguimiento V.4: %w", res.Error)
	}
	return res.RowsAffected > 0, nil
}

// EnsureEntidadesGenericas crea una salvia.entity por sector del formulario
// de identificación, si su entity_i_code todavía no está. No crea sedes ni
// obligaciones: la sede nace cuando alguien elige «Otra ¿cuál?».
// Devuelve cuántas filas insertó.
func EnsureEntidadesGenericas(db *gorm.DB) (int, error) {
	var cityCode string
	if err := db.Raw(`SELECT entity_city_code FROM salvia.entity
		WHERE entity_city_code IS NOT NULL AND btrim(entity_city_code) <> ''
		LIMIT 1`).Scan(&cityCode).Error; err != nil {
		return 0, fmt.Errorf("buscando un entity_city_code: %w", err)
	}
	if strings.TrimSpace(cityCode) == "" {
		return 0, fmt.Errorf("no hay entidades de las que copiar entity_city_code")
	}

	creadas := 0
	for _, g := range models.EntidadesGenericas() {
		res := db.Exec(`
			INSERT INTO salvia.entity
				(entity_i_code, entity_creation_date, entity_update_date, entity_city_code,
				 entity_name, entity_description, entity_is_interoperable,
				 entity_interoperability_code, entity_response_time, entity_sector)
			SELECT ?, now(), now(), ?, ?, ?, 'n', ?, 0, ?
			WHERE NOT EXISTS (
				SELECT 1 FROM salvia.entity WHERE entity_i_code = ?
			)`,
			g.ICode, cityCode, g.Nombre, g.Nombre,
			"GEN-"+strings.ToUpper(g.SectorCode), g.SectorCode, g.ICode,
		)
		if res.Error != nil {
			return creadas, fmt.Errorf("creando %s: %w", g.Nombre, res.Error)
		}
		creadas += int(res.RowsAffected)
	}
	return creadas, nil
}

// EnsureSeguimientoV4Alcance agrega la opción de sede nacional y departamental
// y los textos de la acción libre, sin reemplazar el formulario. Si el
// formulario todavía no existe, no escribe nada: el seed completo ya trae
// estos cambios.
func EnsureSeguimientoV4Alcance(db *gorm.DB) (bool, error) {
	var form int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		SeguimientoV4FormID,
	).Scan(&form).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de seguimiento V.4: %w", err)
	}
	if form == 0 {
		return false, nil
	}

	var antes int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE form_id = ? AND description = 'Cuál acción completada'`,
		SeguimientoV4FormID,
	).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando las preguntas de acción libre: %w", err)
	}

	if err := db.Exec(seguimientoV4AlcanceSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando el alcance de entidades del seguimiento V.4: %w", err)
	}

	var despues int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE form_id = ? AND description = 'Cuál acción completada'`,
		SeguimientoV4FormID,
	).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando las preguntas de acción libre tras aplicarlas: %w", err)
	}
	if despues < 2 {
		return false, fmt.Errorf("el seguimiento V.4 no quedó con las dos preguntas de acción completada")
	}
	return antes < 2, nil
}

// EnsureSeguimientoV4EntidadesSel apunta las fichas de Seguimiento a entidades
// a entidadesEnSeguimiento, la lista de las que el agente marcó. El selector
// sigue leyendo currentEntities. Si el formulario no existe, o el repetidor
// ya apunta a la lista filtrada, no escribe nada.
func EnsureSeguimientoV4EntidadesSel(db *gorm.DB) (bool, error) {
	const repeaterID = "2d252cc8-b411-49d3-b14c-732911af43a4"
	var path string
	err := db.Raw(
		`SELECT COALESCE(MAX(state_items), '') FROM salvia.repeater_group WHERE id = ?`,
		repeaterID,
	).Scan(&path).Error
	if err != nil {
		return false, fmt.Errorf("verificando las fichas de seguimiento a entidades: %w", err)
	}
	if path == "" || path == "entidadesEnSeguimiento" {
		return false, nil
	}

	if err := db.Exec(seguimientoV4EntidadesSelSQL).Error; err != nil {
		return false, fmt.Errorf("apuntando las fichas de seguimiento a entidades a la selección: %w", err)
	}

	if err := db.Raw(
		`SELECT COALESCE(MAX(state_items), '') FROM salvia.repeater_group WHERE id = ?`,
		repeaterID,
	).Scan(&path).Error; err != nil {
		return false, fmt.Errorf("verificando las fichas de seguimiento a entidades tras el cambio: %w", err)
	}
	if path != "entidadesEnSeguimiento" {
		return false, fmt.Errorf("el repetidor de entidades del caso no quedó en entidadesEnSeguimiento")
	}
	return true, nil
}

// EnsureSeguimientoV4SinInfoExclusion oculta el aviso que decía que, al remitir
// a medidas de emergencia, psicosocial y OSIGNH quedan deshabilitadas. La regla
// al completar no cambia. Si el formulario no existe, o la pregunta ya está
// borrada, no escribe nada. Devuelve true cuando la pregunta estaba activa.
func EnsureSeguimientoV4SinInfoExclusion(db *gorm.DB) (bool, error) {
	const questionID = "9678bc5f-c9a2-4efd-8c9b-7d816a6c2047"
	var activa int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&activa).Error
	if err != nil {
		return false, fmt.Errorf("verificando el aviso de exclusión del seguimiento V.4: %w", err)
	}
	if activa == 0 {
		return false, nil
	}

	if err := db.Exec(seguimientoV4SinInfoExclusionSQL).Error; err != nil {
		return false, fmt.Errorf("quitando el aviso de exclusión del seguimiento V.4: %w", err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		questionID,
	).Scan(&activa).Error; err != nil {
		return false, fmt.Errorf("verificando el aviso de exclusión del seguimiento V.4 tras quitarlo: %w", err)
	}
	if activa > 0 {
		return false, fmt.Errorf("el aviso de exclusión del seguimiento V.4 sigue activo")
	}
	return true, nil
}

// EnsureSeguimientoV4EntidadesDic aplica los ajustes de diciembre en
// Seguimiento a entidades e Identificación de entidades. Si el formulario
// no existe, no escribe: el seed completo ya trae estos cambios.
// Devuelve true cuando la pregunta de conclusión todavía tenía el texto viejo.
func EnsureSeguimientoV4EntidadesDic(db *gorm.DB) (bool, error) {
	const motivoID = "90bbfc91-9c05-43d9-8245-43ade2c9818b"
	const nuevo = "¿Se realiza conclusión del seguimiento de la barrera?"

	var form int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		SeguimientoV4FormID,
	).Scan(&form).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de seguimiento V.4: %w", err)
	}
	if form == 0 {
		return false, nil
	}

	var antes string
	if err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		motivoID,
	).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando la conclusión de la barrera del seguimiento V.4: %w", err)
	}

	if err := db.Exec(seguimientoV4EntidadesDicSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando los ajustes de entidades del seguimiento V.4: %w", err)
	}

	var despues string
	if err := db.Raw(
		`SELECT COALESCE(MAX(description), '') FROM salvia.question WHERE id = ? AND deleted_at IS NULL`,
		motivoID,
	).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando la conclusión de la barrera del seguimiento V.4 tras aplicarla: %w", err)
	}
	if antes != "" && despues != nuevo {
		return false, fmt.Errorf("la pregunta de conclusión de la barrera no quedó con el texto nuevo")
	}
	return antes != "" && antes != nuevo, nil
}

// EnsureSeguimientoV4Aprobacion aplica los textos, la visibilidad y el
// escenario B aprobados en el prototipo. Si el formulario no existe, no
// escribe. Devuelve true cuando el repetidor del escenario B no estaba.
func EnsureSeguimientoV4Aprobacion(db *gorm.DB) (bool, error) {
	const repeaterID = "9986b564-d325-4e7c-bb92-7c3aa28af0fc"

	var form int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.form WHERE id = ? AND deleted_at IS NULL`,
		SeguimientoV4FormID,
	).Scan(&form).Error; err != nil {
		return false, fmt.Errorf("verificando el formulario de seguimiento V.4: %w", err)
	}
	if form == 0 {
		return false, nil
	}

	var antes int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.repeater_group WHERE id = ? AND deleted_at IS NULL`,
		repeaterID,
	).Scan(&antes).Error; err != nil {
		return false, fmt.Errorf("verificando el escenario B del seguimiento V.4: %w", err)
	}

	if err := db.Exec(seguimientoV4AprobacionSQL).Error; err != nil {
		return false, fmt.Errorf("aplicando el formulario aprobado de seguimiento V.4: %w", err)
	}

	var despues int64
	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.repeater_group WHERE id = ? AND deleted_at IS NULL`,
		repeaterID,
	).Scan(&despues).Error; err != nil {
		return false, fmt.Errorf("verificando el escenario B del seguimiento V.4 tras aplicarlo: %w", err)
	}
	if despues == 0 {
		return false, fmt.Errorf("el repetidor del escenario B no quedó en el seguimiento V.4")
	}
	return antes == 0, nil
}

func ensureQuestion(db *gorm.DB, questionID, sql, nombre string) (bool, error) {
	var presente int64
	err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ?`,
		questionID,
	).Scan(&presente).Error
	if err != nil {
		return false, fmt.Errorf("verificando la pregunta %s: %w", nombre, err)
	}
	if presente > 0 {
		return false, nil
	}

	if err := db.Exec(sql).Error; err != nil {
		return false, fmt.Errorf("agregando la pregunta %s: %w", nombre, err)
	}

	if err := db.Raw(
		`SELECT COUNT(*) FROM salvia.question WHERE id = ?`,
		questionID,
	).Scan(&presente).Error; err != nil {
		return false, fmt.Errorf("verificando la pregunta %s tras agregarla: %w", nombre, err)
	}
	return presente > 0, nil
}
