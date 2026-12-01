// Uso: node scripts/check_prototipo_alerta.js
// Ejecuta la lógica del prototipo de Alerta Inminente sin navegador.
const fs = require('fs');
const path = require('path');
const vm = require('vm');
const assert = require('assert');

const els = () => ({ appendChild() {}, style: {} });
global.document = { createElement: els, head: els() };
vm.runInThisContext(fs.readFileSync(path.join(__dirname, '..', 'src', 'frontend', 'js', 'prototipo-alerta-inminente.js'), 'utf8'));
const App = vm.runInThisContext('PrototipoAlertaApp');

const c = Object.assign({}, App.methods, App.data.call({}));
for (const k of Object.keys(App.computed)) Object.defineProperty(c, k, { get: () => App.computed[k].call(c) });
const sembradas = c.alertas.length;

// Sin Gestora: solo se exige destino, escenario, un criterio y datos de la víctima.
c.abrirAlerta();
assert.strictEqual(c.aiValido, false, 'sin destino, escenario ni criterios no se puede enviar');
c.aiUI.form.escenario = c.AI_ESCENARIOS[0];
c.aiUI.form.destino = 'Psicosocial';
assert.strictEqual(c.aiValido, false, 'falta al menos un criterio');
c.aiUI.form.generales.push(c.AI_GRUPOS[0][2][0]);
assert.strictEqual(c.aiValido, true);
c.aiUI.form.victima.telefono = '';
assert.strictEqual(c.aiValido, false, 'el teléfono es obligatorio');
c.aiUI.form.victima.telefono = '310 555 0142';

c.enviarAlerta();
assert.match(c.alertas[0].id, /^AI-\d{8}-01$/);
assert.strictEqual(c.alertas[0].estado, 'Por tomar');
assert.strictEqual(c.alertas[0].casoId, c.caso.id);
assert.strictEqual(c.caso.pendienteAlerta, true, 'el registro queda en pausa');
c.retomarRegistro();
assert.strictEqual(c.caso.pendienteAlerta, false);

// La psicóloga levanta la alerta: por defecto va a Medidas de Emergencia.
c.cerrarAlertaUI(); c.rol = 'Psicosocial'; c.abrirAlerta();
assert.strictEqual(c.aiUI.form.destino, 'Medidas de Emergencia');
c.aiUI.form.escenario = c.AI_ESCENARIOS[0]; c.aiUI.form.rutas.push(c.AI_GRUPOS[1][2][0]);
c.enviarAlerta();
assert.match(c.alertas[0].id, /-02$/, 'el consecutivo del día sube');
assert.strictEqual(c.alertas.length, sembradas + 2);

// Bandeja: solo Psicosocial y Medidas de Emergencia; se toma y se atiende sin asignador.
assert.strictEqual(c.puedeBandeja, true);
c.rol = 'Agente Integral'; assert.strictEqual(c.puedeBandeja, false);
c.rol = 'Equipo territorial'; assert.strictEqual(c.puedeBandeja, false);
c.rol = 'Medidas de Emergencia';
assert.ok(c.alertasBandeja.every(a => a.destino === 'Medidas de Emergencia'));
const a = c.alertasBandeja.find(x => x.estado === 'Por tomar');
c.tomarAlerta(a);
assert.strictEqual(a.estado, 'En atención');
assert.match(a.tomadaPor, /Medidas de Emergencia/);
c.atenderAlerta(a);
assert.strictEqual(a.estado, 'Atendida');

// Desde una pantalla sin caso abierto también se puede levantar.
c.vista = 'bandeja'; c.abrirAlerta();
assert.strictEqual(c.aiUI.form.victima.nombre, '');
assert.strictEqual(c.remisiones.length, 3);
console.log('OK: prototipo alerta inminente');
