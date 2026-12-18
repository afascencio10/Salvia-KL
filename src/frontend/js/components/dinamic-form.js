/**
 * dinamic-form
 * Componente reutilizable para renderizar un formulario dinámico por secciones.
 * Soporta: single, multiple, boolean, dropdown, text, date, time, datetime, number, repeater, info.
 * Estilos basados en el prototipo Salvia.
 * Props:
 *   - formId      (String, required): ID del formulario a cargar
 *   - submissionId (String, optional): ID del intento existente a continuar
 */

/* ─── Inyección de estilos ──────────────────────────────────────────────── */
(function injectDinamicFormStyles() {
    if (document.getElementById('dinamic-form-styles')) return;
    const style = document.createElement('style');
    style.id = 'dinamic-form-styles';
    style.textContent = `
        /* Tailwind colors used:
           violet-50 #f5f3ff  violet-200 #ddd6fe  violet-400 #a78bfa
           violet-500 #8b5cf6  violet-600 #7c3aed  violet-700 #6d28d9
           gray-50 #f9fafb  gray-100 #f3f4f6  gray-200 #e5e7eb
           gray-300 #d1d5db  gray-400 #9ca3af  gray-500 #6b7280
           gray-600 #4b5563  gray-700 #374151  gray-900 #111827
           green-500 #22c55e  red-400 #f87171
           shadow-sm: 0 1px 2px 0 rgb(0 0 0/.05) */

        .df-wrapper {
            position: relative;
            display: flex;
            gap: 24px;
            align-items: flex-start;
        }

        /* ── Guardar borrador (flotante) ── */
        .df-draft-save-btn {
            position: absolute;
            top: -44px;
            right: 0;
            display: flex;
            align-items: center;
            gap: 6px;
            font-size: 13px;
            font-weight: 500;
            background: #fff;
            color: #7c3aed;
            border: 1px solid #ddd6fe;
            border-radius: 8px;
            padding: 7px 14px;
            cursor: pointer;
            box-shadow: 0 2px 6px rgba(0,0,0,0.08);
            transition: background 0.15s, border-color 0.15s, color 0.15s;
            z-index: 5;
        }
        .df-draft-save-btn:hover:not(:disabled) { background: #f5f3ff; border-color: #a78bfa; }
        .df-draft-save-btn:disabled { opacity: 0.5; cursor: not-allowed; }
        .df-draft-save-btn.df-draft-saved { color: #16a34a; border-color: #bbf7d0; background: #f0fdf4; }
        .df-draft-save-btn.df-draft-error { color: #dc2626; border-color: #fecaca; background: #fef2f2; }

        /* ── Sidebar ── */
        .df-sidebar {
            width: 208px;
            flex-shrink: 0;
            background: #fff;
            border: 1px solid #e5e7eb;
            border-radius: 12px;
            overflow: hidden;
            box-shadow: 0 1px 2px 0 rgb(0 0 0/.05);
        }
        .df-sidebar-header {
            padding: 12px 16px;
            border-bottom: 1px solid #f3f4f6;
        }
        .df-sidebar-title {
            font-size: 11px;
            font-weight: 600;
            color: #9ca3af;
            text-transform: uppercase;
            letter-spacing: 0.07em;
            margin: 0;
        }
        .df-sidebar-nav {
            padding: 8px;
            display: flex;
            flex-direction: column;
            gap: 2px;
        }
        .df-section-item {
            width: 100%;
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 10px 12px;
            border-radius: 8px;
            font-size: 14px;
            text-align: left;
            background: transparent;
            border: none;
            cursor: pointer;
            transition: background 0.15s, color 0.15s;
            line-height: 1.3;
        }
        .df-section-item.active    { background: #f5f3ff; color: #6d28d9; font-weight: 600; }
        .df-section-item.completed { color: #4b5563; }
        .df-section-item.completed:hover { background: #f9fafb; }
        .df-section-item.enabled   { color: #4b5563; }
        .df-section-item.enabled:hover { background: #f9fafb; }
        .df-section-item.pending   { color: #d1d5db; cursor: not-allowed; }
        .df-badge {
            width: 20px; height: 20px;
            border-radius: 50%;
            display: flex; align-items: center; justify-content: center;
            font-size: 11px; font-weight: 700;
            flex-shrink: 0;
        }
        .df-badge.active    { background: #7c3aed; color: #fff; }
        .df-badge.completed { background: #22c55e; color: #fff; }
        .df-badge.enabled   { background: #e5e7eb; color: #6b7280; }
        .df-badge.pending   { background: #f3f4f6; color: #d1d5db; }
        .df-progress-wrap {
            padding: 12px 16px;
            border-top: 1px solid #f3f4f6;
        }
        .df-progress-label {
            display: flex; justify-content: space-between;
            font-size: 11px; color: #9ca3af; margin-bottom: 6px;
        }
        .df-progress-bar-bg {
            height: 6px; background: #f3f4f6;
            border-radius: 999px; overflow: hidden;
        }
        .df-progress-bar-fill {
            height: 100%; background: #8b5cf6;
            border-radius: 999px; transition: width 0.3s ease;
        }

        /* ── Saving overlay ── */
        .df-saving-overlay {
            position: absolute; inset: 0;
            background: rgba(255,255,255,0.75);
            border-radius: 12px;
            display: flex; align-items: center; justify-content: center;
            gap: 10px;
            font-size: 14px; color: #6b7280;
            z-index: 10;
        }

        /* ── Main panel ── */
        .df-main {
            flex: 1; min-width: 0;
            position: relative;
            background: #fff;
            border: 1px solid #e5e7eb;
            border-radius: 12px;
            box-shadow: 0 1px 2px 0 rgb(0 0 0/.05);
            overflow: hidden;
        }
        .df-section-header {
            padding: 14px 24px;
            border-bottom: 1px solid #f3f4f6;
            background: #f9fafb;
        }
        .df-section-header-row {
            display: flex; align-items: center; gap: 8px; margin-bottom: 2px;
        }
        .df-section-number {
            width: 24px; height: 24px; border-radius: 50%;
            background: #7c3aed; color: #fff;
            font-size: 11px; font-weight: 700;
            display: flex; align-items: center; justify-content: center;
            flex-shrink: 0;
        }
        .df-section-title {
            font-size: 16px; font-weight: 700; color: #111827; margin: 0;
        }
        .df-section-desc {
            font-size: 14px; color: #6b7280; margin: 0; padding-left: 32px;
        }

        /* ── Questions ── */
        .df-questions {
            padding: 20px 24px;
            display: flex; flex-direction: column; gap: 16px;
        }
        .df-question { display: flex; flex-direction: column; }

        /* Divisor debajo de cada pregunta de nivel superior */
        .df-questions > .df-question {
            border-bottom: 1px solid #f0f0f0;
            padding-bottom: 14px;
            margin-bottom: 20px;
        }
        .df-questions > .df-amber-start,
        .df-questions > .df-amber-mid,
        .df-questions > .df-amber-end {
            background: #fffbeb;
            border-left: 1px solid #fde68a;
            border-right: 1px solid #fde68a;
            border-bottom: none;
            margin-bottom: 0;
            padding-left: 16px;
            padding-right: 16px;
        }
        .df-questions > .df-info-banner.df-amber-start {
            margin-top: 12px;
            border: 1px solid #fde68a;
            border-bottom: none;
            border-radius: 12px 12px 0 0;
            background: #fffbeb;
            color: #92400e;
            font-size: 13px;
            font-weight: 700;
            letter-spacing: .04em;
            text-transform: uppercase;
            padding: 14px 16px 4px;
        }
        .df-amber-start .df-info-banner-icon { display: none; }
        .df-questions > .df-amber-mid,
        .df-questions > .df-amber-end { margin-top: -16px; }
        .df-questions > .df-question.df-amber-mid {
            padding-top: 8px;
            padding-bottom: 0;
        }
        .df-questions > .df-question.df-amber-end {
            border-bottom: 1px solid #fde68a;
            border-radius: 0 0 12px 12px;
            padding-top: 8px;
            padding-bottom: 14px;
            margin-bottom: 20px;
        }

        /* Divisor y separación entre preguntas dentro del repeater */
        .df-repeater-item .df-question {
            border-bottom: 1px solid #f0f0f0;
            padding-bottom: 14px;
            margin-bottom: 20px;
        }
        .df-repeater-item .df-question:last-child {
            border-bottom: none;
            padding-bottom: 0;
            margin-bottom: 0;
        }

        /* Estilos base del label (aplica a todos, incluyendo repeater interior) */
        .df-question > label,
        .df-repeater-item label {
            display: block;
            font-size: 14px; font-weight: 500; color: #374151;
            margin-bottom: 4px; margin-top: 0;
            min-height: unset;
        }

        /* Label de preguntas de nivel superior: fuente +25% + ícono */
        .df-questions > .df-question > label,
        .df-repeater-item .df-question > label {
            display: flex;
            align-items: flex-start;
            gap: 8px;
            font-size: 17.5px;
            margin-bottom: 8px;
            line-height: 1.4;
        }
        .df-questions > .df-question > label::before,
        .df-repeater-item .df-question > label::before {
            content: '';
            display: block;
            width: 7px; height: 7px;
            min-width: 7px;
            border-radius: 50%;
            background: #7c3aed;
            margin-top: 6px;
            flex-shrink: 0;
        }

        .df-required { color: #f87171; margin-left: 4px; }

        /* text / date / datetime */
        .df-input, .df-textarea, .df-select {
            width: 100%; font-size: 14px;
            border: 1px solid #e5e7eb; border-radius: 8px;
            padding: 7px 12px; background: #fff; color: #111827;
            outline: none; box-sizing: border-box;
            transition: box-shadow 0.15s, border-color 0.15s;
            font-family: inherit;
        }
        .df-textarea { min-height: 72px; resize: vertical; }
        .df-input:focus, .df-textarea:focus, .df-select:focus {
            border-color: #a78bfa;
            box-shadow: 0 0 0 2px #ddd6fe;
        }

        /* boolean */
        .df-bool-group { display: flex; gap: 12px; }
        .df-bool-btn {
            flex: 1; padding: 7px 0;
            border-radius: 8px; font-size: 14px; font-weight: 500;
            border: 1px solid #e5e7eb; background: #fff; color: #4b5563;
            cursor: pointer; transition: background 0.15s, border-color 0.15s, color 0.15s;
        }
        .df-bool-btn:hover:not(.df-selected) { border-color: #ddd6fe; background: #f5f3ff; }
        .df-bool-btn.df-selected { background: #7c3aed; border-color: #7c3aed; color: #fff; }

        /* single / multiple (chips) */
        .df-btn-group { display: flex; flex-wrap: wrap; gap: 8px; }
        .df-opt-btn {
            padding: 6px 12px; border-radius: 8px;
            font-size: 14px; font-weight: 500;
            border: 1px solid #e5e7eb; background: #fff; color: #4b5563;
            cursor: pointer; transition: background 0.15s, border-color 0.15s, color 0.15s;
        }
        .df-opt-btn:hover:not(.df-selected) { border-color: #ddd6fe; background: #f5f3ff; }
        .df-opt-btn.df-selected { background: #7c3aed; border-color: #7c3aed; color: #fff; }

        /* multiple (dropdown + chips) */
        .df-multi-select { display: flex; flex-direction: column; gap: 8px; }
        .df-chip-list { display: flex; flex-wrap: wrap; gap: 8px; }
        .df-chip {
            display: inline-flex; align-items: center; gap: 6px;
            padding: 6px 10px; border-radius: 8px;
            font-size: 14px; font-weight: 500;
            border: 1px solid #7c3aed; background: #7c3aed; color: #fff;
            cursor: pointer; transition: background 0.15s, border-color 0.15s;
        }
        .df-chip:hover { background: #6d28d9; border-color: #6d28d9; }
        .df-chip:disabled { cursor: default; opacity: 0.85; }
        .df-chip-remove { font-size: 12px; opacity: 0.85; }

        /* repeater */
        .df-repeater { display: flex; flex-direction: column; gap: 12px; }
        .df-repeater-item {
            border: 1px solid #e5e7eb; border-radius: 12px;
            padding: 16px; background: #f9fafb;
            display: flex; flex-direction: column; gap: 12px;
        }
        .df-nested-repeater {
            margin-top: 4px; padding: 12px; border-radius: 12px;
            background: #fff; border: 1px dashed #d1d5db;
        }
        .df-repeater-item-header {
            display: flex; align-items: center; justify-content: space-between;
        }
        .df-repeater-item-title {
            font-size: 12px; font-weight: 600; color: #6b7280; margin: 0;
        }
        .df-repeater-delete {
            font-size: 12px; color: #f87171; background: none; border: none;
            cursor: pointer; padding: 0; transition: color 0.15s;
        }
        .df-repeater-delete:hover { color: #ef4444; }
        .df-repeater-add {
            width: 100%; padding: 12px;
            border: 2px dashed #ddd6fe; border-radius: 12px;
            background: transparent; color: #7c3aed;
            font-size: 14px; font-weight: 500;
            cursor: pointer; transition: border-color 0.15s, background 0.15s;
            box-sizing: border-box;
        }
        .df-repeater-add:hover { border-color: #a78bfa; background: #f5f3ff; }

        /* multiple hint */
        .df-hint  { font-size: 12px; color: #9ca3af; font-style: italic; }
        .df-error { font-size: 12px; color: #f87171; margin-top: 4px; }

        /* ── Navigation ── */
        .df-nav {
            padding: 12px 24px;
            border-top: 1px solid #f3f4f6; background: #f9fafb;
            display: flex; align-items: center; justify-content: space-between;
        }
        .df-btn-prev {
            font-size: 14px; color: #6b7280;
            border: 1px solid #e5e7eb; border-radius: 8px;
            padding: 8px 16px; background: transparent; cursor: pointer;
            transition: background 0.15s;
        }
        .df-btn-prev:hover:not(:disabled) { background: #fff; }
        .df-btn-prev:disabled { opacity: 0.3; cursor: not-allowed; }
        .df-btn-next {
            font-size: 14px; font-weight: 500;
            background: #7c3aed; color: #fff;
            border: 1px solid #7c3aed; border-radius: 8px;
            padding: 8px 20px; cursor: pointer;
            transition: background 0.15s, border-color 0.15s;
        }
        .df-btn-next:hover { background: #6d28d9; border-color: #6d28d9; }

        @keyframes df-spin { to { transform: rotate(360deg); } }

        /* ── Validation popup ── */
        .df-popup-backdrop {
            position: fixed; inset: 0;
            background: rgba(0,0,0,0.35);
            z-index: 100;
            display: flex; align-items: center; justify-content: center;
        }
        .df-popup {
            background: #fff;
            border-radius: 12px;
            padding: 28px 32px;
            max-width: 360px; width: 90%;
            box-shadow: 0 8px 32px rgba(0,0,0,0.18);
            display: flex; flex-direction: column; align-items: center; gap: 16px;
            text-align: center;
        }
        .df-popup-icon {
            width: 44px; height: 44px; border-radius: 50%;
            background: #fef2f2;
            display: flex; align-items: center; justify-content: center;
            font-size: 20px;
        }
        .df-popup-title {
            font-size: 15px; font-weight: 600; color: #111827; margin: 0;
        }
        .df-popup-btn {
            padding: 8px 24px; border-radius: 8px;
            background: #7c3aed; color: #fff;
            border: none; font-size: 14px; font-weight: 500;
            cursor: pointer; transition: background 0.15s;
        }
        .df-popup-btn:hover { background: #6d28d9; }

        /* ── Info banner ── */
        .df-info-banner {
            display: flex;
            align-items: flex-start;
            gap: 10px;
            background: #eff6ff;
            border: 1px solid #bfdbfe;
            border-radius: 8px;
            padding: 12px 16px;
            font-size: 14px;
            color: #1e40af;
            line-height: 1.5;
            white-space: pre-wrap;
        }
        .df-info-banner-icon {
            flex-shrink: 0;
            font-size: 16px;
            margin-top: 1px;
        }

        /* ── Read-only ── */
        .df-input:disabled, .df-textarea:disabled, .df-select:disabled {
            background: #f9fafb; color: #6b7280; cursor: default; opacity: 1;
        }
        .df-opt-btn:disabled, .df-bool-btn:disabled { cursor: default; opacity: 1; }
        .df-opt-btn:disabled:not(.df-selected),
        .df-bool-btn:disabled:not(.df-selected) {
            background: #f9fafb; border-color: #e5e7eb; color: #9ca3af;
        }
        .df-readonly-value {
            padding: 9px 12px; border-radius: 8px;
            background: #f3f4f6; border: 1px solid #e5e7eb;
            color: #374151; font-size: 14px; line-height: 1.4;
            white-space: pre-wrap; overflow-wrap: anywhere;
        }
        .df-readonly-badge {
            display: inline-flex; align-items: center; gap: 4px;
            font-size: 11px; font-weight: 600; color: #9ca3af;
            background: #f3f4f6; border: 1px solid #e5e7eb;
            border-radius: 6px; padding: 2px 8px;
            text-transform: uppercase; letter-spacing: 0.05em;
        }
    `;
    document.head.appendChild(style);
})();

/* ─── Schema de secciones ───────────────────────────────────────────────── */
var DF_BARRERAS_POR_SECTOR = {
    'Salud': [
        'No Aplica',
        'Demoras en asignación de citas y continuidad de tratamientos',
        'Dificultades de aseguramiento o afiliación en salud',
        'Falta de activación de protocolos para violencia sexual',
        'Negación en los servicios de urgencias',
        'Negativa en el acceso a la Interrupción Voluntaria del Embarazo (IVE)',
        'Otras barreras en salud',
    ],
    'Justicia': [
        'No Aplica',
        'Ausencia de representación judicial',
        'Cargas probatorias injustificadas o excesivas',
        'Falta de celeridad en la investigación',
        'Negativa para recibir la denuncia',
        'Tipificación errónea del delito',
        'Otras barreras en justicia',
    ],
    'Protección': [
        'No Aplica',
        'Demoras en la emisión de medidas de protección urgentes',
        'Fallas en la valoración del riesgo',
        'Incumplimiento de medidas de protección sin consecuencias',
        'Medidas de protección ineficaces',
        'Otras barreras en protección',
    ],
};

var DF_PROFESIONALES = [
    'Ana María Mojica Quiroz',
    'Andres Eduardo Barbosa Deaquiz',
    'Andres Felipe Suarez Cabra',
    'Cristian Alexander Rodriguez Alarcon',
    'Daniel Esteban Acosta Rodríguez',
    'Dayan Vargas Sánchez',
    'José Felipe Calixto',
    'Luz Virginia Gomez Morales',
    'Tatiana Geraldine Montalván Caicedo',
];

var DF_SCHEMA = [
    {
        id: 1,
        title: 'Inicio de Seguimiento',
        description: 'Información básica sobre cómo se realizó el seguimiento',
        questions: [
            {
                id: 'nivel_riesgo',
                type: 'single',
                label: '¿Cuál fue el nivel de riesgo identificado en el registro?',
                options: ['Extremo', 'Alto', 'Moderado', 'Bajo', 'Sin Riesgo'],
                required: true,
            },
            {
                id: 'equipo_atencion',
                type: 'single',
                label: 'Equipo que realiza la atención',
                options: ['Agente Integral', 'Riesgo de Feminicidio', 'Seguimiento General', 'Notificación Salvia', 'Psicosocial', 'Masculinidades'],
                required: true,
            },
            {
                id: 'nombre_profesional',
                type: 'dropdown',
                label: 'Nombre del profesional que realiza la atención',
                options: DF_PROFESIONALES,
                required: true,
            },
            {
                id: 'efectividad_llamada',
                type: 'single',
                label: 'Efectividad de la llamada',
                options: [
                    'Llamada Efectiva - Se logra comunicación',
                    'Llamada NO efectiva - NO hay comunicación',
                ],
                required: true,
            },
            {
                id: 'numero_seguimiento',
                type: 'single',
                label: '¿Qué número de seguimiento está registrando?',
                options: ['1', '2', '3', '4', '5', '6', '7', '8', '9', '10'],
                required: true,
            },
            {
                id: 'fecha_seguimiento',
                type: 'date',
                label: 'Fecha del seguimiento',
                required: true,
            },
            {
                id: 'hora_inicio',
                type: 'datetime',
                label: 'Fecha y hora de inicio del seguimiento',
                required: true,
            },
            {
                id: 'codigo_caso',
                type: 'text',
                label: 'Código interno del caso',
                placeholder: 'Ej. SAL-2024-0042',
                required: false,
            },
        ],
    },
    {
        id: 2,
        title: 'Valoración del Riesgo',
        description: 'Evaluación de nuevos hechos y respondiente del seguimiento',
        questions: [
            {
                id: 'respondiente',
                type: 'single',
                label: 'Respondiente del seguimiento',
                options: [
                    'Contacto con la víctima',
                    'Contacto indirecto - Familiar o persona conocida',
                    'Contacto Con Institución',
                ],
                required: true,
            },
            {
                id: 'nuevos_hechos',
                type: 'boolean',
                label: '¿Se han presentado nuevos hechos de violencia desde el último seguimiento?',
                required: true,
            },
            {
                id: 'descripcion_hechos',
                type: 'text',
                multiline: true,
                label: 'Descripción de nuevos hechos de violencia (Tiempo/Modo/Lugar)',
                required: true,
                dependsOn: { id: 'nuevos_hechos', value: true },
            },
        ],
    },
    {
        id: 3,
        title: 'Seguimiento de Caso',
        description: 'Gestión realizada y variaciones identificadas en el caso',
        questions: [
            {
                id: 'info_psicosocial',
                type: 'text',
                multiline: true,
                label: 'Información psicosocial relevante para el seguimiento',
                required: true,
            },
            {
                id: 'gestion_realizada',
                type: 'text',
                multiline: true,
                label: 'Gestión realizada en el seguimiento',
                placeholder: 'Acciones realizadas sobre la ruta, nivel psicosocial, medidas de emergencia...',
                required: true,
            },
            {
                id: 'variacion_riesgo',
                type: 'boolean',
                label: '¿Hubo variación en el nivel de riesgo desde el último seguimiento?',
                required: true,
            },
            {
                id: 'descripcion_variacion',
                type: 'text',
                multiline: true,
                label: 'Describa la variación del riesgo',
                placeholder: 'Registrar si el riesgo aumentó o disminuyó, señales de alerta, cambios en el contexto...',
                required: true,
                dependsOn: { id: 'variacion_riesgo', value: true },
            },
            {
                id: 'necesidades_derivacion',
                type: 'boolean',
                label: 'Se generaron necesidades inmediatas que requieran derivación a los equipos Salvia',
                required: true,
            },
            {
                id: 'equipos_derivacion',
                type: 'multiple',
                label: '¿Cuáles equipos?',
                options: ['Medidas de Emergencia', 'Atención Psicosocial', 'Estabilización'],
                required: true,
                dependsOn: { id: 'necesidades_derivacion', value: true },
            },
            {
                id: 'medidas_emergencia',
                type: 'multiple',
                label: '¿Cuáles medidas de emergencia?',
                options: ['Alojamiento', 'Transporte', 'Alimentación', 'Vestuario', 'Apoyo psicosocial', 'Otras ME'],
                required: true,
                dependsOn: { id: 'equipos_derivacion', operator: 'includes', value: 'Medidas de Emergencia' },
            },
        ],
    },
    {
        id: 4,
        title: 'Identificación de Barreras',
        description: 'Registro de barreras institucionales identificadas durante el seguimiento',
        questions: [
            {
                id: 'barreras_list',
                type: 'repeater',
                label: 'Barreras',
                addLabel: '+ Agregar barrera',
                fields: [
                    {
                        id: 'sector',
                        type: 'dropdown',
                        label: 'Sector de la barrera',
                        options: ['Salud', 'Justicia', 'Protección'],
                        required: true,
                    },
                    {
                        id: 'barreras_sector',
                        type: 'multiple',
                        label: 'Barreras identificadas en este sector',
                        required: true,
                        dynamicOptions: {
                            dependsOn: 'sector',
                            map: DF_BARRERAS_POR_SECTOR,
                        },
                    },
                ],
            },
        ],
    },
    {
        id: 5,
        title: 'Empalme de Seguimiento',
        description: 'Registro de empalme y riesgo inminente',
        questions: [
            {
                id: 'realiza_empalme',
                type: 'boolean',
                label: 'Se realiza empalme del seguimiento',
                required: true,
            },
            {
                id: 'riesgo_inminente',
                type: 'single',
                label: '¿Este seguimiento es de riesgo inminente?',
                options: [
                    'No',
                    'Sí. Requiere seguimiento en 4 horas',
                    'Sí. Requiere seguimiento en 8 horas',
                ],
                required: true,
                dependsOn: { id: 'realiza_empalme', value: true },
            },
            {
                id: 'fecha_hora_accion',
                type: 'datetime',
                label: 'Fecha y hora de la acción a realizar',
                required: true,
                dependsOn: { id: 'realiza_empalme', value: true },
            },
            {
                id: 'equipo_empalme',
                type: 'single',
                label: 'Equipo que realiza la atención',
                options: ['Riesgo de Feminicidio', 'Seguimiento General', 'Agente Integral'],
                required: true,
                dependsOn: { id: 'realiza_empalme', value: true },
            },
            {
                id: 'profesional_empalme',
                type: 'dropdown',
                label: 'Nombre del profesional para empalme',
                options: DF_PROFESIONALES,
                required: true,
                dependsOn: { id: 'realiza_empalme', value: true },
            },
        ],
    },
];

/* ─── getObjectProperty ──────────────────────────────────────────────────────
 * Recorre un objeto anidado siguiendo un path con puntos ("a.b.c").
 * Retorna undefined si algún segmento no existe.
 */
function getObjectProperty(object, path) {
    if (path === undefined || path === null) {
        return object;
    }
    const parts = path.split('.');
    return parts.reduce((obj, key) => {
        if (!obj) return undefined;
        return obj[key];
    }, object);
}

/* ─── applyRenderModifications ──────────────────────────────────────────────
 * Aplica las render_modification de un campo de texto.
 * Orden: SETs primero (reemplazan todo el texto), REPLACEs después (subcadena).
 * Solo aplica si el valor resuelto del formState no es '' ni undefined/null.
 *
 * entryIndex (opcional): índice 0-based de la entry del repeater.
 * Si el statePath contiene '{_entryIndex}', se reemplaza por el índice antes
 * de resolver el path. Ej: "barriers.{_entryIndex}.name" con entryIndex=1
 * → "barriers.1.name".
 * Si entryIndex no se pasa o el path no contiene el placeholder, se resuelve
 * el path tal cual (comportamiento estándar).
 */
function applyRenderModifications(text, modifications, fieldName, formState, entryIndex) {
    const applicable = (modifications || []).filter(m => m.targetField === fieldName);
    if (!applicable.length) return text;

    let result = text || '';

    const resolvePath = (statePath) => {
        const path = (entryIndex !== undefined && entryIndex !== null)
            ? statePath.replace('{_entryIndex}', String(entryIndex))
            : statePath;
        const resolved = getObjectProperty(formState || {}, path);
        console.log('[applyRenderModifications:resolvePath]', { statePath, entryIndex, resolvedPath: path, resolved });
        return resolved;
    };

    // 1. SET — reemplaza todo el texto
    for (const mod of applicable.filter(m => m.modificationType === 'SET')) {
        const raw = resolvePath(mod.statePath);
        if (raw === undefined || raw === null || String(raw) === '') continue;
        result = String(raw);
    }

    // 2. REPLACE — reemplaza subcadena específica (todas las ocurrencias)
    for (const mod of applicable.filter(m => m.modificationType === 'REPLACE')) {
        const raw = resolvePath(mod.statePath);
        if (raw === undefined || raw === null || String(raw) === '') continue;
        if (!mod.searchString) continue;
        result = result.split(mod.searchString).join(String(raw));
    }

    return result;
}

/* ─── resolveQuestionOptions ─────────────────────────────────────────────────
 * Devuelve el array de opciones a renderizar para una pregunta.
 *
 * Si question.stateOptionsPath está definido, es la fuente de verdad:
 *   - Resuelve el path en formState (con soporte de {_entryIndex}).
 *   - Valida que el resultado sea un array de objetos { label, value }.
 *   - Si no resuelve de forma válida → devuelve [] (sin opciones).
 * Si no está definido → devuelve question.options (comportamiento estándar).
 *
 * entryIndex (opcional): índice 0-based de la entry del repeater.
 */
const Q_PENDIENTES_NINGUNA = {
    'ef11ca49-d15b-452d-933f-53a0ee0b4851': true,
    'eae97d87-952f-4bff-a78f-cb7aac2a18eb': true,
    '943a10ae-226b-48d9-8d69-dcaad661c658': true,
};
const AMBER_BOX = {
    '708b7eb1-25a4-48ee-bfa4-49265c57e0ec': 'df-amber-start',
    'fd4f9b2d-e16e-4406-903d-ffaf70770672': 'df-amber-mid',
    '99a67d90-437b-4da8-a2e3-33c0be52fa95': 'df-amber-end',
};
function valueInList(value, list) {
    return String(list || '').split(',').map(function (part) { return part.trim(); }).indexOf(value) !== -1;
}
const Q_FECHA_BARRERA = {
    'd066b40a-aeb3-44f7-887f-e48ef61ccf88': true,
    'f1e77e10-76bd-44ac-b461-9df37a53a284': true,
    'a38734a8-b101-4103-80ec-dbe663dd658f': true,
    'a6722569-8c14-496e-aa7c-b2f4d108868f': true,
};
const FECHA_BARRERA_FUTURA = 'La fecha no puede ser posterior a hoy';

function hoyBogota() {
    return new Intl.DateTimeFormat('en-CA', {
        timeZone: 'America/Bogota', year: 'numeric', month: '2-digit', day: '2-digit',
    }).format(new Date());
}

// AJU-8: rango válido de las preguntas numéricas de edad (ej. integrantes del núcleo
// familiar en la entrevista de caracterización). Aplica a toda pregunta 'number'
// cuyo texto empieza por "Edad", en cualquier formulario dinámico.
const EDAD_MIN = 0;
const EDAD_MAX = 100;

function edadError(question, value) {
    if (!question || question.questionTypeId !== 'number') return '';
    if (!/^\s*edad\b/i.test(question.description || '')) return '';
    if (value === '' || value === null || value === undefined) return '';
    const n = Number(value);
    if (!Number.isInteger(n) || n < EDAD_MIN || n > EDAD_MAX) {
        return `La edad debe ser un número entero entre ${EDAD_MIN} y ${EDAD_MAX} años`;
    }
    return '';
}

function fechaBarreraError(questionId, value) {
    if (!Q_FECHA_BARRERA[questionId] || !value) return '';
    return value > hoyBogota() ? FECHA_BARRERA_FUTURA : '';
}

function resolveQuestionOptions(question, formState, entryIndex) {
    const conNinguna = (list) => {
        if (!Q_PENDIENTES_NINGUNA[question.id]) return list;
        if (list.some(o => o && o.value === 'ninguna')) return list;
        return list.concat([{ id: 'ninguna', value: 'ninguna', label: 'Ninguna' }]);
    };
    if (!question.stateOptionsPath) return conNinguna(question.options || []);

    const path = (entryIndex !== undefined && entryIndex !== null)
        ? question.stateOptionsPath.replace('{_entryIndex}', String(entryIndex))
        : question.stateOptionsPath;

    const raw = getObjectProperty(formState || {}, path);

    if (!Array.isArray(raw) || raw.length === 0) return conNinguna([]);

    // Validar que cada elemento tenga label y value
    const valid = raw.every(o => o && typeof o === 'object' && 'label' in o && 'value' in o);
    return conNinguna(valid ? raw : []);
}

/* ─── checkVisibility ────────────────────────────────────────────────────────
 * Réplica exacta en JS de checkVisibility (Go — form_service.go).
 * formState: objeto externo opcional para condiciones de tipo triggerStatePath.
 */

function findQuestion(fs, questionId) {
    for (const sec of fs.sections) {
        for (const q of (sec.questions || [])) {
            if (q.id === questionId) {
                return { description: q.description, sectionOrder: sec.order, repeaterGroupId: null, orderInSection: q.order, orderInRepeater: 0 };
            }
        }
        for (const r of (sec.repeaters || [])) {
            for (const q of (r.questions || [])) {
                if (q.id === questionId) {
                    return { description: q.description, sectionOrder: sec.order, repeaterGroupId: r.id, orderInSection: r.order, orderInRepeater: q.order };
                }
            }
        }
    }
    return null;
}

function isBeforeInFlow(trigger, item) {
    return trigger.sectionOrder < item.sectionOrder ||
        (trigger.sectionOrder === item.sectionOrder && trigger.orderInSection < item.orderInSection);
}

function checkVisibility(fs, submission, entryAnswers, item, formState) {
    if (!item.conditions || item.conditions.length === 0) return { name: item.name, visible: true };

    const directAnswers = (submission && submission.directAnswers) || [];
    const applicable = [];

    for (const cond of item.conditions) {
        // ── Condición por formState (triggerStatePath) ──────────────────────
        if (cond.triggerStatePath) {
            applicable.push(cond);
            continue;
        }
        // ── Condición por pregunta (triggerQuestionId) ──────────────────────
        const trigger = findQuestion(fs, cond.triggerQuestionId);
        if (!trigger) continue;
        if (trigger.repeaterGroupId !== null) {
            const sameGroup = item.repeaterGroupId && item.repeaterGroupId === trigger.repeaterGroupId;
            const childOfTrigger = item.parentRepeaterGroupId && item.parentRepeaterGroupId === trigger.repeaterGroupId;
            if (sameGroup) {
                if (!entryAnswers) continue;
                if (trigger.orderInRepeater >= item.orderInRepeater) continue;
            } else if (childOfTrigger) {
                // La condición vive en la entrada padre. No aplica el orden
                // dentro del repetidor hijo: el padre puede ir después en la sección.
                if (!entryAnswers) continue;
            } else {
                continue;
            }
        } else {
            if (!isBeforeInFlow(trigger, item)) continue;
        }
        applicable.push(cond);
    }

    if (applicable.length === 0) return { name: item.name, visible: true };

    const failedConditions = [];
    for (const cond of applicable) {
        const trigVal = cond.triggerValue ?? '';
        let condFailed = false;

        if (cond.triggerStatePath) {
            // Resolver valor desde formState (igual que resolveStatePath en Go).
            // {_entryIndex} es el índice de la entrada padre cuando el ítem es un hijo.
            let statePath = cond.triggerStatePath;
            if (item.entryIndex != null) statePath = statePath.replace('{_entryIndex}', String(item.entryIndex));
            const raw = getObjectProperty(formState || {}, statePath);
            const stateVal = (raw === undefined || raw === null) ? '' : String(raw);
            switch (cond.operator.toLowerCase()) {
                case 'equals':             condFailed = stateVal !== trigVal; break;
                case 'includes':
                case 'contains':           condFailed = !stateVal.includes(trigVal); break;
                case 'not_contains':       condFailed = stateVal.includes(trigVal); break;
                case 'not_equals':         condFailed = stateVal === trigVal; break;
                case 'in':                 condFailed = !valueInList(stateVal, trigVal); break;
                default:                   condFailed = false;
            }
            if (condFailed) failedConditions.push({ ...cond });
        } else {
            const trigger = findQuestion(fs, cond.triggerQuestionId);
            const pool    = trigger.repeaterGroupId !== null ? (entryAnswers || []) : directAnswers;
            const answer  = pool.find(a => a.questionId === cond.triggerQuestionId) || null;
            condFailed = !answer;
            if (answer) {
                switch (cond.operator.toLowerCase()) {
                    case 'equals':             condFailed = answer.value !== trigVal; break;
                    case 'includes':
                    case 'contains':           condFailed = !answer.value.includes(trigVal); break;
                    case 'not_contains':       condFailed = answer.value.includes(trigVal); break;
                    case 'not_equals':         condFailed = answer.value === trigVal; break;
                    case 'in':                 condFailed = !valueInList(answer.value, trigVal); break;
                    default:                   condFailed = false;
                }
            }
            if (condFailed) failedConditions.push({ ...cond, triggerQuestionName: trigger.description });
        }
    }

    return failedConditions.length > 0
        ? { name: item.name, visible: false, failedConditions }
        : { name: item.name, visible: true };
}

function sectionItem(sec) {
    return { id: sec.id, name: sec.name, conditions: sec.conditions || [], sectionOrder: sec.order, orderInSection: 0, repeaterGroupId: null, orderInRepeater: 0 };
}
function repeaterItem(r, sectionOrder, entryIndex) {
    return {
        id: r.id,
        name: r.name,
        conditions: r.conditions || [],
        sectionOrder,
        orderInSection: r.order,
        repeaterGroupId: null,
        orderInRepeater: 0,
        parentRepeaterGroupId: r.parentRepeaterGroupId || null,
        entryIndex: entryIndex == null ? null : entryIndex,
    };
}

function mapRepeaterQuestions(r, entry, sectionOrder, fs, submission, formState, entryIndex) {
    const idx = entryIndex != null ? entryIndex : (entry && entry.iteration ? entry.iteration - 1 : null);
    return (r.questions || []).map(q => {
        const qVisItem = repeaterQuestionItem(q, sectionOrder, r.order, r.id, idx);
        const qVis = fs ? checkVisibility(fs, submission, entry.answers, qVisItem, formState) : { visible: true };
        return {
            question: q,
            answer: (entry.answers || []).find(a => a.questionId === q.id) || null,
            isVisible: qVis.visible,
        };
    });
}

const Q_ENTIDADES_SEL = '533d2140-9070-44b8-b58f-750088837dd3';

// Las fichas guardadas cuando el repetidor era toda la lista del caso
// (sin selección) se reconocen por la posición en currentEntities.
// Con una selección guardada, la iteración N es el id N del CSV.
function bindSavedEntityCards(savedEntries, formState, submission) {
    const saved = (savedEntries || []).slice().sort((a, b) => (a.iteration || 0) - (b.iteration || 0));
    const map = {};
    const row = ((submission && submission.directAnswers) || []).find(a => a.questionId === Q_ENTIDADES_SEL);
    const ids = row && row.value
        ? String(row.value).split(',').map(v => v.trim()).filter(Boolean)
        : [];
    if (ids.length) {
        saved.forEach((entry, i) => {
            if (ids[i] && !map[ids[i]]) map[ids[i]] = entry;
        });
        return map;
    }
    const full = (formState && formState.currentEntities) || [];
    saved.forEach((entry, i) => {
        const entity = full[i];
        const key = entity && entity.value != null && entity.value !== '' ? String(entity.value) : '';
        if (key && !map[key]) map[key] = entry;
    });
    return map;
}

function buildRepeaterView(r, sectionOrder, fs, submission, formState, entriesByRepeaterId, parentEntry, parentIndex) {
    const visItem = repeaterItem(r, sectionOrder, parentIndex);
    const parentAnswers = parentEntry ? (parentEntry.answers || []) : null;
    const vis = fs ? checkVisibility(fs, submission, parentAnswers, visItem, formState) : { visible: true };

    let rawSource = entriesByRepeaterId[r.id] || [];
    if (parentEntry) rawSource = rawSource.filter(e => e.parentEntryId === parentEntry.id);

    let entries;
    if (r.stateItems) {
        let path = r.stateItems;
        if (parentIndex != null) path = path.replace('{_entryIndex}', String(parentIndex));
        const stateArray = getObjectProperty(formState || {}, path);
        if (!Array.isArray(stateArray) || stateArray.length === 0) {
            entries = [];
        } else if (path === 'entidadesEnSeguimiento') {
            const bound = bindSavedEntityCards(rawSource, formState, submission);
            entries = stateArray.map((item, idx) => {
                const key = item && item.value != null ? String(item.value) : '';
                const savedEntry = key ? bound[key] : null;
                const iteration = idx + 1;
                const entry = savedEntry
                    ? Object.assign({}, savedEntry, { iteration, _stateValue: key })
                    : {
                        id: `temp-state-${r.id}-${key || iteration}`,
                        repeaterGroupId: r.id,
                        iteration,
                        isTemp: true,
                        answers: [],
                        _stateValue: key,
                    };
                if (parentEntry) entry.parentEntryId = parentEntry.id;
                return { entry, questions: mapRepeaterQuestions(r, entry, sectionOrder, fs, submission, formState, idx) };
            });
        } else {
            const savedByIteration = {};
            rawSource.forEach(e => { savedByIteration[e.iteration] = e; });
            entries = stateArray.map((_, idx) => {
                const iteration = idx + 1;
                const savedEntry = savedByIteration[iteration];
                const entry = savedEntry || {
                    id: parentEntry
                        ? `temp-state-${r.id}-${parentEntry.id}-${iteration}`
                        : `temp-state-${r.id}-${iteration}`,
                    repeaterGroupId: r.id,
                    iteration,
                    isTemp: true,
                    answers: [],
                };
                if (parentEntry) entry.parentEntryId = parentEntry.id;
                const qIndex = parentIndex != null ? parentIndex : idx;
                return { entry, questions: mapRepeaterQuestions(r, entry, sectionOrder, fs, submission, formState, qIndex) };
            });
        }
    } else {
        entries = rawSource.map(entry => ({
            entry,
            questions: mapRepeaterQuestions(
                r, entry, sectionOrder, fs, submission, formState,
                parentIndex != null ? parentIndex : (entry.iteration ? entry.iteration - 1 : null)
            ),
        }));
    }

    return { type: 'repeater', order: r.order, repeater: r, entries, isVisible: vis.visible };
}
function directQuestionItem(q, sectionOrder) {
    return { id: q.id, name: q.description, conditions: q.conditions || [], sectionOrder, orderInSection: q.order, repeaterGroupId: null, orderInRepeater: 0 };
}
function repeaterQuestionItem(q, sectionOrder, repeaterOrder, repeaterGroupId, entryIndex) {
    return {
        id: q.id,
        name: q.description,
        conditions: q.conditions || [],
        sectionOrder,
        orderInSection: repeaterOrder,
        repeaterGroupId,
        orderInRepeater: q.order,
        entryIndex: entryIndex == null ? null : entryIndex,
    };
}

/* ─── buildSectionRenderData ─────────────────────────────────────────────── */
/**
 * Construye la estructura de datos para renderizar una sección:
 * formItems es un array ordenado que mezcla preguntas directas y repeaterGroups,
 * cada uno con su(s) respuesta(s) asociada(s) del submission actual.
 *
 * @param {Object} section    - SectionStructure (de formStructure.sections)
 * @param {Object|null} submission - SubmissionStructure (de formSubmission)
 * @returns {{ section, formItems }}
 */
function buildSectionRenderData(section, submission, fs, formState) {
    const sectionOrder = section.order;

    // ── 1. Índices de respuestas ────────────────────────────────────────────
    const answerByQuestionId  = {};
    const entriesByRepeaterId = {};

    if (submission) {
        (submission.directAnswers || []).forEach(a => {
            answerByQuestionId[a.questionId] = a;
        });
        (submission.repeaterEntries || []).forEach(entry => {
            if (!entriesByRepeaterId[entry.repeaterGroupId])
                entriesByRepeaterId[entry.repeaterGroupId] = [];
            entriesByRepeaterId[entry.repeaterGroupId].push(entry);
        });
    }

    // ── 2. Preguntas directas ───────────────────────────────────────────────
    const questionItems = (section.questions || []).map(q => {
        const visItem  = directQuestionItem(q, sectionOrder);
        const vis      = fs ? checkVisibility(fs, submission, null, visItem, formState) : { visible: true };
        return {
            type:      'question',
            order:     q.order,
            question:  q,
            answer:    answerByQuestionId[q.id] || null,
            isVisible: vis.visible,
        };
    });

    // ── 3. Repeater groups. Un hijo se dibuja dentro de la entrada de su padre. ──
    const childrenOf = {};
    const roots = [];
    for (const r of (section.repeaters || [])) {
        if (r.parentRepeaterGroupId) {
            if (!childrenOf[r.parentRepeaterGroupId]) childrenOf[r.parentRepeaterGroupId] = [];
            childrenOf[r.parentRepeaterGroupId].push(r);
        } else {
            roots.push(r);
        }
    }
    const repeaterItems = roots.map(r => {
        const view = buildRepeaterView(r, sectionOrder, fs, submission, formState, entriesByRepeaterId, null, null);
        for (const ed of view.entries) {
            const parentIndex = ed.entry.iteration - 1;
            ed.childRepeaters = (childrenOf[r.id] || []).map(child =>
                buildRepeaterView(child, sectionOrder, fs, submission, formState, entriesByRepeaterId, ed.entry, parentIndex)
            );
        }
        return view;
    });

    // ── 4. Mezclar y ordenar por order ─────────────────────────────────────
    const formItems = [...questionItems, ...repeaterItems]
        .sort((a, b) => a.order - b.order);

    return { section, formItems };
}

/* ─── Reglas de negocio del formulario "vivo" de seguimiento ────────────────
 * Pregunta "¿Cuáles equipos?" (remisión a equipos SALVIA): Medidas de Emergencia
 * y Atención Psicosocial no se pueden remitir al mismo tiempo, se debe elegir una.
 */
const Q_EQUIPOS_SALVIA        = 'e0d38cf5-fe3f-45cb-9fd3-f5b8f7b2f7dc';
const OPT_MEDIDAS_EMERGENCIA  = 'medidas_emergencia';
const OPT_ATENCION_PSICO      = 'atencion_psico';

// Repeater "Barreras identificadas" (Sección 4 — Identificación de Barreras).
// Único repeater donde las preguntas 'multiple' se ven como dropdown + chips
// en lugar de la grilla de botones — la sección se veía demasiado larga.
const BARRERAS_REPEATER_ID = '5fd3ecdc-2e5f-4b31-97ef-8a994580586a';

/* ─── Componente Vue ─────────────────────────────────────────────────────── */
app.component('dinamic-form', {
    delimiters: ['${', '}'],
    props: {
        formId:       { type: String,  required: true  },
        submissionId: { type: String,  required: false, default: null },
        canEdit:      { type: Boolean, required: false, default: true },
        formState:    { type: Object,  required: false, default: () => ({}) },
        // Opt-in: ids de preguntas directas que se muestran como dato de solo
        // lectura (texto, sin control editable) mientras tengan valor. Por defecto
        // vacío: los demás formularios no cambian. El valor sigue en localAnswers,
        // así que se guarda y cuenta para la validación de obligatorios.
        readonlyQuestionIds: { type: Array, required: false, default: () => [] },
        // Opt-in: texto del botón de la última sección. Por defecto el de siempre.
        lastSectionLabel: { type: String, required: false, default: 'Guardar seguimiento ✓' },
    },
    watch: {
        formState: {
            deep: true,
            handler(newState) {
                if (!this.currentSectionRender) return;
                this._reevaluateVisibility(this._buildTempSubmission(), newState);
                this._clearStaleOptionAnswers(newState);
            },
        },
    },
    data() {
        return {
            // ── Estado de carga ──────────────────────────────────────────
            loading: true,
            saving:  false,
            error:   null,

            // ── Estado principal (poblado por loadForm) ──────────────────
            formStructure:        null,   // { id, name, sections: [...] }
            formSubmission:       null,   // { id, directAnswers, repeaterEntries } | null
            currentSection:       null,   // SectionStructure de la sección activa
            currentSectionRender: null,   // resultado de buildSectionRenderData — para renderizar
            localAnswers:         {},     // respuestas editables en memoria { questionId: value }
            questionErrors:       {},     // errores de validación { answerKey: string | null }

            // ── Estado legacy (a migrar) ─────────────────────────────────
            currentIndex: 0,
            answers: {},
            sections: DF_SCHEMA,

            // ── Validación ───────────────────────────────────────────────
            showValidationError: false,
            repeaterErrors: {},

            // ── Guardar borrador ─────────────────────────────────────────
            draftSaved: false,
            draftError: false,
        };
    },
    computed: {
        // ── Secciones visibles del form real ─────────────────────────────
        visibleSections() {
            if (!this.formStructure) return [];
            return this.formStructure.sections.filter(s => s.isVisible);
        },
        firstUnansweredSection() {
            return this.visibleSections.find(s => !s.isAnswered) || null;
        },
        answeredCount() {
            return this.visibleSections.filter(s => s.isAnswered).length;
        },
        progressPercent() {
            if (!this.visibleSections.length) return 0;
            return Math.round((this.answeredCount / this.visibleSections.length) * 100);
        },

        isFirstSection() {
            if (!this.currentSection || !this.visibleSections.length) return true;
            return this.visibleSections[0].id === this.currentSection.id;
        },
        isLastSection() {
            if (!this.currentSection || !this.visibleSections.length) return false;
            return this.visibleSections[this.visibleSections.length - 1].id === this.currentSection.id;
        },

        // Hay al menos una respuesta cargada en la sección actual (controla si se
        // muestra el botón "Guardar borrador" — no tiene sentido si no hay nada que guardar).
        hasDraftAnswers() {
            return Object.values(this.localAnswers).some(v => v !== '' && v !== null && v !== undefined);
        },

        // ── Legacy (a migrar) ─────────────────────────────────────────────
        legacyCurrentSection() { return this.sections[this.currentIndex]; },
        totalSections()        { return this.sections.length; },
        isFirst() { return this.currentIndex === 0; },
        isLast()  { return this.currentIndex === this.totalSections - 1; },
    },
    async mounted() {
        await this.loadForm();
    },
    methods: {
        /* ── Render modifications ── */
        stateEntryTitle(repeater, entryData, parentIndex) {
            if (repeater && repeater.stateItems) {
                let path = repeater.stateItems;
                if (parentIndex != null) path = path.replace('{_entryIndex}', String(parentIndex));
                const list = getObjectProperty(this.formState || {}, path);
                const item = Array.isArray(list) ? list[(entryData.entry.iteration || 1) - 1] : null;
                if (item && item.label) return String(item.label);
            }
            return this._stateEntryFallback(repeater, entryData);
        },
        _stateEntryFallback(repeater, entryData) {
            const name = applyRenderModifications(
                repeater.itemName || repeater.name,
                repeater.modifications,
                'item_name',
                this.formState,
                entryData.entry.iteration - 1,
            );
            return name + ' #' + entryData.entry.iteration;
        },
        applyRenderModifications(text, modifications, fieldName, formState, entryIndex) {
            const applicable = (modifications || []).filter(m => m.targetField === fieldName);
            if (applicable.length && text && text.includes && text.includes('Barrera') || (applicable.length && entryIndex !== undefined)) {
                console.log('[applyRenderModifications]', {
                    fieldName,
                    text,
                    entryIndex,
                    statePaths: applicable.map(m => m.statePath),
                    formStateKeys: Object.keys(formState || {}),
                    currentBarriers: (formState || {}).currentBarriers,
                });
            }
            return applyRenderModifications(text, modifications, fieldName, formState, entryIndex);
        },
        resolveQuestionOptions(question, formState, entryIndex) {
            return resolveQuestionOptions(question, formState, entryIndex);
        },
        // Texto a mostrar para una pregunta de solo lectura, o null si no aplica
        // (no está en readonlyQuestionIds, no tiene valor, o el valor no se puede
        // mostrar porque ya no está en sus opciones: en ese caso la pregunta se
        // renderiza editable para que se pueda corregir).
        readonlyDisplay(question) {
            if (!this.readonlyQuestionIds.length || !this.readonlyQuestionIds.includes(question.id)) return null;
            const value = this.getLocalAnswer(question.id);
            if (value === '') return null;
            const type = question.questionTypeId;
            if (type === 'boolean') return value === 'true' ? 'Sí' : (value === 'false' ? 'No' : value);
            if (type === 'dropdown' || type === 'single' || type === 'multiple') {
                const opts = resolveQuestionOptions(question, this.formState);
                // Sin lista cargada no se puede resolver la etiqueta: se muestra el valor.
                if (opts.length === 0) return value;
                const labelOf = (v) => { const o = opts.find(x => x.value === v); return o ? o.label : null; };
                const parts = (type === 'multiple' ? value.split(',').map(v => v.trim()).filter(Boolean) : [value]);
                const labels = parts.map(labelOf);
                return labels.some(l => l === null) ? null : labels.join(', ');
            }
            return value;
        },

        /* ── Sidebar ── */
        isSectionActive(section) {
            return this.currentSection && section.id === this.currentSection.id;
        },
        isSectionEnabled(section) {
            // Todas las secciones son navegables desde el inicio — el usuario
            // puede moverse libremente entre submódulos sin tener que
            // responder primero la sección actual.
            return true;
        },
        sidebarSectionClass(section) {
            if (this.isSectionActive(section))  return 'active';
            if (section.isAnswered)             return 'completed';
            if (this.isSectionEnabled(section)) return 'enabled';   // primera no respondida, no activa
            return 'pending';
        },
        sidebarBadgeClass(section) {
            if (section.isAnswered)             return 'completed';
            if (this.isSectionActive(section))  return 'active';
            if (this.isSectionEnabled(section)) return 'enabled';
            return 'pending';
        },
        async goToSectionById(section) {
            if (!this.isSectionEnabled(section)) return;
            if (this.currentSection && section.id === this.currentSection.id) return;
            // Antes de salir de la sección actual, se guarda como borrador lo
            // que se alcanzó a responder, para que no se pierda al cambiar
            // de submódulo.
            if (this.canEdit && this.hasDraftAnswers) {
                await this.saveDraft();
            }
            this._switchSection(section);
        },
        // Cambia la sección activa sin guardar — usar cuando la sección que
        // se deja ya quedó persistida (p.ej. justo después de saveSection()).
        _switchSection(section) {
            this.currentSection       = section;
            this.currentSectionRender = buildSectionRenderData(
                section,
                this.formSubmission,
                this.formStructure,
                this.formState,
            );
            this.initLocalAnswers();
        },

        /* ── Carga inicial del formulario ── */
        async loadForm() {
            this.loading = true;
            this.error   = null;
            console.log('[dinamic-form] mounted — formId:', this.formId, '| submissionId:', this.submissionId);
            try {
                // formState va en el cuerpo: en la query la URL pasa de 8 KB y el
                // proxy de pruebas responde 414. El GET sigue existiendo para quien
                // solo manda submissionId.
                const url = `/api/v1/forms/${this.formId}/load`;
                console.log('[dinamic-form] POST', url);
                const res = await fetch(url, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        submissionId: this.submissionId || '',
                        formState: this.formState || {},
                    }),
                });
                console.log('[dinamic-form] response status:', res.status);

                if (!res.ok) throw new Error(`Error ${res.status} al cargar el formulario`);

                const data = await res.json();
                console.log('[dinamic-form] data recibida:', data);

                this.formStructure        = data.formStructure;
                this.formSubmission       = data.formSubmission  ?? null;
                this.currentSection       = data.currentSection;
                this.currentSectionRender = buildSectionRenderData(
                    this.currentSection,
                    this.formSubmission,
                    this.formStructure,
                    this.formState,
                );
                this.initLocalAnswers();
                this._emitAnswersUpdated();

                console.log('[dinamic-form] estado actualizado:');
                console.log('  formStructure       :', this.formStructure);
                console.log('  formSubmission      :', this.formSubmission);
                console.log('  currentSection      :', this.currentSection);
                console.log('  currentSectionRender:', this.currentSectionRender);
            } catch (e) {
                console.error('[dinamic-form] error en loadForm:', e);
                this.error = e.message;
            } finally {
                this.loading = false;
                console.log('[dinamic-form] loading finalizado');
            }
        },

        getSectionState(index) {
            if (index < this.currentIndex) return 'completed';
            if (index === this.currentIndex) return 'active';
            return 'pending';
        },

        /* ── Respuestas planas (por sección) ── */
        getAnswer(questionId) {
            const key = this.currentSection.id + '_' + questionId;
            return this.answers[key] !== undefined ? this.answers[key] : null;
        },
        setAnswer(questionId, value) {
            const key = this.currentSection.id + '_' + questionId;
            this.answers = { ...this.answers, [key]: value };
        },

        /* ── Visibilidad condicional ── */
        isVisible(question, contextAnswers) {
            if (!question.dependsOn) return true;
            const dep = question.dependsOn;
            const ctx = contextAnswers || this.sectionAnswers();
            const val = ctx[dep.id] !== undefined ? ctx[dep.id] : null;
            if (dep.operator === 'includes') {
                return Array.isArray(val) && val.includes(dep.value);
            }
            return val === dep.value;
        },
        sectionAnswers() {
            const prefix = this.currentSection.id + '_';
            const result = {};
            Object.keys(this.answers).forEach(k => {
                if (k.startsWith(prefix)) result[k.slice(prefix.length)] = this.answers[k];
            });
            return result;
        },

        /* ── Opciones dinámicas de campos multiple ── */
        getDynamicOptions(question, contextAnswers) {
            if (!question.dynamicOptions) return question.options || [];
            const depVal = contextAnswers ? contextAnswers[question.dynamicOptions.dependsOn] : null;
            return question.dynamicOptions.map[depVal] || [];
        },

        /* ── Toggle para campos multiple ── */
        toggleMultiple(questionId, option) {
            const current = this.getAnswer(questionId) || [];
            const arr = Array.isArray(current) ? current : [];
            const next = arr.includes(option)
                ? arr.filter(v => v !== option)
                : [...arr, option];
            this.setAnswer(questionId, next);
        },

        /* ── Repeater ── */
        getRepeaterItems(questionId) {
            const val = this.getAnswer(questionId);
            return Array.isArray(val) ? val : [];
        },
        repeaterAdd(question) {
            const items = this.getRepeaterItems(question.id);
            const blank = {};
            question.fields.forEach(f => { blank[f.id] = f.type === 'multiple' ? [] : ''; });
            this.setAnswer(question.id, [...items, blank]);
        },
        repeaterRemove(questionId, idx) {
            const items = this.getRepeaterItems(questionId);
            this.setAnswer(questionId, items.filter((_, i) => i !== idx));
        },
        repeaterSet(questionId, idx, fieldId, value) {
            const items = [...this.getRepeaterItems(questionId)];
            items[idx] = { ...items[idx], [fieldId]: value };
            this.setAnswer(questionId, items);
        },
        repeaterToggleMultiple(questionId, idx, fieldId, option) {
            const items = [...this.getRepeaterItems(questionId)];
            const current = Array.isArray(items[idx][fieldId]) ? items[idx][fieldId] : [];
            items[idx] = {
                ...items[idx],
                [fieldId]: current.includes(option)
                    ? current.filter(v => v !== option)
                    : [...current, option],
            };
            this.setAnswer(questionId, items);
        },

        /* ── Respuestas locales (editables antes de guardar) ── */
        answerKey(questionId, entryId) {
            return entryId ? `${entryId}__${questionId}` : questionId;
        },
        initLocalAnswers() {
            const map = {};
            if (!this.currentSectionRender) return;
            const seed = (entryData) => {
                const entryIndex = entryData.entry.iteration - 1;
                for (const q of entryData.questions) {
                    if (q.question.questionTypeId === 'info') continue;
                    const savedVal = q.answer?.value ?? '';
                    map[this.answerKey(q.question.id, entryData.entry.id)] = this._sanitizeOptionAnswer(q.question, savedVal, this.formState, entryIndex);
                }
            };
            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question') {
                    if (item.question.questionTypeId === 'info') continue;
                    const savedVal = item.answer?.value ?? '';
                    map[item.question.id] = this._sanitizeOptionAnswer(item.question, savedVal, this.formState, undefined);
                } else {
                    for (const e of item.entries) {
                        seed(e);
                        for (const child of e.childRepeaters || []) {
                            for (const ce of child.entries) seed(ce);
                        }
                    }
                }
            }
            this.localAnswers = map;
            this._revisarMiSalviaEnSeccion();
        },

        // Limpia un valor guardado que ya no existe en las opciones actuales de la pregunta.
        // Para single/dropdown: devuelve '' si el valor no está en opciones.
        // Para multiple: filtra del CSV solo los valores que siguen existiendo.
        // Si la pregunta no tiene stateOptionsPath devuelve el valor sin cambios.
        _sanitizeOptionAnswer(question, value, formState, entryIndex) {
            if (!question.stateOptionsPath || !value) return value;
            const opts  = resolveQuestionOptions(question, formState, entryIndex);
            // Sin opciones resueltas no se puede saber si el valor guardado sigue
            // siendo válido: puede que el padre todavía no haya cargado la lista.
            // Municipio y Competencias la traen por fetch, que resuelve después del
            // primer render, así que al reabrir un seguimiento el valor guardado se
            // comparaba contra una lista vacía y se perdía en silencio. Ante la
            // duda se deja quieto: cuando las opciones lleguen se vuelve a validar.
            if (opts.length === 0) return value;
            const valid = new Set(opts.map(o => o.value));
            if (question.questionTypeId === 'multiple') {
                const kept = value.split(',').map(v => v.trim()).filter(v => v && valid.has(v));
                return kept.join(',');
            }
            return valid.has(value) ? value : '';
        },
        getLocalAnswer(questionId, entryId = null) {
            return this.localAnswers[this.answerKey(questionId, entryId)] ?? '';
        },
        setLocalAnswer(questionId, value, entryId = null) {
            this.localAnswers = { ...this.localAnswers, [this.answerKey(questionId, entryId)]: value };
        },
        isMultipleSelected(questionId, optionValue, entryId = null) {
            const val = this.getLocalAnswer(questionId, entryId);
            return val ? val.split(',').map(v => v.trim()).includes(optionValue) : false;
        },
        // Opciones de una pregunta 'multiple' ya elegidas / aún disponibles —
        // alimentan la lista de chips y el dropdown "Agregar opción".
        multipleSelectedOptions(question, formState, entryIndex, entryId = null) {
            return resolveQuestionOptions(question, formState, entryIndex)
                .filter(opt => this.isMultipleSelected(question.id, opt.value, entryId));
        },
        multipleUnselectedOptions(question, formState, entryIndex, entryId = null) {
            return resolveQuestionOptions(question, formState, entryIndex)
                .filter(opt => !this.isMultipleSelected(question.id, opt.value, entryId));
        },
        // Dropdown + chips. En el formulario vigente solo lo usa «Gestión de la
        // barrera». En el seguimiento V.4 lo usan todas las preguntas de varias opciones.
        usesMultiSelect(repeaterId) {
            if (this.formId === 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f') return true;
            return repeaterId === BARRERAS_REPEATER_ID;
        },
        amberBoxClass(questionId) {
            return AMBER_BOX[questionId] || '';
        },
        toggleMultipleAnswer(questionId, optionValue, entryId = null) {
            const current = this.getLocalAnswer(questionId, entryId);
            let arr = current ? current.split(',').map(v => v.trim()).filter(Boolean) : [];
            // Ninguna es exclusiva solo en el seguimiento V.4. El formulario
            // vigente no tiene esa opción y no entra en esta rama.
            if (this.formId === 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f') {
                if (optionValue === 'ninguna') {
                    this.setLocalAnswer(questionId, arr.length === 1 && arr[0] === 'ninguna' ? '' : 'ninguna', entryId);
                    return;
                }
                arr = arr.filter(v => v !== 'ninguna');
            }
            const idx = arr.indexOf(optionValue);
            if (idx === -1) arr.push(optionValue); else arr.splice(idx, 1);
            this.setLocalAnswer(questionId, arr.join(','), entryId);
        },

        /* ── Responder pregunta: valida + recalcula visibilidad ── */
        onAnswer(questionId, value, entryId = null) {
            // 1. Guardar respuesta
            this.setLocalAnswer(questionId, value, entryId);

            // 2. Validar (v1: solo requerido)
            const key      = this.answerKey(questionId, entryId);
            const question = this._findQuestionInRender(questionId, entryId);
            const errors   = { ...this.questionErrors };
            const fecha = fechaBarreraError(questionId, value);
            if (question && question.required && value === '') {
                errors[key] = 'Este campo es requerido';
            } else if (fecha) {
                errors[key] = fecha;
            } else {
                delete errors[key];
            }
            this.questionErrors = errors;

            // 3. Re-evaluar visibilidad con las respuestas actuales
            this._reevaluateVisibility(this._buildTempSubmission());

            // 4. Limpiar respuestas de items ocultos y re-evaluar en cascada
            if (this._clearHiddenAnswers()) {
                this._reevaluateVisibility(this._buildTempSubmission());
            }

            // 5. Emitir respuestas actuales al padre
            console.log('[onAnswer] emitiendo answers-updated | questionId:', questionId, '| value:', value, '| entryId:', entryId);
            this._emitAnswersUpdated();
            this._revisarMiSalviaDeEntidad(questionId, entryId);
        },

        _esFormularioV4() {
            return this.formId === 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f' && !!window.SeguimientoV4;
        },
        _entryIteration(entryId) {
            if (!entryId || !this.currentSectionRender) return 1;
            const walk = (entries) => {
                for (const ed of entries || []) {
                    if (ed.entry && ed.entry.id === entryId) return ed.entry.iteration || 1;
                    for (const child of ed.childRepeaters || []) {
                        const found = walk(child.entries);
                        if (found) return found;
                    }
                }
                return 0;
            };
            for (const item of this.currentSectionRender.formItems || []) {
                if (item.type !== 'repeater') continue;
                const found = walk(item.entries);
                if (found) return found;
            }
            return 1;
        },
        _avisarMiSalvia(questionId, entryId) {
            const key = this.answerKey(questionId, entryId);
            this.questionErrors = { ...this.questionErrors, [key]: window.SeguimientoV4.avisoMiSalvia };
        },
        _quitarAvisoMiSalvia(questionId, entryId) {
            const key = this.answerKey(questionId, entryId);
            if (this.questionErrors[key] !== window.SeguimientoV4.avisoMiSalvia) return;
            const errors = { ...this.questionErrors };
            delete errors[key];
            this.questionErrors = errors;
        },
        _quitarMiSalvia(questionId, entryId) {
            const actual = this.getLocalAnswer(questionId, entryId);
            const kept = actual.split(',').map(v => v.trim()).filter(v => v && v !== 'misalvia');
            if (kept.join(',') === actual) return;
            this.setLocalAnswer(questionId, kept.join(','), entryId);
            this._avisarMiSalvia(questionId, entryId);
            this._emitAnswersUpdated();
        },
        _revisarMiSalvia(questionId, entryId, iteration) {
            if (!this._esFormularioV4() || !window.SeguimientoV4.esCanalMiSalvia(questionId)) return;
            if (!this.isMultipleSelected(questionId, 'misalvia', entryId)) return;
            const branch = window.SeguimientoV4.sedeDeCanal(
                this.formState,
                questionId,
                (qid) => this.getLocalAnswer(qid, entryId),
                iteration,
            );
            window.SeguimientoV4.puedeMiSalvia(branch).then((ok) => {
                if (!this.isMultipleSelected(questionId, 'misalvia', entryId)) return;
                if (ok) {
                    this._quitarAvisoMiSalvia(questionId, entryId);
                    return;
                }
                this._quitarMiSalvia(questionId, entryId);
            });
        },
        _revisarMiSalviaDeEntidad(questionId, entryId) {
            if (!this._esFormularioV4()) return;
            const canalId = window.SeguimientoV4.canalDeEntidad(questionId);
            if (!canalId) return;
            if (!this.isMultipleSelected(canalId, 'misalvia', entryId)) {
                this._quitarAvisoMiSalvia(canalId, entryId);
                return;
            }
            this._revisarMiSalvia(canalId, entryId, this._entryIteration(entryId));
        },
        _revisarMiSalviaEnSeccion() {
            if (!this._esFormularioV4() || !this.currentSectionRender) return;
            const visit = (entryData) => {
                for (const q of entryData.questions || []) {
                    this._revisarMiSalvia(q.question.id, entryData.entry.id, entryData.entry.iteration || 1);
                }
            };
            for (const item of this.currentSectionRender.formItems || []) {
                if (item.type === 'question') {
                    this._revisarMiSalvia(item.question.id, null, 1);
                } else {
                    for (const e of item.entries || []) {
                        visit(e);
                        for (const child of e.childRepeaters || []) {
                            for (const ce of child.entries || []) visit(ce);
                        }
                    }
                }
            }
        },

        onToggleMultipleAnswer(questionId, optionValue, entryId = null) {
            const agregandoMiSalvia = optionValue === 'misalvia'
                && !this.isMultipleSelected(questionId, optionValue, entryId)
                && this._esFormularioV4()
                && window.SeguimientoV4.esCanalMiSalvia(questionId);
            if (agregandoMiSalvia) {
                const iteration = this._entryIteration(entryId);
                const branch = window.SeguimientoV4.sedeDeCanal(
                    this.formState,
                    questionId,
                    (qid) => this.getLocalAnswer(qid, entryId),
                    iteration,
                );
                window.SeguimientoV4.puedeMiSalvia(branch).then((ok) => {
                    if (this.isMultipleSelected(questionId, 'misalvia', entryId)) return;
                    if (!ok) {
                        this._avisarMiSalvia(questionId, entryId);
                        return;
                    }
                    this._quitarAvisoMiSalvia(questionId, entryId);
                    this.toggleMultipleAnswer(questionId, optionValue, entryId);
                    this.onAnswer(questionId, this.getLocalAnswer(questionId, entryId), entryId);
                });
                return;
            }
            this.toggleMultipleAnswer(questionId, optionValue, entryId);
            this.onAnswer(questionId, this.getLocalAnswer(questionId, entryId), entryId);
        },
        // Dropdown "Agregar opción" de una pregunta 'multiple' — agrega la
        // opción elegida con la misma lógica de toggle y vuelve al placeholder.
        onAddMultipleOption(questionId, event, entryId = null) {
            const value = event.target.value;
            if (value) this.onToggleMultipleAnswer(questionId, value, entryId);
            event.target.value = '';
        },

        onBlur(questionId, entryId = null) {
            console.log('[onBlur] questionId:', questionId, '| entryId:', entryId);
            const question = this._findQuestionInRender(questionId, entryId);
            console.log('[onBlur] question encontrada:', question);
            if (!question || !question.required) {
                console.log('[onBlur] saliendo — no required o no encontrada');
                return;
            }
            const value = this.getLocalAnswer(questionId, entryId);
            console.log('[onBlur] value:', JSON.stringify(value));
            const key = this.answerKey(questionId, entryId);
            const fecha = fechaBarreraError(questionId, value);
            if (fecha) {
                this.questionErrors = { ...this.questionErrors, [key]: fecha };
                return;
            }
            if (value === '') {
                console.log('[onBlur] seteando error en key:', key);
                this.questionErrors = { ...this.questionErrors, [key]: 'Este campo es requerido' };
            }
        },
        dateInputMax(question) {
            if (!question || !Q_FECHA_BARRERA[question.id]) return null;
            return hoyBogota();
        },

        // Construye un tempSubmission combinando base (sin sección actual) + respuestas actuales
        _buildTempSubmission() {
            const base  = this.submissionWithoutCurrentSection() ?? { directAnswers: [], repeaterEntries: [] };
            const fresh = this.collectSectionAnswers();
            return {
                ...base,
                directAnswers:   [...(base.directAnswers   || []), ...fresh.directAnswers],
                repeaterEntries: [...(base.repeaterEntries || []), ...fresh.repeaterEntries],
            };
        },

        // Emite 'answers-updated' con la sección actual y las respuestas completas del submission
        _emitAnswersUpdated() {
            if (!this.currentSection) return;
            const payload = {
                currentSectionId: this.currentSection.id,
                answers:          this._buildTempSubmission(),
            };
            console.log('[_emitAnswersUpdated] emitiendo answers-updated | payload:', payload);
            this.$emit('answers-updated', payload);
        },

        // Fichas de Seguimiento a entidades: la identidad es entityCaseId (value),
        // no la posición. Desmarcar la primera no deja sus respuestas en la segunda.
        // Un borrador viejo, guardado con una ficha por cada entidad del caso,
        // se reconoce en bindSavedEntityCards y después viaja con ese id.
        _syncEntidadCards(view, stateArray) {
            const keys = stateArray.map(item => (
                item && item.value != null && item.value !== '' ? String(item.value) : ''
            ));
            if (keys.some(key => !key)) return;
            const sig = keys.join('\0');
            if (view._stateKeySig === sig) return;

            if (!this._stateEntryCache) this._stateEntryCache = {};
            const cache = this._stateEntryCache[view.repeater.id] || (this._stateEntryCache[view.repeater.id] = {});
            for (const ed of view.entries) {
                const key = ed.entry && ed.entry._stateValue;
                if (key) cache[key] = ed;
            }

            const bucket = { ...this.localAnswers };
            if (!view._stateHydrated) {
                view._stateHydrated = true;
                const saved = ((this.formSubmission && this.formSubmission.repeaterEntries) || [])
                    .filter(e => e.repeaterGroupId === view.repeater.id && !e.parentEntryId);
                const bound = bindSavedEntityCards(saved, this.formState, this.formSubmission);
                Object.keys(bound).forEach(key => {
                    if (cache[key]) return;
                    const entry = Object.assign({}, bound[key], { _stateValue: key });
                    cache[key] = {
                        entry,
                        questions: mapRepeaterQuestions(
                            view.repeater, entry, this.currentSection.order,
                            this.formStructure, this.formSubmission, this.formState,
                        ),
                    };
                });
            }

            const newEntries = [];
            keys.forEach((key, i) => {
                const iteration = i + 1;
                let ed = cache[key];
                if (!ed) {
                    const entry = {
                        id: `temp-state-${view.repeater.id}-${key}`,
                        repeaterGroupId: view.repeater.id,
                        iteration,
                        isTemp: true,
                        answers: [],
                        _stateValue: key,
                    };
                    ed = {
                        entry,
                        questions: (view.repeater.questions || []).map(q => ({
                            question: q, answer: null, isVisible: true,
                        })),
                        childRepeaters: this._childRepeatersFor(view.repeater.id, entry, i),
                    };
                    cache[key] = ed;
                } else {
                    ed.entry._stateValue = key;
                    ed.entry.iteration = iteration;
                    if (!ed.childRepeaters) {
                        ed.childRepeaters = this._childRepeatersFor(view.repeater.id, ed.entry, i);
                    }
                }
                this._seedMissingEntryAnswers(ed, bucket);
                newEntries.push(ed);
            });
            view._stateKeySig = sig;
            view.entries = newEntries;
            this.localAnswers = bucket;
        },
        _seedMissingEntryAnswers(entryView, bucket) {
            const write = (ed) => {
                const entryIndex = (ed.entry.iteration || 1) - 1;
                for (const q of ed.questions || []) {
                    if (!q.question || q.question.questionTypeId === 'info') continue;
                    const key = this.answerKey(q.question.id, ed.entry.id);
                    if (bucket[key] !== undefined) continue;
                    const savedVal = q.answer?.value ?? '';
                    bucket[key] = this._sanitizeOptionAnswer(q.question, savedVal, this.formState, entryIndex);
                }
            };
            write(entryView);
            for (const child of entryView.childRepeaters || []) {
                for (const ce of child.entries || []) write(ce);
            }
        },

        _syncStateEntries(view, stateArray, parentEntryId) {
            const newCount = Array.isArray(stateArray) ? stateArray.length : 0;
            if (newCount === view.entries.length) return;
            const byIteration = {};
            view.entries.forEach(ed => { byIteration[ed.entry.iteration] = ed; });
            const newLocalAnswers = { ...this.localAnswers };
            for (let i = newCount; i < view.entries.length; i++) {
                const ed = byIteration[i + 1];
                if (!ed) continue;
                for (const qData of ed.questions) delete newLocalAnswers[this.answerKey(qData.question.id, ed.entry.id)];
            }
            const newEntries = [];
            for (let i = 0; i < newCount; i++) {
                const iteration = i + 1;
                if (byIteration[iteration]) {
                    if (parentEntryId) byIteration[iteration].entry.parentEntryId = parentEntryId;
                    newEntries.push(byIteration[iteration]);
                    continue;
                }
                const newEntry = {
                    id: `temp-state-${view.repeater.id}-${parentEntryId || 'root'}-${iteration}`,
                    repeaterGroupId: view.repeater.id,
                    parentEntryId: parentEntryId || null,
                    iteration,
                    isTemp: true,
                    answers: [],
                };
                newEntries.push({
                    entry: newEntry,
                    questions: (view.repeater.questions || []).map(q => ({ question: q, answer: null, isVisible: true })),
                });
                for (const q of (view.repeater.questions || [])) {
                    if (q.questionTypeId !== 'info') newLocalAnswers[this.answerKey(q.id, newEntry.id)] = '';
                }
            }
            view.entries = newEntries;
            this.localAnswers = newLocalAnswers;
        },

        // Re-evalúa isVisible de todos los items de la sección y de secciones posteriores
        _reevaluateVisibility(tempSubmission, formState) {
            const fs  = this.formStructure;
            const ord = this.currentSection.order;
            const fst = formState !== undefined ? formState : this.formState;

            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question') {
                    item.isVisible = checkVisibility(fs, tempSubmission, null,
                        directQuestionItem(item.question, ord), fst).visible;
                } else if (item.type === 'repeater') {
                    item.isVisible = checkVisibility(fs, tempSubmission, null,
                        repeaterItem(item.repeater, ord), fst).visible;

                    // ── Re-sincronizar entries si el repeater está controlado por estado ──
                    if (item.repeater.stateItems === 'entidadesEnSeguimiento') {
                        const stateArray = getObjectProperty(fst || {}, item.repeater.stateItems);
                        this._syncEntidadCards(item, Array.isArray(stateArray) ? stateArray : []);
                    } else if (item.repeater.stateItems) {
                        const stateArray = getObjectProperty(fst || {}, item.repeater.stateItems);
                        const newCount     = Array.isArray(stateArray) ? stateArray.length : 0;
                        const currentCount = item.entries.length;

                        if (newCount !== currentCount) {
                            // Índice de entries actuales por iteración para preservar respuestas
                            const byIteration = {};
                            item.entries.forEach(ed => { byIteration[ed.entry.iteration] = ed; });

                            const newLocalAnswers = { ...this.localAnswers };

                            // Eliminar claves de entries que ya no existen
                            for (let i = newCount; i < currentCount; i++) {
                                const ed = byIteration[i + 1];
                                if (ed) {
                                    for (const qData of ed.questions) {
                                        delete newLocalAnswers[this.answerKey(qData.question.id, ed.entry.id)];
                                    }
                                }
                            }

                            // Construir nuevo array de entries
                            const newEntries = [];
                            for (let i = 0; i < newCount; i++) {
                                const iteration = i + 1;
                                const existing  = byIteration[iteration];
                                if (existing) {
                                    newEntries.push(existing);
                                } else {
                                    const newEntry = {
                                        id:              `temp-state-${item.repeater.id}-${iteration}`,
                                        repeaterGroupId: item.repeater.id,
                                        iteration,
                                        isTemp:          true,
                                        answers:         [],
                                    };
                                    const questions = (item.repeater.questions || []).map(q => ({
                                        question:  q,
                                        answer:    null,
                                        isVisible: true,
                                    }));
                                    const row = { entry: newEntry, questions };
                                    row.childRepeaters = this._childRepeatersFor(item.repeater.id, newEntry, iteration - 1);
                                    newEntries.push(row);
                                    for (const q of (item.repeater.questions || [])) {
                                        if (q.questionTypeId !== 'info') {
                                            newLocalAnswers[this.answerKey(q.id, newEntry.id)] = '';
                                        }
                                    }
                                }
                            }

                            item.entries       = newEntries;
                            this.localAnswers  = newLocalAnswers;
                        }
                    }

                    for (const entryData of item.entries) {
                        const entryAnswers = (tempSubmission.repeaterEntries.find(e => e.id === entryData.entry.id) || {}).answers || [];
                        const parentIndex = entryData.entry.iteration - 1;
                        for (const qData of entryData.questions) {
                            qData.isVisible = checkVisibility(fs, tempSubmission, entryAnswers,
                                repeaterQuestionItem(qData.question, ord, item.repeater.order, item.repeater.id, parentIndex), fst).visible;
                        }
                        for (const child of entryData.childRepeaters || []) {
                            child.isVisible = checkVisibility(fs, tempSubmission, entryAnswers,
                                repeaterItem(child.repeater, ord, parentIndex), fst).visible;
                            if (child.repeater.stateItems) {
                                const path = child.repeater.stateItems.replace('{_entryIndex}', String(parentIndex));
                                this._syncStateEntries(child, getObjectProperty(fst || {}, path), entryData.entry.id);
                            }
                            for (const childEntry of child.entries) {
                                const childAnswers = (tempSubmission.repeaterEntries.find(e => e.id === childEntry.entry.id) || {}).answers || [];
                                for (const qData of childEntry.questions) {
                                    qData.isVisible = checkVisibility(fs, tempSubmission, childAnswers,
                                        repeaterQuestionItem(qData.question, ord, child.repeater.order, child.repeater.id, parentIndex), fst).visible;
                                }
                            }
                        }
                    }
                }
            }

            for (const sec of fs.sections) {
                if (sec.order > ord) {
                    sec.isVisible = checkVisibility(fs, tempSubmission, null, sectionItem(sec), fst).visible;
                }
            }

        },

        // Limpia respuestas huérfanas de preguntas con stateOptionsPath.
        // Solo debe llamarse cuando cambia formState (E-16), nunca desde onAnswer.
        _clearStaleOptionAnswers(formState) {
            const fst        = formState !== undefined ? formState : this.formState;
            const newAnswers = { ...this.localAnswers };
            let anyStale     = false;
            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question') {
                    if (!item.question.stateOptionsPath) continue;
                    const key       = this.answerKey(item.question.id);
                    const sanitized = this._sanitizeOptionAnswer(item.question, newAnswers[key] || '', fst, undefined);
                    if (sanitized !== (newAnswers[key] || '')) { newAnswers[key] = sanitized; anyStale = true; }
                } else if (item.type === 'repeater') {
                    for (const entryData of item.entries) {
                        const scrub = (entryView) => {
                            const entryIndex = entryView.entry.iteration - 1;
                            for (const qData of entryView.questions) {
                                if (!qData.question.stateOptionsPath) continue;
                                const key = this.answerKey(qData.question.id, entryView.entry.id);
                                const sanitized = this._sanitizeOptionAnswer(qData.question, newAnswers[key] || '', fst, entryIndex);
                                if (sanitized !== (newAnswers[key] || '')) { newAnswers[key] = sanitized; anyStale = true; }
                            }
                        };
                        scrub(entryData);
                        for (const child of entryData.childRepeaters || []) {
                            for (const childEntry of child.entries) scrub(childEntry);
                        }
                    }
                }
            }
            if (anyStale) this.localAnswers = newAnswers;
        },

        // Vacía localAnswers de los items ocultos. Retorna true si limpió algo (para cascada).
        _clearHiddenAnswers() {
            let anyCleared = false;
            const newAnswers = { ...this.localAnswers };

            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question' && !item.isVisible) {
                    const k = this.answerKey(item.question.id);
                    if (newAnswers[k]) { newAnswers[k] = ''; anyCleared = true; }
                } else if (item.type === 'repeater') {
                    for (const entryData of item.entries) {
                        for (const qData of entryData.questions) {
                            if (!qData.isVisible) {
                                const k = this.answerKey(qData.question.id, entryData.entry.id);
                                if (newAnswers[k]) { newAnswers[k] = ''; anyCleared = true; }
                            }
                        }
                        for (const child of entryData.childRepeaters || []) {
                            for (const childEntry of child.entries) {
                                for (const qData of childEntry.questions) {
                                    if (!child.isVisible || !qData.isVisible) {
                                        const k = this.answerKey(qData.question.id, childEntry.entry.id);
                                        if (newAnswers[k]) { newAnswers[k] = ''; anyCleared = true; }
                                    }
                                }
                            }
                        }
                    }
                }
            }

            if (anyCleared) this.localAnswers = newAnswers;
            return anyCleared;
        },

        // Helper: encuentra la question en currentSectionRender por id (y entryId para repeaters)
        _findQuestionInRender(questionId, entryId = null) {
            if (!this.currentSectionRender) return null;
            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question' && item.question.id === questionId && !entryId) {
                    return item.question;
                }
                if (item.type === 'repeater') {
                    for (const entryData of item.entries) {
                        if (entryData.entry.id === entryId) {
                            const qData = entryData.questions.find(q => q.question.id === questionId);
                            if (qData) return qData.question;
                        }
                        for (const child of entryData.childRepeaters || []) {
                            for (const childEntry of child.entries) {
                                if (childEntry.entry.id !== entryId) continue;
                                const qData = childEntry.questions.find(q => q.question.id === questionId);
                                if (qData) return qData.question;
                            }
                        }
                    }
                }
            }
            return null;
        },

        /* ── Colectar respuestas de la sección actual ── */
        collectSectionAnswers() {
            const directAnswers   = [];
            const repeaterEntries = [];

            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question') {
                    // info banners no generan respuesta
                    if (item.question.questionTypeId === 'info') continue;
                    const value = this.getLocalAnswer(item.question.id);
                    if (value !== '') directAnswers.push({ questionId: item.question.id, value });

                } else if (item.type === 'repeater') {
                    const pushEntry = (view, entryData) => {
                        const answers = [];
                        for (const qData of entryData.questions) {
                            const value = this.getLocalAnswer(qData.question.id, entryData.entry.id);
                            if (value !== '') answers.push({ questionId: qData.question.id, value });
                        }
                        const row = {
                            id:              entryData.entry.id,
                            repeaterGroupId: view.repeater.id,
                            iteration:       entryData.entry.iteration,
                            isTemp:          entryData.entry.isTemp || false,
                            answers,
                        };
                        if (entryData.entry.parentEntryId) row.parentEntryId = entryData.entry.parentEntryId;
                        repeaterEntries.push(row);
                    };
                    for (const entryData of item.entries) {
                        pushEntry(item, entryData);
                        for (const child of entryData.childRepeaters || []) {
                            if (!child.isVisible) continue;
                            for (const childEntry of child.entries) pushEntry(child, childEntry);
                        }
                    }
                }
            }

            return { directAnswers, repeaterEntries };
        },

        /* ── Submission sin respuestas de la sección actual ── */
        submissionWithoutCurrentSection() {
            if (!this.formSubmission) return null;

            const questionIds     = new Set();
            const repeaterGroupIds = new Set();

            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question')  questionIds.add(item.question.id);
                if (item.type === 'repeater') {
                    repeaterGroupIds.add(item.repeater.id);
                    for (const entryData of item.entries) {
                        for (const child of entryData.childRepeaters || []) repeaterGroupIds.add(child.repeater.id);
                    }
                }
            }

            return {
                ...this.formSubmission,
                directAnswers:   (this.formSubmission.directAnswers   || []).filter(a => !questionIds.has(a.questionId)),
                repeaterEntries: (this.formSubmission.repeaterEntries || []).filter(e => !repeaterGroupIds.has(e.repeaterGroupId)),
            };
        },

        /* ── Repeater: agregar / eliminar entries ── */
        addRepeaterEntry(item, parentEntryId) {
            const tempId = 'temp-' + Date.now() + '-' + Math.random().toString(36).slice(2, 8);
            const iteration = parentEntryId ? this._nextChildIteration(item.repeater.id) : item.entries.length + 1;
            const newEntry  = {
                id:              tempId,
                repeaterGroupId: item.repeater.id,
                iteration,
                isTemp:          true,
            };
            if (parentEntryId) newEntry.parentEntryId = parentEntryId;

            const sectionOrder = this.currentSection.order;
            const entryIndex = parentEntryId ? null : iteration - 1;
            const questions = (item.repeater.questions || []).map(q => {
                const qVisItem = repeaterQuestionItem(q, sectionOrder, item.repeater.order, item.repeater.id, entryIndex);
                const qVis     = checkVisibility(this.formStructure, this.formSubmission, [], qVisItem, this.formState);
                return { question: q, answer: null, isVisible: qVis.visible };
            });

            const row = { entry: newEntry, questions };
            if (!parentEntryId) {
                row.childRepeaters = this._childRepeatersFor(item.repeater.id, newEntry, iteration - 1);
            }
            item.entries.push(row);

            const newAnswers = { ...this.localAnswers };
            for (const q of (item.repeater.questions || [])) {
                // info banners no tienen respuesta — no crear clave en localAnswers
                if (q.questionTypeId === 'info') continue;
                newAnswers[this.answerKey(q.id, tempId)] = '';
            }
            if (parentEntryId && window.SeguimientoV4 && typeof SeguimientoV4.prefillNuevaBarrera === 'function') {
                let parentIteration = 0;
                const items = (this.currentSectionRender && this.currentSectionRender.formItems) || [];
                for (const formItem of items) {
                    if (formItem.type !== 'repeater') continue;
                    const found = (formItem.entries || []).find(e => e.entry.id === parentEntryId);
                    if (found) { parentIteration = found.entry.iteration || 0; break; }
                }
                const filled = SeguimientoV4.prefillNuevaBarrera({
                    repeaterId: item.repeater.id,
                    parentIteration,
                    formState: this.formState,
                    readParent: (questionId) => newAnswers[this.answerKey(questionId, parentEntryId)] || '',
                }) || {};
                Object.keys(filled).forEach((questionId) => {
                    const key = this.answerKey(questionId, tempId);
                    if (newAnswers[key] === '' && filled[questionId]) newAnswers[key] = String(filled[questionId]);
                });
            }
            this.localAnswers = newAnswers;

            const min = item.repeater.minRepetitions || 0;
            if (min > 0 && item.entries.length >= min) {
                const { [item.repeater.id]: _, ...rest } = this.repeaterErrors;
                this.repeaterErrors = rest;
            }

            this._emitAnswersUpdated();
        },

        entryFlow(entryData) {
            const rows = [];
            const placed = new Set();
            for (const q of entryData.questions || []) {
                rows.push({ kind: 'question', key: 'q-' + q.question.id, q });
                for (const child of this._childrenAfterQuestion(entryData, q)) {
                    rows.push({ kind: 'child', key: 'c-' + child.repeater.id, child });
                    placed.add(child.repeater.id);
                }
            }
            for (const child of entryData.childRepeaters || []) {
                if (!placed.has(child.repeater.id)) {
                    rows.push({ kind: 'child', key: 'c-' + child.repeater.id, child });
                }
            }
            return rows;
        },
        // El repetidor hijo queda justo debajo de la pregunta que lo muestra.
        _childrenAfterQuestion(entryData, qData) {
            const qid = qData.question.id;
            return (entryData.childRepeaters || []).filter(child => {
                const triggers = (child.repeater.conditions || [])
                    .map(c => c.triggerQuestionId)
                    .filter(Boolean);
                if (!triggers.includes(qid)) return false;
                let lastId = null;
                let lastOrder = -1;
                for (const q of entryData.questions) {
                    if (triggers.includes(q.question.id) && q.question.order >= lastOrder) {
                        lastOrder = q.question.order;
                        lastId = q.question.id;
                    }
                }
                return lastId === qid;
            });
        },
        _childRepeatersFor(parentRepeaterId, parentEntry, parentIndex) {
            const section = (this.formStructure?.sections || []).find(s => s.order === this.currentSection.order);
            const children = (section?.repeaters || []).filter(r => r.parentRepeaterGroupId === parentRepeaterId);
            const byGroup = {};
            for (const e of (this.formSubmission?.repeaterEntries || [])) {
                if (!byGroup[e.repeaterGroupId]) byGroup[e.repeaterGroupId] = [];
                byGroup[e.repeaterGroupId].push(e);
            }
            return children.map(child => buildRepeaterView(
                child, this.currentSection.order, this.formStructure, this.formSubmission,
                this.formState, byGroup, parentEntry, parentIndex
            ));
        },

        _nextChildIteration(repeaterId) {
            let max = 0;
            const walk = (views) => {
                for (const view of views || []) {
                    if (view.repeater && view.repeater.id === repeaterId) {
                        for (const ed of view.entries || []) max = Math.max(max, ed.entry.iteration || 0);
                    }
                    for (const ed of view.entries || []) walk(ed.childRepeaters);
                }
            };
            walk(this.currentSectionRender?.formItems);
            return max + 1;
        },

        removeRepeaterEntry(item, entryData) {
            const idx = item.entries.indexOf(entryData);
            if (idx === -1) return;

            item.entries.splice(idx, 1);
            if (!entryData.entry.parentEntryId) {
                item.entries.forEach((e, i) => { e.entry.iteration = i + 1; });
            }

            const prefix  = entryData.entry.id + '__';
            const cleaned = {};
            for (const [k, v] of Object.entries(this.localAnswers)) {
                if (!k.startsWith(prefix)) cleaned[k] = v;
            }
            this.localAnswers = cleaned;

            const min = item.repeater.minRepetitions || 0;
            if (min > 0 && item.entries.length < min) {
                const itemName = item.repeater.itemName || item.repeater.name;
                this.repeaterErrors = {
                    ...this.repeaterErrors,
                    [item.repeater.id]: `Se deben agregar mínimo ${min} ${itemName}`,
                };
            }

            this._emitAnswersUpdated();
        },

        /* ── Validar sección completa antes de guardar ── */
        validateCurrentSection() {
            const errors         = {};
            const repeaterErrors = {};
            let valid = true;

            for (const item of this.currentSectionRender.formItems) {
                if (item.type === 'question' && item.isVisible && item.question.questionTypeId !== 'info') {
                    const value = this.getLocalAnswer(item.question.id);
                    const fecha = fechaBarreraError(item.question.id, value) || edadError(item.question, value);
                    if (item.question.required && value === '') {
                        errors[this.answerKey(item.question.id)] = 'Este campo es requerido';
                        valid = false;
                    } else if (fecha) {
                        errors[this.answerKey(item.question.id)] = fecha;
                        valid = false;
                    }
                }

                if (item.type === 'question' && item.isVisible && item.question.id === Q_EQUIPOS_SALVIA) {
                    const selected = this.getLocalAnswer(item.question.id).split(',').map(v => v.trim());
                    if (selected.includes(OPT_MEDIDAS_EMERGENCIA) && selected.includes(OPT_ATENCION_PSICO)) {
                        errors[this.answerKey(item.question.id)] = 'No se pueden seleccionar Medidas de Emergencia y Apoyo Psicosocial al mismo tiempo';
                        valid = false;
                    }
                }

                if (item.type === 'repeater' && item.isVisible) {
                    const min = item.repeater.minRepetitions || 0;
                    // Repeaters controlados por estado (stateItems, ej. "Seguimiento a
                    // Barreras"): el conteo de entries lo dicta el estado del caso (barreras
                    // activas), no el usuario — ni siquiera hay botón para agregar una
                    // (ver "+ Agregar", oculto para stateItems más abajo). Exigir un mínimo
                    // acá bloqueaba "Siguiente" sin ninguna acción posible para satisfacerlo
                    // cuando el caso simplemente no tiene barreras activas.
                    if (!item.repeater.stateItems && min > 0 && item.entries.length < min) {
                        const baseName = item.repeater.itemName || item.repeater.name;
                        const itemName = min > 1 ? baseName + 's' : baseName;
                        repeaterErrors[item.repeater.id] = `Se deben agregar mínimo ${min} ${itemName}`;
                        valid = false;
                    }
                    for (const entryData of item.entries) {
                        for (const qData of entryData.questions) {
                            if (qData.isVisible && qData.question.questionTypeId !== 'info') {
                                const value = this.getLocalAnswer(qData.question.id, entryData.entry.id);
                                const fecha = fechaBarreraError(qData.question.id, value) || edadError(qData.question, value);
                                if (qData.question.required && value === '') {
                                    errors[this.answerKey(qData.question.id, entryData.entry.id)] = 'Este campo es requerido';
                                    valid = false;
                                } else if (fecha) {
                                    errors[this.answerKey(qData.question.id, entryData.entry.id)] = fecha;
                                    valid = false;
                                }
                            }
                        }
                        for (const child of entryData.childRepeaters || []) {
                            if (!child.isVisible) continue;
                            const childMin = child.repeater.minRepetitions || 0;
                            if (!child.repeater.stateItems && childMin > 0 && child.entries.length < childMin) {
                                const baseName = child.repeater.itemName || child.repeater.name;
                                repeaterErrors[child.repeater.id] = `Se deben agregar mínimo ${childMin} ${baseName}`;
                                valid = false;
                            }
                            for (const childEntry of child.entries) {
                                for (const qData of childEntry.questions) {
                                    if (qData.isVisible && qData.question.questionTypeId !== 'info') {
                                        const value = this.getLocalAnswer(qData.question.id, childEntry.entry.id);
                                        const fecha = fechaBarreraError(qData.question.id, value) || edadError(qData.question, value);
                                        if (qData.question.required && value === '') {
                                            errors[this.answerKey(qData.question.id, childEntry.entry.id)] = 'Este campo es requerido';
                                            valid = false;
                                        } else if (fecha) {
                                            errors[this.answerKey(qData.question.id, childEntry.entry.id)] = fecha;
                                            valid = false;
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }

            this.questionErrors  = { ...this.questionErrors,  ...errors };
            this.repeaterErrors  = { ...this.repeaterErrors,  ...repeaterErrors };
            return valid;
        },

        /* ── Guardar sección y avanzar ── */
        async saveSection() {
            if (!this.validateCurrentSection()) {
                this.showValidationError = true;
                return;
            }

            this.saving = true;
            const fresh = this.collectSectionAnswers();
            const body  = {
                formId:           this.formId,
                formSectionId:    this.currentSection.id,
                formSubmissionId: this.formSubmission?.id ?? '',
                directAnswers:    fresh.directAnswers,
                repeaterEntries:  fresh.repeaterEntries,
                formState:        this.formState,
            };

            console.log('[saveSection] enviando sección:', this.currentSection.name);
            console.log('[saveSection] body:', body);

            try {
                const res = await fetch('/api/v1/forms/saveSection', {
                    method:  'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body:    JSON.stringify(body),
                });

                console.log('[saveSection] response status:', res.status);
                if (!res.ok) throw new Error('Hubo un error al guardar la información, por favor verifique su conexión a internet y vuelva a intentarlo');

                const data = await res.json();
                console.log('[saveSection] data recibida:', data);

                // Actualizar estado con la respuesta del servidor
                this.formStructure  = data.formStructure;
                this.formSubmission = data.formSubmission ?? null;
                console.log('[saveSection] formSubmission actualizado:', this.formSubmission?.id);
                this._emitAnswersUpdated();

                // Detectar formulario completado (todas las secciones visibles respondidas)
                const allAnswered = this.formStructure.sections
                    .filter(s => s.isVisible)
                    .every(s => s.isAnswered);
                if (allAnswered) {
                    console.log('[saveSection] formulario completado — emitiendo form-completed');
                    this.$emit('form-completed');
                    return;
                }

                // Navegación: primera opción → siguiente sección visible
                // Fallback → currentSection del servidor (si la siguiente no está enabled)
                const savedId     = this.currentSection.id;
                const newVisible  = this.formStructure.sections.filter(s => s.isVisible);
                const savedIdx    = newVisible.findIndex(s => s.id === savedId);
                const nextSection = savedIdx >= 0 && savedIdx < newVisible.length - 1
                    ? newVisible[savedIdx + 1]
                    : null;

                console.log('[saveSection] nextSection:', nextSection?.name ?? 'ninguna');
                console.log('[saveSection] firstUnanswered:', this.firstUnansweredSection?.name ?? 'ninguna');

                if (nextSection && (nextSection.isAnswered || this.firstUnansweredSection?.id === nextSection.id)) {
                    console.log('[saveSection] navegando a siguiente sección visible:', nextSection.name);
                    this._switchSection(nextSection);
                } else if (data.currentSection) {
                    console.log('[saveSection] fallback → currentSection del server:', data.currentSection.name);
                    this._switchSection(data.currentSection);
                }

            } catch (e) {
                console.error('[saveSection] error:', e);
                this.error = e.message;
            } finally {
                this.saving = false;
            }
        },

        /* ── Guardar borrador: omite validación, no navega, no dispara form-completed ── */
        async saveDraft() {
            this.saving = true;
            const fresh = this.collectSectionAnswers();
            const body  = {
                formId:           this.formId,
                formSectionId:    this.currentSection.id,
                formSubmissionId: this.formSubmission?.id ?? '',
                directAnswers:    fresh.directAnswers,
                repeaterEntries:  fresh.repeaterEntries,
                formState:        this.formState,
            };

            console.log('[saveDraft] enviando borrador:', this.currentSection.name);
            console.log('[saveDraft] body:', body);

            try {
                const res = await fetch('/api/v1/forms/saveSection', {
                    method:  'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body:    JSON.stringify(body),
                });

                console.log('[saveDraft] response status:', res.status);
                if (!res.ok) throw new Error('Hubo un error al guardar el borrador');

                const data = await res.json();
                console.log('[saveDraft] data recibida:', data);

                // Actualizar estado con la respuesta del servidor — sin navegar ni
                // evaluar form-completed: un borrador no significa que el usuario
                // haya terminado la sección.
                this.formStructure  = data.formStructure;
                this.formSubmission = data.formSubmission ?? null;
                this._emitAnswersUpdated();

                this.draftSaved = true;
                setTimeout(() => { this.draftSaved = false; }, 2000);
            } catch (e) {
                console.error('[saveDraft] error:', e);
                this.draftError = true;
                setTimeout(() => { this.draftError = false; }, 2000);
            } finally {
                this.saving = false;
            }
        },

        /* ── Navegación entre secciones ── */
        goNext() {
            const idx = this.visibleSections.findIndex(s => s.id === this.currentSection.id);
            if (idx < this.visibleSections.length - 1) this.goToSectionById(this.visibleSections[idx + 1]);
        },
        goPrev() {
            const idx = this.visibleSections.findIndex(s => s.id === this.currentSection.id);
            if (idx > 0) this.goToSectionById(this.visibleSections[idx - 1]);
        },
        goToSection(index) { if (index <= this.currentIndex) this.currentIndex = index; },
    },
    template: `
<div class="df-wrapper">

    <!-- Guardar borrador -->
    <button
        v-if="canEdit && hasDraftAnswers"
        type="button"
        class="df-draft-save-btn"
        :class="{ 'df-draft-saved': draftSaved, 'df-draft-error': draftError }"
        :disabled="saving"
        @click="saveDraft"
    >
        <span v-if="draftSaved">✓ Guardado</span>
        <span v-else-if="draftError">⚠ Error al guardar</span>
        <span v-else>💾 Guardar borrador</span>
    </button>

    <!-- Loader -->
    <div v-if="loading" style="display:flex;align-items:center;justify-content:center;width:100%;padding:48px 0;gap:12px;color:#6b7280;font-size:14px;">
        <svg style="width:20px;height:20px;animation:df-spin 0.8s linear infinite;flex-shrink:0" viewBox="0 0 24 24" fill="none">
            <circle cx="12" cy="12" r="10" stroke="#e5e7eb" stroke-width="3"/>
            <path d="M12 2a10 10 0 0 1 10 10" stroke="#7c3aed" stroke-width="3" stroke-linecap="round"/>
        </svg>
        Cargando formulario...
    </div>

    <!-- Error -->
    <div v-else-if="error" style="width:100%;padding:24px;background:#fef2f2;border:1px solid #fecaca;border-radius:8px;color:#b91c1c;font-size:14px;">
        \${ error }
    </div>

    <!-- Formulario -->
    <template v-else>

    <!-- Sidebar -->
    <aside class="df-sidebar">
        <div class="df-sidebar-header">
            <p class="df-sidebar-title">Secciones</p>
        </div>
        <div class="df-sidebar-nav">
            <button
                v-for="section in visibleSections"
                :key="section.id"
                type="button"
                class="df-section-item"
                :class="sidebarSectionClass(section)"
                :disabled="!isSectionEnabled(section)"
                @click="goToSectionById(section)"
            >
                <span class="df-badge" :class="sidebarBadgeClass(section)">
                    <span v-if="section.isAnswered">✓</span>
                    <span v-else>\${ section.order }</span>
                </span>
                <span>\${ applyRenderModifications(section.name, section.modifications, 'name', formState) }</span>
            </button>
        </div>
        <div class="df-progress-wrap">
            <div class="df-progress-label">
                <span>Progreso</span>
                <span>\${ answeredCount } / \${ visibleSections.length }</span>
            </div>
            <div class="df-progress-bar-bg">
                <div class="df-progress-bar-fill" :style="{ width: progressPercent + '%' }"></div>
            </div>
        </div>
    </aside>

    <!-- Main panel -->
    <div class="df-main">

        <!-- Saving overlay -->
        <div v-if="saving" class="df-saving-overlay">
            <svg style="width:18px;height:18px;animation:df-spin 0.8s linear infinite;flex-shrink:0" viewBox="0 0 24 24" fill="none">
                <circle cx="12" cy="12" r="10" stroke="#e5e7eb" stroke-width="3"/>
                <path d="M12 2a10 10 0 0 1 10 10" stroke="#7c3aed" stroke-width="3" stroke-linecap="round"/>
            </svg>
            Guardando...
        </div>

        <!-- Encabezado de sección -->
        <div class="df-section-header">
            <div class="df-section-header-row">
                <div class="df-section-number">\${ currentSection.order }</div>
                <h2 class="df-section-title">\${ applyRenderModifications(currentSection.name, currentSection.modifications, 'name', formState) }</h2>
                <span v-if="!canEdit" class="df-readonly-badge">🔒 Solo lectura</span>
            </div>
            <p v-if="currentSection.description" class="df-section-desc">\${ applyRenderModifications(currentSection.description, currentSection.modifications, 'description', formState) }</p>
        </div>

        <!-- Items de la sección -->
        <div class="df-questions" v-if="currentSectionRender">
            <template v-for="item in currentSectionRender.formItems" :key="item.type === 'question' ? item.question.id : item.repeater.id">

                <!-- ── Info banner ── -->
                <div v-if="item.type === 'question' && item.isVisible && item.question.questionTypeId === 'info'" class="df-info-banner" :class="amberBoxClass(item.question.id)">
                    <span class="df-info-banner-icon">ℹ️</span>
                    <span>\${ applyRenderModifications(item.question.description, item.question.modifications, 'description', formState) }</span>
                </div>

                <!-- ── Pregunta directa ── -->
                <div v-else-if="item.type === 'question' && item.isVisible" class="df-question" :class="amberBoxClass(item.question.id)">
                    <label>
                        \${ applyRenderModifications(item.question.description, item.question.modifications, 'description', formState) }
                        <span v-if="item.question.required" class="df-required">*</span>
                    </label>

                    <!-- solo lectura (opt-in por readonlyQuestionIds): dato visible, sin control -->
                    <div v-if="readonlyDisplay(item.question) !== null" class="df-readonly-value">\${ readonlyDisplay(item.question) }</div>

                    <!-- single -->
                    <div v-else-if="item.question.questionTypeId === 'single'" class="df-btn-group">
                        <button v-for="opt in resolveQuestionOptions(item.question, formState)" :key="opt.id"
                            type="button" class="df-opt-btn"
                            :class="{ 'df-selected': getLocalAnswer(item.question.id) === opt.value }"
                            :disabled="!canEdit"
                            @click="onAnswer(item.question.id, opt.value)"
                        >\${ opt.label }</button>
                    </div>

                    <!-- dropdown -->
                    <select v-else-if="item.question.questionTypeId === 'dropdown'"
                        class="df-select"
                        :disabled="!canEdit"
                        :value="getLocalAnswer(item.question.id)"
                        @change="onAnswer(item.question.id, $event.target.value)"
                        @blur="onBlur(item.question.id)"
                    >
                        <option value="">Selecciona una opción...</option>
                        <option v-for="opt in resolveQuestionOptions(item.question, formState)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                    </select>

                    <!-- boolean -->
                    <div v-else-if="item.question.questionTypeId === 'boolean'" class="df-bool-group">
                        <button type="button" class="df-bool-btn"
                            :class="{ 'df-selected': getLocalAnswer(item.question.id) === 'true' }"
                            :disabled="!canEdit"
                            @click="onAnswer(item.question.id, 'true')">Sí</button>
                        <button type="button" class="df-bool-btn"
                            :class="{ 'df-selected': getLocalAnswer(item.question.id) === 'false' }"
                            :disabled="!canEdit"
                            @click="onAnswer(item.question.id, 'false')">No</button>
                    </div>

                    <!-- multiple: selector + chips (seguimiento V.4) -->
                    <div v-else-if="item.question.questionTypeId === 'multiple' && usesMultiSelect()" class="df-multi-select">
                        <select
                            class="df-select"
                            :disabled="!canEdit"
                            value=""
                            @change="onAddMultipleOption(item.question.id, $event)"
                        >
                            <option value="">+ Agregar opción...</option>
                            <option v-for="opt in multipleUnselectedOptions(item.question, formState, undefined)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                        </select>
                        <div class="df-chip-list" v-if="multipleSelectedOptions(item.question, formState, undefined).length">
                            <button v-for="opt in multipleSelectedOptions(item.question, formState, undefined)" :key="opt.id"
                                type="button" class="df-chip"
                                :disabled="!canEdit"
                                @click="onToggleMultipleAnswer(item.question.id, opt.value)"
                            >\${ opt.label } <span class="df-chip-remove">✕</span></button>
                        </div>
                    </div>

                    <!-- multiple: grilla de botones (formulario vigente) -->
                    <div v-else-if="item.question.questionTypeId === 'multiple'" class="df-btn-group">
                        <button v-for="opt in resolveQuestionOptions(item.question, formState)" :key="opt.id"
                            type="button" class="df-opt-btn"
                            :class="{ 'df-selected': isMultipleSelected(item.question.id, opt.value) }"
                            :disabled="!canEdit"
                            @click="onToggleMultipleAnswer(item.question.id, opt.value)"
                        >
                            <span v-if="isMultipleSelected(item.question.id, opt.value)">✓ </span>\${ opt.label }
                        </button>
                    </div>

                    <!-- text -->
                    <textarea v-else-if="item.question.questionTypeId === 'text'"
                        class="df-textarea"
                        :disabled="!canEdit"
                        :value="getLocalAnswer(item.question.id)"
                        @input="onAnswer(item.question.id, $event.target.value)"
                        @blur="onBlur(item.question.id)"
                    ></textarea>

                    <!-- number -->
                    <input v-else-if="item.question.questionTypeId === 'number'"
                        class="df-input" type="number"
                        :disabled="!canEdit"
                        :value="getLocalAnswer(item.question.id)"
                        @input="onAnswer(item.question.id, $event.target.value)"
                    />

                    <!-- date -->
                    <input v-else-if="item.question.questionTypeId === 'date'"
                        class="df-input" type="date"
                        :disabled="!canEdit"
                        :max="dateInputMax(item.question)"
                        :value="getLocalAnswer(item.question.id)"
                        @input="onAnswer(item.question.id, $event.target.value)"
                        @blur="onBlur(item.question.id)"
                    />

                    <!-- time -->
                    <input v-else-if="item.question.questionTypeId === 'time'"
                        class="df-input" type="time"
                        :disabled="!canEdit"
                        :value="getLocalAnswer(item.question.id)"
                        @input="onAnswer(item.question.id, $event.target.value)"
                        @blur="onBlur(item.question.id)"
                    />

                    <!-- datetime -->
                    <input v-else-if="item.question.questionTypeId === 'datetime'"
                        class="df-input" type="datetime-local"
                        :disabled="!canEdit"
                        :value="getLocalAnswer(item.question.id)"
                        @input="onAnswer(item.question.id, $event.target.value)"
                        @blur="onBlur(item.question.id)"
                    />
                    <span v-if="questionErrors[item.question.id]" class="df-error">\${ questionErrors[item.question.id] }</span>
                </div>

                <!-- ── Repeater group ── -->
                <div v-else-if="item.type === 'repeater' && item.isVisible" class="df-question">
                    <label>
                        \${ applyRenderModifications(item.repeater.name, item.repeater.modifications, 'name', formState) }
                        <span v-if="item.repeater.minRepetitions > 0" class="df-required">*</span>
                    </label>
                    <div class="df-repeater">

                        <!-- entries -->
                        <div v-for="entryData in item.entries" :key="entryData.entry.id" class="df-repeater-item">
                            <div class="df-repeater-item-header">
                                <span class="df-repeater-item-title">\${ stateEntryTitle(item.repeater, entryData) }</span>
                                <button v-if="canEdit && !item.repeater.stateItems" type="button" class="df-repeater-delete" @click="removeRepeaterEntry(item, entryData)">✕ Eliminar</button>
                            </div>

                            <template v-for="row in entryFlow(entryData)" :key="row.key">
                            <template v-if="row.kind === 'question'">
                            <template v-for="qData in [row.q]" :key="qData.question.id">
                                <!-- info banner dentro de repeater -->
                                <div v-if="qData.isVisible && qData.question.questionTypeId === 'info'" class="df-info-banner">
                                    <span class="df-info-banner-icon">ℹ️</span>
                                    <span>\${ applyRenderModifications(qData.question.description, qData.question.modifications, 'description', formState, entryData.entry.iteration - 1) }</span>
                                </div>

                                <div v-else-if="qData.isVisible" class="df-question">
                                    <label>
                                        \${ applyRenderModifications(qData.question.description, qData.question.modifications, 'description', formState, entryData.entry.iteration - 1) }
                                        <span v-if="qData.question.required" class="df-required">*</span>
                                    </label>

                                    <!-- single -->
                                    <div v-if="qData.question.questionTypeId === 'single'" class="df-btn-group">
                                        <button v-for="opt in resolveQuestionOptions(qData.question, formState, entryData.entry.iteration - 1)" :key="opt.id"
                                            type="button" class="df-opt-btn"
                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, entryData.entry.id) === opt.value }"
                                            :disabled="!canEdit"
                                            @click="onAnswer(qData.question.id, opt.value, entryData.entry.id)"
                                        >\${ opt.label }</button>
                                    </div>

                                    <!-- dropdown -->
                                    <select v-else-if="qData.question.questionTypeId === 'dropdown'"
                                        class="df-select"
                                        :disabled="!canEdit"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @change="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                        @blur="onBlur(qData.question.id, entryData.entry.id)"
                                    >
                                        <option value="">Selecciona una opción...</option>
                                        <option v-for="opt in resolveQuestionOptions(qData.question, formState, entryData.entry.iteration - 1)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                                    </select>

                                    <!-- boolean -->
                                    <div v-else-if="qData.question.questionTypeId === 'boolean'" class="df-bool-group">
                                        <button type="button" class="df-bool-btn"
                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, entryData.entry.id) === 'true' }"
                                            :disabled="!canEdit"
                                            @click="onAnswer(qData.question.id, 'true', entryData.entry.id)">Sí</button>
                                        <button type="button" class="df-bool-btn"
                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, entryData.entry.id) === 'false' }"
                                            :disabled="!canEdit"
                                            @click="onAnswer(qData.question.id, 'false', entryData.entry.id)">No</button>
                                    </div>

                                    <!-- multiple -->
                                    <div v-else-if="qData.question.questionTypeId === 'multiple' && usesMultiSelect(item.repeater.id)" class="df-multi-select">
                                        <select
                                            class="df-select"
                                            :disabled="!canEdit"
                                            value=""
                                            @change="onAddMultipleOption(qData.question.id, $event, entryData.entry.id)"
                                        >
                                            <option value="">+ Agregar opción...</option>
                                            <option v-for="opt in multipleUnselectedOptions(qData.question, formState, entryData.entry.iteration - 1, entryData.entry.id)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                                        </select>
                                        <div class="df-chip-list" v-if="multipleSelectedOptions(qData.question, formState, entryData.entry.iteration - 1, entryData.entry.id).length">
                                            <button v-for="opt in multipleSelectedOptions(qData.question, formState, entryData.entry.iteration - 1, entryData.entry.id)" :key="opt.id"
                                                type="button" class="df-chip"
                                                :disabled="!canEdit"
                                                @click="onToggleMultipleAnswer(qData.question.id, opt.value, entryData.entry.id)"
                                            >\${ opt.label } <span class="df-chip-remove">✕</span></button>
                                        </div>
                                    </div>

                                    <!-- multiple: grilla de botones (resto de repeaters) -->
                                    <div v-else-if="qData.question.questionTypeId === 'multiple'" class="df-btn-group">
                                        <button v-for="opt in resolveQuestionOptions(qData.question, formState, entryData.entry.iteration - 1)" :key="opt.id"
                                            type="button" class="df-opt-btn"
                                            :class="{ 'df-selected': isMultipleSelected(qData.question.id, opt.value, entryData.entry.id) }"
                                            :disabled="!canEdit"
                                            @click="onToggleMultipleAnswer(qData.question.id, opt.value, entryData.entry.id)"
                                        >
                                            <span v-if="isMultipleSelected(qData.question.id, opt.value, entryData.entry.id)">✓ </span>\${ opt.label }
                                        </button>
                                    </div>

                                    <!-- text -->
                                    <textarea v-else-if="qData.question.questionTypeId === 'text'"
                                        class="df-textarea"
                                        :disabled="!canEdit"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @input="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                        @blur="onBlur(qData.question.id, entryData.entry.id)"
                                    ></textarea>

                                    <!-- number -->
                                    <input v-else-if="qData.question.questionTypeId === 'number'"
                                        class="df-input" type="number"
                                        :disabled="!canEdit"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @input="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                    />

                                    <!-- date -->
                                    <input v-else-if="qData.question.questionTypeId === 'date'"
                                        class="df-input" type="date"
                                        :disabled="!canEdit"
                                        :max="dateInputMax(qData.question)"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @input="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                        @blur="onBlur(qData.question.id, entryData.entry.id)"
                                    />

                                    <!-- time -->
                                    <input v-else-if="qData.question.questionTypeId === 'time'"
                                        class="df-input" type="time"
                                        :disabled="!canEdit"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @input="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                        @blur="onBlur(qData.question.id, entryData.entry.id)"
                                    />

                                    <!-- datetime -->
                                    <input v-else-if="qData.question.questionTypeId === 'datetime'"
                                        class="df-input" type="datetime-local"
                                        :disabled="!canEdit"
                                        :value="getLocalAnswer(qData.question.id, entryData.entry.id)"
                                        @input="onAnswer(qData.question.id, $event.target.value, entryData.entry.id)"
                                        @blur="onBlur(qData.question.id, entryData.entry.id)"
                                    />
                                    <span v-if="questionErrors[answerKey(qData.question.id, entryData.entry.id)]" class="df-error">\${ questionErrors[answerKey(qData.question.id, entryData.entry.id)] }</span>
                                </div>
                            </template>
                            </template>
                            <template v-else>
                            <template v-for="child in [row.child]" :key="child.repeater.id">
                                <div v-if="child.isVisible" class="df-nested-repeater">
                                    <label>
                                        \${ applyRenderModifications(child.repeater.name, child.repeater.modifications, 'name', formState) }
                                        <span v-if="child.repeater.minRepetitions > 0" class="df-required">*</span>
                                    </label>
                                    <div class="df-repeater">
                                        <div v-for="childEntry in child.entries" :key="childEntry.entry.id" class="df-repeater-item">
                                            <div class="df-repeater-item-header">
                                                <span class="df-repeater-item-title">\${ stateEntryTitle(child.repeater, childEntry, entryData.entry.iteration - 1) }</span>
                                                <button v-if="canEdit && !child.repeater.stateItems" type="button" class="df-repeater-delete" @click="removeRepeaterEntry(child, childEntry)">✕ Eliminar</button>
                                            </div>
                                            <template v-for="qData in childEntry.questions" :key="qData.question.id">
                                                <div v-if="qData.isVisible && qData.question.questionTypeId === 'info'" class="df-info-banner">
                                                    <span class="df-info-banner-icon">ℹ️</span>
                                                    <span>\${ applyRenderModifications(qData.question.description, qData.question.modifications, 'description', formState, childEntry.entry.iteration - 1) }</span>
                                                </div>
                                                <div v-else-if="qData.isVisible" class="df-question">
                                                    <label>
                                                        \${ applyRenderModifications(qData.question.description, qData.question.modifications, 'description', formState, childEntry.entry.iteration - 1) }
                                                        <span v-if="qData.question.required" class="df-required">*</span>
                                                    </label>
                                                    <div v-if="qData.question.questionTypeId === 'single'" class="df-btn-group">
                                                        <button v-for="opt in resolveQuestionOptions(qData.question, formState, childEntry.entry.iteration - 1)" :key="opt.id"
                                                            type="button" class="df-opt-btn"
                                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, childEntry.entry.id) === opt.value }"
                                                            :disabled="!canEdit"
                                                            @click="onAnswer(qData.question.id, opt.value, childEntry.entry.id)"
                                                        >\${ opt.label }</button>
                                                    </div>
                                                    <select v-else-if="qData.question.questionTypeId === 'dropdown'"
                                                        class="df-select" :disabled="!canEdit"
                                                        :value="getLocalAnswer(qData.question.id, childEntry.entry.id)"
                                                        @change="onAnswer(qData.question.id, $event.target.value, childEntry.entry.id)"
                                                    >
                                                        <option value="">Selecciona una opción...</option>
                                                        <option v-for="opt in resolveQuestionOptions(qData.question, formState, childEntry.entry.iteration - 1)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                                                    </select>
                                                    <div v-else-if="qData.question.questionTypeId === 'boolean'" class="df-bool-group">
                                                        <button type="button" class="df-bool-btn"
                                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, childEntry.entry.id) === 'true' }"
                                                            :disabled="!canEdit"
                                                            @click="onAnswer(qData.question.id, 'true', childEntry.entry.id)">Sí</button>
                                                        <button type="button" class="df-bool-btn"
                                                            :class="{ 'df-selected': getLocalAnswer(qData.question.id, childEntry.entry.id) === 'false' }"
                                                            :disabled="!canEdit"
                                                            @click="onAnswer(qData.question.id, 'false', childEntry.entry.id)">No</button>
                                                    </div>
                                                    <div v-else-if="qData.question.questionTypeId === 'multiple' && usesMultiSelect(child.repeater.id)" class="df-multi-select">
                                                        <select
                                                            class="df-select"
                                                            :disabled="!canEdit"
                                                            value=""
                                                            @change="onAddMultipleOption(qData.question.id, $event, childEntry.entry.id)"
                                                        >
                                                            <option value="">+ Agregar opción...</option>
                                                            <option v-for="opt in multipleUnselectedOptions(qData.question, formState, childEntry.entry.iteration - 1, childEntry.entry.id)" :key="opt.id" :value="opt.value">\${ opt.label }</option>
                                                        </select>
                                                        <div class="df-chip-list" v-if="multipleSelectedOptions(qData.question, formState, childEntry.entry.iteration - 1, childEntry.entry.id).length">
                                                            <button v-for="opt in multipleSelectedOptions(qData.question, formState, childEntry.entry.iteration - 1, childEntry.entry.id)" :key="opt.id"
                                                                type="button" class="df-chip"
                                                                :disabled="!canEdit"
                                                                @click="onToggleMultipleAnswer(qData.question.id, opt.value, childEntry.entry.id)"
                                                            >\${ opt.label } <span class="df-chip-remove">✕</span></button>
                                                        </div>
                                                    </div>
                                                    <div v-else-if="qData.question.questionTypeId === 'multiple'" class="df-btn-group">
                                                        <button v-for="opt in resolveQuestionOptions(qData.question, formState, childEntry.entry.iteration - 1)" :key="opt.id"
                                                            type="button" class="df-opt-btn"
                                                            :class="{ 'df-selected': isMultipleSelected(qData.question.id, opt.value, childEntry.entry.id) }"
                                                            :disabled="!canEdit"
                                                            @click="onToggleMultipleAnswer(qData.question.id, opt.value, childEntry.entry.id)"
                                                        >
                                                            <span v-if="isMultipleSelected(qData.question.id, opt.value, childEntry.entry.id)">✓ </span>\${ opt.label }
                                                        </button>
                                                    </div>
                                                    <textarea v-else-if="qData.question.questionTypeId === 'text'"
                                                        class="df-textarea" :disabled="!canEdit"
                                                        :value="getLocalAnswer(qData.question.id, childEntry.entry.id)"
                                                        @input="onAnswer(qData.question.id, $event.target.value, childEntry.entry.id)"
                                                    ></textarea>
                                                    <input v-else-if="qData.question.questionTypeId === 'date'"
                                                        class="df-input" type="date" :disabled="!canEdit"
                                                        :max="dateInputMax(qData.question)"
                                                        :value="getLocalAnswer(qData.question.id, childEntry.entry.id)"
                                                        @input="onAnswer(qData.question.id, $event.target.value, childEntry.entry.id)"
                                                        @blur="onBlur(qData.question.id, childEntry.entry.id)"
                                                    />
                                                    <input v-else-if="qData.question.questionTypeId === 'number'"
                                                        class="df-input" type="number" :disabled="!canEdit"
                                                        :value="getLocalAnswer(qData.question.id, childEntry.entry.id)"
                                                        @input="onAnswer(qData.question.id, $event.target.value, childEntry.entry.id)"
                                                    />
                                                    <span v-if="questionErrors[answerKey(qData.question.id, childEntry.entry.id)]" class="df-error">\${ questionErrors[answerKey(qData.question.id, childEntry.entry.id)] }</span>
                                                </div>
                                            </template>
                                        </div>
                                        <button v-if="canEdit && !child.repeater.stateItems" type="button" class="df-repeater-add" @click="addRepeaterEntry(child, entryData.entry.id)">+ Agregar \${ applyRenderModifications(child.repeater.itemName || child.repeater.name, child.repeater.modifications, 'item_name', formState) }</button>
                                    </div>
                                </div>
                            </template>
                            </template>
                            </template>
                        </div>

                        <button v-if="canEdit && !item.repeater.stateItems" type="button" class="df-repeater-add" @click="addRepeaterEntry(item)">+ Agregar \${ applyRenderModifications(item.repeater.itemName || item.repeater.name, item.repeater.modifications, 'item_name', formState) }</button>
                    </div>
                    <span v-if="repeaterErrors[item.repeater.id]" class="df-error">\${ repeaterErrors[item.repeater.id] }</span>
                </div>

            </template>
        </div>

        <!-- Navegación -->
        <div class="df-nav">
            <button type="button" class="df-btn-prev" :disabled="isFirstSection" @click="goPrev">← Anterior</button>
            <button v-if="!isLastSection || canEdit" type="button" class="df-btn-next" @click="canEdit ? saveSection() : goNext()">
                <span v-if="isLastSection && canEdit">\${ lastSectionLabel }</span>
                <span v-else>Siguiente →</span>
            </button>
        </div>

    </div>

    </template><!-- v-else -->

    <!-- Popup validación -->
    <div v-if="showValidationError" class="df-popup-backdrop" @click.self="showValidationError = false">
        <div class="df-popup">
            <div class="df-popup-icon">⚠️</div>
            <p class="df-popup-title">Algunas respuestas no son válidas, revisa el formulario</p>
            <button type="button" class="df-popup-btn" @click="showValidationError = false">Entendido</button>
        </div>
    </div>

</div>
    `,
});
