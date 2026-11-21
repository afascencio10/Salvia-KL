package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"bitsflow/salvia/service"
)

type deshecho struct {
	directoryID      string
	borrarDirectorio bool
	sedeICode        string
	borrarSede       bool
}

// altaFalsa registra qué pasos se ejecutaron y qué se deshizo.
type altaFalsa struct {
	pasos      []string
	deshechos  []deshecho
	sedeCreada bool
	sedeStatus int
	userCode   int
	userBody   string
}

func (f *altaFalsa) deps() altaDeps {
	return altaDeps{
		crearDirectorio: func(context.Context, service.CreateDirectoryInput) (string, int, string) {
			f.pasos = append(f.pasos, "directorio")
			return "dir-1", 0, ""
		},
		asegurarSede: func(_ context.Context, id string) (sedeResuelta, bool, int, string) {
			f.pasos = append(f.pasos, "sede")
			if f.sedeStatus != 0 {
				return sedeResuelta{}, false, f.sedeStatus, "sin sede"
			}
			return sedeResuelta{ICode: id, BranchName: "Fiscalía X", EntityName: "Fiscalía General de la Nación", TownCode: "91001000"}, f.sedeCreada, 0, ""
		},
		rolEntidad: func(context.Context) string { return "rol-et" },
		crearUsuario: func(string) (int, string) {
			f.pasos = append(f.pasos, "usuario")
			if f.userCode == 0 {
				return http.StatusOK, `{"ok":true}`
			}
			return f.userCode, f.userBody
		},
		deshacer: func(_ context.Context, id string, bd bool, sede string, bs bool) {
			f.deshechos = append(f.deshechos, deshecho{id, bd, sede, bs})
		},
	}
}

func usuarioValido() usuarioEntidadInput {
	return usuarioEntidadInput{
		Names: "Ana", LastNames: "Ruiz", Login: "ana.ruiz", Pass: "Abcdef1!", Pass2: "Abcdef1!",
		Gender: "f", DocType: "cc", DocNumber: "123", EmailStr: "a@b.co", PhoneNumberStr: "3000000000",
	}
}

func directorioNuevo(tipo string) *service.CreateDirectoryInput {
	return &service.CreateDirectoryInput{Name: "Fiscalía X", Type: tipo, Address: "Calle 1"}
}

func TestAltaConUsuarioEnOrden(t *testing.T) {
	f := &altaFalsa{sedeCreada: true}
	status, body := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo("FI"), usuarioValido())

	if status != http.StatusCreated {
		t.Fatalf("→ %d (%s), esperaba 201", status, body)
	}
	if got := strings.Join(f.pasos, ","); got != "directorio,sede,usuario" {
		t.Errorf("orden de pasos %q, esperaba directorio,sede,usuario", got)
	}
	if len(f.deshechos) != 0 {
		t.Errorf("no debía deshacer nada y deshizo %v", f.deshechos)
	}
}

// Es lo que protege los datos: si el usuario falla, se borra lo que creó esta
// petición y solo eso.
func TestAltaDeshaceLoCreadoSiFallaElUsuario(t *testing.T) {
	f := &altaFalsa{sedeCreada: true, userCode: http.StatusBadRequest, userBody: `{"user":{"login":"ya existe"}}`}
	status, body := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo("FI"), usuarioValido())

	if status != http.StatusBadRequest || string(body) != `{"user":{"login":"ya existe"}}` {
		t.Errorf("→ %d %s, esperaba el 400 del usuario sin tocar", status, body)
	}
	want := []deshecho{{"dir-1", true, "dir-1", true}}
	if !reflect.DeepEqual(f.deshechos, want) {
		t.Errorf("deshizo %v, esperaba %v", f.deshechos, want)
	}
}

// Registro y sede que ya existían no se tocan, falle lo que falle.
func TestAltaNoBorraLoQueYaExistia(t *testing.T) {
	f := &altaFalsa{sedeCreada: false, userCode: http.StatusBadRequest, userBody: `{"x":1}`}
	altaUsuarioEntidad(context.Background(), f.deps(), "dir-existente", nil, usuarioValido())

	if strings.Contains(strings.Join(f.pasos, ","), "directorio") {
		t.Error("con un registro existente no se debe crear otro")
	}
	want := []deshecho{{"dir-existente", false, "dir-existente", false}}
	if !reflect.DeepEqual(f.deshechos, want) {
		t.Errorf("deshizo %v, esperaba %v: no se debe borrar nada que ya existía", f.deshechos, want)
	}
}

// Una sede creada para un registro existente sí se retira si el usuario falla,
// pero el registro no.
func TestAltaRetiraSoloLaSedeNuevaDeUnRegistroExistente(t *testing.T) {
	f := &altaFalsa{sedeCreada: true, userCode: http.StatusBadRequest, userBody: `{"x":1}`}
	altaUsuarioEntidad(context.Background(), f.deps(), "dir-existente", nil, usuarioValido())

	want := []deshecho{{"dir-existente", false, "dir-existente", true}}
	if !reflect.DeepEqual(f.deshechos, want) {
		t.Errorf("deshizo %v, esperaba %v", f.deshechos, want)
	}
}

func TestAltaSinSedeDeshaceSoloElRegistro(t *testing.T) {
	f := &altaFalsa{sedeStatus: http.StatusNotFound}
	status, _ := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo("FI"), usuarioValido())

	if status != http.StatusNotFound {
		t.Errorf("→ %d, esperaba 404", status)
	}
	want := []deshecho{{"dir-1", true, "", false}}
	if !reflect.DeepEqual(f.deshechos, want) {
		t.Errorf("deshizo %v, esperaba %v", f.deshechos, want)
	}
	if strings.Contains(strings.Join(f.pasos, ","), "usuario") {
		t.Error("sin sede no se debe intentar crear el usuario")
	}
}

// Un tipo sin entidad detrás no debe llegar a crear el registro: se rechaza antes.
func TestAltaTipoSinEntidadNoCreaNada(t *testing.T) {
	for _, tipo := range []string{"HO", "RU", "LE", "PE", ""} {
		f := &altaFalsa{}
		status, _ := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo(tipo), usuarioValido())
		if status != http.StatusBadRequest {
			t.Errorf("tipo %q → %d, esperaba 400", tipo, status)
		}
		if len(f.pasos) != 0 || len(f.deshechos) != 0 {
			t.Errorf("tipo %q tocó la base: pasos=%v deshechos=%v", tipo, f.pasos, f.deshechos)
		}
	}
}

func TestAltaValidaAntesDeCrearNada(t *testing.T) {
	sinGenero := usuarioValido()
	sinGenero.Gender = ""
	distintas := usuarioValido()
	distintas.Pass2 = "otra"

	for nombre, u := range map[string]usuarioEntidadInput{"sin género": sinGenero, "contraseñas distintas": distintas} {
		f := &altaFalsa{}
		status, _ := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo("FI"), u)
		if status != http.StatusBadRequest || len(f.pasos) != 0 {
			t.Errorf("%s → %d, pasos=%v; esperaba 400 sin tocar la base", nombre, status, f.pasos)
		}
	}
}

// El stack antiguo devuelve los errores internos como texto plano; el cliente
// espera siempre JSON.
func TestAltaEnvuelveErroresDeTextoPlano(t *testing.T) {
	f := &altaFalsa{sedeCreada: true, userCode: http.StatusInternalServerError, userBody: "connection reset"}
	status, body := altaUsuarioEntidad(context.Background(), f.deps(), "", directorioNuevo("FI"), usuarioValido())

	var parsed map[string]string
	if status != http.StatusInternalServerError || json.Unmarshal(body, &parsed) != nil || parsed["error"] != "connection reset" {
		t.Errorf("→ %d %s, esperaba un JSON con el error", status, body)
	}
}

// Solo acceso: bastan nombres, apellidos, correo, login y contraseña; el resto sale del login.
func TestAltaSoloAccesoCompletaElPerfil(t *testing.T) {
	var payload string
	f := &altaFalsa{}
	d := f.deps()
	d.crearUsuario = func(p string) (int, string) { payload = p; return http.StatusOK, `{}` }
	u := usuarioEntidadInput{Names: "Ana", LastNames: "Ruiz", EmailStr: "ana@x.co", Login: "fiscalia.x", Pass: "Abcdef1!", Pass2: "Abcdef1!", SoloAcceso: true}

	if status, body := altaUsuarioEntidad(context.Background(), d, "dir-1", nil, u); status != http.StatusCreated {
		t.Fatalf("→ %d (%s), esperaba 201", status, body)
	}
	for _, esperado := range []string{`"names":"Ana"`, `"emailStr":"ana@x.co"`, `"docNumber":"SN-fiscalia.x"`, `"lastNames":"Ruiz"`, `"gender":"ot"`} {
		if !strings.Contains(payload, esperado) {
			t.Errorf("payload sin %s: %s", esperado, payload)
		}
	}

	sinClave := usuarioEntidadInput{Names: "Ana", LastNames: "Ruiz", EmailStr: "ana@x.co", Login: "fiscalia.x", SoloAcceso: true}
	g := &altaFalsa{}
	if status, _ := altaUsuarioEntidad(context.Background(), g.deps(), "dir-1", nil, sinClave); status != http.StatusBadRequest || len(g.pasos) != 0 {
		t.Errorf("sin contraseña → %d, pasos=%v; esperaba 400 sin tocar la base", status, g.pasos)
	}
}

// phone_number_data mide 16 en la base: el relleno debe caber aunque el login sea largo.
func TestSoloAccesoRellenoCabeEnLasColumnas(t *testing.T) {
	vistos := map[string]bool{}
	for _, login := range []string{"ab", "entidad.fiscalia.seccional.armenia.quindio", "Entidad.Fiscalia.Seccional.Armenia.Quindio.2"} {
		u := usuarioEntidadInput{Login: login, SoloAcceso: true}.conPerfilDeSede()
		if n := len([]rune(u.PhoneNumberStr)); n > 16 || n < 6 {
			t.Errorf("teléfono de relleno de %q mide %d, debe ir entre 6 y 16", login, n)
		}
		if n := len([]rune(u.DocNumber)); n > 32 || n < 5 {
			t.Errorf("documento de relleno de %q mide %d, debe ir entre 5 y 32", login, n)
		}
		if vistos[u.PhoneNumberStr] {
			t.Errorf("teléfono de relleno repetido: %s", u.PhoneNumberStr)
		}
		vistos[u.PhoneNumberStr] = true
	}

	largo := usuarioValido()
	largo.PhoneNumberStr = "30000000000000000"
	f := &altaFalsa{}
	if status, _ := altaUsuarioEntidad(context.Background(), f.deps(), "dir-1", nil, largo); status != http.StatusBadRequest || len(f.pasos) != 0 {
		t.Errorf("teléfono de 17 caracteres → %d, pasos=%v; esperaba 400 sin tocar la base", status, f.pasos)
	}
}

func TestPayloadUsuarioEntidad(t *testing.T) {
	raw, err := payloadUsuarioEntidad(usuarioValido(), "rol-et", "91001000", "sede-1")
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		User    map[string]interface{} `json:"user"`
		Profile map[string]interface{} `json:"profile"`
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}

	checks := map[string]bool{
		"lang es sp (obligatorio en el backend)": p.User["lang"] == "sp",
		"rol entidad":                            reflect.DeepEqual(p.User["roleIds"], []interface{}{"rol-et"}),
		"municipio de la sede":                   p.Profile["townSelected"] == "91001000",
		"sede":                                   p.Profile["branchSelected"] == "sede-1",
		"género (obligatorio)":                   p.Profile["gender"] == "f",
		"contraseña intacta":                     p.User["pass"] == "Abcdef1!" && p.User["pass2"] == "Abcdef1!",
	}
	for nombre, ok := range checks {
		if !ok {
			t.Errorf("payload sin %s: %s", nombre, raw)
		}
	}
}
