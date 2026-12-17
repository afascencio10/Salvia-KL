/**
 * case-task-history
 * Modal de solo lectura para ver el detalle de una CaseTask ya completada.
 * El padre lo abre vía: this.$refs.taskHistory.open(taskId)
 * No emite eventos ni recibe props — se controla exclusivamente con open(taskId).
 */

/* ─── Estilos ────────────────────────────────────────────────────────────── */
(function injectCaseTaskHistoryStyles() {
    if (document.getElementById('case-task-history-styles')) return;
    const style = document.createElement('style');
    style.id = 'case-task-history-styles';
    style.textContent = `
        .cth-overlay {
            position: fixed;
            inset: 0;
            background: rgba(0,0,0,.45);
            display: flex;
            align-items: center;
            justify-content: center;
            z-index: 1050;
            padding: 16px;
        }

        .cth-modal {
            position: relative;
            background: #fff;
            border-radius: 16px;
            width: 100%;
            max-width: 540px;
            max-height: 90vh;
            display: flex;
            flex-direction: column;
            box-shadow: 0 20px 40px rgba(0,0,0,.18);
            overflow: hidden;
        }

        .cth-header {
            display: flex;
            align-items: center;
            justify-content: space-between;
            padding: 20px 24px 16px;
            border-bottom: 1px solid #e5e7eb;
            flex-shrink: 0;
        }
        .cth-header-left {
            display: flex;
            align-items: center;
            gap: 12px;
        }
        .cth-header-icon {
            width: 40px;
            height: 40px;
            border-radius: 10px;
            background: #f0fdf4;
            color: #16a34a;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 18px;
            flex-shrink: 0;
        }
        .cth-header-title {
            font-size: 16px;
            font-weight: 700;
            color: #111827;
            margin: 0;
        }
        .cth-header-sub {
            font-size: 12px;
            color: #9ca3af;
            margin: 2px 0 0;
        }
        .cth-close-btn {
            background: none;
            border: none;
            font-size: 20px;
            color: #9ca3af;
            cursor: pointer;
            padding: 4px;
            line-height: 1;
            transition: color .15s;
        }
        .cth-close-btn:hover { color: #4b5563; }

        .cth-body {
            flex: 1;
            overflow-y: auto;
            padding: 20px 24px;
        }

        .cth-meta-row {
            display: flex;
            flex-direction: column;
            gap: 4px;
            margin-bottom: 16px;
            padding-bottom: 16px;
            border-bottom: 1px dashed #e5e7eb;
        }
        .cth-completado-por {
            font-size: 13px;
            font-weight: 600;
            color: #374151;
        }
        .cth-fecha {
            font-size: 12px;
            color: #9ca3af;
        }

        .cth-descripcion {
            font-size: 13px;
            color: #374151;
            background: #f9fafb;
            border-radius: 8px;
            padding: 10px 12px;
            margin-bottom: 16px;
            line-height: 1.5;
        }

        .cth-section-title {
            font-size: 11px;
            font-weight: 700;
            color: #9ca3af;
            text-transform: uppercase;
            letter-spacing: .05em;
            margin: 16px 0 10px;
        }
        .cth-section-title:first-child { margin-top: 0; }

        .cth-field {
            margin-bottom: 12px;
        }
        .cth-field-label {
            display: block;
            font-size: 11px;
            font-weight: 600;
            color: #9ca3af;
            text-transform: uppercase;
            letter-spacing: .03em;
            margin-bottom: 3px;
        }
        .cth-field-value {
            font-size: 13px;
            color: #111827;
            line-height: 1.4;
        }

        .cth-chips {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            margin-bottom: 14px;
        }
        .cth-chip {
            display: inline-block;
            padding: 5px 12px;
            border-radius: 999px;
            background: #eff6ff;
            color: #1d4ed8;
            font-size: 12px;
            font-weight: 600;
        }

        .cth-nota-corregido {
            font-size: 13px;
            color: #374151;
            background: #eff6ff;
            border: 1px solid #bfdbfe;
            border-radius: 8px;
            padding: 12px 14px;
            line-height: 1.5;
        }

        /* Error banner */
        .cth-error-banner {
            padding: 10px 14px;
            background: #fef2f2;
            border: 1px solid #fecaca;
            border-radius: 8px;
            color: #b91c1c;
            font-size: 13px;
        }

        /* Loading */
        .cth-loading {
            display: flex;
            flex-direction: column;
            align-items: center;
            padding: 40px 0;
            gap: 12px;
            color: #9ca3af;
            font-size: 13px;
        }
        @keyframes cth-spin { to { transform: rotate(360deg); } }
        .cth-spinner {
            width: 28px; height: 28px;
            animation: cth-spin .7s linear infinite;
        }

        /* Footer */
        .cth-footer {
            display: flex;
            padding: 16px 24px;
            border-top: 1px solid #e5e7eb;
            flex-shrink: 0;
        }
        .cth-btn-close {
            flex: 1;
            padding: 10px 16px;
            border-radius: 8px;
            font-size: 13px;
            font-weight: 600;
            cursor: pointer;
            transition: background .15s;
            border: 1px solid #e5e7eb;
            background: #fff;
            color: #374151;
            outline: none;
        }
        .cth-btn-close:hover { background: #f9fafb; }
    `;
    document.head.appendChild(style);
})();

/* ─── Componente Vue ──────────────────────────────────────────────────────── */
app.component('case-task-history', {
    delimiters: ['${', '}'],

    data() {
        return {
            visible:  false,
            tarea:    null,
            cargando: false,
            error:    null,
        };
    },

    computed: {
        titulo() {
            if (!this.tarea) return 'Detalle de tarea';
            return {
                gestion_llamada:  'Gestión de Llamada',
                proyectar_oficio: 'Proyectar Oficio',
                comite_caso:      'Decisiones del Comité',
                'Corregir oficio': 'Corregir Oficio',
                gestion_propia:   'Gestión Propia',
                solicitud_entidad: 'Solicitud a entidad',
                respuesta_entidad: 'Respuesta institucional',
                aprobar_solicitud_entidad: 'Aprobación de notificaciones',
                ajustar_solicitud_entidad: 'Ajuste de la solicitud',
                remitir_solicitud_entidad: 'Remisión a la entidad',
            }[this.tarea.type] || 'Detalle de tarea';
        },

        iconoTipo() {
            if (!this.tarea) return 'fa-tasks';
            return {
                gestion_llamada:  'fa-phone-alt',
                proyectar_oficio: 'fa-file-signature',
                comite_caso:      'fa-users',
                'Corregir oficio': 'fa-pencil-alt',
                gestion_propia:   'fa-link',
                solicitud_entidad: 'fa-folder',
                respuesta_entidad: 'fa-reply',
                aprobar_solicitud_entidad: 'fa-clipboard-check',
                ajustar_solicitud_entidad: 'fa-undo',
                remitir_solicitud_entidad: 'fa-paper-plane',
            }[this.tarea.type] || 'fa-tasks';
        },

        ubicacion() {
            const f = (this.tarea && this.tarea.formData) || {};
            return [f.departamentoNombre, f.ciudadNombre, f.municipioNombre]
                .filter(Boolean)
                .join(' / ');
        },
    },

    methods: {
        /* ── Public API ──────────────────────────────────────────────────── */

        async open(taskId) {
            this.visible  = true;
            this.tarea    = null;
            this.error    = null;
            this.cargando = true;

            try {
                const res = await fetch('/api/v1/case-tasks/' + taskId);
                if (res.status === 401) { window.location.href = '/static/landing.html'; return; }
                if (!res.ok) throw new Error('Error ' + res.status + ' al cargar la tarea.');
                this.tarea = await res.json();
            } catch (e) {
                this.error = 'No se pudo cargar la tarea. ' + e.message;
            } finally {
                this.cargando = false;
            }
        },

        cerrar() {
            this.visible  = false;
            this.tarea    = null;
            this.error    = null;
        },

        /* ── Cadena de medidas de emergencia ────────────────────────────── */

        // fd: form_data de la tarea como objeto (llega como objeto o como texto JSON).
        fd(tarea) {
            var f = tarea && tarea.formData;
            if (typeof f === 'string') {
                try { f = JSON.parse(f); } catch (e) { f = null; }
            }
            return (f && typeof f === 'object') ? f : {};
        },
        esDevuelto(f) {
            var r = String((f && f.resultado) || '').toLowerCase();
            return r === 'devuelto' || r === 'no_cumple' || r === 'recotizar';
        },
        textoResultadoRevision(tipo, f) {
            if (this.esDevuelto(f)) {
                return tipo === 'aprobar_cotizaciones' ? 'Algunas cotizaciones devueltas a Cruz Roja' : 'Devuelta';
            }
            if (tipo === 'aprobar_cotizaciones') return 'Todas las cotizaciones aprobadas';
            if (tipo === 'revisar_trazabilidad') return 'Preaprobada';
            return 'Aprobada';
        },
        textoResultadoEntrevista(f) {
            switch (f && f.resultado) {
                case 'concluido_sin_me': return 'Gestión concluida sin medidas de emergencia';
                case 'sin_consentimiento': return 'La víctima no otorgó el consentimiento informado';
                default: return 'Caracterizado (consentimiento informado otorgado)';
            }
        },
        textoMotivoConclusion(m) {
            if (m === 'desistimiento') return 'Desistimiento de la ciudadana';
            if (m === 'sin_riesgo') return 'No hay riesgo de feminicidio y tiene rutas de atención activas';
            return m || '—';
        },
        // filasCotizacion: una fila por medida con valor, comentario y link
        // (form_data.cotizacionesDetalle; si no existe, form_data.cotizaciones).
        filasCotizacion(f) {
            var detalle = (f && f.cotizacionesDetalle) || {};
            var valores = (f && f.cotizaciones) || {};
            var medidas = Object.keys(Object.keys(detalle).length ? detalle : valores);
            return medidas.map(function(medida) {
                var d = detalle[medida] || {};
                var valor = d.valor != null ? d.valor : valores[medida];
                return { medida: medida, valor: Number(valor) || 0, comentario: d.comentario || '', link: d.link || '' };
            });
        },
        totalCotizacion(f) {
            return this.filasCotizacion(f).reduce(function(s, x) { return s + (Number(x.valor) || 0); }, 0);
        },
        formatearDinero(v) {
            var n = Number(v) || 0;
            return '$' + n.toLocaleString('es-CO', { maximumFractionDigits: 2 });
        },

        /* ── Utilidades ──────────────────────────────────────────────────── */

        etiquetaRol(role) {
            const nombres = {
                sm: 'Supervisor de Medidas',
                sv: 'Supervisor',
                em: 'Equipo Técnico de Medidas',
                sc: 'Supervisión del Convenio',
                cr: 'Cruz Roja',
                am: 'Agente de Medidas',
                en: 'Enlace Territorial',
                an: 'Agente de notificaciones',
            };
            return nombres[role] || role || '';
        },

        textoCompletadaPor(tarea) {
            const nombre = tarea && String(tarea.assignedUserName || '').trim();
            // Sin assignedRole (tarea creada para una persona, p.ej. la entrevista del
            // agente de medidas) se usa el rol que la gestiona según su tipo.
            const porTipo = { entrevista_caracterizacion: 'am', intentar_contacto_3x3: 'am' };
            const codigoRol = tarea ? (tarea.assignedRole || porTipo[tarea.type] || '') : '';
            const rol = codigoRol ? this.etiquetaRol(codigoRol) : '';
            const quien = nombre || '—';
            if (rol) return 'Completada por: ' + quien + ' · ' + rol;
            return 'Completada por: ' + quien;
        },

        formatearFecha(fecha) {
            if (!fecha) return '';
            const d = new Date(fecha);
            if (isNaN(d.getTime())) return fecha;
            return d.toLocaleDateString('es-CO', { timeZone: 'America/Bogota', day: '2-digit', month: 'long', year: 'numeric' })
                + ' · ' + d.toLocaleTimeString('es-CO', { timeZone: 'America/Bogota', hour: '2-digit', minute: '2-digit' });
        },
    },

    template: `
<div>
<div v-if="visible" class="cth-overlay" @click.self="cerrar">
<div class="cth-modal">

    <!-- Header -->
    <div class="cth-header">
        <div class="cth-header-left">
            <div class="cth-header-icon">
                <i :class="'fas ' + iconoTipo"></i>
            </div>
            <div>
                <p class="cth-header-title">\${ titulo }</p>
                <p v-if="tarea" class="cth-header-sub">ID \${ tarea.id.substring(0,8) }…</p>
            </div>
        </div>
        <button class="cth-close-btn" @click="cerrar">✕</button>
    </div>

    <!-- Body -->
    <div class="cth-body">

        <!-- Cargando -->
        <div v-if="cargando" class="cth-loading">
            <svg class="cth-spinner" viewBox="0 0 24 24" fill="none">
                <circle cx="12" cy="12" r="10" stroke="#e5e7eb" stroke-width="3"/>
                <path d="M12 2a10 10 0 0 1 10 10" stroke="#16a34a" stroke-width="3" stroke-linecap="round"/>
            </svg>
            Cargando tarea...
        </div>

        <!-- Error -->
        <div v-else-if="error" class="cth-error-banner">
            <i class="fas fa-exclamation-circle"></i> \${ error }
        </div>

        <!-- Detalle -->
        <template v-else-if="tarea">

            <div class="cth-meta-row">
                <p class="cth-completado-por">\${ textoCompletadaPor(tarea) }</p>
                <p class="cth-fecha">Completado el \${ formatearFecha(tarea.completedAt) }</p>
            </div>

            <p v-if="tarea.description" class="cth-descripcion">\${ tarea.description }</p>

            <!-- Detalle formData: gestion_llamada -->
            <template v-if="tarea.type === 'gestion_llamada'">
                <p class="cth-section-title">Detalle de la gestión</p>
                <div class="cth-field">
                    <label class="cth-field-label">Ubicación</label>
                    <div class="cth-field-value">\${ ubicacion || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Entidad</label>
                    <div class="cth-field-value">\${ tarea.formData.entidadNombre || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Funcionario</label>
                    <div class="cth-field-value">\${ tarea.formData.funcionario || '—' }</div>
                </div>
                <div class="cth-field" v-if="tarea.formData.descripcion">
                    <label class="cth-field-label">Notas</label>
                    <div class="cth-field-value">\${ tarea.formData.descripcion }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">¿Generó oficio?</label>
                    <div class="cth-field-value">\${ tarea.formData.generaOficio ? 'Sí' : 'No' }</div>
                </div>
                <template v-if="tarea.formData.generaOficio">
                    <div class="cth-field">
                        <label class="cth-field-label">Asunto</label>
                        <div class="cth-field-value">\${ tarea.formData.asunto || '—' }</div>
                    </div>
                    <div class="cth-field">
                        <label class="cth-field-label">Ruta del documento</label>
                        <div class="cth-field-value">\${ tarea.formData.rutaKofax || '—' }</div>
                    </div>
                </template>
            </template>

            <!-- Detalle formData: proyectar_oficio -->
            <template v-else-if="tarea.type === 'proyectar_oficio'">
                <p class="cth-section-title">Detalle del oficio proyectado</p>
                <div class="cth-field">
                    <label class="cth-field-label">Ubicación</label>
                    <div class="cth-field-value">\${ ubicacion || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Entidad</label>
                    <div class="cth-field-value">\${ tarea.formData.entidadNombre || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Funcionario</label>
                    <div class="cth-field-value">\${ tarea.formData.funcionario || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Asunto</label>
                    <div class="cth-field-value">\${ tarea.formData.asunto || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Ruta del documento</label>
                    <div class="cth-field-value">\${ tarea.formData.rutaKofax || '—' }</div>
                </div>
            </template>

            <!-- Detalle formData: comite_caso -->
            <template v-else-if="tarea.type === 'comite_caso'">
                <div class="cth-field" v-if="tarea.formData && tarea.formData.perspectivaProfesional">
                    <label class="cth-field-label">Perspectiva profesional</label>
                    <div class="cth-field-value" style="white-space:pre-wrap">\${ tarea.formData.perspectivaProfesional }</div>
                </div>
                <div class="cth-field" v-if="tarea.formData.analisisMesaTecnica">
                    <label class="cth-field-label">Análisis de la mesa técnica</label>
                    <div class="cth-field-value">\${ tarea.formData.analisisMesaTecnica }</div>
                </div>
                <p class="cth-section-title">Decisiones tomadas</p>
                <div class="cth-chips">
                    <span class="cth-chip" v-for="d in (tarea.formData.decisionesTexto || [])" :key="d">\${ d }</span>
                </div>
                <template v-if="tarea.formData.nivelMecanismo">
                    <div class="cth-field">
                        <label class="cth-field-label">Nivel del mecanismo</label>
                        <div class="cth-field-value">\${ tarea.formData.nivelMecanismoTexto || tarea.formData.nivelMecanismo }</div>
                    </div>
                    <div class="cth-field" v-if="tarea.formData.assignedUserNombre">
                        <label class="cth-field-label">Mecanismo destino</label>
                        <div class="cth-field-value">\${ tarea.formData.assignedUserNombre }</div>
                    </div>
                    <div class="cth-field" v-if="tarea.formData.departmentNombre || tarea.formData.cityNombre || tarea.formData.townNombre">
                        <label class="cth-field-label">Ubicación del mecanismo</label>
                        <div class="cth-field-value">\${ [tarea.formData.townNombre, tarea.formData.cityNombre, tarea.formData.departmentNombre].filter(Boolean).join(', ') }</div>
                    </div>
                    <div class="cth-field" v-if="tarea.formData.salviaCommitment">
                        <label class="cth-field-label">Compromiso de Salvia</label>
                        <div class="cth-field-value">\${ tarea.formData.salviaCommitment }</div>
                    </div>
                </template>
                <template v-if="tarea.formData.gestionaOficioTexto">
                    <div class="cth-field">
                        <label class="cth-field-label">Gestión del oficio</label>
                        <div class="cth-field-value">\${ tarea.formData.gestionaOficioTexto }</div>
                    </div>
                </template>
                <template v-if="tarea.formData.recomendacionesAgente">
                    <div class="cth-field">
                        <label class="cth-field-label">Recomendaciones al agente</label>
                        <div class="cth-field-value">\${ tarea.formData.recomendacionesAgente }</div>
                    </div>
                </template>
            </template>

            <!-- Detalle: Corregir oficio -->
            <template v-else-if="tarea.type === 'Corregir oficio'">
                <p class="cth-nota-corregido">El oficio fue corregido por el agente que lo proyectó</p>
            </template>

            <!-- Detalle formData: gestion_propia -->
            <template v-else-if="tarea.type === 'gestion_propia'">
                <p class="cth-section-title">Detalle de la gestión</p>
                <div class="cth-field">
                    <label class="cth-field-label">Tipo de gestión</label>
                    <div class="cth-field-value">\${ (tarea.formData && tarea.formData.subtipo) || '—' }</div>
                </div>
            </template>

            <!-- Detalle formData: solicitud_entidad -->
            <template v-else-if="tarea.type === 'solicitud_entidad'">
                <p class="cth-section-title">\${ tarea.formData && tarea.formData.requiereAprobacionNotificaciones ? 'Solicitud enviada a aprobación' : 'Solicitudes enviadas' }</p>
                <div v-if="tarea.formData && tarea.formData.entityName" class="cth-field">
                    <label class="cth-field-label">Entidad</label>
                    <div class="cth-field-value">\${ tarea.formData.entityName }</div>
                </div>
                <div v-for="(s, idx) in ((tarea.formData && tarea.formData.solicitudes) || [])" :key="s.obligationId || idx" class="cth-field">
                    <label class="cth-field-label">\${ s.label || ('Ítem ' + (idx + 1)) }</label>
                    <div class="cth-field-value">\${ s.descripcion || '—' }</div>
                </div>
                <div v-if="tarea.formData && tarea.formData.comentario" class="cth-field">
                    <label class="cth-field-label">Comentario</label>
                    <div class="cth-field-value">\${ tarea.formData.comentario }</div>
                </div>
            </template>

            <template v-else-if="tarea.type === 'aprobar_solicitud_entidad' || tarea.type === 'ajustar_solicitud_entidad' || tarea.type === 'remitir_solicitud_entidad'">
                <p class="cth-section-title">\${ tarea.type === 'aprobar_solicitud_entidad' ? 'Revisión de notificaciones' : (tarea.type === 'ajustar_solicitud_entidad' ? 'Ajuste reenviado' : 'Solicitud remitida') }</p>
                <div v-if="tarea.formData && tarea.formData.resultado" class="cth-field">
                    <label class="cth-field-label">Resultado</label>
                    <div class="cth-field-value">\${ tarea.formData.resultado === 'devuelto' ? 'Devuelta para ajuste' : 'Aprobada' }</div>
                </div>
                <div v-if="tarea.formData && tarea.formData.comentario" class="cth-field">
                    <label class="cth-field-label">Comentario</label>
                    <div class="cth-field-value">\${ tarea.formData.comentario }</div>
                </div>
                <div v-for="(s, idx) in ((tarea.formData && tarea.formData.solicitudes) || [])" :key="s.obligationId || idx" class="cth-field">
                    <label class="cth-field-label">\${ s.label || ('Ítem ' + (idx + 1)) }</label>
                    <div class="cth-field-value">\${ s.descripcion || '—' }</div>
                </div>
            </template>

            <!-- Detalle formData: respuesta_entidad -->
            <template v-else-if="tarea.type === 'respuesta_entidad'">
                <p class="cth-section-title">Respuesta institucional</p>
                <div class="cth-field">
                    <label class="cth-field-label">Obligación</label>
                    <div class="cth-field-value">\${ (tarea.formData && tarea.formData.label) || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Solicitud</label>
                    <div class="cth-field-value">\${ (tarea.formData && tarea.formData.descripcionSolicitud) || '—' }</div>
                </div>
                <div class="cth-field" v-if="tarea.formData && tarea.formData.radicado">
                    <label class="cth-field-label">Nº de radicado / NUNC / MP</label>
                    <div class="cth-field-value">\${ tarea.formData.radicado }</div>
                </div>
                <div class="cth-field" v-if="tarea.formData && tarea.formData.ampliacion">
                    <label class="cth-field-label">Ampliación</label>
                    <div class="cth-field-value">\${ tarea.formData.ampliacion }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Estado institucional</label>
                    <div class="cth-field-value">\${ (tarea.formData && (tarea.formData.estadoInstitucionalTexto || tarea.formData.estadoInstitucional)) || '—' }</div>
                </div>
            </template>

            <!-- ── Cadena de medidas de emergencia: lo que se hizo al completar ── -->

            <!-- Entrevista de caracterización (agente de medidas) -->
            <template v-else-if="tarea.type === 'entrevista_caracterizacion'">
                <p class="cth-section-title">Resultado de la entrevista</p>
                <div class="cth-field">
                    <label class="cth-field-label">Resultado</label>
                    <div class="cth-field-value">\${ textoResultadoEntrevista(fd(tarea)) }</div>
                </div>
                <template v-if="fd(tarea).resultado === 'concluido_sin_me'">
                    <div class="cth-field">
                        <label class="cth-field-label">Motivo de conclusión</label>
                        <div class="cth-field-value">\${ textoMotivoConclusion(fd(tarea).motivo) }</div>
                    </div>
                </template>
                <div class="cth-field" v-if="fd(tarea).observacion">
                    <label class="cth-field-label">Observación</label>
                    <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).observacion }</div>
                </div>
                <template v-if="!fd(tarea).resultado || fd(tarea).resultado === 'caracterizado'">
                    <div class="cth-field" v-if="fd(tarea).hallazgos">
                        <label class="cth-field-label">Hallazgos de la entrevista</label>
                        <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).hallazgos }</div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).planAccion">
                        <label class="cth-field-label">Plan de acción</label>
                        <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).planAccion }</div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).enlaceCruzRoja">
                        <label class="cth-field-label">Enlace — remisión a Cruz Roja</label>
                        <div class="cth-field-value"><a :href="fd(tarea).enlaceCruzRoja" target="_blank" rel="noopener noreferrer" style="word-break:break-all">\${ fd(tarea).enlaceCruzRoja }</a></div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).enlaceDeclaracion">
                        <label class="cth-field-label">Enlace — declaración jurada</label>
                        <div class="cth-field-value"><a :href="fd(tarea).enlaceDeclaracion" target="_blank" rel="noopener noreferrer" style="word-break:break-all">\${ fd(tarea).enlaceDeclaracion }</a></div>
                    </div>
                    <div class="cth-field" v-if="(fd(tarea).medidasRequeridas || []).length">
                        <label class="cth-field-label">Medidas requeridas</label>
                        <div class="cth-chips" style="margin-bottom:0"><span class="cth-chip" v-for="m in fd(tarea).medidasRequeridas" :key="m">\${ m }</span></div>
                    </div>
                </template>
            </template>

            <!-- Revisar caracterización / Revisar trazabilidad / Aprobar cotizaciones -->
            <template v-else-if="tarea.type === 'revisar_caracterizacion' || tarea.type === 'revisar_trazabilidad' || tarea.type === 'aprobar_cotizaciones'">
                <p class="cth-section-title">\${ tarea.type === 'aprobar_cotizaciones' ? 'Revisión de cotizaciones' : 'Resultado de la revisión' }</p>
                <div class="cth-field">
                    <label class="cth-field-label">Resultado</label>
                    <div class="cth-field-value">
                        <span class="cth-chip" :style="esDevuelto(fd(tarea)) ? 'background:#fffbeb;color:#92400e' : 'background:#ecfdf5;color:#047857'">\${ textoResultadoRevision(tarea.type, fd(tarea)) }</span>
                    </div>
                </div>
                <!-- Aprobación por medida: tabla de decisiones (form_data.decisiones). -->
                <div v-if="tarea.type === 'aprobar_cotizaciones' && (fd(tarea).decisiones || []).length" style="overflow-x:auto;margin-bottom:12px">
                    <table style="width:100%;border-collapse:collapse;font-size:13px">
                        <thead>
                            <tr style="text-align:left;color:#6b7280;font-size:11px;text-transform:uppercase">
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Medida</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb;text-align:right">Valor</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Decisión</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Motivo</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="(d, i) in fd(tarea).decisiones" :key="d.measureId || i">
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6">\${ d.medida }</td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6;text-align:right;white-space:nowrap">\${ d.valor != null ? formatearDinero(d.valor) : '—' }</td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6;white-space:nowrap">
                                    <span class="cth-chip" :style="d.decision === 'devuelta' ? 'background:#fffbeb;color:#92400e' : 'background:#ecfdf5;color:#047857'">\${ d.decision === 'devuelta' ? '↩ Devuelta' : (d.previa ? '✓ Aprobada antes' : '✓ Aprobada') }</span>
                                </td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6;white-space:pre-wrap">\${ d.motivo || '—' }</td>
                            </tr>
                        </tbody>
                    </table>
                </div>
                <div class="cth-field" v-else-if="fd(tarea).observaciones">
                    <label class="cth-field-label">\${ esDevuelto(fd(tarea)) ? 'Motivo de la devolución' : 'Observaciones' }</label>
                    <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).observaciones }</div>
                </div>
                <!-- Lo que se tenía en pantalla al decidir (form_data.revisado). Solo
                     existe en las revisiones completadas después de este cambio. -->
                <template v-if="tarea.type !== 'aprobar_cotizaciones' && fd(tarea).revisado">
                    <p class="cth-section-title">Información revisada</p>
                    <div class="cth-field" v-if="(fd(tarea).revisado.medidas || []).length">
                        <label class="cth-field-label">Medidas requeridas</label>
                        <div class="cth-chips" style="margin-bottom:0"><span class="cth-chip" v-for="m in fd(tarea).revisado.medidas" :key="m">\${ m }</span></div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).revisado.hallazgos">
                        <label class="cth-field-label">Hallazgos de la entrevista</label>
                        <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).revisado.hallazgos }</div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).revisado.planAccion">
                        <label class="cth-field-label">Plan de acción</label>
                        <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).revisado.planAccion }</div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).revisado.enlaceCruzRoja">
                        <label class="cth-field-label">Enlace — remisión a Cruz Roja</label>
                        <div class="cth-field-value"><a :href="fd(tarea).revisado.enlaceCruzRoja" target="_blank" rel="noopener noreferrer" style="word-break:break-all">\${ fd(tarea).revisado.enlaceCruzRoja }</a></div>
                    </div>
                    <div class="cth-field" v-if="fd(tarea).revisado.enlaceDeclaracion">
                        <label class="cth-field-label">Enlace — declaración jurada</label>
                        <div class="cth-field-value"><a :href="fd(tarea).revisado.enlaceDeclaracion" target="_blank" rel="noopener noreferrer" style="word-break:break-all">\${ fd(tarea).revisado.enlaceDeclaracion }</a></div>
                    </div>
                </template>
            </template>

            <!-- Cargar cotizaciones (Cruz Roja): lo enviado desde la pestaña Medidas -->
            <template v-else-if="tarea.type === 'cargar_cotizaciones'">
                <p class="cth-section-title">Cotizaciones enviadas a aprobación</p>
                <div v-if="filasCotizacion(fd(tarea)).length" style="overflow-x:auto">
                    <table style="width:100%;border-collapse:collapse;font-size:13px">
                        <thead>
                            <tr style="text-align:left;color:#6b7280;font-size:11px;text-transform:uppercase">
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Medida</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb;text-align:right">Valor</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Comentario</th>
                                <th style="padding:6px 8px;border-bottom:1px solid #e5e7eb">Cotización</th>
                            </tr>
                        </thead>
                        <tbody>
                            <tr v-for="fila in filasCotizacion(fd(tarea))" :key="fila.medida">
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6">\${ fila.medida }</td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6;text-align:right;white-space:nowrap">\${ formatearDinero(fila.valor) }</td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6;white-space:pre-wrap">\${ fila.comentario || '—' }</td>
                                <td style="padding:6px 8px;border-bottom:1px solid #f3f4f6"><a v-if="fila.link" :href="fila.link" target="_blank" rel="noopener noreferrer">Ver enlace</a><span v-else>—</span></td>
                            </tr>
                            <tr style="font-weight:700">
                                <td style="padding:6px 8px">Total</td>
                                <td style="padding:6px 8px;text-align:right;white-space:nowrap">\${ formatearDinero(totalCotizacion(fd(tarea))) }</td>
                                <td></td><td></td>
                            </tr>
                        </tbody>
                    </table>
                </div>
                <p v-else class="cth-field-value">No se registraron cotizaciones en esta tarea.</p>
            </template>

            <!-- Gestionar territorio (enlace territorial) -->
            <template v-else-if="tarea.type === 'gestionar_territorio'">
                <p class="cth-section-title">Gestión en territorio</p>
                <div class="cth-field">
                    <label class="cth-field-label">Fecha de la gestión</label>
                    <div class="cth-field-value">\${ fd(tarea).fechaGestion || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Acciones realizadas</label>
                    <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).acciones || '—' }</div>
                </div>
            </template>

            <!-- Marcar otorgadas (Cruz Roja) -->
            <template v-else-if="tarea.type === 'marcar_otorgadas'">
                <p class="cth-section-title">Otorgamiento de las medidas</p>
                <div class="cth-field">
                    <label class="cth-field-label">Fecha de otorgamiento</label>
                    <div class="cth-field-value">\${ fd(tarea).fechaOtorgamiento || '—' }</div>
                </div>
                <div class="cth-field">
                    <label class="cth-field-label">Comentarios</label>
                    <div class="cth-field-value" style="white-space:pre-wrap">\${ fd(tarea).comentarios || '—' }</div>
                </div>
            </template>

        </template>

    </div>

    <!-- Footer -->
    <div class="cth-footer">
        <button class="cth-btn-close" @click="cerrar">Cerrar</button>
    </div>

</div>
</div>
</div>
    `,
});
