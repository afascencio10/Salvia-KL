// Uso: node scripts/check_prototipo_psicosocial.js
// Ejecuta el prototipo psicosocial sin navegador y verifica sus condiciones.
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const els = () => ({ appendChild() {}, style: {} });
global.document = { getElementById: () => null, createElement: els, head: els() };
global.window = global;
global.scrollTo = () => {};
const mem = {};
global.localStorage = { getItem: (k) => (k in mem ? mem[k] : null), setItem: (k, v) => { mem[k] = String(v); }, removeItem: (k) => { delete mem[k]; } };

const js = (f) => fs.readFileSync(path.join(__dirname, '..', 'src', 'frontend', 'js', f), 'utf8');
vm.runInThisContext(js('prototipo-seguimiento-v4.js'));
vm.runInThisContext(js('prototipo-psicosocial.js'));
const App = vm.runInThisContext('PrototipoPsicosocialApp');

function nuevo() {
    const c = {};
    Object.assign(c, App.methods);
    Object.assign(c, App.data.call(c));
    for (const k of Object.keys(App.computed)) {
        Object.defineProperty(c, k, { get: () => App.computed[k].call(c), configurable: true });
    }
    c.$nextTick = () => {};
    return c;
}

function campos(sec) {
    const out = [];
    const walk = (blocks) => (blocks || []).forEach((b) => {
        if (b.kind === 'field') out.push(b);
        if (b.kind === 'card' || b.kind === 'panel') walk(b.fields);
        if (b.kind === 'repeater') (b.items || []).forEach((i) => walk(i.fields));
    });
    walk(sec.blocks);
    return out;
}
const tiene = (c, id, path) => campos(c.sections.find((s) => s.id === id)).some((f) => f.path === path);
const ids = (c) => c.sections.map((s) => s.id).join(',');
const set = (c, p, v) => c.onSet(p, v);

let fallos = 0;
function ok(nombre, cond, det) {
    console.log((cond ? 'OK    ' : 'FALLA ') + nombre + (cond ? '' : '  -> ' + det));
    if (!cond) fallos++;
}

// Plantilla: título y controles de contexto sustituidos
ok('plantilla con título propio', App.template.includes('Formulario de atención psicosocial') && !App.template.includes('seguimiento V.4'), '');
ok('plantilla sin la alerta "no guarda nada"', !App.template.includes('proto-banner') && !App.template.includes('no guarda nada'), '');
ok('plantilla con selector de momento y formulario', App.template.includes('v-model="ctx.momento"') && App.template.includes('v-model="a.poblacion"'), '');

// Primer contacto
let c = nuevo();
ok('primer contacto: el formulario no se elige a mano', !tiene(c, 'primer', 'poblacion'), '');
ok('primer contacto: una sola sección', ids(c) === 'primer', ids(c));
ok('primer contacto: vacío falta lo obligatorio', c.missingOf(c.sections[0]).length >= 3, c.missingOf(c.sections[0]).length);
set(c, 'pc.ajustes', 'si');
ok('ajustes Sí pide ¿Cuál?', tiene(c, 'primer', 'pc.ajustesTexto'), '');
set(c, 'pc.programar', 'agenda');
ok('agenda pide fecha y hora', tiene(c, 'primer', 'pc.fecha') && tiene(c, 'primer', 'pc.hora'), '');
set(c, 'pc.programar', 'inmediata');
ok('inmediata no pide fecha', !tiene(c, 'primer', 'pc.fecha'), '');
set(c, 'pc.voluntariedad', 'si'); set(c, 'pc.ajustes', 'no'); set(c, 'poblacion', 'osignh'); set(c, 'pc.ajustesTexto', '');
ok('primer contacto completo no falta nada', c.missingOf(c.sections[0]).length === 0, JSON.stringify(c.missingOf(c.sections[0]).map((m) => m.path)));

// Atención inmediata: las secciones de la Primera atención se suman al mismo formulario
for (const [pob, esperadas] of [['mujeres', 'primer,primera,segEntidades,idEntidades'], ['osignh', 'primer,identidad,primera,segEntidades,idEntidades']]) {
    const d = nuevo();
    set(d, 'pc.voluntariedad', 'si'); set(d, 'pc.ajustes', 'no'); set(d, 'pc.programar', 'inmediata'); set(d, 'poblacion', pob);
    ok(`inmediata (${pob}): agrega las secciones de la Primera atención`, ids(d) === esperadas, ids(d));
    d.next();
    ok(`inmediata (${pob}): sigue en el mismo formulario, en la sección siguiente`,
        d.ctx.momento === 'primer' && d.currentSectionId === esperadas.split(',')[1] && d.done === false && d.popup === false,
        `${d.ctx.momento}/${d.currentSectionId}/done=${d.done}`);
    // Contesta 'no' a lo obligatorio de una sección, incluido lo que se va abriendo.
    const rellenar = (id) => {
        for (let i = 0; i < 5; i++) {
            const sec = d.sections.find((s) => s.id === id);
            const porPath = Object.fromEntries(campos(sec).map((f) => [f.path, f]));
            d.missingOf(sec).forEach((m) => set(d, m.path, porPath[m.path].type === 'multi' ? [porPath[m.path].options[0].v] : 'no'));
        }
    };
    rellenar('idEntidades'); d.goTo('idEntidades'); d.next();
    ok(`inmediata (${pob}): no termina sin llenar la Primera atención`,
        d.done === false && d.currentSectionId === esperadas.split(',')[1], `${d.currentSectionId}/done=${d.done}`);
    set(d, 'pa.consentimiento', 'si');
    ids(d).split(',').forEach(rellenar);
    d.goTo('idEntidades'); d.next();
    ok(`inmediata (${pob}): el formulario completo termina de una sola vez`, d.done === true, `${d.currentSectionId}/done=${d.done}`);
    set(d, 'pa.consentimiento', 'no');
    ok(`inmediata (${pob}): sin consentimiento no hay secciones de entidades`,
        ids(d) === esperadas.replace(',segEntidades,idEntidades', ''), ids(d));
    set(d, 'pc.programar', 'agenda');
    ok(`inmediata (${pob}): al volver a agendar quedan solo las del primer contacto`, ids(d) === 'primer', ids(d));
}
const e = nuevo();
set(e, 'pc.voluntariedad', 'si'); set(e, 'pc.ajustes', 'no'); set(e, 'pc.programar', 'agenda');
set(e, 'pc.fecha', '2026-12-01'); set(e, 'pc.hora', '10:00'); set(e, 'poblacion', 'mujeres');
e.next();
ok('con agenda el primer contacto termina sin abrir la Primera atención', e.ctx.momento === 'primer' && e.done === true, `${e.ctx.momento}/done=${e.done}`);

// Primera atención: entidades y barreras son las secciones de V.4
c = nuevo(); c.ctx.momento = 'primera'; set(c, 'poblacion', 'mujeres');
ok('primera A: con entidades previas', ids(c) === 'primera,segEntidades,idEntidades', ids(c));
c.ctx.hasEntidades = false;
ok('primera A: sin entidades previas no hay seguimiento a entidades', ids(c) === 'primera,idEntidades', ids(c));
c.ctx.hasEntidades = true;
set(c, 'poblacion', 'osignh');
ok('primera B: con identidad antes', ids(c) === 'identidad,primera,segEntidades,idEntidades', ids(c));
ok('identidad B: sin identidad de género, sexo al nacer ni orientación',
    !['idn.identidad', 'idn.sexo', 'idn.orientacion'].some((p) => tiene(c, 'identidad', p)) && tiene(c, 'identidad', 'idn.pronombre'), '');
set(c, 'pa.consentimiento', 'no');
ok('sin consentimiento se oculta el resto', !tiene(c, 'primera', 'pa.contenido') && ids(c) === 'identidad,primera', ids(c));
set(c, 'pa.consentimiento', 'si');
const bloques = c.sections.find((s) => s.id === 'primera').blocks;
ok('el consentimiento muestra su texto completo antes de preguntar',
    bloques.findIndex((b) => b.key === 'pa-cons-txt') >= 0 &&
    bloques.findIndex((b) => b.key === 'pa-cons-txt') < bloques.findIndex((b) => b.path === 'pa.consentimiento'), '');
ok('persona de apoyo: sin ella no se pide la confirmación', tiene(c, 'primera', 'pa.apoyoHay') && !tiene(c, 'primera', 'pa.apoyo'), '');
ok('persona de apoyo: la pregunta previa es obligatoria', c.missingOf(c.sections.find((s) => s.id === 'primera')).some((m) => m.path === 'pa.apoyoHay'), '');
set(c, 'pa.apoyoHay', 'no');
ok('sin persona de apoyo no falta la confirmación', !c.missingOf(c.sections.find((s) => s.id === 'primera')).some((m) => m.path === 'pa.apoyo'), '');
set(c, 'pa.apoyoHay', 'si');
ok('con persona de apoyo se pide y es obligatoria', tiene(c, 'primera', 'pa.apoyo') && c.missingOf(c.sections.find((s) => s.id === 'primera')).some((m) => m.path === 'pa.apoyo'), '');
set(c, 'pa.suicida', 'si'); set(c, 'rem.necesita', 'si');
ok('conducta suicida pide tipo', tiene(c, 'primera', 'pa.suicidaTipo'), '');
const eqB = campos(c.sections[1]).find((f) => f.path === 'rem.equipos').options.map((o) => o.v);
ok('remisión B incluye Seguimiento y no psicosocial', eqB.includes('seguimiento') && !eqB.includes('psico') && !eqB.includes('osignh'), eqB.join());
set(c, 'poblacion', 'mujeres');
ok('remisión A no incluye Seguimiento', !campos(c.sections[0]).find((f) => f.path === 'rem.equipos').options.some((o) => o.v === 'seguimiento'), '');
set(c, 'rem.equipos', ['medidas']);
ok('equipo medidas pide tipos', tiene(c, 'primera', 'rem.medidas'), '');
ok('sin plan de orientación', !tiene(c, 'primera', 'pa.planOrientacion'), '');
ok('la primera atención no cierra la remisión', !tiene(c, 'primera', 'pa.concluye') && !ids(c).includes('cierre'), ids(c));

// Entidades: las mismas preguntas y condiciones que V.4
set(c, 'ident.conocimiento', 'si');
c.addItem('ident');
set(c, 'ident.entidades.0.nuevaBarrera', 'si');
c.addItem('identb:0');
ok('identificación: pregunta de V.4', campos(c.sections.find((s) => s.id === 'idEntidades'))[0].label.startsWith('¿Ha puesto en conocimiento'), '');
ok('identificación: activación de ruta de la entidad', tiene(c, 'idEntidades', 'ident.entidades.0.acuerdo'), '');
ok('identificación: barrera dentro de la entidad', tiene(c, 'idEntidades', 'ident.entidades.0.barrerasNuevas.0.sector'), '');
const segJson = JSON.stringify(c.sections.find((s) => s.id === 'segEntidades'));
ok('seguimiento a entidades: el mismo título que V.4', segJson.includes('"title":"Seguimiento a entidades"'), '');

// Seguimiento (sesiones 2 y 3): sin cierre, entidades y barreras siempre las de V.4
c = nuevo(); c.ctx.momento = 'seguimiento';
ok('seguimiento: seguimiento, entidades e identificación', ids(c) === 'seguimiento,segEntidades,idEntidades', ids(c));
c.ctx.hasEntidades = false;
ok('seguimiento sin entidades previas: sin seguimiento a entidades', ids(c) === 'seguimiento,idEntidades', ids(c));
ok('seguimiento: no pregunta por nuevas entidades ni barreras aparte', !tiene(c, 'seguimiento', 'sg.nuevaEntidad') && !tiene(c, 'seguimiento', 'sg.nuevaBarrera') && !ids(c).includes('idBarreras'), ids(c));
ok('seguimiento: no se puede cerrar antes de la sesión 4', !tiene(c, 'seguimiento', 'sg.concluye'), '');
set(c, 'sg.seguro', 'no');
ok('lugar no seguro pregunta riesgo inminente', tiene(c, 'seguimiento', 'sg.riesgo'), '');
set(c, 'sg.riesgo', 'si');
ok('riesgo inminente Sí pide acciones', tiene(c, 'seguimiento', 'sg.riesgoTexto'), '');
ok('seguimiento tiene remisiones', tiene(c, 'seguimiento', 'rem.necesita'), '');
set(c, 'sg.hechos', 'si');
ok('nuevos hechos Sí pide relato y fecha', tiene(c, 'seguimiento', 'sg.hechosTexto') && tiene(c, 'seguimiento', 'sg.hechosFecha'), '');

// Seguimiento desde la sesión 4: puede cerrar la remisión
c = nuevo(); c.ctx.momento = 'cierre';
ok('sesión 4: pregunta si se concluye', tiene(c, 'seguimiento', 'sg.concluye'), '');
set(c, 'sg.concluye', 'si');
ok('sesión 4: concluir abre la conclusión al final', ids(c) === 'seguimiento,segEntidades,idEntidades,cierre', ids(c));
const motivos = campos(c.sectionCierre()).find((f) => f.path === 'cn.motivo').options.map((o) => o.l);
ok('conclusión con los 4 motivos de la imagen', motivos.length === 4 && motivos[0] === 'Pérdida de contacto' && motivos[3].includes('plan de trabajo'), motivos.join('|'));

// Resumen
c = nuevo(); c.ctx.momento = 'cierre'; set(c, 'poblacion', 'osignh'); c.done = true;
const resumen = c.summary[0].rows.map((r) => r.label + '=' + r.value).join(';');
ok('el resumen indica momento y formulario', resumen.includes('Momento=Seguimiento con cierre') && resumen.includes('Formulario=B'), resumen);

// El momento sale de la remisión, igual que selectPsicosocialForm del servidor
const psicoMomento = vm.runInThisContext('psicoMomento');
ok('momento: sin primer contacto', psicoMomento({}) === 'primer', '');
ok('momento: con primer contacto y sin atención', psicoMomento({ yaHizoPrimerContacto: true }) === 'primera', '');
ok('momento: sesiones 2 y 3 son seguimiento', psicoMomento({ yaHizoPrimerContacto: true, yaHizoPrimeraAtencion: true, sessionCount: 2 }) === 'seguimiento', '');
ok('momento: desde la sesión 4 puede cerrar', psicoMomento({ yaHizoPrimerContacto: true, yaHizoPrimeraAtencion: true, sessionCount: 3 }) === 'cierre', '');

// Con un caso: todo sale del caso y no vuelve a preguntar lo que ya tiene
const infoCaso = { victima: { nombres: 'Ana', apellidos: 'Ruiz', nombreIdentitario: 'Ani', edad: 30 },
    datosPersonales: { identidadGenero: 'Mujer', orientacionSexual: 'Lesbiana' },
    contacto: { discapacidad: 'Visual' }, riesgo: { nivelRiesgoTexto: 'Alto' } };
const entCaso = [{ entityBranchId: 7, entityBranchName: 'Comisaría de Usme', sector: 'pt' }];
const accCaso = [[{ value: 'ob1', label: 'Medida de protección' }]];
const detalle = (ps) => ({
    psychosocialSupports: [{ status: 'cerrado', yaHizoPrimerContacto: true }, ps],
    barriers: [{ id: 'b1', status: 'OPEN', entityBranchId: 7, sector: 'Protección', description: 'Demora en la medida' },
               { id: 'b2', status: 'MANAGED', entityBranchId: 7, sector: 'Justicia', description: 'Resuelta' }],
});
c = nuevo();
c.aplicarCaso(infoCaso, entCaso, accCaso, detalle({ status: 'en_gestion', yaHizoPrimerContacto: true, yaHizoPrimeraAtencion: true, sessionCount: 3 }));
ok('caso: el formulario sale de la orientación sexual', c.a.poblacion === 'osignh', c.a.poblacion);
ok('caso: el momento sale de la remisión activa, no de la cerrada', c.ctx.momento === 'cierre', c.ctx.momento);
ok('caso: muestra los datos', JSON.stringify(c.sections[0].blocks[0]).includes('Comisaría de Usme'), JSON.stringify(c.sections[0].blocks[0]));
ok('caso: las entidades vienen del caso', c.ctx.hasEntidades === true && ids(c) === 'seguimiento,segEntidades,idEntidades', ids(c));
set(c, 'entidadesSel', ['e7']);
const seg = JSON.stringify(c.sections.find((s) => s.id === 'segEntidades'));
ok('caso: seguimiento con las acciones reales de la entidad', seg.includes('Medida de protección'), '');
ok('caso: seguimiento a la barrera abierta, por nombre', seg.includes('Protección — Demora en la medida'), '');
ok('caso: no muestra la barrera ya gestionada', !seg.includes('Resuelta'), '');
c.ctx.momento = 'primer';
ok('caso: no vuelve a preguntar el ajuste registrado', !tiene(c, 'primer', 'pc.ajustes') && tiene(c, 'primer', 'pc.ajustesTexto'), '');
c.ctx.momento = 'primera';
ok('caso: no vuelve a preguntar los nombres', !tiene(c, 'identidad', 'idn.nombre') && !tiene(c, 'identidad', 'idn.juridico') && tiene(c, 'identidad', 'idn.pronombre'), '');
c = nuevo();
c.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
ok('caso sin remisión: abre el primer contacto', c.ctx.momento === 'primer', c.ctx.momento);
c.aplicarCaso(infoCaso, [], [], detalle({ status: 'abierto', yaHizoPrimerContacto: true }));
ok('caso con primer contacto hecho: abre la primera atención', c.ctx.momento === 'primera', c.ctx.momento);
// Demo: finalizar avanza el momento y se guarda en el navegador, no en el caso.
c = nuevo(); c.casoId = 'X1';
c.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
c.caso && c.avanzarDemo();
ok('demo: finalizar el primer contacto deja la primera atención', c.proximo === 'Primera atención', c.proximo);
const f = nuevo(); f.casoId = 'X3';
f.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
set(f, 'pc.programar', 'inmediata'); f.avanzarDemo();
ok('demo: con atención inmediata quedan hechos el primer contacto y la primera atención', f.proximo === 'Seguimiento psicosocial', f.proximo);
c = nuevo(); c.casoId = 'X1';
c.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
ok('demo: al reabrir el caso abre la primera atención', c.ctx.momento === 'primera', c.ctx.momento);
c.avanzarDemo(); c.avanzarDemo(); c.avanzarDemo();
c = nuevo(); c.casoId = 'X1';
c.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
ok('demo: tras primera atención y 2 seguimientos abre el cierre (sesión 4)', c.ctx.momento === 'cierre', c.ctx.momento);
ok('demo: otro caso no se ve afectado', (() => { const d = nuevo(); d.casoId = 'X2'; d.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] }); return d.ctx.momento === 'primer'; })(), '');
c.reiniciarDemo = App.methods.reiniciarDemo; global.location = { reload() {} }; c.reiniciarDemo();
c = nuevo(); c.casoId = 'X1';
c.aplicarCaso(infoCaso, [], [], { psychosocialSupports: [] });
ok('demo: reiniciar vuelve al estado del caso', c.ctx.momento === 'primer', c.ctx.momento);

console.log(fallos === 0 ? '\nTODAS LAS VERIFICACIONES PASAN' : '\nFALLARON ' + fallos);
process.exit(fallos === 0 ? 0 : 1);
