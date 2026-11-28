/**
 * remision-info-view
 * Vistas de SOLO LECTURA del detalle de una remisión de medida de emergencia,
 * reutilizables (extraídas de remision_medida_detalle.html, pestaña «Info Medida»):
 *
 *   <remision-info-view :remision="obj">      Datos de la remisión + Situación de la víctima
 *   <caracterizacion-view :remision="obj">    Entrevista de caracterización
 *   <remision-lectura-modal :referral-id modo @close>
 *       Overlay secundario (modo 'remision' | 'caracterizacion') que consulta
 *       GET /api/v1/emergency-measure-referrals/:id y muestra una de las dos vistas.
 *       Lo usa case-task-modal en la tarea revisar_trazabilidad.
 *
 * `remision` es el objeto que entrega GET /api/v1/emergency-measure-referrals/:id.
 * Los estilos son los de /static/css/remision-medida-detalle.css (prefijo rmd-):
 * si la página anfitriona no lo cargó, este archivo lo inyecta.
 * Requiere la app Vue global `app` (app.component), como el resto de componentes.
 */

(function ensureRemisionDetalleCss() {
    if (document.querySelector('link[href$="remision-medida-detalle.css"]')) return;
    const link = document.createElement('link');
    link.rel = 'stylesheet';
    link.href = '/static/css/remision-medida-detalle.css';
    document.head.appendChild(link);
})();

(function injectRemisionLecturaStyles() {
    if (document.getElementById('remision-lectura-styles')) return;
    const style = document.createElement('style');
    style.id = 'remision-lectura-styles';
    style.textContent = `
        .rlm-overlay { position: fixed; inset: 0; background: rgba(17,24,39,.55); display: flex; align-items: center; justify-content: center; z-index: 1100; padding: 16px; }
        .rlm-box { background: #f9fafb; border-radius: 16px; width: 100%; max-width: 900px; max-height: 90vh; display: flex; flex-direction: column; box-shadow: 0 20px 50px rgba(0,0,0,.3); font-family: 'Nunito Sans', sans-serif; color: #111827; }
        .rlm-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 16px 20px; border-bottom: 1px solid #e5e7eb; background: #fff; border-radius: 16px 16px 0 0; }
        .rlm-head h3 { margin: 0; font-size: 1.05rem; font-weight: 700; }
        .rlm-head small { display: block; color: #6b7280; font-size: .78rem; font-weight: 500; }
        .rlm-body { padding: 16px 20px; overflow-y: auto; display: flex; flex-direction: column; gap: 16px; }
        .rlm-foot { padding: 12px 20px; border-top: 1px solid #e5e7eb; background: #fff; border-radius: 0 0 16px 16px; display: flex; justify-content: flex-end; }
        .rlm-state { text-align: center; padding: 30px 10px; color: #6b7280; font-size: .9rem; }
        .rlm-state p { margin: 0 0 12px; }
    `;
    document.head.appendChild(style);
})();

/* ─── Datos de la remisión + Situación de la víctima ─────────────────────── */
app.component('remision-info-view', {
    delimiters: ['${', '}'],
    props: {
        remision: { type: Object, required: true },
    },
    computed: {
        agresorActivo: function() {
            return !!(this.remision && this.remision.urgency === 'riesgo_inminente');
        },
        textoHijos: function() {
            if (!this.remision || this.remision.childrenNumber === null || this.remision.childrenNumber === undefined) {
                return 'No';
            }
            var n = this.remision.childrenNumber;
            var etiqueta = n === 1 ? '1 hijo' : (n + ' hijos');
            var texto = 'Sí — ' + etiqueta;
            if (this.remision.childrenAges) texto += ' (' + this.remision.childrenAges + ')';
            return texto;
        },
    },
    methods: {
        inicial: function(nombre) {
            return nombre ? nombre.charAt(0).toUpperCase() : '?';
        },
        claseUrgencia: function(urgencia) {
            return urgencia === 'riesgo_inminente' ? 'rmd-badge--urgencia-inminente' : 'rmd-badge--urgencia-normal';
        },
    },
    template: `
<article class="rmd-panel">
    <h2>Datos de la remisión</h2>
    <div class="rmd-grid">
        <div class="rmd-field">
            <small>Medidas solicitadas</small>
            <div class="rmd-chips" style="margin:0;padding:0;border:0" v-if="remision.measures && remision.measures.length">
                <span v-for="medida in remision.measures" :key="'d'+medida" class="rmd-chip">\${ medida }</span>
            </div>
            <p v-else class="rmd-muted">—</p>
        </div>
        <div class="rmd-field">
            <small>Urgencia</small>
            <span class="rmd-badge" :class="claseUrgencia(remision.urgency)">\${ remision.urgencyLabel }</span>
        </div>
        <div class="rmd-field">
            <small>Remitido por</small>
            <p>\${ remision.submittedByName || '—' }</p>
            <span v-if="remision.submittedByTeam" class="rmd-sub">\${ remision.submittedByTeam }</span>
        </div>
        <div class="rmd-field">
            <small>Fecha de remisión</small>
            <p>\${ remision.referredAt || '—' }</p>
        </div>
        <div class="rmd-field rmd-span-2">
            <small>Motivo</small>
            <!-- La remisión no guarda un motivo propio: se muestra lo que ya existe,
                 indicando de dónde viene (concepto técnico y/o observación del seguimiento). -->
            <template v-if="remision.reason || (remision.technicalReview && remision.technicalReview.concept) || (remision.observacionSeguimiento && remision.observacionSeguimiento.texto)">
                <p v-if="remision.reason" class="rmd-motivo">\${ remision.reason }</p>
                <div v-if="remision.technicalReview && remision.technicalReview.concept" style="margin-top:4px">
                    <small style="display:block;color:#6b7280">Concepto técnico (Equipo Técnico<span v-if="remision.technicalReview.professionalName"> · \${ remision.technicalReview.professionalName }</span><span v-if="remision.technicalReview.date"> · \${ remision.technicalReview.date }</span>)</small>
                    <p class="rmd-motivo">\${ remision.technicalReview.concept }</p>
                </div>
                <div v-if="remision.observacionSeguimiento && remision.observacionSeguimiento.texto" style="margin-top:4px">
                    <small style="display:block;color:#6b7280">Observación del seguimiento<span v-if="remision.observacionSeguimiento.fecha"> · \${ remision.observacionSeguimiento.fecha }</span></small>
                    <p class="rmd-motivo">\${ remision.observacionSeguimiento.texto }</p>
                </div>
            </template>
            <p v-else class="rmd-motivo">—</p>
        </div>
        <div v-if="remision.assignmentComment" class="rmd-field rmd-span-2">
            <small>Recomendación del coordinador</small>
            <p class="rmd-motivo">\${ remision.assignmentComment }</p>
        </div>
        <div v-if="remision.rejectionReason" class="rmd-field rmd-span-2">
            <div class="rmd-devolucion">
                <small>Motivo de devolución</small>
                <p>\${ remision.rejectionReason }</p>
            </div>
        </div>
        <div class="rmd-field">
            <small>Agente asignado</small>
            <div v-if="remision.assignedAgent" class="rmd-inline">
                <div class="rmd-avatar rmd-avatar--sm">\${ inicial(remision.assignedAgent.nombre) }</div>
                <p>\${ remision.assignedAgent.nombre }</p>
            </div>
            <p v-else class="rmd-muted">Sin asignar</p>
        </div>
    </div>
</article>

<article class="rmd-panel">
    <h2>Situación de la víctima</h2>
    <div class="rmd-grid">
        <div class="rmd-field">
            <small>Agresor activo</small>
            <p :class="{ 'rmd-alerta': agresorActivo }">\${ agresorActivo ? '⚠ Sí — riesgo inminente' : 'No reportado' }</p>
        </div>
        <div class="rmd-field">
            <small>Hijos menores de edad</small>
            <p>\${ textoHijos }</p>
        </div>
        <div class="rmd-field">
            <small>Requiere intérprete</small>
            <p>\${ remision.requiresInterpreter ? 'Sí' : 'No' }</p>
        </div>
    </div>
</article>
    `,
});

/* ─── Entrevista de caracterización ──────────────────────────────────────── */
app.component('caracterizacion-view', {
    delimiters: ['${', '}'],
    props: {
        remision: { type: Object, required: true },
    },
    methods: {
        valorLargo: function(valor) {
            return !!valor && valor.length > 80;
        },
    },
    template: `
<article class="rmd-panel rmd-carac">
    <h2>Entrevista de caracterización</h2>
    <p v-if="remision.caracterizacionError" class="rmd-error-inline">\${ remision.caracterizacionError }</p>
    <p v-else-if="!remision.caracterizacion || !remision.caracterizacion.secciones || !remision.caracterizacion.secciones.length" class="rmd-muted">Sin caracterización registrada</p>
    <template v-else>
        <section v-for="(seccion, si) in remision.caracterizacion.secciones" :key="'cs' + si" class="rmd-carac-sec">
            <h3>\${ seccion.nombre }</h3>
            <div class="rmd-grid">
                <template v-for="(bloque, bi) in seccion.bloques" :key="'cb' + si + '-' + bi">
                    <div v-if="bloque.tipo === 'pregunta'" class="rmd-field" :class="{ 'rmd-span-2': valorLargo(bloque.valor) }">
                        <small>\${ bloque.etiqueta }</small>
                        <p class="rmd-carac-valor">\${ bloque.valor }</p>
                    </div>
                    <div v-else class="rmd-field rmd-span-2">
                        <small>\${ bloque.etiqueta } (\${ bloque.entradas.length })</small>
                        <ul class="rmd-carac-lista">
                            <li v-for="(entrada, ei) in bloque.entradas" :key="'ce' + si + '-' + bi + '-' + ei">
                                <strong>\${ entrada.titulo }</strong>
                                <dl class="rmd-carac-dl">
                                    <div v-for="(resp, ri) in entrada.respuestas" :key="'cr' + ri">
                                        <dt>\${ resp.etiqueta }</dt>
                                        <dd>\${ resp.valor }</dd>
                                    </div>
                                </dl>
                            </li>
                        </ul>
                    </div>
                </template>
            </div>
        </section>
    </template>
</article>
    `,
});

/* ─── Overlay secundario de solo lectura (carga por referralId) ──────────── */
app.component('remision-lectura-modal', {
    delimiters: ['${', '}'],
    props: {
        referralId: { type: String, default: '' },
        modo: { type: String, default: 'remision' }, // 'remision' | 'caracterizacion'
    },
    emits: ['close'],
    data: function() {
        return { cargando: false, error: '', remision: null };
    },
    computed: {
        titulo: function() {
            return this.modo === 'caracterizacion' ? 'Entrevista de caracterización' : 'Remisión';
        },
    },
    mounted: function() {
        this.cargar();
    },
    methods: {
        cargar: function() {
            var self = this;
            if (!this.referralId) {
                this.error = 'La tarea no tiene una remisión asociada.';
                return;
            }
            this.cargando = true;
            this.error = '';
            fetch('/api/v1/emergency-measure-referrals/' + encodeURIComponent(this.referralId), { credentials: 'same-origin' })
                .then(function(res) {
                    return res.json().catch(function() { return {}; }).then(function(body) {
                        if (!res.ok) throw new Error((body && body.error) ? body.error : 'No se pudo cargar la información.');
                        return body || {};
                    });
                })
                .then(function(data) { self.remision = data; })
                .catch(function(err) {
                    self.remision = null;
                    self.error = err.message || 'No se pudo cargar la información.';
                })
                .finally(function() { self.cargando = false; });
        },
    },
    template: `
<div class="rlm-overlay" @click.self="$emit('close')">
    <div class="rlm-box" role="dialog" aria-modal="true" :aria-label="titulo">
        <div class="rlm-head">
            <div>
                <h3>\${ titulo }</h3>
                <small v-if="remision">\${ remision.caseName }<span v-if="remision.docNumber"> · \${ remision.docNumber }</span> (solo lectura)</small>
                <small v-else>Solo lectura</small>
            </div>
            <button type="button" class="rmd-btn rmd-btn--ghost" @click="$emit('close')">Cerrar</button>
        </div>
        <div class="rlm-body">
            <div v-if="cargando" class="rlm-state"><i class="fa fa-spinner fa-spin"></i> Cargando…</div>
            <div v-else-if="error" class="rlm-state">
                <p class="rmd-error-inline">\${ error }</p>
                <button type="button" class="rmd-btn" @click="cargar">Reintentar</button>
            </div>
            <template v-else-if="remision">
                <remision-info-view v-if="modo === 'remision'" :remision="remision"></remision-info-view>
                <caracterizacion-view v-else :remision="remision"></caracterizacion-view>
            </template>
        </div>
        <div class="rlm-foot">
            <button type="button" class="rmd-btn rmd-btn--ghost" @click="$emit('close')">Cerrar</button>
        </div>
    </div>
</div>
    `,
});
