/**
 * notifications.js — Lógica Vue de la pantalla de Notificaciones Salvia (EntityLetter)
 *
 * Las variables de sesión (currentUser, currentRole, currentUserId) se inyectan
 * desde el template Go como window.NotifConfig antes de cargar este archivo.
 */

(function () {
    'use strict';

    const cfg = window.NotifConfig || {};

    // Sectores para el filtro de entidades del modal Proyectar — GET /api/v1/entity-branches
    // espera estas palabras (no códigos de 2 letras). Mismo catálogo que case-entities.js.
    var NF_SECTORES_MODAL = [
        { value: 'salud', label: 'Salud' },
        { value: 'justicia', label: 'Justicia' },
        { value: 'proteccion', label: 'Protección' },
        { value: 'otras_instituciones', label: 'Otras instituciones' },
    ];

    var home = Vue.createApp({
        delimiters: ['${', '}'],
        data() {
            return {
                currentUser:   cfg.currentUser   || '',
                currentRole:   cfg.currentRole   || '',
                currentUserId: cfg.currentUserId || '',
                canRadicar:    cfg.canRadicar === true,

                isLoading: false,
                loadError: null,

                currentTab: 'todos',
                gestionScope: 'todos',
                suppressEstadoWatch: false,

                stateCounts: {},

                contactoId: '', // oficio con el contacto de la entidad desplegado en la tabla

                // Trazabilidad abierta
                trazaOficio:     null,
                historial:       [],
                historialEstado: '', // '' | 'cargando' | 'error'

                filters: {
                    estado:       '',
                    identidad:    '',
                    entidad:      '',
                    radicado:     '',
                    revisadoPor:  '',
                    radicadoPor:  '',
                    respuestaPor: ''
                },

                notificationAgents: [],

                itemsPerPage: 5,
                currentPage:  0,
                totalItems:   0,

                filterDebounceTimer: null,

                showModal:      false,
                activeModal:    null,
                selectedOficio: null,

                // Locaciones cargadas al montar (E05 background)
                allDepartments: [],
                allCities:      [],
                sectoresModal:  NF_SECTORES_MODAL,

                modalForm: {
                    // Campos del modal proyectar v2
                    departmentId:         '',
                    cityId:               '',
                    townId:               '',
                    sector:               '',
                    entityBranchId:       '',
                    entityName:           '',
                    officialDependency:   '',
                    subject:              '',
                    cities:               [],
                    towns:                [],
                    entityBranches:       [],
                    // Campos comunes
                    kofaxPath:            '',
                    prioridad:            'normal',
                    // Campos otros modales
                    asunto:               '',
                    correoEntidad:        '',
                    numeroRadicado:       '',
                    fechaRespuesta:       '',
                    correoRemitente:      '',
                    asuntoRespuesta:      '',
                    respuestaRecibidaPor: '',
                    decision:                   '', // revisar | por_corregir
                    reasonCorrections:          [],
                    reasonCorrectionOtherEnabled: false,
                    reasonCorrectionOther:      ''
                },

                isSaving:  false,
                saveError: null,

                modalByStatus: {
                    por_proyectar:       'proyectar',
                    para_revisar:        'revisar',
                    en_correccion:       'corregir',
                    aprobacion_juridica: 'aprobar',
                    para_radicar:        'aprobar',
                    radicado:            'registrar_respuesta'
                },

                statusLabels: {
                    por_proyectar:       'Por proyectar',
                    para_revisar:        'Para revisar',
                    en_correccion:       'En corrección (proyección)',
                    aprobacion_juridica: 'Aprobación jurídica',
                    para_radicar:        'Para radicar',
                    radicado:            'Radicado',
                    respondido:          'Respuesta de entidad'
                },

                priorityLabels: {
                    normal: 'Normal',
                    alta:   'Alta'
                },

                correctionReasonOptions: [
                    'Número de identificación incorrecto.',
                    'Incumplimiento de lineamientos técnicos de forma (omisión de comillas en la transcripción de los hechos, ausencia del nombre del agente que proyecta el oficio, etc).',
                    'Inconsistencias en la descripción de los hechos (relato ambiguo, información confusa, redacción imprecisa o secuencia cronológica inconsistente).',
                    'Solicitudes que requieren ajuste o precisión.',
                    'Inconsistencias entre el registro en SALVIA y el contenido del oficio.',
                    'Inconsistencias en las entidades destinatarias del oficio (entidades que no corresponden con el caso o con las competencias requeridas).',
                    'Caso que no corresponde a una Violencia Basada en Género (VBG).'
                ],

                oficios: []
            };
        },

        mounted() {
            document.getElementById('app').style.display = 'block';
            this.loadOficios();
            this.loadLocations();
            this.loadNotificationAgents();
        },

        computed: {
            numPages() {
                return Math.max(1, Math.ceil(this.totalItems / this.itemsPerPage));
            },

            paginatedOficios() {
                return this.oficios;
            },

            visiblePages() {
                const max    = this.numPages;
                const cur    = this.currentPage;
                const delta  = 2;
                const range  = [];
                const result = [];
                let   last;

                for (let i = 0; i < max; i++) {
                    if (i === 0 || i === max - 1 || (i >= cur - delta && i <= cur + delta)) {
                        range.push(i);
                    }
                }
                for (let i of range) {
                    if (last !== undefined) {
                        if (i - last === 2) result.push(last + 1);
                        else if (i - last > 2) result.push('...');
                    }
                    result.push(i);
                    last = i;
                }
                return result;
            },

            hasReasonCorrectionSelection() {
                return this.getReasonCorrectionParts().length > 0;
            },

            radicadoPorAgents() {
                return this.notificationAgents.filter(function (agent) {
                    return agent.canRadicar === true;
                });
            }
        },

        methods: {

            loadLocations() {
                var self = this;
                Promise.all([
                    new Promise(function (resolve) {
                        getData('/api/v1/locations/departments', function (status, response) {
                            if (status === 200) {
                                var items = Array.isArray(response) ? response : (response && response.items ? response.items : []);
                                self.allDepartments = items;
                            }
                            resolve();
                        }, true);
                    }),
                    new Promise(function (resolve) {
                        getData('/api/v1/locations/cities', function (status, response) {
                            if (status === 200) {
                                var items = Array.isArray(response) ? response : (response && response.items ? response.items : []);
                                self.allCities = items;
                            }
                            resolve();
                        }, true);
                    })
                ]);
            },

            loadNotificationAgents() {
                var self = this;
                getData('/api/v1/agents/by-role?role=an', function (status, response) {
                    if (status === 200 && response && Array.isArray(response.agents)) {
                        self.notificationAgents = response.agents;
                    } else {
                        self.notificationAgents = [];
                    }
                }, true);
            },

            buildOficiosUrl() {
                const params = new URLSearchParams();
                params.set('page', String(this.currentPage));
                params.set('limit', String(this.itemsPerPage));

                const role = String(this.currentRole || '').trim();
                const userId = String(this.currentUserId || '').trim();

                if (role === 'op' || role === 'ro') {
                    if (userId) {
                        params.set('agentId', userId);
                    }
                    if (this.currentTab === 'gestionar') {
                        params.set('manageableOnly', 'true');
                    }
                } else if (role === 'an' || role === 'sv') {
                    const queueState = this.queueStateForTab(this.currentTab);
                    const gestionarMios = this.currentTab === 'gestionar' && this.gestionScope === 'mios';
                    if (queueState) {
                        params.set('listAll', 'true');
                    } else if (this.currentTab === 'mis_oficios' || gestionarMios) {
                        params.set('mineOnly', 'true');
                        if (userId) {
                            params.set('notificationAgentId', userId);
                        }
                        if (gestionarMios) {
                            params.set('manageableOnly', 'true');
                        }
                    } else {
                        params.set('listAll', 'true');
                        if (this.currentTab === 'gestionar') {
                            params.set('manageableOnly', 'true');
                        }
                    }
                    if (this.filters.revisadoPor) {
                        params.set('notificationUserIdReview', this.filters.revisadoPor);
                    }
                    if (this.filters.radicadoPor) {
                        params.set('notificationUserIdRadicado', this.filters.radicadoPor);
                    }
                    if (this.filters.respuestaPor) {
                        params.set('notificationUserIdResponse', this.filters.respuestaPor);
                    }
                }
                const queueState = (role === 'an' || role === 'sv' || role === 'op' || role === 'ro')
                    ? this.queueStateForTab(this.currentTab)
                    : '';
                if (queueState) {
                    params.set('state', queueState);
                } else if (this.filters.estado) {
                    params.set('state', this.filters.estado);
                }
                if (this.filters.identidad.trim()) {
                    params.set('identidad', this.filters.identidad.trim());
                }
                if (this.filters.entidad.trim()) {
                    params.set('entidad', this.filters.entidad.trim());
                }
                if (this.filters.radicado.trim()) {
                    params.set('numeroRadicado', this.filters.radicado.trim());
                }

                return '/api/v1/entity-letters?' + params.toString();
            },

            loadOficios() {
                const VALID_ROLES = ['op', 'an', 'ro', 'sv'];
                const role = String(this.currentRole || '').trim();
                if (!VALID_ROLES.includes(role)) {
                    this.loadError = 'Rol no autorizado para acceder a esta pantalla.';
                    return;
                }

                if (role === 'an' && (this.currentTab === 'mis_oficios' || (this.currentTab === 'gestionar' && this.gestionScope === 'mios')) && !String(this.currentUserId || '').trim()) {
                    this.loadError = 'No se pudo identificar al usuario en sesión.';
                    return;
                }

                this.isLoading = true;
                this.loadError = null;

                const url = this.buildOficiosUrl();

                getData(url, (function (status, response) {
                    this.isLoading = false;

                    if (status === 200) {
                        const items = Array.isArray(response)
                            ? response
                            : (response && response.items ? response.items : []);

                        this.oficios = items.map(el => this.mapApiToOficio(el));

                        if (response && typeof response.total === 'number') {
                            this.totalItems = response.total;
                        } else {
                            this.totalItems = items.length;
                        }
                        this.stateCounts = (response && response.stateCounts) || {};

                        if (this.currentPage > 0 && this.currentPage >= this.numPages) {
                            this.currentPage = Math.max(0, this.numPages - 1);
                            this.loadOficios();
                        }
                    } else if (status === 401) {
                        location.assign('/static/landing.html');
                    } else {
                        this.loadError = 'No se pudo cargar la lista de oficios. Intenta de nuevo.';
                    }
                }).bind(this), true);
            },

            canManageForRole(state) {
                if (this.currentRole === 'sv') {
                    return false;
                }
                if (this.currentRole === 'op' || this.currentRole === 'ro') {
                    return ['por_proyectar', 'en_correccion'].includes(state);
                }
                if (this.currentRole === 'an') {
                    if (state === 'aprobacion_juridica' || state === 'para_radicar') {
                        return this.canRadicar;
                    }
                    return ['para_revisar', 'radicado'].includes(state);
                }
                return false;
            },

            mapApiToOficio(el) {
                const fecha = el.createdAt ? el.createdAt.split('T')[0] : null;

                const victimFull = [el.victimName, el.victimLastName]
                    .filter(s => s && s.trim())
                    .join(' ') || '—';

                const sectors = (el.barrierSector && el.barrierSector.trim())
                    ? [el.barrierSector]
                    : [];

                const rawPriority = (el.priority || 'normal').toLowerCase().trim();
                const letterPriority = rawPriority === 'alta' ? 'alta' : 'normal';

                return {
                    id:              el.id,
                    victimName:      victimFull,
                    caseCode:        el.caseCode       || el.caseId   || '—',
                    docNumber:       el.victimDocNumber || '—',
                    caseId:          el.caseId         || '',
                    barrierId:       el.barrierId      || '',
                    priority:        'Alto',
                    letterPriority:  letterPriority,
                    sectors:         sectors,
                    barrierOrg:      el.barrierSector      || '—',
                    barrierDesc:     el.barrierDescription || '—',
                    status:          el.state,
                    canManage:       this.canManageForRole(el.state),
                    title:           '—',
                    radicado:        null,
                    fecha:           fecha,
                    correo:          '—',
                    entidad:              el.entidad             || el.entityBranchName || null,
                    entityBranchId:       el.entityBranchId      || null,
                    nivel:                el.nivel               || null,
                    urlKofax:             el.urlKofax            || null,
                    asuntoRadicado:       el.asuntoRadicado      || null,
                    correoEntidad:        el.correoEntidad       || null,
                    numeroRadicado:       el.numeroRadicado      || null,
                    reasonCorrection:     el.reasonCorrection    || null,
                    officialDependency:   el.officialDependency  || null,
                    subject:              el.subject             || null,
                    townName:             el.townName            || null,
                    radicadoDate:         el.radicadoDate        || null,
                    updatedAt:            el.updatedAt           || null,
                    projectedByName:            el.projectedByName            || null,
                    reviewByName:               el.reviewByName               || null,
                    radicadoByName:             el.radicadoByName             || null,
                    responseByName:             el.responseByName             || null,
                    notificationUserIdReview:   el.notificationUserIdReview   || null,
                    notificationUserIdRadicado: el.notificationUserIdRadicado || null,
                    notificationUserIdResponse: el.notificationUserIdResponse || null
                };
            },

            abrirTraza(oficio) {
                this.trazaOficio = oficio;
                this.historial = [];
                this.historialEstado = 'cargando';
                getData('/api/v1/entity-letters/' + oficio.id + '/history', (status, response) => {
                    if (!this.trazaOficio || this.trazaOficio.id !== oficio.id) return; // respuesta de otro oficio
                    this.historialEstado = status === 200 ? '' : 'error';
                    this.historial = (status === 200 && response && response.items) || [];
                }, true);
            },

            // Hoy en Colombia (YYYY-MM-DD), tope de la fecha de respuesta.
            hoy() {
                return new Date().toLocaleDateString('en-CA', { timeZone: 'America/Bogota' });
            },

            fechaCorta(iso) {
                return iso ? new Date(iso).toLocaleDateString('es-CO', { timeZone: 'America/Bogota' }) : '—';
            },

            fechaHora(iso) {
                return iso ? new Date(iso).toLocaleString('es-CO', { dateStyle: 'short', timeStyle: 'short' }) : '—';
            },

            // Lo que mostrará cada pestaña al abrirla, con los filtros escritos.
            contarTab(tab) {
                let estados = Object.keys(this.stateCounts);
                const cola = this.queueStateForTab(tab);
                if (cola) estados = [cola];
                else if (tab === 'gestionar') estados = estados.filter((e) => this.canManageForRole(e));
                else if (this.filters.estado) estados = [this.filters.estado];
                return estados.reduce((total, e) => total + (this.stateCounts[e] || 0), 0);
            },

            /* ── Utilidades ─────────────────────────────────────────────────────── */

            slugify(str) {
                if (!str) return '';
                return str.toLowerCase()
                    .normalize('NFD')
                    .replace(/[\u0300-\u036f]/g, '')
                    .replace(/\s+/g, '-');
            },

            priorityLabel(priority) {
                return this.priorityLabels[priority] || priority;
            },

            queueStateForTab(tab) {
                if (tab === 'corregir') return 'en_correccion';
                if (tab === 'revisar') return 'para_revisar';
                if (tab === 'corregir') return 'en_correccion';
                if (tab === 'radicar') return 'aprobacion_juridica';
                if (tab === 'responder') return 'radicado';
                if (tab === 'respondidos') return 'respondido';
                if (tab === 'proyectar') return 'por_proyectar';
                return '';
            },

            switchTab(tab) {
                if (tab === 'todos') {
                    this.gestionScope = 'todos';
                } else if (tab === 'mis_oficios') {
                    this.gestionScope = 'mios';
                }
                if (this.queueStateForTab(tab) && this.filters.estado) {
                    this.suppressEstadoWatch = true;
                    this.filters.estado = '';
                }
                this.currentTab  = tab;
                this.currentPage = 0;
                this.loadOficios();
            },

            goToPage(page) {
                if (page < 0 || page >= this.numPages) return;
                this.currentPage = page;
                window.scrollTo(0, 0);
                this.loadOficios();
            },

            /* ── Modal de gestión ───────────────────────────────────────────────── */

            openGestionarModal(oficio) {
                console.log('[NF] openGestionarModal id=' + oficio.id + ' status=' + oficio.status);

                this.selectedOficio = oficio;
                this.activeModal    = this.modalByStatus[oficio.status] || null;

                this.modalForm = {
                    // Proyectar v2 — siempre vacío (por_proyectar nunca regresa a ese estado)
                    departmentId:         '',
                    cityId:               '',
                    townId:               '',
                    // Precarga el sector de la barrera cuando coincide con el catálogo del
                    // buscador — el usuario puede cambiarlo si necesita otro sector.
                    sector:               this.sectoresModal.some(function (s) { return s.value === oficio.barrierSector; })
                                            ? oficio.barrierSector : '',
                    entityBranchId:       '',
                    entityName:           '',
                    officialDependency:   '',
                    subject:              '',
                    cities:               [],
                    towns:                [],
                    entityBranches:       [],
                    // Campos comunes
                    kofaxPath:            oficio.urlKofax          || '',
                    prioridad:            oficio.letterPriority    || 'normal',
                    // Otros modales
                    asunto:               oficio.asuntoRadicado    || oficio.title || '',
                    correoEntidad:        oficio.correoEntidad     || oficio.correo || '',
                    numeroRadicado:       oficio.numeroRadicado    || '',
                    fechaRespuesta:       '',
                    correoRemitente:      oficio.correo            || '',
                    asuntoRespuesta:      '',
                    respuestaRecibidaPor: '',
                    decision:                   '',
                    reasonCorrections:          [],
                    reasonCorrectionOtherEnabled: false,
                    reasonCorrectionOther:      ''
                };

                this.saveError = null;
                this.showModal = true;
            },

            closeModal() {
                this.showModal          = false;
                this.activeModal        = null;
                this.selectedOficio     = null;
                this.saveError          = null;
                this.modalForm.reasonCorrections          = [];
                this.modalForm.reasonCorrectionOtherEnabled = false;
                this.modalForm.reasonCorrectionOther      = '';
            },

            getReasonCorrectionParts() {
                var parts = Array.isArray(this.modalForm.reasonCorrections)
                    ? this.modalForm.reasonCorrections.slice()
                    : [];

                if (this.modalForm.reasonCorrectionOtherEnabled) {
                    var other = String(this.modalForm.reasonCorrectionOther || '').trim();
                    if (other) {
                        parts.push(other);
                    }
                }

                return parts.filter(function (part) {
                    return part && String(part).trim();
                });
            },

            buildReasonCorrectionText() {
                return this.getReasonCorrectionParts().join(' - ');
            },

            validateReasonCorrection() {
                var selectedCount = Array.isArray(this.modalForm.reasonCorrections)
                    ? this.modalForm.reasonCorrections.length
                    : 0;

                if (this.modalForm.reasonCorrectionOtherEnabled) {
                    var other = String(this.modalForm.reasonCorrectionOther || '').trim();
                    if (!other) {
                        alert('Ingrese la razón en el campo "Otra".');
                        return false;
                    }
                }

                if (selectedCount === 0 && !this.modalForm.reasonCorrectionOtherEnabled) {
                    alert('Seleccione al menos una razón de corrección.');
                    return false;
                }

                return true;
            },

            submitModal(action) {
                if (!this.selectedOficio) return;

                let payload = {
                    action: action,
                    userId: this.currentUserId
                };

                if (action === 'proyectar') {
                    if (!this.modalForm.departmentId) {
                        alert('El campo "Departamento" es requerido.');
                        return;
                    }
                    if (!this.modalForm.cityId) {
                        alert('El campo "Ciudad" es requerido.');
                        return;
                    }
                    if (!this.modalForm.townId) {
                        alert('El campo "Municipio" es requerido.');
                        return;
                    }
                    if (!this.modalForm.entityBranchId) {
                        alert('El campo "Entidad" es requerido.');
                        return;
                    }
                    // Nombre de la entidad, Funcionario, Asunto y Ruta del documento son opcionales:
                    // el agente puede no tener todavía el dato completo al proyectar el oficio.
                    var entityName = '';
                    if (this.modalForm.entityBranchId === 'otra') {
                        entityName = this.modalForm.entityName || '';
                    } else {
                        var selected = this.modalForm.entityBranches.find(function (e) {
                            return e.id === this.modalForm.entityBranchId;
                        }.bind(this));
                        entityName = selected ? selected.name : '';
                    }
                    payload.departmentId       = this.modalForm.departmentId;
                    payload.cityId             = this.modalForm.cityId;
                    payload.townId             = this.modalForm.townId;
                    payload.entityBranchId     = this.modalForm.entityBranchId !== 'otra' ? this.modalForm.entityBranchId : null;
                    payload.entityName         = entityName;
                    payload.officialDependency = this.modalForm.officialDependency;
                    payload.subject            = this.modalForm.subject;
                    payload.urlKofax           = this.modalForm.kofaxPath;
                    payload.priority           = this.modalForm.prioridad || 'normal';
                }

                if (action === 'por_corregir') {
                    if (!this.validateReasonCorrection()) {
                        return;
                    }
                    payload.reasonCorrection = this.buildReasonCorrectionText();
                }

                if (action === 'registrar_respuesta') {
                    if (!this.modalForm.fechaRespuesta) {
                        alert('El campo "Fecha de respuesta" es requerido.');
                        return;
                    }
                    if (this.modalForm.fechaRespuesta > this.hoy()) {
                        alert('La "Fecha de respuesta" no puede ser futura.');
                        return;
                    }
                    if (!this.modalForm.correoRemitente) {
                        alert('El campo "Correo del remitente" es requerido.');
                        return;
                    }
                    if (!this.modalForm.asuntoRespuesta) {
                        alert('El campo "Asunto de la respuesta" es requerido.');
                        return;
                    }
                    if (!this.modalForm.respuestaRecibidaPor) {
                        alert('El campo "Respuesta recibida por" es requerido.');
                        return;
                    }
                    payload.responseDate     = this.modalForm.fechaRespuesta;
                    payload.correoRemitente  = this.modalForm.correoRemitente;
                    payload.asuntoRespuesta  = this.modalForm.asuntoRespuesta;
                    payload.responseReviewBy = this.modalForm.respuestaRecibidaPor;
                }

                if (action === 'radicar') {
                    if (!this.modalForm.asunto) {
                        alert('El campo "Asunto" es requerido.');
                        return;
                    }
                    if (!this.modalForm.correoEntidad) {
                        alert('El campo "Correo entidad" es requerido.');
                        return;
                    }
                    if (!this.modalForm.numeroRadicado) {
                        alert('El campo "Número radicado" es requerido.');
                        return;
                    }
                    payload.asuntoRadicado = this.modalForm.asunto;
                    payload.correoEntidad  = this.modalForm.correoEntidad;
                    payload.numeroRadicado = this.modalForm.numeroRadicado;
                }

                this.isSaving  = true;
                this.saveError = null;

                const url = '/api/v1/entity-letters/' + this.selectedOficio.id + '/action';
                console.log('[NF] submitModal url=' + url + ' payload=' + JSON.stringify(payload));

                updateEntity(url, payload, (function (status, response) {
                    this.isSaving = false;

                    if (status === 200) {
                        setTimeout(() => {
                            const overlay = document.getElementById('successOverlay');
                            if (overlay) overlay.style.display = 'none';
                        }, 1200);

                        this.closeModal();
                        this.loadOficios();
                    } else if (status === 401) {
                        location.assign('/static/landing.html');
                    } else if (status === 422) {
                        this.saveError = (response && response.error) ? response.error : 'Transición de estado no permitida.';
                    } else {
                        this.saveError = (response && response.error)
                            ? response.error
                            : 'No se pudo guardar el oficio. Intenta de nuevo.';
                    }
                }).bind(this));
            },

            /* ── E08: Cuando selecciona departamento en modal proyectar ─────────── */

            onDepartmentChange() {
                var deptId = this.modalForm.departmentId;
                console.log('[NF] onDepartmentChange deptId=' + deptId + ' allCities=' + this.allCities.length);
                var filtered = deptId
                    ? this.allCities.filter(function (c) { return String(c.departmentId) === String(deptId); })
                    : [];
                console.log('[NF] cities filtered=' + filtered.length);
                this.modalForm.cities        = filtered;
                this.modalForm.cityId        = '';
                this.modalForm.townId        = '';
                this.modalForm.entityBranchId = '';
                this.modalForm.entityName    = '';
                this.modalForm.towns         = [];
                this.modalForm.entityBranches = [];
            },

            /* ── E09: Cuando selecciona ciudad en modal proyectar ───────────────── */

            onCityChange() {
                var cityId = this.modalForm.cityId;
                this.modalForm.townId         = '';
                this.modalForm.entityBranchId = '';
                this.modalForm.entityName     = '';
                this.modalForm.towns          = [];
                this.modalForm.entityBranches = [];

                if (!cityId) return;

                var self = this;
                getData('/api/v1/locations/towns?city_id=' + encodeURIComponent(cityId), function (status, response) {
                    if (status === 200) {
                        self.modalForm.towns = Array.isArray(response) ? response : (response && response.items ? response.items : []);
                    }
                }, true);
            },

            /* ── E10: Cuando selecciona municipio en modal proyectar ────────────── */

            onTownChange() {
                this.modalForm.entityBranchId = '';
                this.modalForm.entityName     = '';
                this.modalForm.entityBranches = [];
                this.buscarEntidadesProyectar();
            },

            /* ── Cuando selecciona sector en modal proyectar ─────────────────────
               El sector filtra las entidades del municipio elegido (igual que el
               buscador de case-entities.js) — requerido junto con Municipio antes
               de consultar /api/v1/entity-branches. */
            onSectorChange() {
                this.modalForm.entityBranchId = '';
                this.modalForm.entityName     = '';
                this.modalForm.entityBranches = [];
                this.buscarEntidadesProyectar();
            },

            buscarEntidadesProyectar() {
                var townId = this.modalForm.townId;
                var sector = this.modalForm.sector;
                if (!townId || !sector) return;

                var self = this;
                var url = '/api/v1/entity-branches?town_code=' + encodeURIComponent(townId) + '&sector=' + encodeURIComponent(sector);
                getData(url, function (status, response) {
                    if (status === 200) {
                        self.modalForm.entityBranches = Array.isArray(response) ? response : [];
                        console.log('[NF] entityBranches town_code=' + townId + ' sector=' + sector + ' count=' + self.modalForm.entityBranches.length + ' first=' + JSON.stringify(self.modalForm.entityBranches[0]));
                    }
                }, true);
            },

            logout() {
                logout('/seguridad/logout');
            }
        },

        watch: {
            filters: {
                deep: true,
                handler() {
                    if (this.suppressEstadoWatch) {
                        this.suppressEstadoWatch = false;
                        return;
                    }
                    if (this.queueStateForTab(this.currentTab) && this.filters.estado) {
                        this.currentTab = 'todos';
                    }
                    this.currentPage = 0;
                    clearTimeout(this.filterDebounceTimer);
                    this.filterDebounceTimer = setTimeout(() => {
                        this.loadOficios();
                    }, 350);
                }
            }
        }
    });

    // Entidad a la que va el oficio y sus datos de contacto; se usa en la tabla y en los modales.
    home.component('nf-entidad', {
        delimiters: ['${', '}'],
        props: { branchId: [Number, String], nombre: String, correo: String },
        data() { return { contacto: null, estado: '' }; },
        watch: { branchId: { immediate: true, handler() { this.cargar(); } } },
        computed: {
            datos() {
                const c = this.contacto || {};
                return [
                    ['Institución', c.organization],
                    ['Dirección', c.address],
                    ['Municipio', c.town],
                    ['Teléfono', c.phone],
                    ['Correo', c.email],
                    ['Correo usado al radicar', this.correo],
                    ['Horario', c.openingHours]
                ].filter((d) => d[1] && d[1] !== '—');
            }
        },
        methods: {
            cargar() {
                const id = Number(this.branchId) || 0; // «otra» entidad no tiene sede
                this.contacto = null;
                this.estado = id ? 'cargando' : '';
                if (!id) return;
                getData('/api/v1/entity-branches/' + id + '/contact', (status, response) => {
                    if (Number(this.branchId) !== id) return; // ya se eligió otra
                    this.estado = status === 200 ? '' : 'error';
                    this.contacto = status === 200 ? response : null;
                }, true);
            }
        },
        template: `
            <div class="nf-entidad">
                <div class="nf-entidad-titulo">Oficio dirigido a</div>
                <div class="nf-entidad-nombre">\${ nombre || (contacto && contacto.branchName) || 'Entidad por definir' }</div>
                <div v-if="estado === 'cargando'" class="nf-entidad-aviso">Cargando contacto...</div>
                <div v-else-if="estado === 'error'" class="nf-entidad-aviso">No se pudo cargar el contacto.</div>
                <dl v-if="datos.length" class="nf-entidad-datos">
                    <template v-for="d in datos" :key="d[0]"><dt>\${ d[0] }</dt><dd>\${ d[1] }</dd></template>
                </dl>
                <div v-if="!estado && (!contacto || (!contacto.phone && !contacto.email))" class="nf-entidad-aviso">Sin teléfono ni correo registrados para esta entidad.</div>
            </div>`
    });

    home.mount('#app');

    /* ── Configuración para el componente hijo OficiosList ──────────────────
     *
     * Angular-like: el "componente padre" (esta pantalla) le pasa parámetros
     * al "componente hijo" (oficios-list) antes de que éste cargue y se monte.
     *
     * El orden de ejecución garantiza que este objeto esté disponible cuando
     * oficios-list.js lee window.OficiosListConfig en su función mount().
     *
     * Para filtrar por caso:    { caseId:    '<uuid>' }
     * Para filtrar por barrera: { barrierId: '<uuid>' }
     * Para filtrar por usuario: { userId:    '<icode>' }
     * ─────────────────────────────────────────────────────────────────────── */
    /*window.OficiosListConfig = {
        caseId:    '019d020a-16cf-7c25-8744-5c1fd6f43a72',
        barrierId: '34e367b4-ea59-4936-b080-5e5491a60380',
    };*/

})();
