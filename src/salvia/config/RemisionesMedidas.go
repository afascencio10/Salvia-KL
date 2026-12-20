package salvia_config

const (
	VistaMedidasSupervisor          = "supervisor"
	VistaMedidasEquipoTecnico       = "equipo-tecnico"
	VistaMedidasSupervisionConvenio = "supervision-convenio"
	VistaMedidasCruzRoja            = "cruz-roja"
	VistaMedidasAgente              = "agente"
	VistaMedidasRemitente           = "remitente"
	// VistaMedidasEnlace es el recorte del Enlace Territorial (en): solo el
	// detalle de remisiones con gestionar_territorio de su departamento. No
	// tiene bandeja (get_remisiones_medidas no incluye a en).
	VistaMedidasEnlace = "enlace"
)

// VistaRemisionesMedidas traduce el rol de sesión a la vista de la bandeja.
// sm y sv reasignan. em y te comparten equipo-tecnico. am es la bandeja propia.
// ro ve lo que él envió. ok es false si el rol no participa.
func VistaRemisionesMedidas(role string) (vista string, puedeReasignar bool, ok bool) {
	switch role {
	case "em", "te":
		return VistaMedidasEquipoTecnico, false, true
	case "sc":
		return VistaMedidasSupervisionConvenio, false, true
	case "cr":
		return VistaMedidasCruzRoja, false, true
	case "sm", "sv":
		return VistaMedidasSupervisor, true, true
	case "am":
		return VistaMedidasAgente, false, true
	case "ro":
		return VistaMedidasRemitente, false, true
	case "ot":
		// Operador territorio medidas: ve todas las remisiones (bandeja de supervisor)
		// pero no reasigna; en el detalle solo comenta en la trazabilidad de las medidas.
		return VistaMedidasSupervisor, false, true
	case "en":
		return VistaMedidasEnlace, false, true
	default:
		return "", false, false
	}
}
