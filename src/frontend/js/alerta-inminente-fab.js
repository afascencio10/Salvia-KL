/**
 * Botón flotante «Alerta Inminente», presente en todas las pantallas para quien atiende casos.
 * JS plano (sin Vue): cada página monta su propia app sobre <body>, así que el botón y el
 * modal viven en un contenedor aparte, hijo de <html>. Envía POST /api/v1/imminent-alerts, que
 * guarda el formulario de la alerta en el caso elegido (ya no crea remisiones).
 *
 * Títulos y opciones salen del mockup de referencia (Reporte y Registro). Para agregar
 * opciones basta editar ESCENARIOS, GRUPOS o los roles de ROLES_SUPERVISOR / ROLES_ACTIVADOR.
 */
(function () {
    var script = document.currentScript;
    var role = script && script.getAttribute('data-role');
    var ROLES = ['op', 'ro', 'an', 'ps', 'ts', 'sv', 'te', 'sm', 'em', 'sc', 'cr', 'am', 'en'];
    if (!role || ROLES.indexOf(role) < 0) return;

    // AJU-12: actores involucrados. Supervisor (rol sv) y agente activador (la dupla que apoya):
    // agentes integrales, de seguimiento y psicosociales. [rol, etiqueta que se muestra].
    var ROLES_SUPERVISOR = [['sv', 'Supervisor(a)']];
    var ROLES_ACTIVADOR = [['op', 'Agente integral'], ['ro', 'Agente de seguimiento'], ['ps', 'Psicología'], ['ts', 'Trabajo social']];
    // [valor guardado, título, aclaración]
    var ESCENARIOS = [
        ['Riesgo para la vida', 'Riesgo para la vida', 'Peligro de morir'],
        ['Riesgo para la integridad personal (tiempo de respuesta hasta 36 horas)', 'Riesgo para la integridad personal', 'Tiempo de respuesta hasta 36 horas'],
    ];
    var GRUPOS = [
        ['generales', 'Generales', 'b. Criterios generales', [
            'Agresión en curso sin lograr contacto', 'El agresor toma el celular', 'Amenaza directa a la vida en tiempo real', 'Conducta suicida estructurada',
            'Presencia o uso reciente de armas', 'Privación de libertad o encierro', 'Escape y resguardo temporal de forma transitoria huyendo de su agresor',
            'Lesiones graves o sangrado activo', 'Tentativa reciente de feminicidio (24-48 h) o de homicidio motivado por prejuicio (24-48 h)',
            'Violencia sexual con amenaza de muerte', 'Agresor bajo efectos de sustancias con violencia activa', 'Víctima en la calle por VBG',
            'Expulsión inmediata por orientación sexual / identidad o expresión de género', 'Desalojo en horario nocturno', 'Ataque con agentes químicos',
            'Escape con rango de tiempo mínimo', 'Violencia sexual reciente']],
        ['rutas', 'Rutas de respuesta diferenciada', 'c. Criterios ante rutas de respuesta diferenciada', [
            'Zona sin presencia de Policía Nacional', 'Amenazas colectivas o selectivas por motivo de prejuicio o control territorial', 'Agresor miembro de la Fuerza Pública',
            'En el marco del conflicto armado / grupos al margen de la ley', 'Desaparición de un niño, niña, adolescente, mujer / Alerta Rosa']],
        ['poblacion', 'Grupo poblacional', 'd. Criterios por grupo poblacional o sujeto de especial protección', [
            'Personas con discapacidad', 'Personas migrantes', 'Personas defensoras y lideresas sociales, comunitarias de DDHH o ambientales',
            'Mujeres que ejercen actividades sexuales pagadas', 'Personas indígenas y afrodescendientes, raizales y palenqueras',
            'Presencia de niñas, niños y adolescentes (NNA)', 'Personas con orientaciones sexuales, identidades o expresiones de género no hegemónicas (OSIGNH)']],
    ];

    function esc(t) {
        return String(t).replace(/[&<>"']/g, function (c) { return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]; });
    }
    // Búsqueda sin tildes ni mayúsculas.
    function norm(t) { return String(t).normalize('NFD').replace(/[̀-ͯ]/g, '').toLowerCase(); }
    function $(id) { return document.getElementById(id); }
    function all(sel, ctx) { return Array.prototype.slice.call((ctx || document).querySelectorAll(sel)); }
    var CHEVRON = '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>';

    var style = document.createElement('style');
    style.textContent = [
        '#aif-fab{position:fixed;right:24px;bottom:24px;z-index:2000;display:flex;align-items:center;gap:8px;background:#B42318;color:#fff;border:1px solid #8E1B12;border-radius:8px;padding:12px 18px;font-weight:600;font-size:14px;cursor:pointer;box-shadow:0 1px 3px rgba(0,0,0,.3);width:auto;min-height:unset;margin:0}',
        '#aif-fab:hover{background:#9E1F14}',
        '#aif-ov{position:fixed;inset:0;background:rgba(17,24,39,.6);z-index:2100;display:flex;align-items:center;justify-content:center;padding:16px;font-family:inherit}',
        '#aif-ov *{box-sizing:border-box}',
        '#aif-ov .aif-modal{background:#fff;border-radius:0;width:720px;max-width:100%;max-height:calc(100vh - 32px);display:flex;flex-direction:column;overflow:hidden;box-shadow:0 18px 44px rgba(0,0,0,.32);font-size:13px;color:#111827;line-height:1.4}',
        '#aif-ov .aif-head{background:#5106A7;color:#fff;padding:22px 20px 22px 32px;display:flex;justify-content:space-between;align-items:center;gap:12px;flex:none}',
        '#aif-ov .aif-head b{display:block;font-size:18px;font-weight:600}',
        '#aif-ov .aif-head span{display:block;font-size:13px;color:#E2D4F8;margin-top:3px}',
        '#aif-ov .aif-x{width:32px;height:32px;border:0;border-radius:0;background:rgba(255,255,255,.16);color:#fff;font-size:18px;line-height:1;cursor:pointer;padding:0;min-height:unset;margin:0;flex:none}',
        '#aif-ov .aif-x:hover{background:rgba(255,255,255,.28)}',
        '#aif-ov .aif-hint{border-left:3px solid #D9C7F5;padding:2px 0 2px 14px;color:#4B5563;font-size:12.5px;line-height:1.55}',
        '#aif-ov .aif-body{overflow-y:auto;padding:26px 32px 10px;display:flex;flex-direction:column;gap:26px;flex:1}',
        '#aif-ov .aif-lbl{font-size:13px;font-weight:600;margin-bottom:8px}',
        '#aif-ov .aif-lbl.row{display:flex;justify-content:space-between;align-items:baseline;gap:8px}',
        '#aif-ov .aif-lbl small{font-size:12px;font-weight:400;color:#6B7280}',
        '#aif-ov .aif-sub{font-size:12px;color:#6B7280;margin:-4px 0 6px}',
        '#aif-ov .aif-req{color:#B42318}',
        '#aif-ov .aif-two{display:grid;grid-template-columns:1fr 1fr;gap:16px}',
        '#aif-ov .aif-two label{display:block;font-size:12px;color:#4B5563;margin-bottom:4px}',
        '#aif-ov .aif-in{width:100%;height:40px;border:1px solid #D1D5DB;border-radius:0;padding:0 12px;font:inherit;font-size:13.5px;background:#fff;color:#111827;min-height:unset;margin:0}',
        '#aif-ov textarea.aif-in{height:auto;padding:8px 12px;resize:vertical}',
        '#aif-ov .aif-in:focus,#aif-pop .aif-in:focus{outline:2px solid #D9C7F5;border-color:#5106A7}',
        '#aif-ov .aif-link{display:inline-block;margin-top:8px;font-size:12.5px;font-weight:600;color:#5106A7;background:none;border:0;padding:0;cursor:pointer;width:auto;min-height:unset}',
        '#aif-ov .aif-link:hover{color:#3B0A78;text-decoration:underline}',
        '#aif-ov .aif-dd{width:100%;height:40px;display:flex;align-items:center;justify-content:space-between;gap:8px;padding:0 12px;border:1px solid #D1D5DB;border-radius:0;background:#fff;font:inherit;font-size:13.5px;color:#111827;text-align:left;cursor:pointer;margin:0;min-height:unset}',
        '#aif-ov .aif-dd .ph{color:#9CA3AF}',
        '#aif-ov .aif-dd:hover{border-color:#9CA3AF}',
        '#aif-ov .aif-dd[aria-expanded=true],#aif-ov .aif-dd:focus-visible{outline:2px solid #D9C7F5;border-color:#5106A7}',
        '#aif-ov .aif-dd svg{flex:none;color:#6B7280;transition:transform .15s}',
        '#aif-ov .aif-dd[aria-expanded=true] svg{transform:rotate(180deg)}',
        '#aif-ov .aif-lf{border:1px solid #D1D5DB;background:#fff}',
        '#aif-ov .aif-lf .aif-o{display:block;width:100%;text-align:left;border:0;border-bottom:1px solid #F1F2F4;border-left:3px solid transparent;background:#fff;padding:12px 16px 12px 15px;font:inherit;font-size:13px;color:#111827;cursor:pointer;margin:0;min-height:unset}',
        '#aif-ov .aif-lf .aif-o:hover,#aif-ov .aif-lf .aif-o:focus-visible{background:#F9FAFB;outline:none}',
        '#aif-ov .aif-lf .aif-o[aria-selected=true]{background:#F5F0FD;border-left-color:#5106A7;color:#3B0A78;font-weight:600}',
        '#aif-ov .aif-lf .aif-o:last-child{border-bottom:0}',
        '#aif-ov .aif-sl{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:10px 8px 10px 14px;border-bottom:1px solid #E5E7EB}',
        '#aif-ov .aif-sl .t{display:block;font-size:13.5px;color:#111827}',
        '#aif-ov .aif-sl .g{display:block;font-size:11.5px;color:#6B7280;margin-top:1px}',
        '#aif-ov .aif-sl button{width:28px;height:28px;border:0;background:none;color:#6B7280;font-size:18px;line-height:1;cursor:pointer;padding:0;min-height:unset;margin:0;flex:none}',
        '#aif-ov .aif-sl button:hover{background:#F3F4F6;color:#3B0A78}',
        '#aif-ov .aif-sl.solo{border-bottom:0}',
        '#aif-ov .aif-empty{padding:12px 14px;color:#6B7280;font-size:13px;border-bottom:1px solid #E5E7EB}',
        '#aif-ov .aif-add{display:block;width:100%;padding:11px 14px;background:#FAF7FE;border:0;color:#5106A7;font:inherit;font-size:13px;font-weight:600;text-align:left;cursor:pointer;margin:0;min-height:unset}',
        '#aif-ov .aif-add:hover,#aif-ov .aif-add[aria-expanded=true]{background:#F3EDFE}',
        '#aif-ov .bad{border-color:#B42318!important;outline:2px solid #F9D4D0}',
        '#aif-pop{position:fixed;z-index:2200;background:#fff;border:1px solid #D8DADD;border-radius:0;box-shadow:0 12px 30px rgba(17,24,39,.22);display:flex;flex-direction:column;overflow:hidden;font-size:13px;color:#111827;font-family:inherit}',
        '#aif-pop *{box-sizing:border-box}',
        '#aif-pop .hd{padding:8px;border-bottom:1px solid #F1F2F4;flex:none}',
        '#aif-pop .aif-in{width:100%;height:36px;border:1px solid #D1D5DB;border-radius:0;padding:0 12px;font:inherit;font-size:13.5px;background:#fff;min-height:unset;margin:0}',
        '#aif-pop .list{overflow-y:auto;flex:1;min-height:0}',
        '#aif-pop .aif-grp{border-bottom:1px solid #E5E7EB}',
        '#aif-pop .gh{position:sticky;top:0;z-index:1;display:flex;align-items:center;gap:10px;width:100%;text-align:left;border:0;border-bottom:1px solid #E5E7EB;background:#F3F4F6;padding:11px 16px;font:inherit;font-size:12.5px;font-weight:600;color:#374151;cursor:pointer;margin:0;min-height:unset}',
        '#aif-pop .gh:hover,#aif-pop .gh:focus-visible{background:#E9EBEF;outline:none}',
        '#aif-pop .gh .gt{flex:1}',
        '#aif-pop .gh .gl{display:inline-block;min-width:16px;color:#5106A7}',
        '#aif-pop .gh .gc{font-weight:500;color:#6B7280;white-space:nowrap}',
        '#aif-pop .gh .gc.on{font-weight:700;color:#3B0A78}',
        '#aif-pop .gh svg{flex:none;color:#6B7280;transition:transform .15s}',
        '#aif-pop .aif-grp.open .gh svg{transform:rotate(180deg)}',
        '#aif-pop .rows{display:none}',
        '#aif-pop .aif-grp.open .rows,#aif-pop.srch .rows{display:block}',
        '#aif-pop .aif-o{display:block;width:100%;text-align:left;border:0;border-bottom:1px solid #F1F2F4;border-left:3px solid transparent;background:#fff;padding:12px 16px 12px 15px;font:inherit;font-size:13px;color:#1F2937;cursor:pointer;margin:0;min-height:unset;line-height:1.35;border-radius:0}',
        '#aif-pop .aif-o:hover,#aif-pop .aif-o:focus-visible{background:#F9FAFB;outline:none}',
        '#aif-pop .aif-o .t{display:block;font-weight:500}',
        '#aif-pop .aif-o .s{display:block;font-size:12px;font-weight:400;color:#6B7280;margin-top:2px}',
        '#aif-pop .aif-o[aria-selected=true]{background:#F5F0FD;border-left-color:#5106A7;color:#3B0A78}',
        '#aif-pop .aif-o[aria-selected=true] .t{font-weight:600}',
        '#aif-pop .aif-o:last-child{border-bottom:0}',
        '#aif-pop .none{padding:10px;color:#6B7280;font-size:12.5px}',
        '#aif-pop .ft{display:flex;justify-content:space-between;align-items:center;gap:10px;padding:8px 12px;border-top:1px solid #E5E7EB;background:#F9FAFB;font-size:12px;color:#4B5563;flex:none}',
        '#aif-pop .ft button{font:inherit;cursor:pointer;margin:0;min-height:unset;width:auto}',
        '#aif-pop .ft .lk{border:0;background:none;color:#5106A7;font-size:12.5px;font-weight:600;padding:0 12px 0 0}',
        '#aif-pop .ft .done{height:28px;padding:0 12px;border:0;border-radius:0;background:#5106A7;color:#fff;font-size:12.5px;font-weight:600}',
        // Criterios en línea (AJU-13): categorías plegables con casillas, sin tener que abrir un "+".
        '#aif-ov .aif-crit{border:1px solid #D1D5DB;background:#fff}',
        '#aif-ov .aif-crit .hd{padding:8px;border-bottom:1px solid #F1F2F4}',
        '#aif-ov .aif-crit .aif-grp{border-bottom:1px solid #E5E7EB}',
        '#aif-ov .aif-crit .aif-grp:last-of-type{border-bottom:0}',
        '#aif-ov .aif-crit .gh{display:flex;align-items:center;gap:10px;width:100%;text-align:left;border:0;background:#F3F4F6;padding:11px 16px;font:inherit;font-size:12.5px;font-weight:600;color:#374151;cursor:pointer;margin:0;min-height:unset}',
        '#aif-ov .aif-crit .gh:hover{background:#E9EBEF}',
        '#aif-ov .aif-crit .gh .gt{flex:1}',
        '#aif-ov .aif-crit .gh .gl{display:inline-block;min-width:16px;color:#5106A7}',
        '#aif-ov .aif-crit .gh .gc{font-weight:500;color:#6B7280;white-space:nowrap}',
        '#aif-ov .aif-crit .gh .gc.on{font-weight:700;color:#3B0A78}',
        '#aif-ov .aif-crit .gh svg{flex:none;color:#6B7280;transition:transform .15s}',
        '#aif-ov .aif-crit .aif-grp.open .gh svg{transform:rotate(180deg)}',
        '#aif-ov .aif-crit .rows{display:none}',
        '#aif-ov .aif-crit .aif-grp.open .rows,#aif-ov .aif-crit.srch .rows{display:block}',
        '#aif-ov .aif-ck{display:flex;align-items:flex-start;gap:10px;width:100%;text-align:left;border:0;border-bottom:1px solid #F1F2F4;background:#fff;padding:10px 16px;font:inherit;font-size:13px;color:#1F2937;cursor:pointer;margin:0;min-height:unset;line-height:1.35}',
        '#aif-ov .aif-ck:hover{background:#F9FAFB}',
        '#aif-ov .aif-ck .bx{flex:none;width:18px;height:18px;margin-top:1px;border:2px solid #9CA3AF;background:#fff;display:flex;align-items:center;justify-content:center;color:#fff;font-size:12px;font-weight:700;line-height:1}',
        '#aif-ov .aif-ck[aria-checked=true]{background:#F5F0FD;color:#3B0A78;font-weight:600}',
        '#aif-ov .aif-ck[aria-checked=true] .bx{background:#5106A7;border-color:#5106A7}',
        '#aif-ov .aif-crit .none{padding:10px 16px;color:#6B7280;font-size:12.5px}',
        '#aif-ov .aif-crit .ft{display:flex;justify-content:space-between;align-items:center;padding:8px 12px;border-top:1px solid #E5E7EB;background:#F9FAFB;font-size:12px;color:#4B5563}',
        '#aif-ov .aif-crit .ft button{border:0;background:none;color:#5106A7;font:inherit;font-size:12.5px;font-weight:600;cursor:pointer;padding:0;margin:0;min-height:unset;width:auto}',
        '#aif-ov .aif-foot{display:flex;justify-content:flex-end;align-items:center;gap:14px;padding:18px 32px;border-top:1px solid #E5E7EB;background:#F9FAFB;flex:none}',
        '#aif-ov .aif-msg{font-size:12.5px;color:#92400E;margin-right:auto}',
        '#aif-ov .aif-btns{display:flex;gap:10px;flex:none}',
        '#aif-ov .aif-btn{height:38px;padding:0 20px;border:0;background:#5106A7;color:#fff;border-radius:0;font:inherit;font-size:13px;font-weight:600;cursor:pointer;width:auto;min-height:unset;margin:0}',
        '#aif-ov .aif-btn:hover:not(:disabled){background:#3B0A78}',
        '#aif-ov .aif-btn.off,#aif-ov .aif-btn:disabled{opacity:.45}',
        '#aif-ov .aif-ghost{height:38px;padding:0 18px;border:1px solid #D1D5DB;background:#fff;color:#374151;border-radius:0;font:inherit;font-size:13px;cursor:pointer;width:auto;min-height:unset;margin:0}',
        '#aif-ov .aif-done{padding:26px 28px 24px;text-align:center}',
        '#aif-ov .aif-code{font-family:ui-monospace,Consolas,monospace;font-weight:700;font-size:24px;color:#1F2937;margin:6px 0 8px}',
        '#aif-ov .aif-state{display:inline-block;background:#FEF3C7;color:#92400E;border-radius:0;font-size:11.5px;font-weight:600;padding:2px 10px;margin-left:2px}',
        '#aif-ov .aif-ok{margin:20px 0 0;text-align:left;border:1px solid #E5E7EB;border-radius:0;overflow:hidden}',
        '#aif-ov .aif-ok div{display:flex;gap:12px;padding:12px 16px;border-bottom:1px solid #F1F2F4}',
        '#aif-ov .aif-ok div:last-child{border-bottom:0}',
        '#aif-ov .aif-ok i{color:#15803D;font-style:normal;font-weight:700}',
        '@media (max-width:600px){',
        '#aif-ov{align-items:flex-end;padding:0}',
        '#aif-ov .aif-modal{width:100%;max-height:96vh;border-radius:0}',
        '#aif-ov .aif-body,#aif-ov .aif-foot{padding-left:18px;padding-right:18px}',
        '#aif-ov .aif-head{padding-left:18px}',
        '#aif-ov .aif-two{grid-template-columns:1fr}',
        '#aif-ov .aif-in,#aif-ov .aif-dd{height:44px;font-size:15px}',
        '#aif-pop .aif-o{padding:13px 14px 13px 13px}',
        '#aif-ov .aif-x{width:44px;height:44px}',
        '#aif-ov .aif-foot{flex-direction:column;align-items:stretch}',
        '#aif-ov .aif-btns{flex-direction:column-reverse}',
        '#aif-ov .aif-btn,#aif-ov .aif-ghost{height:46px;width:100%}',
        '#aif-fab{right:16px;bottom:16px}}',
    ].join('');
    document.head.appendChild(style);

    var caseId = (location.pathname.match(/\/salvia\/casos\/([^/]+)\/detalle/) || [])[1] || '';
    var root = document.createElement('div');
    root.id = 'aif-root';

    var st; // lo elegido vive aquí; el DOM se pinta a partir de ello
    var pop = null, popTrig = null, popAt = 0; // dropdown abierto, su disparador y cuándo se abrió
    function nuevoEstado() {
        var c = {};
        GRUPOS.forEach(function (g) { c[g[0]] = []; });
        return { escenario: '', criterios: c, abiertos: { generales: true }, caseId: caseId, caseLocked: !!caseId, caseLabel: null, found: [], caseAgent: '',
            supervisor: null, activador: null, personas: { sup: null, act: null }, activa: new Date().toLocaleString('es-CO', { dateStyle: 'short', timeStyle: 'short' }) };
    }
    function grupo(k) { return GRUPOS.filter(function (g) { return g[0] === k; })[0]; }
    function total() { return GRUPOS.reduce(function (n, g) { return n + st.criterios[g[0]].length; }, 0); }
    function escValor(e) { return e[0]; }

    // Carga una vez por apertura la lista de personas de los roles indicados (GET /api/v1/agents/by-role).
    function cargaPersonas(kind, roles) {
        Promise.all(roles.map(function (r) {
            return fetch('/api/v1/agents/by-role?role=' + encodeURIComponent(r[0]), { credentials: 'same-origin' })
                .then(function (x) { return x.ok ? x.json() : { agents: [] }; })
                .then(function (d) {
                    return (d.agents || []).filter(function (a) { return !a.inactive; }).map(function (a) {
                        return { id: a.icode, name: ((a.names || '') + ' ' + (a.lastNames || '')).trim() || 'Sin nombre', rol: r[1] };
                    });
                })
                .catch(function () { return []; });
        })).then(function (ls) {
            if (!st) return;
            var vistos = {}, out = [];
            ls.forEach(function (l) { l.forEach(function (p) { if (!vistos[p.id]) { vistos[p.id] = 1; out.push(p); } }); });
            out.sort(function (a, b) { return a.name.localeCompare(b.name, 'es'); });
            st.personas[kind] = out;
            if (pop && popTrig && popTrig.getAttribute('data-dd') === kind) pintaPersonas(kind, ($('aif-qp') || {}).value || '');
        });
    }
    function personaTxt(p) { return p ? p.name + ' · ' + p.rol : ''; }

    function trigger(id, kind, label) {
        return '<button type="button" class="aif-dd" id="' + id + '" data-dd="' + kind + '" aria-haspopup="listbox" aria-expanded="false"><span class="v"></span>' + CHEVRON + '</button>';
    }

    function esqueleto() {
        return '<div class="aif-modal" role="dialog" aria-modal="true" aria-labelledby="aif-ttl">' +
            '<div class="aif-head"><div><b id="aif-ttl">Alerta inminente</b><span>Riesgo a la vida o a la integridad identificado durante la atención</span></div>' +
              '<button type="button" class="aif-x" data-aif="cerrar" aria-label="Cerrar">×</button></div>' +
            '<div class="aif-body" id="aif-bd">' +
              '<div class="aif-hint"><b>Mantenga la conversación con la víctima.</b> <i>«Vamos a darle atención prioritaria. Por favor no cuelgue, seguimos en contacto mientras activamos la ayuda.»</i></div>' +
              '<div><div class="aif-lbl">Caso relacionado <span class="aif-req">*</span></div><div class="aif-sub" id="aif-csub"></div><div id="aif-case"></div></div>' +
              '<div><div class="aif-lbl">La activación procede ante la identificación de: <span class="aif-req">*</span></div>' + trigger('aif-dd-esc', 'esc') + '</div>' +
              '<div><div class="aif-lbl">a. Actores involucrados en la alerta</div>' +
                '<div class="aif-two">' +
                  '<div><label for="aif-dd-sup">Supervisor o supervisora <span class="aif-req">*</span></label>' + trigger('aif-dd-sup', 'sup') + '</div>' +
                  '<div><label for="aif-dd-act">Agente activador (dupla de apoyo) <span class="aif-req">*</span></label>' + trigger('aif-dd-act', 'act') + '</div>' +
                '</div></div>' +
              '<div><div class="aif-lbl">Criterios de alerta inminente <span class="aif-req">*</span></div>' +
                '<div class="aif-sub">Marque todos los criterios que aplican. Puede elegir uno o varios.</div>' +
                '<div class="aif-crit" id="aif-lf">' + criteriosHTML() + '</div></div>' +
              '<div><label class="aif-lbl" for="aif-obs" style="display:block">Observación</label>' +
                '<textarea id="aif-obs" rows="3" class="aif-in" maxlength="2000" placeholder="Qué está pasando ahora, dónde está la víctima, con quién..."></textarea></div>' +
            '</div>' +
            '<div class="aif-foot"><span class="aif-msg" id="aif-msg"></span>' +
              '<div class="aif-btns"><button type="button" class="aif-ghost" data-aif="cerrar">Cancelar</button><button type="button" class="aif-btn off" id="aif-send" data-aif="enviar">Enviar alerta</button></div></div></div>';
    }

    function setTrig(id, text, placeholder) {
        $(id).querySelector('.v').innerHTML = text ? esc(text) : '<span class="ph">' + esc(placeholder) + '</span>';
    }

    // Qué falta para poder enviar: [clave, elemento]. Se marca solo al intentar enviar, no mientras se escribe.
    function faltantes() {
        var f = [];
        if (!st.caseId) f.push(['caso', $('aif-dd-case') || $('aif-case')]);
        if (!st.escenario) f.push(['esc', $('aif-dd-esc')]);
        if (!st.supervisor) f.push(['sup', $('aif-dd-sup')]);
        if (!st.activador) f.push(['act', $('aif-dd-act')]);
        if (!total()) f.push(['crit', $('aif-lf')]);
        return f;
    }

    // Criterios en línea: buscador, una sección plegable por categoría con casillas y un pie con el total.
    function criteriosHTML() {
        return '<div class="hd"><input type="search" class="aif-in" id="aif-q" placeholder="Buscar criterio…" aria-label="Buscar criterio" autocomplete="off"></div>' +
            GRUPOS.map(function (g) {
                return '<div class="aif-grp" data-grp="' + g[0] + '"><button type="button" class="gh" data-gh="' + g[0] + '" aria-expanded="false">' +
                    '<span class="gt"><span class="gl">' + g[2].charAt(0) + '.</span>' + esc(g[2].slice(3)) + '</span><span class="gc"></span>' + CHEVRON + '</button><div class="rows">' +
                    g[3].map(function (t, i) {
                        return '<button type="button" role="checkbox" class="aif-ck" data-g="' + g[0] + '" data-i="' + i + '" data-t="' + esc(norm(t)) + '" aria-checked="false"><span class="bx">✓</span><span>' + esc(t) + '</span></button>';
                    }).join('') + '</div></div>';
            }).join('') + '<div class="none" id="aif-none" style="display:none">Ningún criterio coincide.</div>' +
            '<div class="ft"><span id="aif-ftc"></span><button type="button" data-aif="limpiar">Quitar todos</button></div>';
    }
    function syncCriterios() {
        all('#aif-lf .aif-ck').forEach(function (b) {
            var g = b.getAttribute('data-g'), t = grupo(g)[3][+b.getAttribute('data-i')];
            b.setAttribute('aria-checked', st.criterios[g].indexOf(t) >= 0 ? 'true' : 'false');
        });
        GRUPOS.forEach(function (g) {
            var box = document.querySelector('#aif-lf [data-grp="' + g[0] + '"]');
            if (!box) return;
            var n = st.criterios[g[0]].length, abierta = !!st.abiertos[g[0]];
            box.classList.toggle('open', abierta);
            box.querySelector('.gh').setAttribute('aria-expanded', abierta ? 'true' : 'false');
            var gc = box.querySelector('.gc');
            gc.textContent = n ? n + ' de ' + g[3].length + ' marcados' : g[3].length + ' opciones';
            gc.className = 'gc' + (n ? ' on' : '');
        });
        var ft = $('aif-ftc');
        if (ft) ft.textContent = total() ? total() + ' criterio' + (total() === 1 ? '' : 's') + ' marcado' + (total() === 1 ? '' : 's') : 'Ningún criterio marcado';
    }

    // Repinta lo que depende del estado: textos de los dropdowns, criterios marcados y botón de envío.
    function refresh() {
        var esc0 = ESCENARIOS.filter(function (e) { return escValor(e) === st.escenario; })[0];
        setTrig('aif-dd-esc', esc0 ? escValor(esc0) : '', 'Seleccione la situación…');
        setTrig('aif-dd-sup', personaTxt(st.supervisor), 'Seleccione el supervisor…');
        setTrig('aif-dd-act', personaTxt(st.activador), 'Seleccione el agente…');
        syncCriterios();
        var f = faltantes();
        all('#aif-ov .bad').forEach(function (el) { if (!f.some(function (x) { return x[1] === el; })) el.classList.remove('bad'); });
        $('aif-send').classList.toggle('off', f.length > 0);
    }

    // ---- dropdown flotante (fixed, fuera del scroll del modal para que no se recorte) ----
    function cierraDD() {
        if (pop) { pop.remove(); pop = null; }
        if (popTrig) { popTrig.setAttribute('aria-expanded', 'false'); popTrig = null; }
    }
    function opcion(data, selected, title, sub) {
        return '<button type="button" role="option" class="aif-o" ' + data + ' aria-selected="' + selected + '"><span class="t">' + esc(title) + '</span>' + (sub ? '<span class="s">' + esc(sub) + '</span>' : '') + '</button>';
    }
    function contenidoDD(kind) {
        if (kind === 'esc') return '<div class="list">' + ESCENARIOS.map(function (e, i) { return opcion('data-pick="esc" data-i="' + i + '"', st.escenario === e[0], e[1], e[2]); }).join('') + '</div>';
        if (kind === 'case') return '<div class="hd"><input type="search" class="aif-in" id="aif-qc" placeholder="Nombre, documento o teléfono…" aria-label="Buscar caso" autocomplete="off"></div><div class="list" id="aif-clist"><div class="none">Escriba al menos 2 caracteres para buscar.</div></div>';
        // sup / act: lista de personas con buscador por nombre.
        return '<div class="hd"><input type="search" class="aif-in" id="aif-qp" placeholder="Buscar por nombre…" aria-label="Buscar persona" autocomplete="off"></div><div class="list" id="aif-plist"></div>';
    }
    function pintaPersonas(kind, q) {
        var box = $('aif-plist');
        if (!box) return;
        var ls = st.personas[kind];
        if (!ls) { box.innerHTML = '<div class="none">Cargando…</div>'; return; }
        var nq = norm(q.trim()), sel = kind === 'sup' ? st.supervisor : st.activador;
        var vis = ls.filter(function (p) { return !nq || norm(p.name).indexOf(nq) >= 0; });
        box.innerHTML = vis.length ? vis.map(function (p) {
            return opcion('data-pick="' + kind + '" data-v="' + esc(p.id) + '"', !!(sel && sel.id === p.id), p.name, p.rol);
        }).join('') : '<div class="none">' + (ls.length ? 'Nadie coincide con la búsqueda.' : 'No hay personas disponibles.') + '</div>';
    }
    function abrirDD(kind, trig) {
        cierraDD();
        trig.scrollIntoView({ block: 'nearest' });
        var p = document.createElement('div');
        p.id = 'aif-pop';
        p.setAttribute('role', 'listbox');
        p.innerHTML = contenidoDD(kind);
        $('aif-ov').appendChild(p);
        if (kind === 'sup' || kind === 'act') pintaPersonas(kind, '');
        var r = trig.getBoundingClientRect(), below = window.innerHeight - r.bottom - 12, above = r.top - 12;
        p.style.left = r.left + 'px';
        p.style.width = r.width + 'px';
        if (below >= 240 || below >= above) { p.style.top = (r.bottom + 4) + 'px'; p.style.maxHeight = Math.min(360, below) + 'px'; }
        else { p.style.bottom = (window.innerHeight - r.top + 4) + 'px'; p.style.maxHeight = Math.min(360, above) + 'px'; }
        trig.setAttribute('aria-expanded', 'true');
        pop = p; popTrig = trig; popAt = Date.now();
        var f = p.querySelector('input[type=search]') || p.querySelector('.aif-o[aria-selected=true]') || p.querySelector('.aif-o');
        if (f) f.focus();
    }
    // Al buscar se muestran abiertas todas las categorías con coincidencias.
    function filtra(q) {
        var box = $('aif-lf');
        q = norm(q.trim());
        var hay = false;
        box.classList.toggle('srch', !!q);
        GRUPOS.forEach(function (g) {
            var vis = 0;
            all('.aif-ck[data-g="' + g[0] + '"]', box).forEach(function (b) {
                var ok = !q || b.getAttribute('data-t').indexOf(q) >= 0;
                b.style.display = ok ? '' : 'none';
                if (ok) vis++;
            });
            box.querySelector('[data-grp="' + g[0] + '"]').style.display = vis ? '' : 'none';
            if (vis) hay = true;
        });
        $('aif-none').style.display = hay ? 'none' : '';
    }

    function cerrar() {
        cierraDD();
        var ov = $('aif-ov');
        if (ov) { ov.remove(); document.removeEventListener('keydown', onKey); var f = $('aif-fab'); if (f) f.focus(); }
    }
    function onKey(e) {
        if (e.key === 'Escape') {
            if (pop) { var t = popTrig; cierraDD(); if (t) t.focus(); e.stopPropagation(); return; }
            // Sin dropdown abierto, Escape solo cierra si no hay nada elegido: no se debe perder lo diligenciado.
            if (st && !total() && !st.escenario) cerrar();
            return;
        }
        if (pop && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
            var os = all('.aif-o', pop).filter(function (b) { return b.offsetParent !== null; }), i = os.indexOf(document.activeElement);
            var n = e.key === 'ArrowDown' ? Math.min(os.length - 1, i + 1) : Math.max(0, i - 1);
            if (os[n]) os[n].focus();
            e.preventDefault();
        } else if (!pop && e.key === 'ArrowDown' && document.activeElement && document.activeElement.hasAttribute('data-dd')) {
            document.activeElement.click();
            e.preventDefault();
        }
    }

    // Trae los datos del caso en el que se levanta la alerta (nombre, documento y agente) para mostrarlos.
    function prefill(id) {
        fetch('/api/v1/casos/' + encodeURIComponent(id) + '/info-completa', { credentials: 'same-origin' })
            .then(function (r) { return r.ok ? r.json() : Promise.reject(); })
            .then(function (c) {
                if (!$('aif-case') || st.caseId !== id) return; // se cambió de caso mientras cargaba
                var v = c.victima || {};
                var nombre = ((v.nombres || '') + ' ' + (v.apellidos || '')).trim();
                st.caseAgent = (c.encabezado || {}).agenteAsignado || st.caseAgent;
                st.caseLabel = { name: nombre, doc: v.numeroDocumento || '', phone: (c.contacto || {}).telefonoContacto || '', agent: st.caseAgent };
                pintaCaso();
            })
            .catch(function () {});
    }

    function detalleCaso(l) {
        return [l.doc ? 'Doc. ' + l.doc : '', l.phone ? 'Tel. ' + l.phone : '', l.agent ? 'Agente: ' + l.agent : ''].filter(Boolean).join(' · ') || 'Caso asociado';
    }

    // Sin caso elegido se muestra el buscador; con caso, una fila con sus datos (con × salvo que la alerta se levante dentro del caso).
    function pintaCaso() {
        var box = $('aif-case');
        if (!st.caseId) {
            box.innerHTML = '<button type="button" class="aif-dd" id="aif-dd-case" data-dd="case" aria-haspopup="listbox" aria-expanded="false"><span class="v"><span class="ph">Buscar por nombre, documento o teléfono…</span></span>' + CHEVRON + '</button>';
            return;
        }
        var l = st.caseLabel;
        box.innerHTML = '<div class="aif-lf"><div class="aif-sl solo"><span><span class="t">' + esc(l ? (l.name || 'Caso seleccionado') : 'Caso actual') + '</span><span class="g">' + esc(l ? detalleCaso(l) : 'Cargando datos…') + '</span></span>' +
            (st.caseLocked ? '' : '<button type="button" data-aif="quitarcaso" aria-label="Quitar el caso">×</button>') + '</div></div>';
    }

    // Búsqueda de casos con el listado existente (/api/v1/cases/list); el retraso evita una consulta por cada tecla.
    var qTimer = null, qSeq = 0;
    function buscaCasos(q) {
        clearTimeout(qTimer);
        var box = $('aif-clist');
        if (!box) return;
        q = q.trim();
        if (q.length < 2) { box.innerHTML = '<div class="none">Escriba al menos 2 caracteres para buscar.</div>'; return; }
        box.innerHTML = '<div class="none">Buscando…</div>';
        var seq = ++qSeq;
        qTimer = setTimeout(function () {
            fetch('/api/v1/cases/list?search=' + encodeURIComponent(q) + '&page_size=8&page=1', { credentials: 'same-origin' })
                .then(function (r) { return r.ok ? r.json() : Promise.reject(); })
                .then(function (d) {
                    if (seq !== qSeq || !$('aif-clist')) return;
                    st.found = d.cases || [];
                    $('aif-clist').innerHTML = st.found.length ? st.found.map(function (c, i) {
                        var l = { doc: c.docNumber, phone: c.victimPhone, agent: ((c.ownerNames || '') + ' ' + (c.ownerLastNames || '')).trim() };
                        return opcion('data-case="' + i + '"', false, ((c.names || '') + ' ' + (c.lastNames || '')).trim() || 'Sin nombre', detalleCaso(l));
                    }).join('') : '<div class="none">No se encontraron casos.</div>';
                })
                .catch(function () { if (seq === qSeq && $('aif-clist')) $('aif-clist').innerHTML = '<div class="none">No se pudo buscar. Intente de nuevo.</div>'; });
        }, 300);
    }

    function abrir() {
        st = nuevoEstado();
        var ov = document.createElement('div');
        ov.id = 'aif-ov';
        ov.innerHTML = esqueleto();
        root.appendChild(ov);
        document.addEventListener('keydown', onKey);
        // Al desplazar el modal se cierra el dropdown; el margen evita que lo cierre el scroll de su propia apertura.
        $('aif-bd').addEventListener('scroll', function () { if (Date.now() - popAt > 300) cierraDD(); });
        $('aif-csub').textContent = st.caseLocked ? 'La alerta quedará anotada en este caso.' : 'Toda alerta pertenece a un caso: búsquelo por nombre, documento o teléfono.';
        pintaCaso();
        refresh();
        cargaPersonas('sup', ROLES_SUPERVISOR);
        cargaPersonas('act', ROLES_ACTIVADOR);
        if (st.caseId) prefill(st.caseId);
        if (!st.caseId) { var tc = $('aif-dd-case'); if (tc) tc.focus(); }
    }

    function enviar() {
        var f = faltantes();
        if (f.length) { // se marcan los campos pendientes en vez de explicar en el pie
            all('#aif-ov .bad').forEach(function (el) { el.classList.remove('bad'); });
            f.forEach(function (x) { x[1].classList.add('bad'); });
            f[0][1].scrollIntoView({ block: 'center' });
            if (f[0][1].focus) f[0][1].focus();
            return;
        }
        var btn = $('aif-send'), txt = btn.textContent;
        btn.disabled = true;
        btn.textContent = 'Enviando…';
        $('aif-msg').textContent = '';
        var body = {
            caseId: st.caseId, caseAgentName: st.caseAgent, scenario: st.escenario, observation: $('aif-obs').value, criteria: st.criterios,
            supervisorId: st.supervisor.id, supervisorName: st.supervisor.name,
            activatorId: st.activador.id, activatorName: st.activador.name, activatorRole: st.activador.rol,
        };
        fetch('/api/v1/imminent-alerts', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
            .then(function (r) { return r.json().then(function (j) { return { ok: r.ok, j: j }; }); })
            .then(function (res) {
                if (!res.ok) { $('aif-msg').textContent = res.j.error || 'No se pudo enviar la alerta.'; btn.disabled = false; btn.textContent = txt; return; }
                var a = res.j;
                cierraDD();
                document.querySelector('#aif-ov .aif-modal').innerHTML =
                    '<div class="aif-head"><div><b>Alerta inminente</b><span>Alerta registrada</span></div><button type="button" class="aif-x" data-aif="cerrar" aria-label="Cerrar">×</button></div>' +
                    '<div class="aif-body"><div class="aif-done"><div style="color:#6B7280">Alerta registrada en el caso</div>' +
                    (a.code ? '<div class="aif-code">' + esc(a.code) + '</div>' : '<div class="aif-code">Registrada</div>') + '<div><span class="aif-state">Riesgo inminente</span></div>' +
                    '<div class="aif-ok"><div><i>✓</i><span>El formulario quedó guardado en el caso con los criterios, la observación y los actores involucrados.</span></div>' +
                    '<div><i>✓</i><span>Usted continúa en contacto con la víctima y puede seguir la atención cuando sea posible.</span></div></div>' +
                    '<button type="button" class="aif-btn" style="background:#5106A7;margin-top:22px;height:38px;padding:0 20px" data-aif="cerrar">Volver a la atención con la víctima</button></div></div>';
                window.dispatchEvent(new CustomEvent('alerta-inminente:creada', { detail: a }));
            })
            .catch(function () { $('aif-msg').textContent = 'No se pudo enviar la alerta. Intente de nuevo; si continúa, avise a soporte.'; btn.disabled = false; btn.textContent = txt; });
    }

    root.addEventListener('click', function (e) {
        var t = e.target.closest && e.target.closest('[data-aif],[data-dd],[data-pick],[data-g],[data-gh],[data-case]');
        // Un clic fuera del dropdown abierto lo cierra.
        if (pop && !(e.target.closest && (e.target.closest('#aif-pop') || e.target.closest('[data-dd]')))) cierraDD();
        if (!t) return;
        if (t.hasAttribute('data-dd')) {
            if (popTrig === t) cierraDD(); else abrirDD(t.getAttribute('data-dd'), t);
            return;
        }
        if (t.hasAttribute('data-pick')) {
            var tr = popTrig, pk = t.getAttribute('data-pick');
            if (pk === 'esc') st.escenario = escValor(ESCENARIOS[+t.getAttribute('data-i')]);
            else {
                var pid = t.getAttribute('data-v'), per = (st.personas[pk] || []).filter(function (p) { return p.id === pid; })[0] || null;
                if (pk === 'sup') st.supervisor = per; else st.activador = per;
            }
            cierraDD(); refresh(); if (tr) tr.focus();
            return;
        }
        if (t.hasAttribute('data-case')) { // elegir el caso al que pertenece la alerta
            var cs = st.found[+t.getAttribute('data-case')];
            st.caseId = cs.i_code;
            st.caseLabel = { name: ((cs.names || '') + ' ' + (cs.lastNames || '')).trim(), doc: cs.docNumber || '', phone: cs.victimPhone || '', agent: ((cs.ownerNames || '') + ' ' + (cs.ownerLastNames || '')).trim() };
            st.caseAgent = st.caseLabel.agent;
            cierraDD(); pintaCaso(); refresh(); prefill(st.caseId);
            return;
        }
        if (t.hasAttribute('data-gh')) { // plegar o desplegar una categoría
            var gk = t.getAttribute('data-gh');
            st.abiertos[gk] = !st.abiertos[gk];
            syncCriterios();
            return;
        }
        if (t.hasAttribute('data-g')) { // marcar o desmarcar un criterio (se pueden marcar varios)
            var g = t.getAttribute('data-g'), v = grupo(g)[3][+t.getAttribute('data-i')], arr = st.criterios[g], i = arr.indexOf(v);
            if (i >= 0) arr.splice(i, 1); else arr.push(v);
            refresh();
            return;
        }
        var a = t.getAttribute('data-aif');
        if (a === 'cerrar') cerrar();
        else if (a === 'enviar') enviar();
        else if (a === 'limpiar') { GRUPOS.forEach(function (g2) { st.criterios[g2[0]] = []; }); refresh(); }
        else if (a === 'quitarcaso') { st.caseId = ''; st.caseLabel = null; st.caseAgent = ''; pintaCaso(); refresh(); }
    });
    root.addEventListener('input', function (e) {
        if (!st) return;
        if (e.target.id === 'aif-q') { filtra(e.target.value); return; }
        if (e.target.id === 'aif-qp') { if (popTrig) pintaPersonas(popTrig.getAttribute('data-dd'), e.target.value); return; }
        if (e.target.id === 'aif-qc') { buscaCasos(e.target.value); return; }
        if ($('aif-send')) refresh();
    });

    // El <body> arranca oculto hasta que la página monta su app: se espera para no mostrar el botón sobre una pantalla en blanco.
    var intentos = 0;
    (function montar() {
        if (document.body && document.body.style.display === 'none' && intentos++ < 100) return setTimeout(montar, 300);
        var fab = document.createElement('button');
        fab.id = 'aif-fab';
        fab.type = 'button';
        fab.title = 'Levanta una alerta de riesgo a la vida o a la integridad';
        fab.innerHTML = '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3 2.5 20h19L12 3z"/><path d="M12 10v4.5M12 17.5v.01"/></svg>Alerta inminente';
        fab.addEventListener('click', abrir);
        root.appendChild(fab);
        document.documentElement.appendChild(root);
    })();
})();
