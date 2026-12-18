/**
 * Prototipo del formulario de atención psicosocial (estructura nueva).
 * Reusa el motor de prototipo-seguimiento-v4.js (cargar ese archivo antes).
 * Renderiza y captura respuestas en memoria. Con ?caso=<código> lee (solo lectura) el caso:
 * datos, entidades con sus acciones y barreras, y la remisión psicosocial, de la que sale el
 * momento. Entidades y barreras son las secciones de V.4 sin cambios. Sin caso usa datos de ejemplo.
 */
var PSICO_BASE = SeguimientoV4App;

var PSICO_MOMENTOS = [
    ['primer', 'Primer contacto'],
    ['primera', 'Primera atención'],
    ['seguimiento', 'Seguimiento psicosocial'],
    ['cierre', 'Seguimiento con cierre de la remisión (desde la sesión 4)'],
];
var PSICO_MOTIVOS = [
    ['perdida', 'Pérdida de contacto'],
    ['solicitud', 'Solicitud expresa de la persona para finalizar el proceso'],
    ['objetivos', 'Cumplimiento de objetivos'],
    ['plan', 'Cumplimiento de plan de trabajo psicosocial'],
];
var PSICO_VISIBLE = 'En Detalle del caso → Atenciones Salvia → Psicosocial se verán por ahora solo las observaciones y los nuevos hechos.';

// Sector de la entidad en la base → sector que usan las barreras del prototipo.
var PSICO_SECTORES = { he: 'salud', js: 'justicia', pt: 'proteccion' };

// Igual que selectPsicosocialForm del servidor: la sesión 4 es la primera que puede cerrar.
function psicoMomento(ps) {
    if (!ps.yaHizoPrimerContacto) return 'primer';
    if (!ps.yaHizoPrimeraAtencion) return 'primera';
    return (ps.sessionCount || 0) < 3 ? 'seguimiento' : 'cierre';
}
// Igual que buildBarrierName del servidor.
function psicoNombreBarrera(b) {
    var desc = (b.description || b.specificBarriers || '').trim(), sector = (b.sector || '').trim();
    return sector && desc ? sector + ' — ' + desc : sector || desc;
}

var PrototipoPsicosocialApp = Object.assign({}, PSICO_BASE, {
    created: function () {
        var id = typeof location !== 'undefined' && new URLSearchParams(location.search).get('caso');
        if (id) {
            this.cargando = true;
            this.casoId = id;
            this.cargarCaso(id).finally(function () { this.cargando = false; }.bind(this));
        }
    },
    data: function () {
        return {
            ctx: { momento: 'primer', hasEntidades: true },
            a: {
                // Sale del registro del caso; sin caso se elige a mano.
                poblacion: 'mujeres',
                pc: {}, pa: {}, sg: {}, cn: {}, rem: {}, idn: {},
                // Claves que reusan las secciones de entidades y barreras de V.4.
                ident: { conocimiento: '', entidades: [], acuerdoSugerida: '', debidaSugerida: '', sugeridas: [] },
                entidadesSel: [], seg: {},
            },
            caso: null,
            casoId: '',
            remEstado: {},
            proximo: '',
            cargando: false,
            casoError: '',
            currentSectionId: 'primer',
            passed: {},
            errors: {},
            popup: false,
            popupText: '',
            done: false,
        };
    },
    watch: Object.assign({}, PSICO_BASE.watch, {
        'ctx.momento': function () { this.done = false; this.errors = {}; },
    }),
    methods: Object.assign({}, PSICO_BASE.methods, {
        esOsignh: function () { return this.a.poblacion === 'osignh'; },

        cargarCaso: async function (id) {
            var get = async function (url) {
                var r = await fetch(url);
                if (!r.ok) throw new Error(url + ' → ' + r.status);
                return r.json();
            };
            try {
                var base = '/api/v1/casos/' + encodeURIComponent(id);
                // Las acciones de cada entidad se piden apenas llega la lista, sin esperar el resto.
                var pEnt = get(base + '/entidades').then(function (l) { return l || []; });
                var pAcc = pEnt.then(function (l) {
                    return Promise.all(l.map(function (e) {
                        return get('/api/v1/entity-branches/' + e.entityBranchId + '/obligations').catch(function () { return []; });
                    }));
                });
                var res = await Promise.all([get(base + '/info-completa'), pEnt, get(base + '/detalle'), pAcc]);
                this.aplicarCaso(res[0], res[1], res[3], res[2]);
            } catch (err) {
                console.error(err);
                this.casoError = 'No se pudo cargar el caso: se muestran datos de ejemplo.';
            }
        },

        aplicarCaso: function (info, entidades, acciones, detalle) {
            var v = info.victima || {}, d = info.datosPersonales || {}, ct = info.contacto || {};
            var identidad = d.identidadGenero || '', orientacion = d.orientacionSexual || '';
            var osignh = /tran|no binari/i.test(identidad) ||
                (!!orientacion && !/heterosexual|no informa|no registra/i.test(orientacion));
            // Barreras abiertas del caso por sede: el seguimiento a barreras las muestra por nombre.
            var barreras = ((detalle && detalle.barriers) || []).filter(function (b) { return b.status !== 'MANAGED'; });
            DEMO_ENTIDADES = entidades.map(function (e, i) {
                var opciones = ((acciones && acciones[i]) || []).filter(function (o) { return o.value !== 'otra'; })
                    .map(function (o) { return { v: o.value, l: o.label }; });
                return {
                    id: 'e' + e.entityBranchId, nombre: e.entityBranchName, sector: PSICO_SECTORES[e.sector] || '',
                    barreras: barreras.filter(function (b) { return Number(b.entityBranchId) === Number(e.entityBranchId); })
                        .map(function (b) { return { id: b.id, nombre: psicoNombreBarrera(b) }; }),
                    obligaciones: opciones.concat([{ v: 'otra', l: 'Otra' }]),
                };
            });
            // El momento sale de la remisión psicosocial activa del caso.
            var remisiones = (detalle && detalle.psychosocialSupports) || [];
            var rem = remisiones.find(function (r) { return r.status !== 'cerrado'; }) || remisiones[0];
            // El avance de la demo (si lo hay) manda sobre lo que dice el caso.
            var guardado = localStorage.getItem('psicoDemo:' + this.casoId);
            this.remEstado = guardado ? JSON.parse(guardado) : Object.assign({}, rem);
            this.ctx.momento = psicoMomento(this.remEstado);
            this.a.poblacion = osignh ? 'osignh' : 'mujeres';
            this.ctx.hasEntidades = entidades.length > 0;
            this.a.entidadesSel = [];
            this.a.seg = {};
            this.caso = {
                remision: rem ? 'remisión ' + (rem.status || '') + ', ' + (rem.sessionCount || 0) + ' sesión(es) hechas' : 'sin remisión psicosocial',
                nombre: [v.nombres, v.apellidos].filter(Boolean).join(' '),
                nombreIdentitario: v.nombreIdentitario || '',
                edad: v.edad || '',
                identidad: identidad,
                orientacion: orientacion,
                ajustes: [
                    v.ajusteRazonable ? 'intérprete o apoyo: ' + v.ajusteRazonable : '',
                    ct.discapacidad ? 'discapacidad: ' + ct.discapacidad : '',
                ].filter(Boolean).join(' · '),
                riesgo: (info.riesgo && info.riesgo.nivelRiesgoTexto) || '',
                entidades: DEMO_ENTIDADES.map(function (e) { return e.nombre; }),
            };
        },

        // Demo: al finalizar, el avance de la remisión se guarda solo en este navegador (localStorage).
        avanzarDemo: function () {
            var p = this.remEstado, m = this.ctx.momento;
            p.yaHizoPrimerContacto = true;
            if (m !== 'primer') {
                p.yaHizoPrimeraAtencion = true;
                p.sessionCount = (p.sessionCount || 0) + 1;
            }
            localStorage.setItem('psicoDemo:' + this.casoId, JSON.stringify(p));
            var sig = PSICO_MOMENTOS.find(function (x) { return x[0] === psicoMomento(p); });
            this.proximo = sig ? sig[1] : '';
        },
        reiniciarDemo: function () {
            localStorage.removeItem('psicoDemo:' + this.casoId);
            location.reload();
        },

        resumenCaso: function () {
            var k = this.caso;
            return 'Datos tomados del caso — ' + [
                ['Nombre', k.nombreIdentitario || k.nombre], ['Edad', k.edad], ['Identidad de género', k.identidad],
                ['Orientación sexual', k.orientacion], ['Nivel de riesgo', k.riesgo], ['Ajustes', k.ajustes],
                ['Entidades', k.entidades.join(', ')], ['Atención', k.remision],
            ].filter(function (x) { return x[1]; }).map(function (x) { return x[0] + ': ' + x[1]; }).join(' · ');
        },

        // Pregunta Sí/No que abre un texto según la respuesta.
        yn: function (path, label, textMode, textLabel) {
            var out = [this.field(path, 'bool', label, { required: true })];
            if (this.val(path) === textMode) {
                out.push(this.field(path + 'Texto', 'text', textLabel || 'Describa', { required: true }));
            }
            return out;
        },
        // Atención inmediata: el formulario de la Primera atención se abre solo.
        next: function () {
            var antes = this.done;
            PSICO_BASE.methods.next.call(this);
            if (this.done && !antes && this.caso) this.avanzarDemo();
            if (this.done && this.ctx.momento === 'primer' && this.a.pc.programar === 'inmediata') {
                this.done = false;
                this.passed = {};
                this.ctx.momento = 'primera';
                this.currentSectionId = this.esOsignh() ? 'identidad' : 'primera';
                this.popupText = 'Atención inmediata: se abrió la Primera atención.';
                this.popup = true;
            }
        },
        // Entidades y barreras: las secciones de V.4 tal cual, sin preguntas propias.
        buildSections: function () {
            var m = this.ctx.momento;
            var s = [];
            if (m === 'primer') s.push(this.sectionPrimerContacto());
            if (m === 'primera') {
                if (this.esOsignh()) s.push(this.sectionIdentidad());
                s.push(this.sectionPrimeraAtencion());
            }
            if (m === 'seguimiento' || m === 'cierre') s.push(this.sectionSeguimiento());
            if (m !== 'primer' && !(m === 'primera' && this.a.pa.consentimiento === 'no')) {
                if (this.ctx.hasEntidades) s.push(this.sectionSegEntidades());
                s.push(this.sectionIdent());
            }
            if (m === 'cierre' && this.a.sg.concluye === 'si') s.push(this.sectionCierre());
            if (this.caso && s.length) s[0].blocks.unshift(this.info('caso-datos', this.resumenCaso()));
            if (this.casoError && s.length) s[0].blocks.unshift(this.info('caso-error', this.casoError));
            return s;
        },


        sectionPrimerContacto: function () {
            var b = [];
            b.push(this.field('pc.voluntariedad', 'bool', '¿Hay voluntariedad para la atención?', { required: true }));
            if (this.caso && this.caso.ajustes) {
                b.push(this.field('pc.ajustesTexto', 'text', '¿Necesita algún ajuste razonable que no esté ya registrado en el caso?'));
            } else {
                b = b.concat(this.yn('pc.ajustes', '¿Requiere algún ajuste razonable en el marco de la atención?', 'si', '¿Cuál?'));
            }
            b.push(this.field('pc.programar', 'single', 'Programar atención', {
                required: true,
                options: opts([['agenda', 'Fecha diferente (la agenda)'], ['inmediata', 'De inmediato']]),
            }));
            if (this.a.pc.programar === 'agenda') {
                b.push(this.field('pc.fecha', 'date', 'Fecha de la atención', { required: true, rule: 'future' }));
                b.push(this.field('pc.hora', 'time', 'Hora de la atención', { required: true, pairDate: 'pc.fecha' }));
            }
            if (this.a.pc.programar === 'inmediata') {
                b.push(this.info('pc-inm', 'Con atención inmediata, al guardar se abre sola la Primera atención.'));
            }
            b.push(this.info('pc-form', 'El formulario (A — Mujeres o B — Personas OSIGNH) se abre solo, según los datos del registro del caso.'));
            return { id: 'primer', title: 'Primer contacto', desc: 'Voluntariedad, ajustes y programación', blocks: b };
        },

        // Solo formulario B (Excel OSIGNH, sin tipo ni número de documento).
        sectionIdentidad: function () {
            var b = [];
            b.push(this.info('i0', 'Pregunte primero con qué nombre se identifica y después el que aparece en el documento.'));
            // El nombre jurídico siempre está en el caso; el identitario, solo si se registró.
            if (!(this.caso && this.caso.nombreIdentitario)) {
                b.push(this.field('idn.nombre', 'input', '¿Con qué nombre se identifica o prefiere que le llamemos?', { required: true }));
            }
            if (!this.caso) {
                b.push(this.field('idn.juridico', 'input', '¿Cuáles son los nombres y apellidos que aparecen en su documento de identidad?', { required: true }));
            }
            b.push(this.field('idn.pronombre', 'single', '¿Con qué pronombre(es) prefieres que me refiera a ti?', {
                required: true, options: opts([['ella', 'Ella'], ['el', 'El'], ['elle', 'Elle']]),
            }));
            return { id: 'identidad', title: 'Identidad (formulario B)', desc: 'Solo para personas OSIGNH', blocks: b };
        },

        sectionPrimeraAtencion: function () {
            var b = [];
            b.push(this.info('pa-cons-txt', '[Texto completo del consentimiento informado, pendiente del equipo psicosocial. Se muestra aquí antes de preguntar.]'));
            b.push(this.field('pa.consentimiento', 'bool', '¿La persona da su consentimiento para la atención psicosocial?', { required: true }));
            if (this.a.pa.consentimiento === 'no') {
                b.push(this.info('pa-nc', 'Sin consentimiento no se continúa la atención.'));
                return { id: 'primera', title: 'Primera atención', desc: 'Consentimiento, contenido, compromisos y remisiones', blocks: b };
            }
            b.push(this.field('pa.apoyoHay', 'bool', '¿Participa una persona de apoyo en la atención?', { required: true }));
            if (this.a.pa.apoyoHay === 'si') {
                b.push(this.field('pa.apoyo', 'bool', 'Confirmación de la persona de apoyo', { required: true }));
            }
            b.push(this.field('pa.encuesta', 'bool', '¿Da su consentimiento para ser contactada después para la encuesta de satisfacción?', { required: true }));
            b.push(this.field('pa.suicida', 'bool', 'Ingresa por conducta suicida asociada a VBG o VpP', { required: true }));
            if (this.a.pa.suicida === 'si') {
                b.push(this.field('pa.suicidaTipo', 'single', 'Tipo de conducta suicida', {
                    required: true, options: opts([['ideacion', 'Ideación'], ['amenaza', 'Amenaza'], ['intento', 'Intento']]),
                }));
            }
            b.push(this.field('pa.contenido', 'text', 'Contenido de la atención', { required: true }));
            b.push(this.field('pa.plan', 'text', 'Plan de trabajo y orientaciones', { required: true }));
            b.push(this.field('pa.compromisos', 'text', 'Compromisos', { required: true }));
            b.push(this.field('pa.agendar', 'bool', 'Agendar nueva sesión', { required: true }));
            if (this.a.pa.agendar === 'si') {
                b.push(this.field('pa.fecha', 'date', 'Fecha de la próxima atención', { required: true, rule: 'future' }));
                b.push(this.field('pa.hora', 'time', 'Hora de la próxima atención', { required: true, pairDate: 'pa.fecha' }));
            }
            b.push(this.field('pa.observaciones', 'text', 'Observaciones', { required: true }));
            b.push(this.info('pa-det', PSICO_VISIBLE));
            b = b.concat(this.bloquesRemision());
            return { id: 'primera', title: 'Primera atención', desc: 'Consentimiento, contenido, compromisos y remisiones', blocks: b };
        },

        bloquesRemision: function () {
            var b = [this.heading('rem-titulo', 'Remisiones SALVIA')];
            b.push(this.field('rem.necesita', 'bool', 'Durante la atención se han generado necesidades que requieran remisión a los equipos SALVIA', { required: true }));
            if (this.a.rem.necesita === 'si') {
                var equipos = EQUIPOS.filter(function (e) { return e[0] !== 'psico' && e[0] !== 'osignh'; });
                if (this.esOsignh()) equipos = equipos.concat([['seguimiento', 'Seguimiento']]);
                b.push(this.field('rem.equipos', 'multi', 'Equipos', { required: true, options: opts(equipos) }));
                if ((this.a.rem.equipos || []).indexOf('medidas') !== -1) {
                    b.push(this.field('rem.medidas', 'multi', 'Medidas de emergencia a las que remite', { required: true, options: opts(MEDIDAS_TIPO) }));
                }
                b.push(this.field('rem.elementos', 'text', 'Describa los elementos que evidencia para realizar la remisión', { required: true }));
            }
            return b;
        },

        sectionSeguimiento: function () {
            var b = [];
            b.push(this.field('sg.seguro', 'bool', '¿Se encuentra en un lugar seguro?', {
                required: true, hint: 'No aparece en la imagen de la estructura nueva; viene del Excel y del formulario actual. Por confirmar.',
            }));
            if (this.a.sg.seguro === 'no') {
                b.push(this.field('sg.riesgo', 'bool', '¿Se encuentra en riesgo inminente?', { required: true }));
                if (this.a.sg.riesgo === 'si') {
                    b.push(this.field('sg.riesgoTexto', 'text', 'Describa las acciones realizadas ante la situación de riesgo inminente', { required: true }));
                }
            }
            b.push(this.field('sg.hechos', 'bool', '¿Se presentaron nuevos hechos de violencia desde la última atención?', { required: true }));
            if (this.a.sg.hechos === 'si') {
                b.push(this.field('sg.hechosTexto', 'text', 'Registre los nuevos hechos: tiempo, modo, lugar y relación de la víctima con la persona agresora', { required: true }));
                b.push(this.field('sg.hechosFecha', 'date', 'Fecha en la que se presentaron los hechos', { required: true, rule: 'past' }));
            }
            b.push(this.field('sg.contenido', 'text', 'Contenido de la atención', { required: true }));
            b.push(this.field('sg.compromisos', 'text', 'Compromisos', { required: true }));
            b.push(this.field('sg.fecha', 'date', 'Fecha de la próxima atención', { required: true, rule: 'future' }));
            b.push(this.field('sg.observaciones', 'text', 'Observaciones'));
            b.push(this.info('sg-det', PSICO_VISIBLE));
            b = b.concat(this.bloquesRemision());
            // Solo desde la sesión 4 se puede cerrar la remisión.
            if (this.ctx.momento === 'cierre') {
                b.push(this.field('sg.concluye', 'bool', '¿Se concluye la atención psicosocial?', { required: true, hint: 'Sí: se abre la sección Conclusión.' }));
            }
            return { id: 'seguimiento', title: 'Seguimiento psicosocial', desc: 'Seguimiento 1, 2, 3, 4…', blocks: b };
        },

        sectionCierre: function () {
            var b = [];
            b.push(this.field('cn.contenido', 'text', 'Contenido de la atención', { required: true }));
            b.push(this.field('cn.temas', 'text', 'Temas trabajados durante la atención', { required: true }));
            b.push(this.field('cn.motivo', 'single', 'Conclusión de la atención', { required: true, options: opts(PSICO_MOTIVOS) }));
            b.push(this.field('cn.observaciones', 'text', 'Observaciones', { required: true }));
            b.push(this.info('cn-det', PSICO_VISIBLE));
            return { id: 'cierre', title: 'Conclusión de la atención psicosocial', desc: 'Contenido, temas y criterio de cierre', blocks: b };
        },

        momentoTexto: function () {
            var m = PSICO_MOMENTOS.find(function (x) { return x[0] === this.ctx.momento; }, this);
            return m ? m[1] : '';
        },
        formularioTexto: function () {
            return { mujeres: 'A — Mujeres en todas sus diversidades', osignh: 'B — Personas OSIGNH' }[this.a.poblacion] || 'Sin definir';
        },

        buildSummary: function () {
            var out = PSICO_BASE.methods.buildSummary.call(this);
            out[0].title = 'Contexto del caso';
            out[0].rows = [
                { label: 'Momento', value: this.momentoTexto() },
                { label: 'Formulario', value: this.formularioTexto() },
                { label: 'Entidades previas', value: this.ctx.hasEntidades ? 'Sí' : 'No' },
            ];
            return out;
        },
    }),
    template: PSICO_BASE.template
        .replace('Prototipo — Formulario de seguimiento V.4', 'Prototipo — Formulario de atención psicosocial')
        .replace(/<div class="proto-banner">[\s\S]*?<\/div>\s*/, '')
        // Con caso, momento y formulario salen de él; sin caso se eligen a mano.
        .replace(/<div class="proto-context">[\s\S]*?(?=\s*<div v-if="!done" class="df-wrapper">)/,
            '<div class="proto-context"><h3>Contexto del caso</h3>' +
            '<p v-if="cargando">Cargando el caso…</p>' +
            '<p v-else-if="caso">Momento: <b>{{ momentoTexto() }}</b> · Formulario: <b>{{ formularioTexto() }}</b>. Ambos salen del caso.' +
            ' <a href="#" @click.prevent="reiniciarDemo">Reiniciar demo del caso</a></p>' +
            '<template v-else><p>Ábralo desde el detalle del caso (sección Psicosocial). Sin caso, el contexto se elige a mano.</p>' +
            '<div class="proto-grid"><label>Momento de la atención <select v-model="ctx.momento">' +
            PSICO_MOMENTOS.map(function (x) { return '<option value="' + x[0] + '">' + x[1] + '</option>'; }).join('') +
            '</select></label>' +
            '<label>Formulario <select v-model="a.poblacion">' +
            '<option value="mujeres">A — Mujeres en todas sus diversidades</option>' +
            '<option value="osignh">B — Personas OSIGNH</option></select></label>' +
            '<label><input type="checkbox" v-model="ctx.hasEntidades"> El caso ya tiene entidades</label></div></template>' +
            '<p v-if="proximo">Avance guardado solo en este navegador: la próxima vez abre en <b>{{ proximo }}</b>.</p></div>'
        )
        // Mientras carga el caso no se pinta el formulario: evita ver un momento equivocado.
        .replace('<div v-if="!done" class="df-wrapper">',
            '<div v-if="cargando" class="df-wrapper"><p>Cargando el caso…</p></div>\n    <div v-else-if="!done" class="df-wrapper">'),
});
