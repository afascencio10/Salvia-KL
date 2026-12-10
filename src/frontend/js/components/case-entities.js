(function injectCaseEntitiesStyles() {
    if (document.getElementById('ce-styles')) return;
    var style = document.createElement('style');
    style.id = 'ce-styles';
    style.textContent = `
        .ce-container { padding: 4px 0 }
        .ce-loading { text-align:center;padding:32px 0;color:#9ca3af;font-size:.85rem }
        .ce-error { background:#fef2f2;border:1px solid #fecaca;border-radius:8px;padding:12px 16px;color:#dc2626;font-size:.82rem;display:flex;align-items:center;justify-content:space-between;gap:12px }
        .ce-error button { background:#dc2626;color:#fff;border:none;border-radius:6px;padding:5px 12px;font-size:.75rem;font-weight:600;cursor:pointer;white-space:nowrap }
        .ce-empty { text-align:center;padding:32px 0;color:#9ca3af;font-size:.84rem }
        .ce-filtros { display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin-bottom:16px }
        .ce-filtros select, .ce-buscador { font-size:.82rem;border:1px solid #d1d5db;border-radius:8px;padding:7px 10px;background:#fff;outline:none }
        .ce-buscador { flex:1;min-width:180px }
        .ce-btn-agregar { margin-left:auto;background:#5106A7;color:#fff;border:none;border-radius:8px;padding:8px 14px;font-size:.8rem;font-weight:600;cursor:pointer;white-space:nowrap }
        .ce-grid { display:grid;grid-template-columns:repeat(auto-fill, minmax(280px, 1fr));gap:14px }
        .ce-card { background:#fff;border:1px solid #e5e7eb;border-radius:12px;padding:14px 16px;display:flex;flex-direction:column;gap:6px }
        .ce-card-header { display:flex;align-items:center;gap:8px;flex-wrap:wrap }
        .ce-badge-sector { font-size:.68rem;font-weight:700;padding:2px 8px;border-radius:6px;background:#ede9fe;color:#5106A7;text-transform:uppercase;letter-spacing:.03em }
        .ce-badge-usuario { font-size:.68rem;font-weight:700;padding:2px 8px;border-radius:6px;letter-spacing:.02em;white-space:nowrap }
        .ce-badge-usuario--si { background:#f0fdf4;color:#15803d;border:1px solid #bbf7d0 }
        .ce-badge-usuario--no { background:#f3f4f6;color:#6b7280;border:1px solid #e5e7eb }
        .ce-nombre { font-size:.9rem;font-weight:700;color:#111827 }
        .ce-ubicacion { font-size:.78rem;color:#6b7280 }
        .ce-direccion { font-size:.78rem;color:#6b7280 }
        .ce-objetivo { font-size:.82rem;color:#374151;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden }
        .ce-stats { display:flex;flex-wrap:wrap;gap:10px;font-size:.74rem;color:#6b7280;margin-top:4px }
        .ce-actions { margin-top:8px;display:flex;justify-content:flex-end }
        .ce-btn-detalle { background:none;border:none;color:#5106A7;font-size:.78rem;font-weight:600;cursor:pointer;padding:0 }
        .ce-modal-overlay { position:fixed;inset:0;background:rgba(0,0,0,.4);display:flex;align-items:center;justify-content:center;z-index:1000;padding:16px }
        .ce-modal { background:#fff;border-radius:14px;width:100%;max-width:480px;max-height:90vh;overflow-y:auto;box-shadow:0 10px 40px rgba(0,0,0,.2) }
        .ce-modal-header { display:flex;align-items:center;justify-content:space-between;padding:16px 20px;border-bottom:1px solid #f3f4f6 }
        .ce-modal-header h3 { margin:0;font-size:1rem;font-weight:700;color:#111827 }
        .ce-modal-close { background:none;border:none;font-size:1.2rem;color:#9ca3af;cursor:pointer;line-height:1 }
        .ce-modal-body { padding:16px 20px;display:flex;flex-direction:column;gap:14px }
        .ce-field label { display:block;font-size:.78rem;font-weight:600;color:#374151;margin-bottom:4px }
        .ce-field select, .ce-field textarea, .ce-field input { width:100%;font-size:.85rem;border:1px solid #d1d5db;border-radius:8px;padding:8px 10px;outline:none;box-sizing:border-box }
        .ce-field textarea { resize:vertical;min-height:70px;font-family:inherit }
        .ce-field-error { color:#dc2626;font-size:.72rem;margin-top:3px }
        .ce-modal-footer { display:flex;justify-content:flex-end;gap:10px;padding:14px 20px;border-top:1px solid #f3f4f6 }
        .ce-btn-cancel { background:#fff;border:1px solid #d1d5db;color:#374151;border-radius:8px;padding:8px 16px;font-size:.82rem;font-weight:600;cursor:pointer }
        .ce-btn-guardar { background:#5106A7;color:#fff;border:none;border-radius:8px;padding:8px 16px;font-size:.82rem;font-weight:600;cursor:pointer }
        .ce-btn-guardar:disabled { opacity:.5;cursor:not-allowed }
        .ce-hint { font-size:.75rem;color:#9ca3af }
        .ce-resp { border-top:1px solid #f3f4f6;margin-top:8px;padding-top:8px }
        .ce-resp-head { display:flex;align-items:baseline;justify-content:space-between;gap:8px }
        .ce-resp-title { font-size:.7rem;font-weight:700;color:#6b7280;text-transform:uppercase;letter-spacing:.04em }
        .ce-resp-count { font-size:.74rem;font-weight:700;color:#5106A7;white-space:nowrap }
        .ce-resp-accion { font-size:.78rem;color:#374151;margin-top:5px }
        .ce-resp-estado { display:inline-block;font-size:.7rem;font-weight:600;padding:2px 8px;border-radius:4px;border:1px solid #bbf7d0;background:#f0fdf4;color:#15803d;margin-top:4px }
        .ce-resp-dato { font-size:.74rem;color:#6b7280;margin-top:4px }
        .ce-resp-ampliacion { font-size:.76rem;color:#4b5563;margin-top:4px;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden }
        .ce-resp-vacia { font-size:.76rem;color:#9ca3af;font-style:italic;margin-top:4px }
    `;
    document.head.appendChild(style);
})();

// Sectores para el filtro de la lista — codigos reales de entity.entity_sector.
var CE_SECTOR_LABELS = { he: 'Salud', js: 'Justicia', pt: 'Protección', os: 'Otras instituciones' };

// Sectores para el buscador del modal — GET /api/v1/entity-branches espera estas
// palabras (no los códigos de 2 letras), ver entity_branch_api_controller.go.
var CE_SECTORES_MODAL = [
    { value: 'salud', label: 'Salud' },
    { value: 'justicia', label: 'Justicia' },
    { value: 'proteccion', label: 'Protección' },
    { value: 'otras_instituciones', label: 'Otras instituciones' },
];

app.component('case-entities', {
    delimiters: ['${', '}'],
    props: {
        caseId: { type: String, required: true },
        userId: { type: String, required: true },
        userRole: { type: String, required: true },
    },
    data: function() {
        return {
            cargando: false,
            error: null,
            entidades: [],

            busqueda: '',
            filtroSector: '',
            filtroBarrerasActivas: '',

            sectorLabels: CE_SECTOR_LABELS,
            sectoresModal: CE_SECTORES_MODAL,

            modalAgregarAbierto: false,
            departamentos: [],
            ciudades: [],
            municipios: [],
            entidadesDisponibles: [],
            cargandoEntidades: false,
            guardando: false,
            errores: {},
            otraAccionAbierta: false,
            otraAccionTexto: '',
            form: { departamento: '', ciudad: '', municipio: '', sector: '', entidadId: '', otraNombre: '', objetivo: '', solicitud: '', radicado: '', obligaciones: [], otrasAcciones: [] },

            // Checklist de tareas de la entidad seleccionada
            tareasEntidad: [],           // catálogo de tareas de la entidad elegida [{value, label}]
            cargandoTareas: false,
        };
    },
    computed: {
        // Centinelas de la cascada: escoger uno corta los niveles de abajo.
        esNivelNacional: function() { return this.form.departamento === '__nacional__'; },
        esNivelDepartamental: function() { return this.form.ciudad === '__departamental__'; },
        // Hay territorio definido cuando se eligió un nivel completo, sea cual sea.
        hayTerritorio: function() {
            return this.esNivelNacional || this.esNivelDepartamental || !!this.form.municipio;
        },
        entidadesFiltradas: function() {
            var self = this;
            var q = this.busqueda.trim().toLowerCase();
            return this.entidades.filter(function(e) {
                var porSector = !self.filtroSector || e.sector === self.filtroSector;
                var porTexto = !q || (e.entityBranchName || '').toLowerCase().includes(q);
                var porBarreras =
                    !self.filtroBarrerasActivas ? true :
                    self.filtroBarrerasActivas === 'si' ? e.barrerasActivasCount > 0 :
                    e.barrerasActivasCount === 0;
                return porSector && porTexto && porBarreras;
            });
        },
        esOtra: function() { return this.form.entidadId === 'otra'; },
        formValido: function() {
            var entidad = this.esOtra ? !!this.form.otraNombre.trim() : !!this.form.entidadId;
            return entidad && !!this.form.objetivo.trim();
        },
        // Cualquier rol con acceso a la pantalla de Detalle del Caso puede ver/filtrar
        // entidades (ya lo garantiza el backend al montar este componente) — pero solo
        // sv/op/ro pueden agregar una nueva. Ver case-entities-interface.md.
        puedeAgregar: function() {
            return this.userRole === 'sv' || this.userRole === 'op' || this.userRole === 'ro' || this.userRole === 'ad';
        },
    },
    mounted: function() {
        this.cargar();
    },
    methods: {
        cargar: function() {
            var self = this;
            self.cargando = true;
            self.error = null;
            fetch('/api/v1/casos/' + self.caseId + '/entidades')
                .then(function(res) {
                    if (!res.ok) throw new Error('Error ' + res.status);
                    return res.json();
                })
                .then(function(data) {
                    self.entidades = Array.isArray(data) ? data : [];
                    self.cargando = false;
                })
                .catch(function() {
                    self.error = 'No se pudieron cargar las entidades relacionadas con este caso.';
                    self.cargando = false;
                });
        },

        sectorLabel: function(code) {
            return this.sectorLabels[code] || code || '—';
        },

        // Misma regla que Mi Salvia en seguimiento v4: exactamente un usuario.
        tieneUsuario: function(entidad) {
            return Number(entidad && entidad.entityUsersCount) === 1;
        },

        // ── Modal: agregar entidad ──────────────────────────────────────────────
        abrirModalAgregar: function() {
            this.form = { departamento: '', ciudad: '', municipio: '', sector: '', entidadId: '', otraNombre: '', objetivo: '', solicitud: '', radicado: '', obligaciones: [], otrasAcciones: [] };
            this.otraAccionAbierta = false;
            this.otraAccionTexto = '';
            this.ciudades = [];
            this.municipios = [];
            this.entidadesDisponibles = [];
            this.tareasEntidad = [];
            this.cargandoTareas = false;
            this.cargandoEntidades = false;
            this.errores = {};
            this.guardando = false;
            this.modalAgregarAbierto = true;
            if (this.departamentos.length === 0) this.cargarDepartamentos();
        },
        cerrarModalAgregar: function() {
            this.modalAgregarAbierto = false;
        },
        cargarDepartamentos: function() {
            var self = this;
            fetch('/api/v1/locations/departments')
                .then(function(res) { return res.json(); })
                .then(function(data) { self.departamentos = Array.isArray(data) ? data : []; })
                .catch(function() { self.departamentos = []; });
        },
        onCambiaDepartamento: function() {
            this.form.ciudad = '';
            this.form.municipio = '';
            this.ciudades = [];
            this.municipios = [];
            this.entidadesDisponibles = [];
            this.form.entidadId = '';
            this.form.otraNombre = '';
            if (!this.form.departamento) return;
            if (this.esNivelNacional) { this.buscarEntidadesDisponibles(); return; }
            var self = this;
            fetch('/api/v1/locations/cities?department_id=' + encodeURIComponent(this.form.departamento))
                .then(function(res) { return res.json(); })
                .then(function(data) { self.ciudades = Array.isArray(data) ? data : []; })
                .catch(function() { self.ciudades = []; });
        },
        onCambiaCiudad: function() {
            this.form.municipio = '';
            this.municipios = [];
            this.entidadesDisponibles = [];
            this.form.entidadId = '';
            this.form.otraNombre = '';
            if (!this.form.ciudad) return;
            if (this.esNivelDepartamental) { this.buscarEntidadesDisponibles(); return; }
            var self = this;
            fetch('/api/v1/locations/towns?city_id=' + encodeURIComponent(this.form.ciudad))
                .then(function(res) { return res.json(); })
                .then(function(data) { self.municipios = Array.isArray(data) ? data : []; })
                .catch(function() { self.municipios = []; });
        },
        onCambiaMunicipio: function() {
            this.entidadesDisponibles = [];
            this.form.entidadId = '';
            this.form.otraNombre = '';
            this.tareasEntidad = [];
            this.form.obligaciones = [];
            this.buscarEntidadesDisponibles();
        },
        onCambiaSectorModal: function() {
            this.entidadesDisponibles = [];
            this.form.entidadId = '';
            this.form.otraNombre = '';
            this.tareasEntidad = [];
            this.form.obligaciones = [];
            this.buscarEntidadesDisponibles();
        },
        // El alcance viaja dentro del propio DIVIPOLA que se consulta: completo
        // para un municipio, el departamento con ceros para una entidad
        // departamental, y 00000000 para las nacionales, que no pertenecen a
        // ningún departamento. Ver models.DivipolaDepartamental en el backend.
        townCodeConsultado: function() {
            if (this.esNivelNacional) return '00000000'; // models.DivipolaConsultaNacional
            if (this.esNivelDepartamental) {
                var dep = this.departamentos.find(function (d) { return String(d.value) === String(this.form.departamento); }, this);
                var code = dep && dep.code ? String(dep.code) : '';
                return code ? code.padStart(2, '0').slice(0, 2) + '000000' : '';
            }
            return this.form.municipio;
        },
        buscarEntidadesDisponibles: function() {
            var townCode = this.townCodeConsultado();
            if (!townCode || !this.form.sector) return;
            var self = this;
            self.cargandoEntidades = true;
            fetch('/api/v1/entity-branches?town_code=' + encodeURIComponent(townCode) + '&sector=' + encodeURIComponent(this.form.sector))
                .then(function(res) { return res.json(); })
                .then(function(data) {
                    self.entidadesDisponibles = Array.isArray(data) ? data : [];
                    self.cargandoEntidades = false;
                })
                .catch(function() {
                    self.entidadesDisponibles = [];
                    self.cargandoEntidades = false;
                });
        },
        // OtraSedeInput no usa los rótulos del modal: Ciudad del modal es el
        // municipio (id de ciudad o __departamental__) y Municipio es el DIVIPOLA.
        otraParaGuardar: function() {
            var nombre = this.form.otraNombre.trim();
            if (this.esNivelNacional) {
                return { sector: this.form.sector, nombre: nombre, departamento: '__nacional__', municipio: '', ciudad: '' };
            }
            if (this.esNivelDepartamental) {
                return { sector: this.form.sector, nombre: nombre, departamento: this.form.departamento, municipio: '__departamental__', ciudad: '' };
            }
            return {
                sector: this.form.sector,
                nombre: nombre,
                departamento: this.form.departamento,
                municipio: this.form.ciudad,
                ciudad: this.form.municipio,
            };
        },
        guardarEntidad: function() {
            var self = this;
            var errores = {};
            if (this.esOtra) {
                if (!this.form.otraNombre.trim()) errores.otra = 'Escribe el nombre de la entidad';
            } else if (!this.form.entidadId) {
                errores.entidad = 'Selecciona una entidad';
            }
            if (!this.form.objetivo.trim()) errores.objetivo = 'Describe el objetivo con la entidad';
            this.errores = errores;
            if (Object.keys(errores).length > 0) return;

            var cuerpo = {
                objetivo: self.form.objetivo.trim(),
                solicitud: self.form.solicitud.trim() || null,
                radicado: self.form.radicado.trim() || null,
                createdById: self.userId,
                obligationIds: self.esOtra ? [] : self.form.obligaciones,
                customObligations: self.form.otrasAcciones,
            };
            if (self.esOtra) cuerpo.otra = self.otraParaGuardar();
            else cuerpo.entityBranchId = Number(self.form.entidadId);

            self.guardando = true;
            fetch('/api/v1/casos/' + self.caseId + '/entidades', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(cuerpo),
            })
                .then(function(res) {
                    if (res.status === 409) {
                        return res.json().then(function(d) { throw new Error(d.error || 'Esta entidad ya está asociada a este caso'); });
                    }
                    if (!res.ok) {
                        return res.json().catch(function() { return {}; }).then(function(d) {
                            throw new Error(d.error || ('Error ' + res.status));
                        });
                    }
                    return res.json();
                })
                .then(function() {
                    self.guardando = false;
                    self.modalAgregarAbierto = false;
                    self.cargar();
                })
                .catch(function(err) {
                    self.guardando = false;
                    self.errores.entidad = err.message || 'Error al guardar. Intente nuevamente.';
                });
        },

        // ── Checklist de tareas de la entidad seleccionada ──────────────────────
        // Al elegir una entidad en el select, trae el catálogo de tareas gestionables
        // de esa organización (GET /api/v1/entity-branches/:branchId/obligations).
        onCambiaEntidad: function() {
            this.tareasEntidad = [];
            this.form.obligaciones = [];
            if (this.form.entidadId !== 'otra') this.form.otraNombre = '';
            if (!this.form.entidadId || this.form.entidadId === 'otra') return;
            var self = this;
            self.cargandoTareas = true;
            fetch('/api/v1/entity-branches/' + encodeURIComponent(this.form.entidadId) + '/obligations')
                .then(function(res) { return res.ok ? res.json() : []; })
                .then(function(data) {
                    // El endpoint agrega "Otra" al final; la excluimos del checklist.
                    self.tareasEntidad = (Array.isArray(data) ? data : []).filter(function(o) {
                        return o.value !== 'otra';
                    });
                    self.cargandoTareas = false;
                })
                .catch(function() {
                    self.tareasEntidad = [];
                    self.cargandoTareas = false;
                });
        },

        toggleObligacion: function(value) {
            var idx = this.form.obligaciones.indexOf(value);
            if (idx > -1) {
                this.form.obligaciones.splice(idx, 1);
            } else {
                this.form.obligaciones.push(value);
            }
        },

        // Acción institucional que no está en el catálogo de la entidad (la «Otra» del formulario de seguimiento).
        agregarOtraAccion: function() {
            var t = this.otraAccionTexto.trim();
            if (!t) return;
            if (this.form.otrasAcciones.indexOf(t) === -1) this.form.otrasAcciones.push(t);
            this.otraAccionTexto = '';
        },
        quitarOtraAccion: function(i) { this.form.otrasAcciones.splice(i, 1); },

        obligacionSeleccionada: function(value) {
            return this.form.obligaciones.indexOf(value) > -1;
        },

        // Mismo formato que el resto de la pestaña (ver case-gestion-institucional.js).
        fechaRespuesta: function(iso) {
            if (!iso) return '';
            var d = new Date(iso);
            if (isNaN(d.getTime())) return '';
            return d.toLocaleDateString('es-CO', { timeZone: 'America/Bogota', year: 'numeric', month: '2-digit', day: '2-digit' });
        },

        onVerDetalle: function(entidad) {
            if (!entidad || !entidad.relId) {
                console.warn('[case-entities] entidad sin relId, no se puede abrir detalle');
                return;
            }
            window.location.href = '/salvia/casos-entidad/' + encodeURIComponent(entidad.relId) + '/detalle';
        },
    },
    template: `
        <div class="ce-container">
            <div v-if="cargando" class="ce-loading">Cargando entidades...</div>
            <div v-else-if="error" class="ce-error">
                <span>\${ error }</span>
                <button @click="cargar">Reintentar</button>
            </div>
            <template v-else>
                <div class="ce-filtros">
                    <select v-model="filtroSector">
                        <option value="">Todos los sectores</option>
                        <option v-for="(label, code) in sectorLabels" :key="code" :value="code">\${ label }</option>
                    </select>
                    <input type="text" class="ce-buscador" v-model="busqueda" placeholder="Buscar por nombre de entidad..." />
                    <select v-model="filtroBarrerasActivas">
                        <option value="">¿Con barreras activas?</option>
                        <option value="si">Sí</option>
                        <option value="no">No</option>
                    </select>
                    <button v-if="puedeAgregar" class="ce-btn-agregar" @click="abrirModalAgregar">+ Agregar entidad</button>
                </div>

                <div v-if="entidadesFiltradas.length === 0" class="ce-empty">
                    \${ entidades.length === 0 ? 'No hay entidades registradas para este caso' : 'No hay entidades que coincidan con los filtros' }
                </div>
                <div v-else class="ce-grid">
                    <div v-for="entidad in entidadesFiltradas" :key="entidad.relId" class="ce-card">
                        <div class="ce-card-header">
                            <span class="ce-badge-sector">\${ sectorLabel(entidad.sector) }</span>
                            <span class="ce-badge-usuario" :class="tieneUsuario(entidad) ? 'ce-badge-usuario--si' : 'ce-badge-usuario--no'">
                                \${ tieneUsuario(entidad) ? 'Con usuario' : 'Sin usuario' }
                            </span>
                            <span class="ce-nombre">\${ entidad.entityBranchName }</span>
                        </div>
                        <div class="ce-ubicacion" v-if="entidad.townName || entidad.cityName || entidad.departmentName">
                            📍 \${ [entidad.departmentName, entidad.cityName, entidad.townName].filter(Boolean).join(' · ') }
                        </div>
                        <div class="ce-direccion" v-if="entidad.address">\${ entidad.address }</div>
                        <div class="ce-objetivo" v-if="entidad.objetivo">\${ entidad.objetivo }</div>
                        <div class="ce-stats">
                            <span>Oficios: \${ entidad.oficiosCount }</span>
                            <span>Barreras activas: \${ entidad.barrerasActivasCount }</span>
                            <span v-if="entidad.radicado">N° de radicado: \${ entidad.radicado }</span>
                            <span v-if="entidad.lastAction">Última acción: \${ entidad.lastAction }</span>
                            <span v-else>Sin acciones registradas</span>
                        </div>
                        <!-- Lo que la propia entidad reportó desde "Mis Acciones
                             Institucionales": misma tabla, no una copia. -->
                        <div v-if="entidad.respuestaEntidad" class="ce-resp">
                            <div class="ce-resp-head">
                                <span class="ce-resp-title">Respuesta de la entidad</span>
                                <span class="ce-resp-count">
                                    \${ entidad.respuestaEntidad.respondidas } de \${ entidad.respuestaEntidad.total }
                                </span>
                            </div>
                            <template v-if="entidad.respuestaEntidad.estado">
                                <div class="ce-resp-accion" v-if="entidad.respuestaEntidad.accionLabel">
                                    \${ entidad.respuestaEntidad.accionLabel }
                                </div>
                                <div class="ce-resp-estado">\${ entidad.respuestaEntidad.estadoLabel || entidad.respuestaEntidad.estado }</div>
                                <div class="ce-resp-dato" v-if="entidad.respuestaEntidad.radicado">
                                    Radicado de la entidad: \${ entidad.respuestaEntidad.radicado }
                                </div>
                                <div class="ce-resp-ampliacion" v-if="entidad.respuestaEntidad.ampliacion">
                                    \${ entidad.respuestaEntidad.ampliacion }
                                </div>
                                <div class="ce-resp-dato" v-if="entidad.respuestaEntidad.respondedAt">
                                    Reportado el \${ fechaRespuesta(entidad.respuestaEntidad.respondedAt) }
                                </div>
                            </template>
                            <div v-else class="ce-resp-vacia">La entidad aún no ha reportado su gestión.</div>
                        </div>

                        <div class="ce-actions">
                            <button class="ce-btn-detalle" @click="onVerDetalle(entidad)">Ver Detalle →</button>
                        </div>
                    </div>
                </div>
            </template>

            <div v-if="modalAgregarAbierto" class="ce-modal-overlay" @click.self="cerrarModalAgregar">
                <div class="ce-modal">
                    <div class="ce-modal-header">
                        <h3>Agregar entidad al caso</h3>
                        <button class="ce-modal-close" @click="cerrarModalAgregar">×</button>
                    </div>
                    <div class="ce-modal-body">
                        <!-- El nivel se escoge dentro de la misma cascada: cada
                             select ofrece cortarla ahí y los de abajo se ocultan. -->
                        <div class="ce-field">
                            <label>Departamento *</label>
                            <select v-model="form.departamento" @change="onCambiaDepartamento">
                                <option value="">Seleccione el departamento</option>
                                <option value="__nacional__">Entidad a nivel nacional</option>
                                <option v-for="d in departamentos" :key="d.value" :value="d.value">\${ d.label }</option>
                            </select>
                        </div>
                        <div class="ce-field" v-if="!esNivelNacional">
                            <label>Ciudad *</label>
                            <select v-model="form.ciudad" @change="onCambiaCiudad" :disabled="!form.departamento">
                                <option value="">Seleccione la ciudad</option>
                                <option value="__departamental__">Entidad a nivel departamental</option>
                                <option v-for="c in ciudades" :key="c.value" :value="c.value">\${ c.label }</option>
                            </select>
                        </div>
                        <div class="ce-field" v-if="!esNivelNacional && !esNivelDepartamental">
                            <label>Municipio *</label>
                            <select v-model="form.municipio" @change="onCambiaMunicipio" :disabled="!form.ciudad">
                                <option value="">Seleccione el municipio</option>
                                <option v-for="m in municipios" :key="m.value" :value="m.value">\${ m.label }</option>
                            </select>
                        </div>
                        <div class="ce-field">
                            <label>Sector *</label>
                            <select v-model="form.sector" @change="onCambiaSectorModal" :disabled="!hayTerritorio">
                                <option value="">Seleccione el sector</option>
                                <option v-for="s in sectoresModal" :key="s.value" :value="s.value">\${ s.label }</option>
                            </select>
                        </div>

                        <div v-if="cargandoEntidades" class="ce-hint">Buscando sedes disponibles...</div>

                        <div class="ce-field" v-if="form.sector && hayTerritorio && !cargandoEntidades">
                            <label>Entidad *</label>
                            <select v-model="form.entidadId" @change="onCambiaEntidad">
                                <option value="">Seleccione la entidad</option>
                                <option v-for="opt in entidadesDisponibles" :key="opt.id" :value="opt.id">\${ opt.name }</option>
                                <option value="otra">Otra</option>
                            </select>
                            <div v-if="errores.entidad" class="ce-field-error">\${ errores.entidad }</div>
                        </div>

                        <div class="ce-field" v-if="esOtra">
                            <label>Otra ¿cuál? *</label>
                            <input type="text" v-model="form.otraNombre" placeholder="Nombre de la entidad" />
                            <div v-if="errores.otra" class="ce-field-error">\${ errores.otra }</div>
                        </div>

                        <!-- Checklist de tareas de la entidad (solo tras elegir una sede del catálogo) -->
                        <div class="ce-field" v-if="form.entidadId">
                            <label>Acciones institucionales</label>
                            <div v-if="esOtra" class="ce-hint">Esta entidad no tiene catálogo: escriba las acciones que necesita.</div>
                            <div v-else-if="cargandoTareas" class="ce-hint">Cargando tareas...</div>
                            <div v-else-if="tareasEntidad.length === 0" class="ce-hint">
                                Esta entidad no tiene tareas configuradas en el catálogo.
                            </div>
                            <div v-else style="display:flex;flex-wrap:wrap;gap:8px;margin-top:4px">
                                <button
                                    type="button"
                                    v-for="t in tareasEntidad"
                                    :key="t.value"
                                    @click="toggleObligacion(t.value)"
                                    :style="obligacionSeleccionada(t.value)
                                        ? 'border:1px solid #5106A7;background:#5106A7;color:#fff;border-radius:20px;padding:7px 16px;font-size:.8rem;font-weight:600;cursor:pointer'
                                        : 'border:1px solid #c4b5fd;background:#fff;color:#5106A7;border-radius:20px;padding:7px 16px;font-size:.8rem;font-weight:500;cursor:pointer'">
                                    <span v-if="obligacionSeleccionada(t.value)">✓ </span>\${ t.label }
                                </button>
                            </div>
                            <div v-if="form.otrasAcciones.length" style="display:flex;flex-wrap:wrap;gap:8px;margin-top:8px">
                                <span v-for="(a, i) in form.otrasAcciones" :key="a"
                                    style="display:inline-flex;align-items:center;gap:8px;border:1px solid #5106A7;background:#5106A7;color:#fff;border-radius:20px;padding:7px 12px 7px 16px;font-size:.8rem;font-weight:600">
                                    \${ a }
                                    <button type="button" @click="quitarOtraAccion(i)" :aria-label="'Quitar ' + a" style="border:0;background:transparent;color:#fff;font-size:1rem;line-height:1;cursor:pointer;padding:0">×</button>
                                </span>
                            </div>
                            <div v-if="otraAccionAbierta" style="display:flex;gap:8px;margin-top:8px">
                                <input type="text" v-model="otraAccionTexto" maxlength="300" placeholder="Escriba la otra acción institucional" @keyup.enter="agregarOtraAccion" style="flex:1" />
                                <button type="button" class="ce-btn-guardar" :disabled="!otraAccionTexto.trim()" @click="agregarOtraAccion">Agregar</button>
                            </div>
                            <button v-else type="button" @click="otraAccionAbierta = true"
                                style="margin-top:8px;border:1px dashed #c4b5fd;background:#fff;color:#5106A7;border-radius:20px;padding:7px 16px;font-size:.8rem;font-weight:600;cursor:pointer">
                                + Otra acción
                            </button>
                        </div>

                        <div class="ce-field">
                            <label>Solicitud a la entidad</label>
                            <textarea v-model="form.solicitud" placeholder="¿Qué acciones institucionales se requieren?"></textarea>
                        </div>

                        <div class="ce-field">
                            <label>¿Cuenta con un N° de radicado, NUNC, MP, etc.?</label>
                            <input type="text" v-model="form.radicado" placeholder="N° de radicado, NUNC, MP, etc." />
                        </div>

                        <div class="ce-field">
                            <label>Objetivo con la entidad *</label>
                            <textarea v-model="form.objetivo" placeholder="¿Qué debe gestionar la víctima en esta entidad?"></textarea>
                            <div v-if="errores.objetivo" class="ce-field-error">\${ errores.objetivo }</div>
                        </div>
                    </div>
                    <div class="ce-modal-footer">
                        <button class="ce-btn-cancel" @click="cerrarModalAgregar">Cancelar</button>
                        <button class="ce-btn-guardar" :disabled="!formValido || guardando" @click="guardarEntidad">
                            \${ guardando ? 'Guardando...' : 'Agregar entidad' }
                        </button>
                    </div>
                </div>
            </div>
        </div>
    `,
});
