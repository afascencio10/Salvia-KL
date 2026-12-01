/**
 * Prototipo del formulario de atención psicosocial (estructura nueva).
 * Reusa el motor de prototipo-seguimiento-v4.js (cargar ese archivo antes).
 * Renderiza y captura respuestas en memoria. No llama al servidor.
 */
var PSICO_BASE = SeguimientoV4App;

var PSICO_MOMENTOS = [
    ['primer', 'Primer contacto'],
    ['primera', 'Primera atención'],
    ['seguimiento', 'Seguimiento psicosocial'],
    ['conclusion', 'Conclusión de la atención'],
];
var PSICO_MOTIVOS = [
    ['perdida', 'Pérdida de contacto'],
    ['solicitud', 'Solicitud expresa de la persona para finalizar el proceso'],
    ['objetivos', 'Cumplimiento de objetivos'],
    ['plan', 'Cumplimiento de plan de trabajo psicosocial'],
];
var PSICO_IDENTIDAD = [
    ['mujer_trans', 'Mujer transgénero'],
    ['hombre_trans', 'Hombre transgénero'],
    ['nb_aman', 'No binaria - asignado masculino al nacer (AMAN)'],
    ['nb_afan', 'No binaria - asignado femenino al nacer (AFAN)'],
    ['otro', 'Otro'],
];
var PSICO_ORIENTACION = [
    ['gay', 'Gay'],
    ['lesbiana', 'Lesbiana'],
    ['bisexual', 'Bisexual'],
    ['pansexual', 'Pansexual'],
    ['heterosexual', 'Heterosexual'],
    ['no_sabe', 'No sabe / No informa'],
];

var PrototipoPsicosocialApp = Object.assign({}, PSICO_BASE, {
    data: function () {
        return {
            ctx: { momento: 'primer', hasEntidades: true },
            a: {
                poblacion: '',
                pc: {}, pa: {}, sg: {}, cn: {}, rem: {}, idn: {},
                // Claves que reusan los bloques de entidades y barreras de V.4.
                ident: { conocimiento: '', entidades: [] },
                entidadesSel: [], seg: {},
                barr: { list: [] },
            },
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

        ensureStructures: function () {
            PSICO_BASE.methods.ensureStructures.call(this);
            if (this.a.sg.nuevaBarrera === 'si' && !this.a.barr.list.length) {
                this.a.barr.list.push(emptyBarreraEntidad());
            }
        },
        onSet: function (path, value) {
            PSICO_BASE.methods.onSet.call(this, path, value);
            // La pregunta de seguimiento ya hace de "¿acudió a una entidad?".
            if (path === 'sg.nuevaEntidad') PSICO_BASE.methods.onSet.call(this, 'ident.conocimiento', value);
        },
        // Atención inmediata: el formulario de la Primera atención se abre solo.
        next: function () {
            PSICO_BASE.methods.next.call(this);
            if (this.done && this.ctx.momento === 'primer' && this.a.pc.programar === 'inmediata') {
                this.done = false;
                this.passed = {};
                this.ctx.momento = 'primera';
                this.currentSectionId = this.esOsignh() ? 'identidad' : 'primera';
                this.popupText = 'Atención inmediata: se abrió la Primera atención.';
                this.popup = true;
            }
        },
        addItem: function (id) {
            if (id === 'barr') this.a.barr.list.push(emptyBarreraEntidad());
            else PSICO_BASE.methods.addItem.call(this, id);
        },
        removeItem: function (id, index) {
            if (id === 'barr') {
                if (this.a.barr.list.length > 1) this.a.barr.list.splice(index, 1);
            } else PSICO_BASE.methods.removeItem.call(this, id, index);
        },

        buildSections: function () {
            var m = this.ctx.momento;
            var s = [];
            if (m === 'primer') s.push(this.sectionPrimerContacto());
            if (m === 'primera') {
                if (this.esOsignh()) s.push(this.sectionIdentidad());
                s.push(this.sectionPrimeraAtencion());
                if (this.a.pa.consentimiento !== 'no' && this.a.pa.concluye === 'si') s.push(this.sectionCierre());
            }
            if (m === 'seguimiento') {
                s.push(this.sectionSeguimiento());
                if (this.ctx.hasEntidades) s.push(this.sectionSegEntidadesBarreras());
                if (this.a.sg.nuevaEntidad === 'si') s.push(this.sectionIdEntidades());
                if (this.a.sg.nuevaBarrera === 'si') s.push(this.sectionIdBarreras());
                if (this.a.sg.concluye === 'si') s.push(this.sectionCierre());
            }
            if (m === 'conclusion') s.push(this.sectionCierre());
            return s;
        },

        sectionPrimerContacto: function () {
            var b = [];
            b.push(this.field('pc.voluntariedad', 'bool', '¿Hay voluntariedad para la atención?', { required: true }));
            b = b.concat(this.yn('pc.ajustes', '¿Requiere algún ajuste razonable en el marco de la atención?', 'si', '¿Cuál?'));
            b.push(this.field('pc.programar', 'single', 'Programar atención', {
                required: true,
                options: opts([['agenda', 'Fecha diferente (la agenda)'], ['inmediata', 'De inmediato']]),
            }));
            if (this.a.pc.programar === 'agenda') {
                b.push(this.field('pc.fecha', 'date', 'Fecha de la atención', { required: true }));
                b.push(this.field('pc.hora', 'input', 'Hora de la atención (HH:MM)', { required: true }));
            }
            if (this.a.pc.programar === 'inmediata') {
                b.push(this.info('pc-inm', 'Con atención inmediata, al guardar se abre sola la Primera atención.'));
            }
            b.push(this.field('poblacion', 'single', 'La atención psicosocial estará dirigida a', {
                required: true,
                options: opts([
                    ['mujeres', 'A — Mujeres en todas sus diversidades (Formulario A)'],
                    ['osignh', 'B — Personas OSIGNH (Formulario B)'],
                ]),
                hint: 'Última pregunta: de aquí en adelante define qué formulario se usa en TODA la atención psicosocial.',
            }));
            return { id: 'primer', title: 'Primer contacto', desc: 'Voluntariedad, ajustes, programación y formulario que se usará', blocks: b };
        },

        // Solo formulario B (Excel OSIGNH, sin tipo ni número de documento).
        sectionIdentidad: function () {
            var b = [];
            b.push(this.info('i0', 'Pregunte primero con qué nombre se identifica y después el que aparece en el documento.'));
            b.push(this.field('idn.nombre', 'input', '¿Con qué nombre se identifica o prefiere que le llamemos?', { required: true }));
            b.push(this.field('idn.juridico', 'input', '¿Cuáles son los nombres y apellidos que aparecen en su documento de identidad?', { required: true }));
            b.push(this.field('idn.pronombre', 'single', '¿Con qué pronombre(es) prefieres que me refiera a ti?', {
                required: true, options: opts([['ella', 'Ella'], ['el', 'El'], ['elle', 'Elle']]),
            }));
            b.push(this.field('idn.identidad', 'single', 'Identidad de género', { required: true, options: opts(PSICO_IDENTIDAD) }));
            if (this.a.idn.identidad === 'otro') b.push(this.field('idn.cual', 'input', '¿Cuál?', { required: true }));
            b.push(this.field('idn.sexo', 'single', 'Sexo asignado al nacer', {
                required: true, options: opts([['hombre', 'Hombre'], ['mujer', 'Mujer'], ['intersexual', 'Intersexual']]),
            }));
            b.push(this.field('idn.orientacion', 'single', 'Orientación sexual', {
                required: true, options: opts(PSICO_ORIENTACION),
                hint: 'El Excel no trae «Heterosexual»; el formulario actual sí. Por confirmar con el equipo.',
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
                b.push(this.field('pa.fecha', 'date', 'Fecha de la próxima atención', { required: true }));
                b.push(this.field('pa.hora', 'input', 'Hora de la próxima atención (HH:MM)', { required: true }));
            }
            b.push(this.field('pa.observaciones', 'text', 'Observaciones', { required: true }));
            b.push(this.info('pa-det', 'El plan de trabajo y las observaciones se verán en Detalle del caso → Atenciones Salvia → Psicosocial.'));
            b.push(this.heading('pa-rem', 'Remisiones SALVIA'));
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
            b.push(this.field('pa.concluye', 'bool', '¿Se concluye la atención psicosocial?', {
                required: true, hint: 'Sí: se abre la sección Conclusión.',
            }));
            return { id: 'primera', title: 'Primera atención', desc: 'Consentimiento, contenido, compromisos y remisiones', blocks: b };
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
            b.push(this.field('sg.contenido', 'text', 'Contenido de la atención', { required: true }));
            b.push(this.field('sg.compromisos', 'text', 'Compromisos', { required: true }));
            b.push(this.field('sg.fecha', 'date', 'Fecha de la próxima atención', { required: true }));
            b.push(this.field('sg.observaciones', 'text', 'Observaciones'));
            b.push(this.field('sg.nuevaEntidad', 'bool', '¿La persona ha accedido a una nueva entidad después del último contacto con Salvia?', {
                required: true, hint: 'Sí: se abre Identificación de entidades como obligatoria.',
            }));
            b.push(this.field('sg.nuevaBarrera', 'bool', '¿En el seguimiento psicosocial identificó una nueva barrera?', {
                required: true, hint: 'Sí: se abre Identificación de barreras como obligatoria.',
            }));
            b.push(this.field('sg.concluye', 'bool', '¿Se concluye la atención psicosocial?', { required: true, hint: 'Sí: se abre la sección Conclusión.' }));
            return { id: 'seguimiento', title: 'Seguimiento psicosocial', desc: 'Seguimiento 1, 2, 3, 4…', blocks: b };
        },

        sectionSegEntidadesBarreras: function () {
            var s = this.sectionSegEntidades();
            s.title = 'Seguimiento a entidades y barreras';
            s.desc = 'Obligatorio si el caso ya tiene entidades y/o barreras';
            return s;
        },

        sectionIdEntidades: function () {
            var s = this.sectionIdent();
            s.blocks = s.blocks.slice(1); // la pregunta de acceso ya se respondió en el seguimiento
            s.desc = 'Obligatoria porque la persona accedió a una nueva entidad';
            return s;
        },

        sectionIdBarreras: function () {
            var list = this.a.barr.list;
            var items = list.map(function (bar, i) {
                return {
                    key: bar.uid, title: 'Barrera ' + (i + 1), canDelete: list.length > 1,
                    remove: 'barr', index: i, fields: this.fieldsBarreraEntidad('barr.list.' + i, bar),
                };
            }, this);
            return {
                id: 'idBarreras', title: 'Identificación de barreras', desc: 'Obligatoria porque se identificó una nueva barrera',
                blocks: [{ kind: 'repeater', key: 'barr-rep', canAdd: true, addId: 'barr', addLabel: 'Agregar otra barrera', items: items }],
            };
        },

        sectionCierre: function () {
            var b = [];
            b.push(this.field('cn.contenido', 'text', 'Contenido de la atención', { required: true }));
            b.push(this.field('cn.temas', 'text', 'Temas trabajados durante la atención', { required: true }));
            b.push(this.field('cn.motivo', 'single', 'Conclusión de la atención', { required: true, options: opts(PSICO_MOTIVOS) }));
            b.push(this.field('cn.observaciones', 'text', 'Observaciones', { required: true }));
            b.push(this.info('cn-det', 'Los temas trabajados, el criterio de cierre y las observaciones se verán en Detalle del caso → Atenciones Salvia → Psicosocial.'));
            return { id: 'cierre', title: 'Conclusión de la atención psicosocial', desc: 'Contenido, temas y criterio de cierre', blocks: b };
        },

        buildSummary: function () {
            var out = PSICO_BASE.methods.buildSummary.call(this);
            var momento = PSICO_MOMENTOS.find(function (x) { return x[0] === this.ctx.momento; }, this);
            var forms = { mujeres: 'A — Mujeres en todas sus diversidades', osignh: 'B — Personas OSIGNH' };
            out[0].rows.unshift(
                { label: 'Momento', value: momento ? momento[1] : '' },
                { label: 'Formulario', value: forms[this.a.poblacion] || 'Sin definir' }
            );
            return out;
        },
    }),
    template: PSICO_BASE.template
        .replace('Prototipo — Formulario de seguimiento V.4', 'Prototipo — Formulario de atención psicosocial')
        .replace(/<div class="proto-banner">[\s\S]*?<\/div>\s*/, '')
        .replace(
            '<label><input type="checkbox" v-model="ctx.hasEntidades"> Hay entidades registradas antes</label>',
            '<label>Momento de la atención <select v-model="ctx.momento">' +
            PSICO_MOMENTOS.map(function (x) { return '<option value="' + x[0] + '">' + x[1] + '</option>'; }).join('') +
            '</select></label>' +
            '<label>Formulario <select v-model="a.poblacion">' +
            '<option value="">Sin definir</option>' +
            '<option value="mujeres">A — Mujeres en todas sus diversidades</option>' +
            '<option value="osignh">B — Personas OSIGNH</option></select></label>' +
            '<label v-if="ctx.momento===\'seguimiento\'"><input type="checkbox" v-model="ctx.hasEntidades"> El caso ya tiene entidades y/o barreras</label>'
        ),
});
