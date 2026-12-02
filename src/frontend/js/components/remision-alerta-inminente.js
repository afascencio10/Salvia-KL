/**
 * remision-alerta-inminente
 * Muestra, en el detalle de una remisión (Medidas de Emergencia o Psicosocial), lo que se reportó en
 * la Alerta Inminente que la originó. No pinta nada si la remisión no nació de una alerta.
 *   <remision-alerta-inminente :referral-id="id"></remision-alerta-inminente>
 * Consulta GET /api/v1/imminent-alerts/referral/:id. Requiere la app Vue global `app`.
 */
(function injectRemisionAlertaStyles() {
    if (document.getElementById('rai-styles')) return;
    var style = document.createElement('style');
    style.id = 'rai-styles';
    style.textContent = [
        '.rai-box{background:#fff;border:1px solid #e5e7eb;border-left:4px solid #dc2626;border-radius:12px;padding:24px 28px;display:flex;flex-direction:column;gap:22px;font-size:.9rem;color:#1f2937}',
        '.rai-head{display:flex;align-items:center;gap:12px}',
        '.rai-ic{flex:none;width:34px;height:34px;border-radius:9px;display:flex;align-items:center;justify-content:center;background:#fee2e2;color:#dc2626}',
        '.rai-head b{display:block;font-size:.95rem}.rai-head span{display:block;color:#6b7280;font-size:.82rem;margin-top:1px}',
        '.rai-fs{font-size:.82rem;font-weight:700;color:#1f2937;margin-bottom:8px}',
        '.rai-two{display:grid;grid-template-columns:1fr 1fr;gap:12px 16px}',
        '.rai-f label{display:block;font-size:.75rem;color:#4b5563;margin:0 0 4px}',
        '.rai-fv{min-height:40px;padding:9px 12px;background:#f9fafb;border:1px solid #e5e7eb;font-size:.88rem;line-height:1.4}',
        '.rai-lf{border:1px solid #e5e7eb;background:#fff}',
        '.rai-lr{padding:10px 14px;border-bottom:1px solid #e5e7eb}.rai-lr:last-child{border-bottom:0}',
        '.rai-lr .t{display:block;font-size:.88rem;color:#111827}.rai-lr .g{display:block;font-size:.72rem;color:#6b7280;margin-top:1px}',
        '@media(max-width:600px){.rai-box{padding:18px}.rai-two{grid-template-columns:1fr}}',
    ].join('');
    document.head.appendChild(style);
})();

app.component('remision-alerta-inminente', {
    delimiters: ['${', '}'],
    props: { referralId: { type: String, default: '' } },
    data: function () { return { alerta: null }; },
    template: `
    <section v-if="alerta" class="rai-box">
      <div class="rai-head">
        <span class="rai-ic"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3 2.5 20h19L12 3z"/><path d="M12 10v4.5M12 17.5v.01"/></svg></span>
        <div><b>Alerta inminente <span style="display:inline;font-family:ui-monospace,Consolas,monospace;color:#4b5563">\${ alerta.code }</span></b><span>Reportada el \${ fecha(alerta.createdAt) }</span></div>
      </div>
      <div>
        <div class="rai-fs">La activación procede ante la identificación de:</div>
        <div class="rai-fv">\${ alerta.scenario }</div>
      </div>
      <div>
        <div class="rai-fs">a. Actores involucrados en la alerta</div>
        <div class="rai-two">
          <div class="rai-f"><label>Equipo que atiende la alerta</label><div class="rai-fv">\${ alerta.destination === 'psicosocial' ? 'Psicosocial' : 'Medidas de Emergencia' }</div></div>
          <div class="rai-f"><label>Reportada por</label><div class="rai-fv">\${ alerta.createdByName }</div></div>
          <div class="rai-f"><label>Agente del caso</label><div class="rai-fv">\${ alerta.caseAgentName || 'Sin dato' }</div></div>
        </div>
      </div>
      <div v-if="grupos.length">
        <div class="rai-fs">Criterios de alerta inminente</div>
        <div class="rai-lf">
          <template v-for="g in grupos" :key="g[0]">
            <div v-for="c in g[1]" :key="g[0] + c" class="rai-lr"><span class="t">\${ c }</span><span class="g">\${ g[0] }</span></div>
          </template>
        </div>
      </div>
      <div v-if="alerta.observation">
        <div class="rai-fs">Observación breve</div>
        <div class="rai-fv">\${ alerta.observation }</div>
      </div>
    </section>`,
    computed: {
        grupos: function () {
            var c = (this.alerta && this.alerta.criteria) || {};
            return [['b. Criterios generales', c.generales || []], ['c. Criterios ante rutas de respuesta diferenciada', c.rutas || []], ['d. Criterios por grupo poblacional o sujeto de especial protección', c.poblacion || []]]
                .filter(function (g) { return g[1].length; });
        },
    },
    watch: { referralId: function () { this.cargar(); } },
    mounted: function () { this.cargar(); },
    methods: {
        cargar: function () {
            var self = this;
            if (!this.referralId) { this.alerta = null; return; }
            fetch('/api/v1/imminent-alerts/referral/' + encodeURIComponent(this.referralId), { credentials: 'same-origin' })
                .then(function (r) { return r.status === 200 ? r.json() : null; })
                .then(function (a) { self.alerta = a; })
                .catch(function () { self.alerta = null; });
        },
        fecha: function (v) { return v ? new Date(v).toLocaleString('es-CO', { day: '2-digit', month: '2-digit', year: 'numeric', hour: 'numeric', minute: '2-digit' }) : ''; },
    },
});
