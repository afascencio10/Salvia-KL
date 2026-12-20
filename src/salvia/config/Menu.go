package salvia_config

//Definimos todo lo de permisos y menús

// Permisos generales según el rol.
var PermissionsByRole map[string]map[string]bool = map[string]map[string]bool{
	//Victim COntact
	"get_victim_contact": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"get_victim_contacts": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"get_victim_contacts_by_all": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"set_victim_contact": {
		"op": true,
		"ro": true,
		"et": true,
	},
	"put_victim_contact": {
		"op": true,
		"ro": true,
	},
	//Victim Case
	"get_victim_case": {
		"op": true,
		"do": true,
		"ro": true,
		"et": true,
		"us": true,
		"sv": true,
		"no": true,
		"fo": true,
		"te": true,
		"an": true,
	},
	"get_victim_cases": {
		"op": true,
		"ro": true,
		"do": true,
		"us": true,
		"sv": true,
		"no": true,
		"fo": true,
		"an": true,
	},
	"get_victim_case_by_document": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
		"an": true,
	},
	"get_victim_cases_by_all": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"set_victim_case": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
		"do": true,
		"fo": true,
		"ad": true,
		"an": true,
	},
	// view_new_victim_case: controla el acceso a la pantalla /casos/nuevo.
	// Solo agente integral (op), agente de seguimiento (ro) y agente de notificaciones (an).
	"view_new_victim_case": {
		"op": true,
		"ro": true,
		"an": true,
	},
	"update_victim_case": {
		"op": true,
		"ro": true,
	},
	"report_victim_cases": {
		"op": true,
		"ro": true,
		"sv": true,
		"no": true,
	},
	"report_followups_consolidated": {
		"sv": true,
		"ad": true,
	},
	"report_contacts_consolidated": {
		"sv": true,
		"ad": true,
	},
	"approve_victim_case": {
		"op": true,
		"ro": true,
	},
	//EntityBranch
	"get_entity_branches_by_towncode": {
		"op": true,
		"ro": true,
		"et": true,
		"ad": true,
		"sv": true,
		"no": true,
		"an": true,
	},
	"get_entity_branches_by_towncode_and_entity": {
		"op": true,
		"ro": true,
		"do": true,
		"et": true,
		"ad": true,
		"sv": true,
		"no": true,
		"an": true,
	},
	"get_entity_branches_with_moments": {
		"op": true,
		"ro": true,
		"et": true,
		"ad": true,
		"sv": true,
		"no": true,
		"an": true,
	},
	"get_entity_branches": {
		"do": true,
		"ro": true,
	},
	"set_entity_branch": {
		"do": true,
	},
	"put_entity_branch": {
		"do": true,
	},
	"update_entity_branch": {
		"do": true,
	},
	//Moment
	"update_moment": {
		"et": true,
	},
	//Alert
	"get_alerts_by_victim_case": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"get_alerts_by_town_code": {
		"op": true,
		"ro": true,
		"et": true,
		"sv": true,
		"no": true,
	},
	"get_alerts_in_danger": {
		"op": true,
		"ro": true,
		"sv": true,
		"no": true,
	},
	"get_alerts_by_all": {
		"sv": true,
		"op": true,
		"ro": true,
		"et": true,
	},
	//CaseLog
	"set_case_log": {
		"op": true,
		"ro": true,
		"et": true,
		"us": true,
		"sv": true,
		"no": true,
		"do": true,
	},
	//Files
	"load_plain_files": {
		"ad": true,
	},
	//AssignOperators
	"assign_operators": {
		"sv": true,
	},
	//FollowUp
	"set_follow_up": {
		"ro": true,
	},
	//FollowUpEntry
	"update_follow_up_entry": {
		"ro": true,
	},
	"set_follow_up_entry": {
		"ro": true,
	},
	//FollowUpEntryActing
	"set_follow_up_entry_acting": {
		"do": true,
	},
	//Barrier
	"get_barrier": {
		"ro": true,
	},
	//Entity
	"get_entity": {
		"do": true,
	},
	//Feminicide
	"get_feminicide": {
		"ro": true,
		"fo": true,
	},
	"get_feminicides": {
		"ro": true,
		"fo": true,
	},
	"set_feminicide": {
		"ro": true,
		"fo": true,
	},
	//FeminicideRisk
	"get_feminicide_risk": {
		"ro": true,
		"fo": true,
	},
	"get_feminicide_risks": {
		"ro": true,
		"fo": true,
	},
	"set_feminicide_risk": {
		"ro": true,
		"fo": true,
	},

	// ── Módulo de Notificaciones ─────────────────────────────────────────────
	"get_notificaciones": {"op": true, "an": true, "no": true, "sv": true, "ad": true, "ro": true, "et": true},

	// ── Módulo de Mis Barreras ────────────────────────────────────────────────
	// Barreras personalmente asignadas al usuario (en = Enlace Territorial,
	// no = Operador territorial nacional).
	"get_mis_barreras": {"en": true, "no": true},

	// ── Módulo de Mis Tareas ─────────────────────────────────────────────────
	// Visible para roles internos. Quedan fuera a propósito: en (Enlace
	// Territorial) y et (Entidad) — el rol Entidad no debe ver "Mis Tareas" ni
	// por menú ni por URL (este permiso bloquea también el acceso directo a
	// /salvia/mis-tareas vía CheckAndGetSession en MisTareasFacade).
	"get_mis_tareas": {"op": true, "ro": true, "sv": true, "no": true, "do": true, "us": true, "fo": true, "ad": true, "an": true, "ps": true, "ts": true, "ab": true, "mn": true, "te": true},

	// ── Módulo de Barreras Departamento ──────────────────────────────────────
	// Solo el enlace territorial (en) puede ver el panorama de barreras de su departamento.
	"get_barreras_departamento": {"en": true},

	// ── Módulo de Seguimiento (HU-027) ──────────────────────────────────────
	"get_seguimiento_detalle_caso": {"ad": true, "sv": true, "op": true},
	"get_seguimiento_detalle":      {"ad": true, "sv": true, "op": true},
	"get_seguimiento_formulario":   {"op": true},
	"get_mis_seguimientos_dia":     {"op": true},
	// Carga de la pantalla HTML: mismos roles que get_notificaciones; uso real solo op/ro (validación en frontend).
	"get_my_cases":   {"op": true, "an": true, "no": true, "sv": true, "ad": true, "ro": true, "et": true},
	"get_list_cases": {"op": true, "an": true, "no": true, "sv": true, "ad": true, "ro": true, "do": true, "us": true, "fo": true, "ps": true, "ts": true},

	// Gestión de reportes (FigJam l25jrzyf) — Listado Reportes / Mis Reportes /
	// gestion-reporte-modal. Ver DocsMD/Screens/Listado Reportes/.
	"get_list_reports":         {"op": true, "sv": true},
	"get_my_reports":           {"op": true},
	"list_victim_contacts":     {"op": true, "sv": true},
	"manage_victim_contacts":   {"op": true, "sv": true}, // GAP-2 confirmado 2026-10-11: ambos pueden gestionar cualquier reporte
	"reassign_victim_contacts": {"sv": true},             // FigJam: "Solo el supervisor puede hacer esto"

	// Registro V3 (DocsMD/Screens/Registro V3) — mismo criterio de acceso
	// que Registro de Caso V2 (operador y supervisor pueden diligenciar).
	"manage_registro_v3": {"op": true, "sv": true},

	"get_seguimientos_area":           {"ad": true, "sv": true},
	"get_hacer_seguimiento":           {"ro": true, "op": true, "ad": true},
	"generate_calendario_seguimiento": {"ad": true, "sv": true, "op": true},

	"get_case_detail_sv": {
		"op": true,
		"ro": true,
		"do": true,
		"et": true,
		"en": true,
		"us": true,
		"sv": true,
		"no": true,
		"fo": true,
		"ps": true,
		"ts": true,
		"an": true,
		"te": true,
		"mc": true,
		"mn": true,
		"ad": true,
	},

	// ── Dashboard KPIs (Salvia_KPIs_v1) ──────────────────────────────────────
	"get_kpis": {"sv": true, "ad": true},

	// Reporte por agentes: matriz de casos por agente de seguimiento. Solo sv.
	"get_reporte_agentes": {"sv": true},

	// ── Historial de Remisiones (Atención Psicosocial) ─────────────────────
	"get_historial_remisiones": {"sv": true},

	// ── Detalle de remisión psicosocial (profesional ps/ts + supervisor sv) ─
	"get_remision_psicosocial_detalle": {"ps": true, "ts": true, "sv": true},

	// ── Administrar Duplas (Atención Psicosocial — solo sv) ────────────────
	"get_administrar_duplas": {"sv": true},

	// ── Casos Entidad (rol et + ro, op, sv, en Enlace Territorial) ─────────
	"get_casos_entidad": {"et": true, "ro": true, "op": true, "sv": true, "en": true},
	// Mis Acciones Institucionales es solo del rol entidad: la pantalla se acota
	// con el entity_branch_id de la sesión, y los roles sin sede no tienen nada que
	// consultar ahí.
	"get_mis_acciones_institucionales": {"et": true},

	// ── Casos Mecanismo (rol mc — mecanismos articuladores) ────────────────
	"get_casos_mecanismo": {"mc": true},

	// ── Mis remisiones Psicosocial (profesional ps / ts) ────────────────────
	"get_mis_remisiones_psicosocial": {"ps": true, "ts": true},

	// ── Remisiones Medidas de Emergencia ────────────────────────────────────
	// sm, em, te, sc y cr comparten /salvia/remisiones-medidas; la vista sale del rol.
	// te hace lo mismo que em (vista equipo-tecnico) y conserva el comité.
	// sv entra a esa misma pantalla (vista supervisor), puede revisar y reasignar.
	// am ve lo asignado. ro ve lo que él envió, en la misma pantalla.
	// ot (Operador territorio medidas) ve la bandeja completa en modo consulta.
	"get_remisiones_medidas":     {"sm": true, "em": true, "te": true, "sc": true, "cr": true, "sv": true, "ot": true},
	"get_mis_remisiones_medidas": {"am": true, "ro": true},
	// en (Enlace Territorial) ya no entra: se quitó su paso "Gestionar territorio".
	// ot ve todo el detalle y solo comenta (comentar_medida_emergencia).
	"get_remision_medida_detalle": {"sm": true, "em": true, "te": true, "sc": true, "cr": true, "sv": true, "am": true, "ro": true, "ot": true},
	"reassign_remisiones_medidas": {"sm": true, "sv": true},
	"review_remisiones_medidas":   {"sm": true, "em": true, "te": true, "sv": true},
	// Pestaña "Medidas de emergencia" del detalle de la remisión. Ver la pestaña
	// usa get_remision_medida_detalle; estas tres son las acciones.
	"edit_avance_medida_emergencia": {"am": true, "cr": true, "sv": true},
	"otorgar_medida_emergencia":     {"cr": true, "sv": true},
	"comentar_medida_emergencia":    {"am": true, "cr": true, "ot": true},
	// Cotizar cada medida y enviar las cotizaciones a aprobación (pestaña Medidas de emergencia).
	"cotizar_medida_emergencia": {"cr": true, "sv": true},

	// ── Registrar sesión psicosocial (profesional ps / ts) ──────────────────
	"get_registrar_sesion_psicosocial": {"ps": true, "ts": true},

	// ── Test — selección de casos psicosocial (solo desarrollo / supervisión) ─
	"get_test_psicosocial": {"ps": true, "ts": true, "sv": true, "ad": true},
	// ── Flujo 3x3 de Atención Psicosocial (profesional ps / ts) ─────────────
	"get_psychosocial_contact_attempts":     {"ps": true, "ts": true, "sv": true},
	"register_psychosocial_contact_attempt": {"ps": true, "ts": true},
	"set_psychosocial_consent":              {"ps": true, "ts": true},
	"schedule_psychosocial_session":         {"ps": true, "ts": true},
	"set_psychosocial_next_attempt":         {"ps": true, "ts": true},
	"init_psychosocial_closure_form":        {"ps": true, "ts": true},
	"close_psychosocial_process":            {"ps": true, "ts": true},

	// ── Calendario Psicosocial ─────────────────────────────────────────────
	// ts (trabajador social) comparte el resto de permisos psicosociales con ps y
	// también agenda sesiones, por lo que necesita su propio cronograma.
	"get_psychosocial_calendar": {"ps": true, "ts": true, "sv": true},

	// ── Directorio de Entidades ────────────────────────────────────────────
	// Opción A: todos los roles internos pueden ver; et + sv pueden crear;
	// solo sv puede editar/deshabilitar. Los permisos de escritura se validan
	// en el frontend (botones ocultos) y también deben validarse en el backend.
	"get_directorio_entidades":   {"op": true, "ro": true, "et": true, "sv": true, "no": true, "do": true, "us": true, "fo": true, "ad": true, "an": true, "ps": true, "ts": true, "ab": true, "mn": true},
	"set_directorio_entidad":     {"et": true, "sv": true, "ad": true},
	"update_directorio_entidad":  {"sv": true, "ad": true},
	"disable_directorio_entidad": {"sv": true, "ad": true},

	// Crear el usuario de una entidad desde el Directorio. Es del admin y no de
	// quien puede agregar entidades: son dos cosas distintas sobre la misma pantalla.
	"set_usuario_entidad_directorio": {"ad": true, "sv": true},
}

// Menús del sistema. Se filtra por el tipo de menú (ie/ default) y luego por la sección principal repesentada por el locale.
var Menu map[string]map[string]map[string][]map[string]string = map[string]map[string]map[string][]map[string]string{
	"sp": {
		"op": {
			Locale["sp"]["menu_title_victim_contact"]: {
				{
					"label":       Locale["sp"]["menu_get_victim_contacts"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_get_victim_contacts_by_all"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_set_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"] + "/" + Locale["sp"]["new"],
					"customClass": "fas fa-archive unable",
				},
			},
		},
		"ro": {
			Locale["sp"]["menu_title_victim_contact"]: {
				{
					"label":       Locale["sp"]["menu_get_victim_contacts"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_get_victim_contacts_by_all"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_set_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"] + "/" + Locale["sp"]["new"],
					"customClass": "fas fa-archive unable",
				},
			},
		},
		"et": {
			Locale["sp"]["menu_title_victim_contact"]: {
				{
					"label":       Locale["sp"]["menu_get_victim_contacts"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_get_victim_contacts_by_all"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_set_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"] + "/" + Locale["sp"]["new"],
					"customClass": "fas fa-archive unable",
				},
			},
		},
		"us": {
			Locale["sp"]["menu_title_victim_cases"]: {
				{
					"label":       Locale["sp"]["menu_get_victim_cases"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
	},
}

// Menús secundarios del sistema para definir las acciones de edición, eliminación, etc. Se filtra por el idioma, luego por el rol, nombre del menú y finalmente sus respectivos items.
var MenuTools map[string]map[string]map[string][]map[string]string = map[string]map[string]map[string][]map[string]string{
	"sp": {
		"op": {
			"menu_tool_get_victim_contacts": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_tool_new_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      Locale["sp"]["new"],
					"customClass": "fas fa-plus-circle",
				},
			},
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_alerts": {
				{
					"label":       Locale["sp"]["menu_tool_get_alert"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["Alert"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_case_logs": {
				{
					"label":       Locale["sp"]["menu_tool_get_case_logs"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["CaseLog"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"ro": {
			"menu_tool_get_victim_contacts": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_tool_new_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      Locale["sp"]["new"],
					"customClass": "fas fa-plus-circle",
				},
			},
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_alerts": {
				{
					"label":       Locale["sp"]["menu_tool_get_alert"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["Alert"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_case_logs": {
				{
					"label":       Locale["sp"]["menu_tool_get_case_logs"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["CaseLog"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"do": {
			"menu_tool_get_entity_branches": {
				{
					"label":       Locale["sp"]["menu_tool_update_entity_branch"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["EntityBranch"],
					"action":      Locale["sp"]["update"],
					"customClass": "fas fa-pencil-square-o icoacciones",
				},
			},
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"et": {
			"menu_tool_get_victim_contacts": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_tool_new_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      Locale["sp"]["new"],
					"customClass": "fas fa-plus-circle",
				},
			},
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_alerts": {
				{
					"label":       Locale["sp"]["menu_tool_get_alert"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"us": {
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_alerts": {
				{
					"label":       Locale["sp"]["menu_tool_get_alert"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"sv": {
			"menu_tool_get_victim_contacts": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_contact"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimContact"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_tool_new_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      Locale["sp"]["new"],
					"customClass": "fas fa-plus-circle",
				},
			},
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_alerts": {
				{
					"label":       Locale["sp"]["menu_tool_get_alert"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["Alert"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_case_logs": {
				{
					"label":       Locale["sp"]["menu_tool_get_case_logs"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["CaseLog"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"no": {
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"an": {
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
		},
		"fo": {
			"menu_tool_get_victim_cases": {
				{
					"label":       Locale["sp"]["menu_tool_get_victim_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["VictimCase"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
			},
			"menu_tool_get_feminicide_risks": {
				{
					"label":       Locale["sp"]["menu_tool_get_feminicide_risk_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["FeminicideRisk"],
					"action":      "",
					"customClass": "fas fa-eye icoacciones",
				},
				{
					"label":       Locale["sp"]["menu_tool_update_feminicide_risk_case"],
					"path":        "/" + Locale["sp"]["salvia"] + "/" + Locale["sp"]["FeminicideRisk"],
					"action":      Locale["sp"]["update"],
					"customClass": "fas fa-pencil icoacciones",
				},
			},
		},
	},
}
