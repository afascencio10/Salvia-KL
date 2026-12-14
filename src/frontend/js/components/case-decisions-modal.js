(function() {
    var registrationErrorMessage = 'Este caso aún se encuentra en fase de registro, por lo cual no se puede actualizar desde este archivo.';
    var vueApp = (typeof app !== 'undefined') ? app : (typeof home !== 'undefined' ? home : null);
    if (!vueApp) {
        console.error('[case-decisions-modal] No se encontró app/home.');
        return;
    }

    vueApp.component('case-decisions-modal', {
        template: window.__caseDecisionsModalTpl || '#tpl-case-decisions-modal',
        delimiters: ['${', '}'],
        data: function() {
            return {
                visible: false,
                file: null,
                loading: false,
                loadingMessage: '',
                errorMessage: '',
                preview: null,
                result: null,
            };
        },
        computed: {
            errorSource: function() {
                if (this.result && this.result.errors) {
                    return this.result.errors;
                }
                if (this.preview && this.preview.errors) {
                    return this.preview.errors;
                }
                return [];
            },
            registrationErrors: function() {
                return this.errorSource.filter(function(item) {
                    return item && item.message === registrationErrorMessage;
                });
            },
            groupRegistrationErrors: function() {
                return this.registrationErrors.length >= 2;
            },
            registrationErrorSummary: function() {
                var n = this.registrationErrors.length;
                return n + ' casos aún se encuentran en fase de registro, por lo cual no se pueden actualizar desde este archivo.';
            },
            listedErrors: function() {
                if (!this.groupRegistrationErrors) {
                    return this.errorSource;
                }
                return this.errorSource.filter(function(item) {
                    return !item || item.message !== registrationErrorMessage;
                });
            },
            visibleErrors: function() {
                return this.listedErrors.slice(0, 30);
            },
            hiddenErrorCount: function() {
                var total = 0;
                if (this.result && this.result.errorCount) {
                    total = this.result.errorCount;
                } else if (this.preview && this.preview.errorCount) {
                    total = this.preview.errorCount;
                }
                var grouped = this.groupRegistrationErrors ? this.registrationErrors.length : 0;
                return Math.max(0, total - grouped - this.visibleErrors.length);
            },
        },
        methods: {
            open: function() {
                this.file = null;
                this.loading = false;
                this.loadingMessage = '';
                this.errorMessage = '';
                this.preview = null;
                this.result = null;
                this.visible = true;
            },
            close: function() {
                if (this.loading) {
                    return;
                }
                this.visible = false;
            },
            onFileChange: function(event) {
                var files = event.target.files;
                this.file = files && files.length ? files[0] : null;
                this.preview = null;
                this.result = null;
                this.errorMessage = '';
            },
            review: function() {
                this.sendFile('/api/v1/cases/decisions/preview', false);
            },
            apply: function() {
                this.sendFile('/api/v1/cases/decisions/apply', true);
            },
            sendFile: function(url, isApply) {
                var self = this;
                if (!self.file || self.loading) {
                    return;
                }
                self.loading = true;
                self.loadingMessage = isApply ? 'Importando decisiones…' : 'Revisando archivo…';
                self.errorMessage = '';
                var body = new FormData();
                body.append('file', self.file);
                fetch(url, { method: 'POST', body: body })
                    .then(function(res) {
                        return res.json().then(function(data) {
                            return { ok: res.ok, data: data };
                        });
                    })
                    .then(function(response) {
                        self.loading = false;
                        if (!response.ok) {
                            self.errorMessage = (response.data && response.data.error) || 'No se pudo procesar el archivo.';
                            return;
                        }
                        if (isApply) {
                            self.result = response.data;
                            if (response.data.updated > 0) {
                                self.$emit('applied');
                            }
                            return;
                        }
                        self.preview = response.data;
                    })
                    .catch(function() {
                        self.loading = false;
                        self.errorMessage = 'No se pudo procesar el archivo.';
                    });
            },
        },
    });
})();
