/**
 * Prototipo: Alerta Inminente con botón flotante en todas las pantallas, bandeja
 * de alertas para Psicosocial y Medidas de Emergencia, y detalle completo de las
 * remisiones en «Atención SALVIA». Datos de ejemplo en memoria; no llama al servidor.
 * Criterios y escenarios tomados del mockup de Reporte y Registro.
 */
var AI_ESCENARIOS = ['Riesgo para la vida', 'Riesgo para la integridad personal (tiempo de respuesta hasta 36 horas)'];
var AI_GENERALES = [
    'Agresión en curso sin lograr contacto', 'El agresor toma el celular', 'Amenaza directa a la vida en tiempo real', 'Conducta suicida estructurada',
    'Presencia o uso reciente de armas', 'Privación de libertad o encierro', 'Escape y resguardo temporal de forma transitoria huyendo de su agresor',
    'Lesiones graves o sangrado activo', 'Tentativa reciente de feminicidio (24-48 h) o de homicidio motivado por prejuicio (24-48 h)',
    'Violencia sexual con amenaza de muerte', 'Agresor bajo efectos de sustancias con violencia activa', 'Víctima en la calle por VBG',
    'Expulsión inmediata por orientación sexual / identidad o expresión de género', 'Desalojo en horario nocturno', 'Ataque con agentes químicos',
    'Escape con rango de tiempo mínimo', 'Violencia sexual reciente',
];
var AI_RUTAS = [
    'Zona sin presencia de Policía Nacional', 'Amenazas colectivas o selectivas por motivo de prejuicio o control territorial', 'Agresor miembro de la Fuerza Pública',
    'En el marco del conflicto armado / grupos al margen de la ley', 'Desaparición de un niño, niña, adolescente, mujer / Alerta Rosa',
];
var AI_POBLACION = [
    'Personas con discapacidad', 'Personas migrantes', 'Personas defensoras y lideresas sociales, comunitarias de DDHH o ambientales',
    'Mujeres que ejercen actividades sexuales pagadas', 'Personas indígenas y afrodescendientes, raizales y palenqueras',
    'Presencia de niñas, niños y adolescentes (NNA)', 'Personas con orientaciones sexuales, identidades o expresiones de género no hegemónicas (OSIGNH)',
];
var AI_ROLES = ['Agente Integral', 'Psicosocial', 'Medidas de Emergencia', 'Equipo territorial'];
var AI_PERSONAS = { 'Agente Integral': 'Paola Méndez', 'Psicosocial': 'Camila Rey', 'Medidas de Emergencia': 'Luis Herrera', 'Equipo territorial': 'Andrea Gómez' };
var AI_DESTINOS = [['Psicosocial', 'Riesgo suicida (ideación, amenaza o intento)'], ['Medidas de Emergencia', 'Agresión inminente o riesgo de feminicidio: policía, transporte y alojamiento']];
var AI_CLASE_ESTADO = { 'Por tomar': 'pai-e-por', 'En atención': 'pai-e-act', 'Atendida': 'pai-e-ate' };
function aiPrefijo(d) { var p2 = function (n) { return ('0' + n).slice(-2); }; return 'AI-' + d.getFullYear() + p2(d.getMonth() + 1) + p2(d.getDate()) + '-'; }
var AI_GRUPOS = [['b. Criterios generales', 'generales', AI_GENERALES],
    ['c. Criterios ante rutas de respuesta diferenciada', 'rutas', AI_RUTAS],
    ['d. Criterios por grupo poblacional o sujeto de especial protección', 'poblacion', AI_POBLACION]];

(function inyectarEstilos() {
    var s = document.createElement('style');
    s.textContent = [
        '.pai-note{background:#f5f3ff;border:1px solid #c4b5fd;color:#5106A7;border-radius:10px;padding:8px 14px;font-size:.8rem;margin-bottom:14px}',
        '.pai-btn{background:#dc2626;color:#fff;border:none;border-radius:8px;padding:8px 16px;font-weight:700;font-size:.82rem;cursor:pointer;width:auto;min-height:unset;margin-top:0}',
        '.pai-fab{position:fixed;right:24px;bottom:24px;z-index:1100;border-radius:999px;padding:14px 22px;font-size:.92rem;box-shadow:0 6px 18px rgba(220,38,38,.45)}',
        '.pai-nav{display:flex;gap:8px;margin-bottom:14px;flex-wrap:wrap}.pai-nav button{width:auto;min-height:unset;margin:0;border:1px solid #d1d5db;background:#fff;border-radius:8px;padding:7px 14px;font-size:.82rem;cursor:pointer}.pai-nav button.on{background:#5106A7;border-color:#5106A7;color:#fff}',
        '.pai-btn:hover{background:#b91c1c}.pai-btn:disabled{opacity:.4;cursor:not-allowed}',
        '.pai-ghost{background:#fff;color:#374151;border:1px solid #d1d5db;border-radius:8px;padding:8px 16px;font-size:.82rem;cursor:pointer;width:auto;min-height:unset;margin-top:0}',
        '.pai-card{border:1px solid #e5e7eb;border-radius:12px;background:#fff;margin-bottom:14px;overflow:hidden}',
        '.pai-card-h{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:12px 16px;cursor:pointer}',
        '.pai-lbl{font-size:.68rem;font-weight:700;color:#9ca3af;text-transform:uppercase;letter-spacing:.05em;margin:12px 0 4px}',
        '.pai-chip{display:inline-block;padding:3px 10px;border-radius:16px;font-size:.74rem;border:1px solid #d1d5db;background:#fff;color:#374151;margin:0 6px 6px 0}',
        '.pai-chk{display:inline-block;padding:4px 10px;border-radius:16px;font-size:.76rem;border:1px solid #d1d5db;background:#fff;color:#374151;margin:0 6px 6px 0;cursor:pointer;user-select:none}',
        '.pai-chk.on{background:#fef2f2;border-color:#f87171;color:#7f1d1d;font-weight:600}',
        '.pai-est{display:inline-block;padding:2px 9px;border-radius:12px;font-size:.7rem;font-weight:700}',
        '.pai-e-por{background:#dc2626;color:#fff}.pai-e-asi{background:#ffedd5;color:#9a3412}.pai-e-act{background:#fef3c7;color:#92400e}.pai-e-ate{background:#d1fae5;color:#065f46}',
        '.pai-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:10px}',
        '.pai-ov{position:fixed;inset:0;background:rgba(0,0,0,.6);z-index:1200;overflow-y:auto;display:flex;justify-content:center;align-items:flex-start;padding:24px 12px}',
        '.pai-modal{background:#fff;border-radius:14px;max-width:880px;width:100%;overflow:hidden}',
        '.pai-in{width:100%;border:1px solid #d1d5db;border-radius:8px;padding:7px 10px;font-size:.82rem;min-height:unset;margin-top:0}',
        '.pai-t{width:100%;border-collapse:collapse;font-size:.78rem}.pai-t th{text-align:left;padding:6px 10px;background:#f8fafc;color:#334155;text-transform:uppercase;font-size:.68rem}.pai-t td{padding:6px 10px;border-top:1px solid #f1f5f9}',
    ].join('');
    document.head.appendChild(s);
})();

var PaiAlertaDetalle = {
    props: ['a'],
    template: `
<div style="padding:4px 16px 14px;font-size:.82rem">
  <div class="pai-grid">
    <div><p class="pai-lbl">Víctima</p>{{ a.victima.nombre }} · {{ a.victima.telefono }}<br>{{ a.victima.ubicacion }} {{ a.victima.direccion ? '· ' + a.victima.direccion : '' }}</div>
    <div><p class="pai-lbl">Caso</p>{{ a.casoId }}</div>
    <div><p class="pai-lbl">Dirigida a</p>{{ a.destino }}</div>
    <div><p class="pai-lbl">Agente que atiende el caso</p>{{ a.agenteCaso }}</div>
    <div><p class="pai-lbl">Tomada por</p>{{ a.tomadaPor || 'Nadie todavía' }}</div>
  </div>
  <p class="pai-lbl">Situación identificada</p>{{ a.escenario }}
  <template v-for="g in [['Criterios generales', a.generales], ['Rutas de respuesta diferenciada', a.rutas], ['Grupo poblacional', a.poblacion]]">
    <template v-if="g[1].length"><p class="pai-lbl">{{ g[0] }}</p><span v-for="c in g[1]" :key="c" class="pai-chip" style="background:#fef2f2;border-color:#fca5a5">{{ c }}</span></template>
  </template>
  <template v-if="a.observacion"><p class="pai-lbl">Observación</p>{{ a.observacion }}</template>
  <p class="pai-lbl">Historial</p>
  <p v-for="(h, i) in a.historial" :key="i" style="margin:0 0 2px"><span style="font-family:monospace;color:#9ca3af">{{ h.ts }}</span> · <b>{{ h.quien }}</b> · {{ h.accion }}</p>
</div>`,
};

function aiSemilla(n, casoId, nombre, destino, estado, tomadaPor, agente, esc, crit, obs, tel, ubi) {
    var d = new Date(Date.now() - 864e5), ts = d.toLocaleString('es-CO');
    var h = [{ ts: ts, quien: agente + ' (Agente Integral)', accion: 'Alerta levantada y enviada a la bandeja de ' + destino }];
    if (tomadaPor) h.push({ ts: ts, quien: tomadaPor, accion: 'Toma el caso' });
    return { id: aiPrefijo(d) + ('0' + n).slice(-2), ts: ts, casoId: casoId, escenario: esc, destino: destino, estado: estado, tomadaPor: tomadaPor, agenteCaso: agente,
        generales: crit, rutas: [], poblacion: [], observacion: obs, victima: { nombre: nombre, telefono: tel, ubicacion: ubi, direccion: '' }, historial: h };
}

var PrototipoAlertaApp = {
    components: { 'alerta-detalle': PaiAlertaDetalle },
    data: function () {
        return {
            AI_ESCENARIOS: AI_ESCENARIOS, AI_ROLES: AI_ROLES, AI_DESTINOS: AI_DESTINOS, AI_GRUPOS: AI_GRUPOS,
            rol: 'Agente Integral', vista: 'caso', filtro: 'mi',
            tab: 'remisiones',
            abiertas: {},
            aiUI: null,
            alertas: [
                aiSemilla(1, '2026.11.19.017', 'Lucía Pérez Gómez', 'Psicosocial', 'Por tomar', '', 'Jorge Villamil', AI_ESCENARIOS[0], ['Conducta suicida estructurada'], 'Dice que no aguanta más y tiene pastillas a la mano.', '300 555 0188', 'Bogotá'),
                aiSemilla(2, '2026.11.18.009', 'Rosa Elena Díaz', 'Medidas de Emergencia', 'En atención', 'Luis Herrera', 'Sandra Beltrán', AI_ESCENARIOS[0], ['Amenaza directa a la vida en tiempo real', 'Presencia o uso reciente de armas'], 'El agresor está afuera de la vivienda.', '311 555 0121', 'Soacha'),
            ],
            caso: {
                id: '2026.11.20.031', nombre: 'Marcela Torres Rojas', edad: 34, ubicacion: 'Soacha, Cundinamarca',
                documento: 'CC 52123456', telefono: '310 555 0142', direccion: 'Cra 7 # 12-30, Soacha', canal: 'Línea 155', creado: '20/11/2026',
                pendienteAlerta: false, agente: 'Paola Méndez',
            },
            remisiones: [
                { id: 'REM-ME-0042', proceso: 'Medidas de Emergencia', color: '#dc2626', fondo: '#fef2f2', estado: 'En proceso', creada: '20/11/2026 10:15',
                    remitente: 'Paola Méndez', equipo: 'Agentes Integrales', urgencia: 'Riesgo inminente', origen: 'Sugerida por el formulario de Registro',
                    asignado: 'Equipo de Medidas de Emergencia · Coordinación',
                    criterios: ['Riesgo inminente para la vida o la integridad', 'Sin red de apoyo en el municipio'],
                    evidencia: 'La víctima refiere amenazas del expareja con arma blanca y no tiene a dónde ir esta noche.',
                    medidas: ['Alojamiento', 'Transporte', 'Alimentación'], sesiones: [],
                    historial: [{ ts: '20/11/2026 10:15', quien: 'Paola Méndez', accion: 'Crea la remisión' }, { ts: '20/11/2026 10:40', quien: 'Coordinación ME', accion: 'Acepta y pasa a En proceso' }] },
                { id: 'REM-PS-0108', proceso: 'Atención Psicosocial', color: '#1d4ed8', fondo: '#eff6ff', estado: 'Asignada', creada: '20/11/2026 10:20',
                    remitente: 'Paola Méndez', equipo: 'Agentes Integrales', urgencia: 'Normal', origen: 'Manual',
                    asignado: 'Dupla Psicosocial 3 · Camila Rey (Psicóloga) y Julián Soto (Trabajo Social)',
                    criterios: ['Criterio obligatorio: mujer víctima de VBG con voluntariedad (obligatorio)', 'Conducta suicida derivada de VBG (3 puntos)', 'Sin acceso a la atención psicosocial (1 punto)'],
                    evidencia: 'Expresa ideas de muerte desde el último episodio de violencia; no ha tenido atención psicológica.',
                    medidas: [], sesiones: [{ fecha: '22/11/2026', hora: '09:00', profesional: 'Camila Rey', estado: 'Programada', resumen: '—' }],
                    historial: [{ ts: '20/11/2026 10:20', quien: 'Paola Méndez', accion: 'Crea la remisión (criterios válidos: 4 puntos)' }, { ts: '20/11/2026 11:05', quien: 'Coordinación Psicosocial', accion: 'Asigna a Dupla Psicosocial 3' }] },
                { id: 'REM-ES-0019', proceso: 'Estabilización', color: '#15803d', fondo: '#f0fdf4', estado: 'Por validar', creada: '20/11/2026 10:30',
                    remitente: 'Paola Méndez', equipo: 'Agentes Integrales', urgencia: 'Normal', origen: 'Manual', asignado: 'Sin asignar',
                    criterios: ['No tiene ninguna forma de ingresos o tiene ingresos inestables', 'Tiene personas a cargo que limitan su tiempo para trabajar/estudiar'],
                    evidencia: 'Madre cabeza de hogar con dos hijos menores; perdió su empleo al salir de la vivienda.',
                    medidas: [], sesiones: [], historial: [{ ts: '20/11/2026 10:30', quien: 'Paola Méndez', accion: 'Crea la remisión' }] },
            ],
        };
    },
    computed: {
        aiNumCriterios: function () {
            var f = this.aiUI && this.aiUI.form;
            return f ? f.generales.length + f.rutas.length + f.poblacion.length : 0;
        },
        aiValido: function () {
            var f = this.aiUI && this.aiUI.form;
            return !!(f && f.escenario && f.destino && this.aiNumCriterios >= 1 && f.victima.nombre && f.victima.telefono);
        },
        puedeBandeja: function () { return this.rol === 'Psicosocial' || this.rol === 'Medidas de Emergencia'; },
        alertasCaso: function () { var id = this.caso.id; return this.alertas.filter(function (a) { return a.casoId === id; }); },
        porTomar: function () { var r = this.rol; return this.alertas.filter(function (a) { return a.estado === 'Por tomar' && a.destino === r; }).length; },
        alertasBandeja: function () {
            var r = this.rol, f = this.filtro;
            var l = this.alertas.filter(function (a) { return f === 'todas' || a.destino === r; });
            return l.filter(function (a) { return a.estado === 'Por tomar'; }).concat(l.filter(function (a) { return a.estado !== 'Por tomar'; }));
        },
    },
    methods: {
        claseEstado: function (e) { return AI_CLASE_ESTADO[e] || ''; },
        nCriterios: function (a) { return a.generales.length + a.rutas.length + a.poblacion.length; },
        toggle: function (id) { this.abiertas[id] = !this.abiertas[id]; },
        persona: function () { return AI_PERSONAS[this.rol] + ' (' + this.rol + ')'; },
        ajustarVista: function () { if (!this.puedeBandeja) this.vista = 'caso'; },
        abrirAlerta: function () {
            var c = this.caso, enCaso = this.vista === 'caso';
            this.aiUI = {
                fase: 'form', inicio: new Date().toLocaleString('es-CO'),
                form: { escenario: '', destino: this.rol === 'Psicosocial' ? 'Medidas de Emergencia' : '', generales: [], rutas: [], poblacion: [], observacion: '',
                    victima: enCaso ? { nombre: c.nombre, telefono: c.telefono, ubicacion: c.ubicacion, direccion: c.direccion } : { nombre: '', telefono: '', ubicacion: '', direccion: '' } },
            };
        },
        cerrarAlertaUI: function () { this.aiUI = null; },
        enviarAlerta: function () {
            if (!this.aiValido) return;
            var f = this.aiUI.form, enCaso = this.vista === 'caso', pref = aiPrefijo(new Date());
            var al = {
                id: pref + ('0' + (this.alertas.filter(function (a) { return a.id.indexOf(pref) === 0; }).length + 1)).slice(-2),
                ts: this.aiUI.inicio, casoId: enCaso ? this.caso.id : 'Sin caso abierto', escenario: f.escenario, destino: f.destino, estado: 'Por tomar', tomadaPor: '',
                agenteCaso: enCaso ? this.caso.agente + ' (Agente Integral)' : 'Por identificar', generales: f.generales.slice(), rutas: f.rutas.slice(), poblacion: f.poblacion.slice(),
                observacion: f.observacion, victima: Object.assign({}, f.victima),
                historial: [{ ts: this.aiUI.inicio, quien: this.persona(), accion: 'Alerta levantada y enviada a la bandeja de ' + f.destino }],
            };
            this.alertas.unshift(al);
            if (enCaso) this.caso.pendienteAlerta = true;
            this.aiUI.fase = 'enviada';
            this.aiUI.alerta = al;
            this.abiertas[al.id] = true;
        },
        tomarAlerta: function (a) {
            if (a.estado !== 'Por tomar') return;
            a.estado = 'En atención'; a.tomadaPor = this.persona();
            a.historial.push({ ts: new Date().toLocaleString('es-CO'), quien: this.persona(), accion: 'Toma el caso y contacta al agente' });
        },
        atenderAlerta: function (a) {
            if (a.estado !== 'En atención') return;
            a.estado = 'Atendida';
            a.historial.push({ ts: new Date().toLocaleString('es-CO'), quien: this.persona(), accion: 'Marca la alerta como atendida' });
        },
        retomarRegistro: function () { this.caso.pendienteAlerta = false; },
    },
    template: `
<div style="background:#f3f4f6;padding:24px 16px;border-radius:12px">
  <div class="cd-breadcrumb"><a href="#" onclick="history.back();return false;">← Volver</a><span>/</span><span class="cd-current">Prototipo · Alerta Inminente</span></div>
  <div class="pai-note">Prototipo con datos de ejemplo: no guarda nada ni llama al servidor. Recargue para reiniciarlo.
    &nbsp;<b>Ver como:</b> <select v-model="rol" @change="ajustarVista" style="border:1px solid #c4b5fd;border-radius:6px;padding:2px 6px"><option v-for="r in AI_ROLES" :key="r" :value="r">{{ r }}</option></select>
    <span style="color:#6b7280">· el botón rojo flotante aparece en todas las pantallas; la bandeja solo la ven Psicosocial y Medidas de Emergencia.</span></div>

  <div class="pai-nav">
    <button :class="{on: vista === 'caso'}" @click="vista = 'caso'">Detalle del caso</button>
    <button v-if="puedeBandeja" :class="{on: vista === 'bandeja'}" @click="vista = 'bandeja'">⚠ Bandeja de alertas inminentes<span v-if="porTomar"> ({{ porTomar }} por tomar)</span></button>
  </div>

  <template v-if="vista === 'caso'">
  <div class="cd-header">
    <div class="cd-header-left">
      <div class="cd-avatar">{{ caso.nombre.charAt(0) }}</div>
      <div>
        <p class="cd-case-name">{{ caso.nombre }}</p>
        <p class="cd-case-sub">{{ caso.edad }} años · {{ caso.ubicacion }} · Caso {{ caso.id }}</p>
      </div>
      <div class="cd-badges">
        <span class="badge-riesgo badge-alto">Riesgo alto</span>
        <span class="badge-estado badge-seguimiento">En seguimiento</span>
        <span v-if="alertasCaso.length" class="badge-riesgo badge-critico">⚠ Alerta inminente</span>
      </div>
    </div>
  </div>

  <div v-if="caso.pendienteAlerta" style="background:#fffbeb;border:1px solid #fcd34d;border-radius:10px;padding:8px 16px;margin-bottom:8px;font-size:.82rem;display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap">
    <span><b>Registro en pausa por Alerta Inminente.</b> Lo diligenciado quedó guardado; se completa en un contacto posterior.</span>
    <button class="pai-ghost" @click="retomarRegistro">Retomar registro</button>
  </div>
  <div v-for="a in alertasCaso" :key="'b' + a.id" :style="{background: a.estado === 'Atendida' ? '#ecfdf5' : '#fef2f2', border: '1px solid ' + (a.estado === 'Atendida' ? '#a7f3d0' : '#fca5a5'), borderRadius: '10px', padding: '8px 16px', marginBottom: '8px', fontSize: '.82rem', display: 'flex', justifyContent: 'space-between', gap: '10px', flexWrap: 'wrap'}">
    <span><b>Alerta Inminente {{ a.id }}</b> · {{ a.ts }} · Dirigida a {{ a.destino }} · Atiende: <b>{{ a.tomadaPor || 'esperando que un profesional la tome' }}</b></span>
    <span class="pai-est" :class="claseEstado(a.estado)">{{ a.estado }}</span>
  </div>

  <div class="cd-panel">
    <div class="cd-tabs">
      <button v-for="t in [['info','👤 Info General'],['remisiones','↗️ Atención SALVIA']]" :key="t[0]" :class="['cd-tab-btn', tab === t[0] ? 'active' : '']" @click="tab = t[0]">{{ t[1] }}</button>
    </div>
    <div class="cd-tab-content">

      <template v-if="tab === 'info'">
        <div class="cd-info-summary">
          <div class="cd-info-field"><p class="cd-lbl">Documento</p><p class="cd-val">{{ caso.documento }}</p></div>
          <div class="cd-info-field"><p class="cd-lbl">Teléfono</p><p class="cd-val">{{ caso.telefono }}</p></div>
          <div class="cd-info-field"><p class="cd-lbl">Canal</p><p class="cd-val">{{ caso.canal }}</p></div>
          <div class="cd-info-field"><p class="cd-lbl">Agente del caso</p><p class="cd-val">{{ caso.agente }}</p></div>
          <div class="cd-info-field"><p class="cd-lbl">Registro</p><p class="cd-val">{{ caso.pendienteAlerta ? 'En pausa por alerta' : 'En diligenciamiento' }}</p></div>
        </div>
        <p class="cd-section-title">Alertas inminentes ({{ alertasCaso.length }})</p>
        <p v-if="!alertasCaso.length" style="font-size:.82rem;color:#9ca3af">En este caso no se ha activado ninguna alerta. Use el botón rojo flotante.</p>
        <div v-for="a in alertasCaso" :key="a.id" class="pai-card" style="border-color:#fca5a5">
          <div class="pai-card-h" style="background:#fef2f2" @click="toggle(a.id)">
            <span><b style="font-family:monospace">{{ a.id }}</b> · {{ a.ts }} · {{ a.destino }} · {{ nCriterios(a) }} criterio(s)</span>
            <span><span class="pai-est" :class="claseEstado(a.estado)">{{ a.estado }}</span> {{ abiertas[a.id] ? '▲' : '▼' }}</span>
          </div>
          <alerta-detalle v-if="abiertas[a.id]" :a="a"></alerta-detalle>
        </div>
      </template>

      <template v-else>
        <p style="font-size:.8rem;color:#6b7280;margin:0 0 14px">Todas las remisiones del caso con su detalle completo: criterios, evidencia, medidas, asignación, sesiones e historial.</p>
        <div v-for="r in remisiones" :key="r.id" class="pai-card" :style="{borderColor: r.color}">
          <div class="pai-card-h" :style="{background: r.fondo}" @click="toggle(r.id)">
            <span><b :style="{color: r.color}">{{ r.proceso }}</b> <span style="font-family:monospace;font-size:.74rem;color:#6b7280">{{ r.id }}</span>
              <span v-if="r.urgencia === 'Riesgo inminente'" class="pai-est pai-e-por" style="margin-left:6px">Riesgo inminente</span><br>
              <span style="font-size:.76rem;color:#6b7280">{{ r.creada }} · Remitido por {{ r.remitente }}</span></span>
            <span><span class="pai-est" style="background:#fff;border:1px solid #d1d5db">{{ r.estado }}</span> {{ abiertas[r.id] ? '▲' : '▼' }}</span>
          </div>
          <div v-if="abiertas[r.id]" style="padding:4px 16px 14px;font-size:.82rem">
            <div class="pai-grid">
              <div><p class="pai-lbl">Estado</p>{{ r.estado }}</div>
              <div><p class="pai-lbl">Urgencia</p>{{ r.urgencia }}</div>
              <div><p class="pai-lbl">Remitido por</p>{{ r.remitente }} · {{ r.equipo }}</div>
              <div><p class="pai-lbl">Origen</p>{{ r.origen }}</div>
              <div><p class="pai-lbl">Asignado a</p>{{ r.asignado }}</div>
            </div>
            <p class="pai-lbl">Criterios de remisión</p>
            <span v-for="c in r.criterios" :key="c" class="pai-chip">{{ c }}</span>
            <p class="pai-lbl">Elementos que evidencian la remisión</p>
            <p style="margin:0">{{ r.evidencia }}</p>
            <template v-if="r.medidas.length"><p class="pai-lbl">Medidas solicitadas</p><span v-for="m in r.medidas" :key="m" class="pai-chip">{{ m }}</span></template>
            <template v-if="r.sesiones.length">
              <p class="pai-lbl">Sesiones ({{ r.sesiones.length }})</p>
              <table class="pai-t"><thead><tr><th>Fecha</th><th>Hora</th><th>Profesional</th><th>Estado</th><th>Resumen</th></tr></thead>
                <tbody><tr v-for="(s, i) in r.sesiones" :key="i"><td>{{ s.fecha }}</td><td>{{ s.hora }}</td><td>{{ s.profesional }}</td><td>{{ s.estado }}</td><td>{{ s.resumen }}</td></tr></tbody></table>
            </template>
            <p class="pai-lbl">Historial</p>
            <p v-for="(h, i) in r.historial" :key="i" style="margin:0 0 2px"><span style="font-family:monospace;color:#9ca3af">{{ h.ts }}</span> · <b>{{ h.quien }}</b> · {{ h.accion }}</p>
          </div>
        </div>
      </template>
    </div>
  </div>
  </template>

  <template v-else>
    <div class="cd-panel"><div class="cd-tab-content">
      <div style="display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap;margin-bottom:12px">
        <div><p class="cd-section-title" style="margin:0">Bandeja de alertas inminentes</p>
          <p style="font-size:.78rem;color:#6b7280;margin:2px 0 0">Las alertas llegan directo aquí, sin asignación previa. Cualquier profesional del equipo escoge una, la toma y contacta al agente que está con la víctima.</p></div>
        <select v-model="filtro" class="pai-in" style="width:auto"><option value="mi">Dirigidas a {{ rol }}</option><option value="todas">Todas las alertas</option></select>
      </div>
      <p v-if="!alertasBandeja.length" style="font-size:.82rem;color:#9ca3af">No hay alertas en la bandeja.</p>
      <div v-for="a in alertasBandeja" :key="a.id" class="pai-card" :style="{borderColor: a.estado === 'Por tomar' ? '#dc2626' : '#e5e7eb'}">
        <div class="pai-card-h" :style="{background: a.estado === 'Por tomar' ? '#fef2f2' : '#fff'}" @click="toggle(a.id)">
          <span><b style="font-family:monospace">{{ a.id }}</b> · {{ a.victima.nombre }} · Caso {{ a.casoId }}<br>
            <span style="font-size:.76rem;color:#6b7280">{{ a.ts }} · Dirigida a {{ a.destino }} · Agente: {{ a.agenteCaso }} · {{ nCriterios(a) }} criterio(s)</span></span>
          <span style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;justify-content:flex-end">
            <span class="pai-est" :class="claseEstado(a.estado)">{{ a.estado }}</span>
            <button v-if="a.estado === 'Por tomar'" class="pai-btn" @click.stop="tomarAlerta(a)">Tomar caso</button>
            <button v-if="a.estado === 'En atención'" class="pai-ghost" @click.stop="atenderAlerta(a)">Marcar atendida</button>
            {{ abiertas[a.id] ? '▲' : '▼' }}</span>
        </div>
        <alerta-detalle v-if="abiertas[a.id]" :a="a"></alerta-detalle>
      </div>
    </div></div>
  </template>

  <button v-if="!aiUI" class="pai-btn pai-fab" @click="abrirAlerta" title="Levanta una alerta de riesgo a la vida o a la integridad">⚠ Alerta Inminente</button>

  <div v-if="aiUI" class="pai-ov">
    <div class="pai-modal">
      <div style="background:#dc2626;color:#fff;padding:14px 22px;display:flex;justify-content:space-between;align-items:center">
        <div><p style="margin:0;font-weight:900;font-size:1.05rem;letter-spacing:.05em">⚠ ALERTA INMINENTE</p><p style="margin:0;font-size:.74rem;color:#fecaca">Riesgo a la vida o a la integridad identificado durante la atención</p></div>
        <button v-if="aiUI.fase === 'form'" @click="cerrarAlertaUI" style="background:none;border:none;color:#fecaca;text-decoration:underline;cursor:pointer;width:auto;min-height:unset;margin:0">Cancelar</button>
      </div>

      <template v-if="aiUI.fase === 'form'">
        <div style="padding:16px 22px 0">
          <div style="background:#fffbeb;border:1px solid #fcd34d;border-radius:10px;padding:10px 14px;font-size:.82rem;color:#78350f">
            <b>1. El registro en curso queda en pausa.</b> Lo diligenciado hasta ahora queda guardado y se retoma después.<br>
            <b>Mantenga la conversación con la víctima.</b> <i>«Vamos a darle atención prioritaria. Por favor no cuelgue, seguimos en contacto mientras activamos la ayuda.»</i>
          </div>
        </div>
        <div style="padding:14px 22px" class="pai-grid">
          <div class="pai-card" style="padding:10px 14px;margin:0"><p class="pai-lbl" style="margin-top:0;color:#dc2626">Quién activa la alerta</p><b>{{ persona() }}</b><br><span style="font-size:.76rem;color:#6b7280">Activación: {{ aiUI.inicio }}</span></div>
          <div class="pai-card" style="padding:10px 14px;margin:0"><p class="pai-lbl" style="margin-top:0;color:#dc2626">Información básica de la víctima</p>
            <input v-model="aiUI.form.victima.nombre" class="pai-in" placeholder="Nombre *" style="margin-bottom:6px">
            <div style="display:grid;grid-template-columns:1fr 1fr;gap:6px;margin-bottom:6px"><input v-model="aiUI.form.victima.telefono" class="pai-in" placeholder="Teléfono de contacto *"><input v-model="aiUI.form.victima.ubicacion" class="pai-in" placeholder="Ubicación actual"></div>
            <input v-model="aiUI.form.victima.direccion" class="pai-in" placeholder="Dirección o punto de referencia">
            <p style="font-size:.7rem;color:#9ca3af;margin:4px 0 0">{{ vista === 'caso' ? 'Prediligenciado desde el caso ' + caso.id + '; ajuste si la víctima está en otro lugar.' : 'No hay un caso abierto en esta pantalla: diligencie los datos de la víctima.' }}</p></div>
        </div>
        <div style="padding:0 22px 8px;font-size:.84rem">
          <p style="font-weight:700;margin:0 0 6px">¿A quién va la alerta? *</p>
          <span v-for="d in AI_DESTINOS" :key="d[0]" class="pai-chk" :class="{on: aiUI.form.destino === d[0]}" @click="aiUI.form.destino = d[0]"><b>{{ d[0] }}</b> · {{ d[1] }}</span>
          <p style="font-weight:700;margin:12px 0 6px">La activación procede ante la identificación de: *</p>
          <span v-for="e in AI_ESCENARIOS" :key="e" class="pai-chk" :class="{on: aiUI.form.escenario === e}" @click="aiUI.form.escenario = e">{{ e }}</span>
          <p style="font-weight:700;margin:12px 0 6px">Criterios de alerta inminente * <span class="pai-est" :class="aiNumCriterios ? 'pai-e-por' : 'pai-e-act'">{{ aiNumCriterios ? aiNumCriterios + ' marcado(s)' : 'Marque al menos 1 criterio' }}</span></p>
          <div v-for="g in AI_GRUPOS" :key="g[1]" style="margin-bottom:10px">
            <p style="font-size:.72rem;font-weight:700;color:#374151;text-transform:uppercase;margin:0 0 4px">{{ g[0] }} ({{ aiUI.form[g[1]].length }})</p>
            <label v-for="c in g[2]" :key="c" class="pai-chk" :class="{on: aiUI.form[g[1]].includes(c)}"><input type="checkbox" class="d-none" style="display:none" :value="c" v-model="aiUI.form[g[1]]">{{ c }}</label>
          </div>
          <label style="font-size:.74rem;font-weight:600;color:#4b5563">Observación breve (opcional)</label>
          <textarea v-model="aiUI.form.observacion" rows="2" class="pai-in" placeholder="Qué está pasando ahora, dónde está la víctima, con quién..."></textarea>
        </div>
        <div style="padding:12px 22px;background:#f9fafb;border-top:1px solid #e5e7eb;display:flex;justify-content:space-between;align-items:center;gap:10px;flex-wrap:wrap">
          <span style="font-size:.76rem;color:#6b7280">Al enviar, la alerta llega a la bandeja del equipo elegido con los datos del caso, de la víctima y de este formulario. No hay asignación previa.</span>
          <button class="pai-btn" :disabled="!aiValido" @click="enviarAlerta">Enviar alerta a {{ aiUI.form.destino || 'la bandeja' }}</button>
        </div>
      </template>

      <template v-else>
        <div style="padding:24px;text-align:center">
          <p style="color:#6b7280;margin:0">Alerta enviada a la bandeja de alertas inminentes</p>
          <p style="font-family:monospace;font-weight:900;font-size:1.8rem;color:#b91c1c;margin:6px 0">{{ aiUI.alerta.id }}</p>
          <p style="margin:0">Dirigida a: <b>{{ aiUI.alerta.destino }}</b> · Estado: <span class="pai-est" :class="claseEstado(aiUI.alerta.estado)">{{ aiUI.alerta.estado }}</span></p>
          <div style="margin:16px auto;max-width:520px;text-align:left;border:1px solid #e5e7eb;border-radius:10px;padding:12px 16px;font-size:.84rem">
            <p style="margin:0 0 4px">✓ Un profesional de {{ aiUI.alerta.destino }} la tomará y se pondrá en contacto con {{ aiUI.alerta.agenteCaso }}.</p>
            <p v-if="aiUI.alerta.casoId !== 'Sin caso abierto'" style="margin:0 0 4px">✓ El registro del caso <b style="font-family:monospace">{{ aiUI.alerta.casoId }}</b> quedó en pausa y se puede retomar después.</p>
            <p style="margin:0">✓ Usted continúa en contacto con la víctima hasta que el equipo se conecte.</p>
          </div>
          <button class="pai-btn" style="background:#5106A7" @click="cerrarAlertaUI(); tab = 'info'">Cerrar</button>
        </div>
      </template>
    </div>
  </div>
</div>`,
};
