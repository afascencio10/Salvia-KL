/**
 * Catálogos del formulario de seguimiento V.4.
 * Las preguntas no traen opciones en la base: leen formState con las rutas
 * que dejó el seed (hasEntidades, currentEntities, identEntidades, statesColombia).
 */
(function () {
    var IDENT_GROUP = '2bda4735-3927-4634-a666-c7f97949be0a';
    var SUG_GROUP = '9986b564-d325-4e7c-bb92-7c3aa28af0fc';
    var Q_ENTIDADES_SEL = '533d2140-9070-44b8-b58f-750088837dd3';
    var NIVEL_NACIONAL = '__nacional__';
    var NIVEL_DEPARTAMENTAL = '__departamental__';
    var Q_IDENT = {
        sector: '55faf667-6ea2-40ff-871d-3321cd2e1f31',
        depto: '7bc62f4c-f2d9-4900-b356-0ef6751e9351',
        municipio: 'ce975302-ed4e-4451-a18f-3ca9322417f5',
        ciudad: '1f5a960c-0fb6-4e6a-9afd-330b7b539630',
        entidad: '34a1fdb4-5876-4a51-ba04-5c1c169dbcf8',
        otra: 'e64c1a56-ff30-431d-8dd4-f98ccd4bff39',
    };
    var Q_SUG = {
        sector: 'dc00b15f-a367-4585-8662-6131b8fce04c',
        depto: '21c6e7ff-5085-4f6a-8dab-1451cd7e35b9',
        municipio: '32d05c77-0ee6-4934-86e6-1779722636b3',
        ciudad: '0c82a3a2-8de9-47ec-88b5-8ecd3aa18505',
        entidad: '30a0eab2-0cdc-4118-9c2c-86b86a9c69e5',
        otra: 'dd07da2b-7c3d-4896-b281-e399718c07ca',
    };
    var BARRERAS = {
        '52387e43-9d64-412d-83b5-b2b6cbbf02c8': {
            bucket: 'ident',
            sector: 'b1f1e669-24e7-40d6-ad7c-d3f8a2ee0459',
            depto: 'b0a00008-defe-49f0-892b-cf67e337bafd',
            municipio: '17bbe2a5-257f-4d88-8500-a54758414494',
        },
        'c3561d3f-f207-4541-80b8-a323dce70f90': {
            bucket: 'seg',
            sector: '42efd290-27c5-4300-830d-1cce352a585e',
            depto: 'df74f0d3-1685-4fde-9d42-57e997b12bef',
            municipio: '4ecd6ef7-81ae-4854-bac6-230637437813',
        },
    };
    var SECTOR_BARRERA = {
        salud: 'salud', justicia: 'justicia', proteccion: 'proteccion',
        he: 'salud', js: 'justicia', pt: 'proteccion',
    };

    function answerValue(entry, questionId) {
        var found = (entry.answers || []).find(function (a) { return a.questionId === questionId; });
        return found ? (found.value || '') : '';
    }

    function codigoDepartamento(vm, deptId) {
        var list = (vm.formState && vm.formState.identDepartamentos) || [];
        var found = list.find(function (d) { return String(d.value) === String(deptId); });
        if (!found || !found.code) return '';
        var code = String(found.code).trim();
        if (code.length === 1) code = '0' + code;
        return code.length >= 2 ? code.slice(0, 2) : '';
    }

    // Nacional se consulta con 00000000. Departamental, con el código DANE
    // y seis ceros. Municipal sigue siendo el DIVIPOLA de la ciudad.
    function townCodeIdent(vm, dept, municipio, ciudad) {
        if (dept === NIVEL_NACIONAL) return '00000000';
        if (municipio === NIVEL_DEPARTAMENTAL) {
            var code = codigoDepartamento(vm, dept);
            return code ? code + '000000' : '';
        }
        return ciudad;
    }

    function citiesOf(vm, departmentId) {
        return (vm.allCities || [])
            .filter(function (c) { return String(c.departmentId) === String(departmentId); })
            .map(function (c) { return { label: c.label, value: String(c.value) }; });
    }

    function slot(list, index) {
        while (list.length <= index) {
            list.push({ municipios: [], ciudades: [], entidades: [], obligaciones: [] });
        }
        return list[index];
    }

    function changed(vm, key, value, ready) {
        if (ready === false) return false;
        if (vm._v4cache[key] !== undefined && String(vm._v4cache[key]) === String(value)) return false;
        vm._v4cache[key] = value;
        return true;
    }

    function ensure(vm) {
        var fs = vm.formState;
        if (!fs.identEntidades) fs.identEntidades = [];
        if (!fs.identSugeridas) fs.identSugeridas = [];
        if (!fs.identDepartamentos) fs.identDepartamentos = [];
        if (!fs.entidadesConocidas) fs.entidadesConocidas = [];
        if (!fs.ident) fs.ident = { barrera: [] };
        if (!fs.seg) fs.seg = { barrera: [] };
        if (!fs.ident.barrera) fs.ident.barrera = [];
        if (!fs.seg.barrera) fs.seg.barrera = [];
        if (!fs.entidadesEnSeguimiento) fs.entidadesEnSeguimiento = [];
        if (fs.canReassignLow == null) fs.canReassignLow = '';
        if (fs.psicoRemisionState == null) fs.psicoRemisionState = '';
        if (fs.sugerirMedidas == null) fs.sugerirMedidas = '';
        if (!vm._v4cache) vm._v4cache = {};
    }

    var Q_PROTECTORES = '44b5dfcf-6006-4bfc-8014-1a273167ca49';
    var Q_EXTREMOS = '3886b772-0141-48d1-ae72-b0ec8e57f007';
    var Q_PSICO = 'a1df7e02-a0d1-45e9-a779-f1c6860dc5b4';

    function countedValues(csv) {
        return String(csv || '').split(',').map(function (v) { return v.trim(); }).filter(function (v) {
            return v && v !== 'ninguna' && v !== 'ninguno';
        });
    }

    function directValue(payload, questionId) {
        var direct = (payload && payload.answers && payload.answers.directAnswers) || [];
        var found = direct.find(function (a) { return a.questionId === questionId; });
        return found ? (found.value || '') : '';
    }

    // La confirmación de riesgo bajo solo aparece con el caso en nivel 3 o más,
    // tres protectores o más y ningún factor extremo. «Ninguna» no cuenta.
    function updateReasignacionBaja(vm, payload) {
        var level = Number(vm.victimInfo && vm.victimInfo.riskLevel) || 0;
        var protectores = countedValues(directValue(payload, Q_PROTECTORES));
        var extremos = countedValues(directValue(payload, Q_EXTREMOS));
        vm.formState.canReassignLow = (level >= 3 && extremos.length === 0 && protectores.length >= 3) ? 'true' : '';
        vm.formState.sugerirMedidas = extremos.length > 0 ? 'true' : '';
    }

    // La misma cuenta que v4PsicoAplica: poblacion es obligatorio y vale 0.
    // Conducta suicida vale 3, interseccionalidad 2 y el resto 1. El mínimo es 3.
    function updatePsicoApto(vm, payload) {
        var selected = String(directValue(payload, Q_PSICO) || '').split(',').map(function (v) {
            return v.trim();
        }).filter(Boolean);
        if (selected.length === 0) {
            vm.formState.psicoRemisionState = '';
            return;
        }
        var scores = { poblacion: 0, suicida: 3, temor: 1, inter: 2, territorio: 1, sin_acceso: 1, naturalizacion: 1 };
        var points = selected.reduce(function (sum, v) { return sum + (scores[v] || 0); }, 0);
        var cumple = selected.indexOf('poblacion') !== -1 && points >= 3;
        vm.formState.psicoRemisionState = cumple ? 'Remisión: SI cumple' : 'Remisión: NO cumple';
    }

    function sedesDe(alcance, sector) {
        return fetch('/api/v1/entity-branches?town_code=' + encodeURIComponent(alcance) + '&sector=' + encodeURIComponent(sector))
            .then(function (r) { return r.json(); })
            .then(function (branches) { return Array.isArray(branches) ? branches : []; })
            .catch(function () { return []; });
    }

    // «Otra» no tiene el sector de las alcaldías. Se piden los dos catálogos
    // y se juntan: las sedes ya creadas en Otra y las de Otras instituciones.
    function sectoresDeEntidad(sector) {
        if (sector === 'otra') return ['otra', 'otras_instituciones'];
        return [sector];
    }

    function opcionesDeSedes(listas) {
        var seen = {};
        var opciones = [];
        listas.forEach(function (branches) {
            branches.forEach(function (b) {
                var id = b && b.id != null ? String(b.id) : '';
                if (!id || seen[id]) return;
                seen[id] = true;
                opciones.push({ label: b.name, value: id });
            });
        });
        opciones.sort(function (a, b) {
            return String(a.label).localeCompare(String(b.label), 'es');
        });
        opciones.push({ value: 'otra', label: 'Otra' });
        return opciones;
    }

    function knownEntities(formState) {
        var seen = {};
        var list = [];
        function add(value, label) {
            if (!value || seen[value]) return;
            seen[value] = true;
            list.push({ value: String(value), label: label || String(value) });
        }
        (formState.currentEntities || []).forEach(function (e) {
            add(e.entityBranchId, e.nombre);
        });
        (formState._identLabels || []).forEach(function (item) {
            add(item.value, item.label);
        });
        formState.entidadesConocidas = list;
    }

    function attachCase(formState, barriers) {
        var list = barriers || [];
        formState.hasEntidades = (formState.currentEntities || []).length > 0 ? 'true' : '';
        (formState.currentEntities || []).forEach(function (entity) {
            var obligations = entity.obligaciones || entity.obligacionesPendientes || [];
            entity.obligaciones = obligations;
            var mine = list.filter(function (b) {
                return b.entityBranchId != null && String(b.entityBranchId) === String(entity.entityBranchId);
            }).map(function (b) {
                return { value: b.id, label: b.barrierName };
            });
            entity.barreras = mine;
            entity.hasBarriers = mine.length > 0 ? 'true' : '';
            entity.label = entity.nombre || entity.label || '';
            if (entity.entityCaseId) entity.value = String(entity.entityCaseId);
        });
        if (!formState.entidadesEnSeguimiento) formState.entidadesEnSeguimiento = [];
        knownEntities(formState);
    }

    // El selector sigue leyendo currentEntities. Las fichas solo muestran
    // las marcadas, en el orden del CSV, y reutilizan el mismo objeto
    // (obligaciones, barreras y hasBarriers).
    function updateEntidadesEnSeguimiento(vm, payload) {
        var fs = vm.formState;
        var direct = (payload && payload.answers && payload.answers.directAnswers) || [];
        var found = direct.find(function (a) { return a.questionId === Q_ENTIDADES_SEL; });
        var ids = found && found.value
            ? String(found.value).split(',').map(function (v) { return v.trim(); }).filter(Boolean)
            : [];
        var byId = {};
        (fs.currentEntities || []).forEach(function (entity) {
            if (entity && entity.value != null && entity.value !== '') byId[String(entity.value)] = entity;
        });
        var next = [];
        var seen = {};
        ids.forEach(function (id) {
            if (seen[id] || !byId[id]) return;
            seen[id] = true;
            next.push(byId[id]);
        });
        fs.entidadesEnSeguimiento = next;
    }

    function updateIdent(vm, entries, cfg) {
        cfg = cfg || { listName: 'identEntidades', q: Q_IDENT, keyPrefix: 'ident', collectLabels: true };
        var fs = vm.formState;
        if (!fs[cfg.listName]) fs[cfg.listName] = [];
        var labels = [];
        entries.forEach(function (entry, idx) {
            var row = slot(fs[cfg.listName], idx);
            var dept = answerValue(entry, cfg.q.depto);
            var city = answerValue(entry, cfg.q.municipio);
            var town = answerValue(entry, cfg.q.ciudad);
            var sector = answerValue(entry, cfg.q.sector);
            var entidad = answerValue(entry, cfg.q.entidad);
            var otra = answerValue(entry, cfg.q.otra);
            var key = cfg.keyPrefix + ':' + (entry.id || idx);
            var citiesReady = !dept || dept === NIVEL_NACIONAL || (vm.allCities || []).length > 0;
            var alcance = townCodeIdent(vm, dept, city, town);

            if (changed(vm, key + ':d', dept, citiesReady)) {
                if (!dept || dept === NIVEL_NACIONAL) {
                    row.municipios = [];
                } else {
                    row.municipios = [{ value: NIVEL_DEPARTAMENTAL, label: 'Entidad departamental' }]
                        .concat(citiesOf(vm, dept));
                }
            }
            if (changed(vm, key + ':c', city)) {
                row.ciudades = [];
                if (city && city !== NIVEL_DEPARTAMENTAL) {
                    fetch('/api/v1/locations/towns?city_id=' + encodeURIComponent(city))
                        .then(function (r) { return r.json(); })
                        .then(function (towns) { row.ciudades = Array.isArray(towns) ? towns : []; })
                        .catch(function () { row.ciudades = []; });
                }
            }
            if (changed(vm, key + ':e', alcance + '|' + sector)) {
                row.entidades = [];
                if (alcance && sector) {
                    var pedido = alcance + '|' + sector;
                    Promise.all(sectoresDeEntidad(sector).map(function (s) { return sedesDe(alcance, s); }))
                        .then(function (listas) {
                            if (vm._v4cache[key + ':e'] !== pedido) return;
                            row.entidades = opcionesDeSedes(listas);
                            knownEntities(fs);
                        });
                } else {
                    row.entidades = [{ value: 'otra', label: 'Otra' }];
                }
            }
            if (changed(vm, key + ':o', entidad)) {
                row.obligaciones = [];
                if (entidad === 'otra') {
                    row.obligaciones = [{ value: 'otra', label: 'Otra' }];
                } else if (entidad) {
                    fetch('/api/v1/entity-branches/' + encodeURIComponent(entidad) + '/obligations')
                        .then(function (r) { return r.json(); })
                        .then(function (opts) { row.obligaciones = Array.isArray(opts) ? opts : []; })
                        .catch(function () { row.obligaciones = []; });
                }
            }
            if (!cfg.collectLabels) return;
            if (entidad === 'otra' && otra) {
                labels.push({ value: otra, label: otra });
            } else if (entidad && entidad !== 'otra') {
                var opt = (row.entidades || []).find(function (o) { return String(o.value) === String(entidad); });
                labels.push({ value: String(entidad), label: opt ? opt.label : String(entidad) });
            }
        });
        if (!cfg.collectLabels) return;
        fs._identLabels = labels;
        knownEntities(fs);
    }

    function updateBarrier(vm, cfg, entries) {
        var bucket = cfg.bucket === 'ident' ? vm.formState.ident.barrera : vm.formState.seg.barrera;
        entries.forEach(function (entry) {
            var idx = Math.max(0, (entry.iteration || 1) - 1);
            var row = slot(bucket, idx);
            var dept = answerValue(entry, cfg.depto);
            var key = cfg.bucket + ':' + (entry.id || idx);
            var ready = !dept || (vm.allCities || []).length > 0;
            if (changed(vm, key, dept, ready)) {
                row.municipios = dept ? citiesOf(vm, dept) : [];
            }
        });
    }

    function dosDigitos(code) {
        code = String(code || '').trim();
        if (code.length === 1) code = '0' + code;
        return code.length >= 2 ? code.slice(0, 2) : '';
    }

    function departamentoIdPorCodigo(formState, code) {
        var want = dosDigitos(code);
        if (!want) return '';
        var lists = [formState.statesColombia, formState.identDepartamentos];
        for (var i = 0; i < lists.length; i++) {
            var found = (lists[i] || []).find(function (d) { return dosDigitos(d.code) === want; });
            if (found && found.value && found.value !== NIVEL_NACIONAL) return String(found.value);
        }
        return '';
    }

    // La sede nacional no tiene territorio. La departamental solo tiene
    // departamento. La municipal trae el departamento y la ciudad del join.
    function territorioSede(formState, entity) {
        var town = String(entity.townCode || '').trim();
        var depto = String(entity.departmentId || '').trim();
        var ciudad = String(entity.cityId || '').trim();
        if (!town || town === '00000000') return { depto: '', municipio: '' };
        if (/^\d{2}000000$/.test(town)) {
            return { depto: depto || departamentoIdPorCodigo(formState, town.slice(0, 2)), municipio: '' };
        }
        return { depto: depto, municipio: ciudad };
    }

    function prefillNuevaBarrera(ctx) {
        var cfg = BARRERAS[ctx.repeaterId];
        if (!cfg) return {};
        var sector = '';
        if (cfg.bucket === 'ident') {
            sector = SECTOR_BARRERA[String(ctx.readParent(Q_IDENT.sector) || '').trim()] || '';
        } else {
            var list = (ctx.formState && ctx.formState.entidadesEnSeguimiento) || [];
            var entity = list[Math.max(0, (ctx.parentIteration || 1) - 1)] || {};
            sector = SECTOR_BARRERA[String(entity.sector || '').trim()] || '';
        }
        var out = {};
        if (sector) out[cfg.sector] = sector;
        return out;
    }

    function onAnswers(vm, payload) {
        ensure(vm);
        vm._lastAnswers = payload;
        updateEntidadesEnSeguimiento(vm, payload);
        var entries = (payload && payload.answers && payload.answers.repeaterEntries) || [];
        updateIdent(vm, entries.filter(function (e) { return e.repeaterGroupId === IDENT_GROUP; }));
        updateIdent(vm, entries.filter(function (e) { return e.repeaterGroupId === SUG_GROUP; }), {
            listName: 'identSugeridas', q: Q_SUG, keyPrefix: 'sug', collectLabels: false,
        });
        Object.keys(BARRERAS).forEach(function (groupId) {
            updateBarrier(vm, BARRERAS[groupId], entries.filter(function (e) { return e.repeaterGroupId === groupId; }));
        });
        updateReasignacionBaja(vm, payload);
        updatePsicoApto(vm, payload);
    }

    var Q_CANALES = {
        ident: '9cfcf58a-d511-4027-80c8-de1d70900a30',
        seg: '313c47e0-0f5c-4417-b11b-f250c33b631f',
        con: '729d7638-f568-4c87-b1c1-98aec8884ef1',
        sug: '4e4794fa-efa4-4d77-a72d-ecb0ea4787d2',
    };
    var Q_CON_ENTIDAD = '6ebedc93-f632-4aa5-be1a-b828f8faadab';
    var AVISO_MI_SALVIA = 'Mi Salvia requiere que la sede tenga exactamente un usuario. Esta entidad no lo tiene.';
    var usuariosPorSede = {};

    function esCanalMiSalvia(questionId) {
        return questionId === Q_CANALES.ident || questionId === Q_CANALES.seg || questionId === Q_CANALES.con || questionId === Q_CANALES.sug;
    }

    function canalDeEntidad(questionId) {
        if (questionId === Q_IDENT.entidad) return Q_CANALES.ident;
        if (questionId === Q_SUG.entidad) return Q_CANALES.sug;
        if (questionId === Q_CON_ENTIDAD) return Q_CANALES.con;
        return '';
    }

    function sedeDeCanal(formState, questionId, read, iteration) {
        if (questionId === Q_CANALES.ident) return String(read(Q_IDENT.entidad) || '').trim();
        if (questionId === Q_CANALES.sug) return String(read(Q_SUG.entidad) || '').trim();
        if (questionId === Q_CANALES.con) return String(read(Q_CON_ENTIDAD) || '').trim();
        if (questionId === Q_CANALES.seg) {
            var list = (formState && formState.entidadesEnSeguimiento) || [];
            var entity = list[Math.max(0, (iteration || 1) - 1)] || {};
            return String(entity.entityBranchId || '').trim();
        }
        return '';
    }

    function puedeMiSalvia(branchId) {
        var id = String(branchId || '').trim();
        if (!/^\d+$/.test(id)) return Promise.resolve(false);
        if (Object.prototype.hasOwnProperty.call(usuariosPorSede, id)) {
            return Promise.resolve(usuariosPorSede[id] === 1);
        }
        return fetch('/api/v1/entity-branches/' + encodeURIComponent(id) + '/usuarios-entidad')
            .then(function (res) { return res.ok ? res.json() : { count: 0 }; })
            .then(function (data) {
                var n = Number(data && data.count);
                if (!isFinite(n)) n = 0;
                usuariosPorSede[id] = n;
                return n === 1;
            })
            .catch(function () { return false; });
    }

    window.SeguimientoV4 = {
        formId: 'c4a8e2b1-6d3f-4a70-8e15-9f0b2c3d4e5f',
        nivelNacional: NIVEL_NACIONAL,
        nivelDepartamental: NIVEL_DEPARTAMENTAL,
        avisoMiSalvia: AVISO_MI_SALVIA,
        esCanalMiSalvia: esCanalMiSalvia,
        canalDeEntidad: canalDeEntidad,
        sedeDeCanal: sedeDeCanal,
        puedeMiSalvia: puedeMiSalvia,
        departamentosIdent: function (departments) {
            return [{ value: NIVEL_NACIONAL, label: 'Entidad nacional' }].concat(departments || []);
        },
        attachCase: attachCase,
        onAnswers: onAnswers,
        ensure: ensure,
        prefillNuevaBarrera: prefillNuevaBarrera,
    };
})();
