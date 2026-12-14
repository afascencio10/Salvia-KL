// Uso: node scripts/check_prototipo_psicosocial.js
// Ejecuta el prototipo psicosocial sin navegador y verifica sus condiciones.
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const els = () => ({ appendChild() {}, style: {} });
global.document = { getElementById: () => null, createElement: els, head: els() };
global.window = global;
global.scrollTo = () => {};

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

// Atención inmediata: al terminar el primer contacto se abre sola la Primera atención
for (const [pob, esperada] of [['mujeres', 'primera'], ['osignh', 'identidad']]) {
    const d = nuevo();
    set(d, 'pc.voluntariedad', 'si'); set(d, 'pc.ajustes', 'no'); set(d, 'pc.programar', 'inmediata'); set(d, 'poblacion', pob);
    ok('inmediata: no menciona que la profesional deba salir', !JSON.stringify(d.sections).includes('sale de este formulario'), '');
    d.next();
    ok(`inmediata (${pob}): abre la Primera atención en la sección ${esperada}`,
        d.ctx.momento === 'primera' && d.currentSectionId === esperada && d.done === false && d.popup === true,
        `${d.ctx.momento}/${d.currentSectionId}/done=${d.done}`);
}
const e = nuevo();
set(e, 'pc.voluntariedad', 'si'); set(e, 'pc.ajustes', 'no'); set(e, 'pc.programar', 'agenda');
set(e, 'pc.fecha', '2026-12-01'); set(e, 'pc.hora', '10:00'); set(e, 'poblacion', 'mujeres');
e.next();
ok('con agenda el primer contacto termina sin abrir la Primera atención', e.ctx.momento === 'primer' && e.done === true, `${e.ctx.momento}/done=${e.done}`);

// Primera atención
c = nuevo(); c.ctx.momento = 'primera'; set(c, 'poblacion', 'mujeres');
ok('primera A: sin identidad, con entidades', ids(c) === 'primera,idEntidades', ids(c));
set(c, 'poblacion', 'osignh');
ok('primera B: con identidad antes', ids(c) === 'identidad,primera,idEntidades', ids(c));
ok('identidad B: sin identidad de género, sexo al nacer ni orientación',
    !['idn.identidad', 'idn.sexo', 'idn.orientacion'].some((p) => tiene(c, 'identidad', p)) && tiene(c, 'identidad', 'idn.pronombre'), '');
set(c, 'pa.consentimiento', 'no');
ok('sin consentimiento se oculta el resto', !tiene(c, 'primera', 'pa.contenido') && !ids(c).includes('idEntidades'), ids(c));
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
set(c, 'pa.concluye', 'si');
ok('concluye Sí abre la conclusión', ids(c).endsWith('cierre'), ids(c));

// Primera atención: entidades con activación de ruta y barreras
set(c, 'ident.conocimiento', 'si');
set(c, 'ident.entidades.0.nuevaBarrera', 'si');
ok('primera: entidad con activación de ruta', tiene(c, 'idEntidades', 'ident.entidades.0.acuerdo'), '');
ok('primera: barrera de la entidad', tiene(c, 'idEntidades', 'ident.entidades.0.barrerasNuevas.0.sector'), '');

// Seguimiento
c = nuevo(); c.ctx.momento = 'seguimiento';
ok('seguimiento con entidades previas: 2 secciones', ids(c) === 'seguimiento,segEntidades', ids(c));
c.ctx.hasEntidades = false;
ok('sin entidades previas: solo seguimiento', ids(c) === 'seguimiento', ids(c));
set(c, 'sg.seguro', 'no');
ok('lugar no seguro pregunta riesgo inminente', tiene(c, 'seguimiento', 'sg.riesgo'), '');
set(c, 'sg.riesgo', 'si');
ok('riesgo inminente Sí pide acciones', tiene(c, 'seguimiento', 'sg.riesgoTexto'), '');
ok('seguimiento tiene remisiones', tiene(c, 'seguimiento', 'rem.necesita'), '');
set(c, 'sg.hechos', 'si');
ok('nuevos hechos Sí pide relato y fecha', tiene(c, 'seguimiento', 'sg.hechosTexto') && tiene(c, 'seguimiento', 'sg.hechosFecha'), '');
set(c, 'sg.nuevaEntidad', 'si');
ok('nueva entidad abre identificación', ids(c).includes('idEntidades'), ids(c));
ok('identificación de entidades arranca con una entidad', c.a.ident.entidades.length === 1, c.a.ident.entidades.length);
ok('no repite la pregunta de acceso a entidad', !tiene(c, 'idEntidades', 'ident.conocimiento'), '');
ok('la identificación de entidades es obligatoria', c.missingOf(c.sections.find((s) => s.id === 'idEntidades')).length > 0, '');
set(c, 'sg.nuevaEntidad', 'no');
ok('nueva entidad No la oculta', !ids(c).includes('idEntidades'), ids(c));
set(c, 'sg.nuevaBarrera', 'si');
ok('nueva barrera abre identificación con una barrera', ids(c).includes('idBarreras') && c.a.barr.list.length === 1, ids(c));
c.addItem('barr');
ok('agregar barrera', c.a.barr.list.length === 2, c.a.barr.list.length);
c.removeItem('barr', 0);
ok('quitar barrera', c.a.barr.list.length === 1, c.a.barr.list.length);
ok('la identificación de barreras es obligatoria', c.missingOf(c.sections.find((s) => s.id === 'idBarreras')).length > 0, '');
set(c, 'sg.concluye', 'si');
ok('orden: seguimiento, barreras, conclusión', ids(c) === 'seguimiento,idBarreras,cierre', ids(c));

// Conclusión
c = nuevo(); c.ctx.momento = 'conclusion';
ok('conclusión: una sección', ids(c) === 'cierre', ids(c));
const motivos = campos(c.sections[0]).find((f) => f.path === 'cn.motivo').options.map((o) => o.l);
ok('conclusión con los 4 motivos de la imagen', motivos.length === 4 && motivos[0] === 'Pérdida de contacto' && motivos[3].includes('plan de trabajo'), motivos.join('|'));

// Resumen
c = nuevo(); c.ctx.momento = 'conclusion'; set(c, 'poblacion', 'osignh'); c.done = true;
const resumen = c.summary[0].rows.map((r) => r.label + '=' + r.value).join(';');
ok('el resumen indica momento y formulario', resumen.includes('Momento=Conclusión') && resumen.includes('Formulario=B'), resumen);

console.log(fallos === 0 ? '\nTODAS LAS VERIFICACIONES PASAN' : '\nFALLARON ' + fallos);
process.exit(fallos === 0 ? 0 : 1);
