package controller

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"bitsflow/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Ver models.EntidadPorTipoDirectorio.
var entidadPorTipoDirectorio = models.EntidadPorTipoDirectorio

const maxTextoSede = 254

// recortaTexto deja el texto dentro del ancho de la columna, cortando por runas
// para no partir una tilde por la mitad.
func recortaTexto(texto string, max int) string {
	texto = strings.TrimSpace(texto)
	r := []rune(texto)
	if len(r) <= max {
		return texto
	}
	return strings.TrimSpace(string(r[:max]))
}

const maxOmitidasListadas = 200

// Sin municipio, la app móvil igual los lista enteros.
var tiposNacionales = map[string]bool{
	models.DirectoryTypeRedUrgencias:     true,
	models.DirectoryTypeLineasEmergencia: true,
}

func genericaDelSector(sector string) string { return models.GenericaDelSector(sector) }

type sedeOmitida struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Municipio string `json:"municipio"`
	Motivo    string `json:"motivo"`
}

type resumenTipo struct {
	Registros       int `json:"registros"`
	SedesCreadas    int `json:"sedesCreadas"`
	SedesYaExistian int `json:"sedesYaExistian"`
	Omitidas        int `json:"omitidas"`
}

type sedesDirectorioResult struct {
	Aplicado             bool                    `json:"aplicado"`
	Registros            int                     `json:"registros"`
	SedesCreadas         int                     `json:"sedesCreadas"`
	SedesReutilizadas    int                     `json:"sedesReutilizadas"`
	SedesYaExistian      int                     `json:"sedesYaExistian"`
	ContactosGuardados   int                     `json:"contactosGuardados"`
	SedesOtraSinRegistro int                     `json:"sedesOtraSinRegistro"`
	TextosRecortados     int                     `json:"textosRecortados"`
	PorTipo              map[string]*resumenTipo `json:"porTipo"`
	OmitidasPorMotivo    map[string]int          `json:"omitidasPorMotivo"`
	Omitidas             []sedeOmitida           `json:"omitidas,omitempty"`
}

// MigrateSedesDirectorio lleva todo el Directorio de Entidades a salvia.entity_branch
// y copia su contacto, horario, tipo, sector y estado a salvia.entity_branch_contact.
// Cada registro queda con el id del directorio como icode, así que volver a
// correrla no duplica nada, y el contacto que ya exista no se sobrescribe.
//
// Sin parámetros solo simula y devuelve el reporte; con aplicar=true escribe, todo
// en una transacción: si algo falla no queda nada a medias.
//
// No crea sedes en municipios homónimos. El directorio resolvió varias filas al
// municipio equivocado — la Fiscalía Seccional de Armenia, Quindío quedó con el
// DIVIPOLA de Armenia, Antioquia — y ahí el dato de origen está mal, no la
// migración. Esas filas salen en "omitidas" para corregirlas en el directorio.
//
//	POST /api/v1/admin/migrate/sedes-directorio              (simula)
//	POST /api/v1/admin/migrate/sedes-directorio?aplicar=true (escribe)
func (c *MigrateController) MigrateSedesDirectorio(ctx *gin.Context) {
	aplicar := ctx.Query("aplicar") == "true"
	res := sedesDirectorioResult{
		Aplicado:          aplicar,
		PorTipo:           map[string]*resumenTipo{},
		OmitidasPorMotivo: map[string]int{},
	}
	err := c.db.WithContext(ctx.Request.Context()).Transaction(func(db *gorm.DB) error {
		return migraSedesDirectorio(db, aplicar, &res)
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no se guardó nada: " + err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, res)
}

type sedeFila struct {
	ID        string   `gorm:"column:id"`
	Nombre    string   `gorm:"column:name"`
	Direccion string   `gorm:"column:address"`
	Tipo      string   `gorm:"column:type"`
	Sector    *string  `gorm:"column:sector"`
	Telefono  *string  `gorm:"column:phone"`
	Correo    *string  `gorm:"column:email"`
	Horario   *string  `gorm:"column:opening_hours"`
	Activo    bool     `gorm:"column:active"`
	Municipio *string  `gorm:"column:city_name"`
	TownCode  string   `gorm:"column:town_code"`
	Latitud   *float64 `gorm:"column:latitude"`
	Longitud  *float64 `gorm:"column:longitude"`
}

func migraSedesDirectorio(db *gorm.DB, aplicar bool, res *sedesDirectorioResult) error {
	type entidadFila struct {
		EntityID   int64  `gorm:"column:entity_id"`
		EntityName string `gorm:"column:entity_name"`
		ICode      string `gorm:"column:entity_i_code"`
	}
	var entidades []entidadFila
	if err := db.Raw(`SELECT entity_id, entity_name, entity_i_code FROM salvia.entity`).Scan(&entidades).Error; err != nil {
		return fmt.Errorf("listando entidades: %w", err)
	}
	idPorClave := make(map[string]int64, len(entidades))
	idPorICode := make(map[string]int64, len(entidades))
	for _, e := range entidades {
		idPorClave[claveNombre(e.EntityName)] = e.EntityID
		idPorICode[e.ICode] = e.EntityID
	}

	// Un mismo nombre de municipio en varios departamentos: el directorio no
	// distingue cuál es, así que no se puede confiar en su DIVIPOLA.
	var homonimos []string
	db.Raw(`SELECT city_name FROM security.city GROUP BY city_name HAVING COUNT(*) > 1`).Scan(&homonimos)
	esHomonimo := make(map[string]bool, len(homonimos))
	for _, n := range homonimos {
		esHomonimo[claveNombre(n)] = true
	}

	// Sede que ya tiene cada registro: por icode, o la enlazada desde «Otra ¿cuál?».
	var pares []struct {
		DirID    string `gorm:"column:dir_id"`
		BranchID int64  `gorm:"column:branch_id"`
	}
	if err := db.Raw(`
		SELECT d.id AS dir_id, eb.entity_branch_id AS branch_id
		FROM salvia.directories d
		JOIN salvia.entity_branch eb
		  ON eb.entity_branch_i_code = d.id OR eb.entity_branch_id = d.entity_branch_id
		ORDER BY d.id, (eb.entity_branch_i_code = d.id) DESC`).Scan(&pares).Error; err != nil {
		return fmt.Errorf("buscando sedes existentes: %w", err)
	}
	sedeDe := make(map[string]int64, len(pares))
	for _, p := range pares {
		if _, ok := sedeDe[p.DirID]; !ok {
			sedeDe[p.DirID] = p.BranchID
		}
	}

	var conContacto []int64
	if err := db.Raw(`SELECT entity_branch_id FROM salvia.entity_branch_contact`).Scan(&conContacto).Error; err != nil {
		return fmt.Errorf("listando contactos: %w", err)
	}
	tieneContacto := make(map[int64]bool, len(conContacto))
	for _, id := range conContacto {
		tieneContacto[id] = true
	}

	// Sedes que ya existen por entidad y municipio: si un registro del directorio es una de
	// ellas (mismo nombre) se le suma el contacto en vez de crear una sede repetida.
	var existentes []struct {
		ID       int64  `gorm:"column:id"`
		EntityID int64  `gorm:"column:entity_id"`
		Town     string `gorm:"column:town"`
		Name     string `gorm:"column:name"`
	}
	if err := db.Raw(`SELECT entity_branch_id AS id, entity_id, LEFT(COALESCE(entity_branch_town_code, ''), 5) AS town,
		entity_branch_name AS name FROM salvia.entity_branch`).Scan(&existentes).Error; err != nil {
		return fmt.Errorf("listando sedes: %w", err)
	}
	type sedeConocida struct {
		id   int64
		name string
	}
	porEntidadMunicipio := map[string][]sedeConocida{}
	for _, e := range existentes {
		k := fmt.Sprintf("%d|%s", e.EntityID, e.Town)
		porEntidadMunicipio[k] = append(porEntidadMunicipio[k], sedeConocida{e.ID, e.Name})
	}
	// sedeUnica devuelve la sede libre con ese nombre solo si hay una; con varias no se sabe cuál es.
	sedeUnica := func(entityID int64, town, nombre string) int64 {
		if len(town) < 5 {
			return 0
		}
		var id int64
		n := 0
		for _, s := range porEntidadMunicipio[fmt.Sprintf("%d|%s", entityID, town[:5])] {
			if !tieneContacto[s.id] && models.MismaSede(nombre, s.name) {
				id = s.id
				n++
			}
		}
		if n != 1 {
			return 0
		}
		return id
	}

	// Una sede de alcaldía por municipio: a ella va el contacto de los registros AL.
	var alcaldias []struct {
		Town string `gorm:"column:town"`
		ID   int64  `gorm:"column:id"`
	}
	if idAlc := idPorClave[claveNombre(entidadAlcaldias)]; idAlc != 0 {
		if err := db.Raw(`SELECT LEFT(entity_branch_town_code, 5) AS town, MIN(entity_branch_id) AS id
		        FROM salvia.entity_branch WHERE entity_id = ? GROUP BY 1`, idAlc).Scan(&alcaldias).Error; err != nil {
			return fmt.Errorf("listando alcaldías: %w", err)
		}
	}
	alcaldiaDe := make(map[string]int64, len(alcaldias))
	for _, a := range alcaldias {
		if a.Town != "" {
			alcaldiaDe[a.Town] = a.ID
		}
	}

	// town_i_code guarda el DIVIPOLA cuando viene, igual que lo lee el Directorio
	// de Entidades; si no, se cae al menor centro poblado del municipio.
	var filas []sedeFila
	if err := db.Raw(`
		SELECT d.id, d.name, d.address, d.type, d.sector, d.phone, d.email, d.opening_hours, d.active,
		       c.city_name,
		       COALESCE(NULLIF(TRIM(d.town_i_code), ''),
		                (SELECT MIN(t.town_code) FROM security.town t WHERE t.city_id = c.city_id), '') AS town_code,
		       d.latitude, d.longitude
		FROM salvia.directories d
		LEFT JOIN security.city c ON c.city_i_code = d.city_id
		ORDER BY d.name`).Scan(&filas).Error; err != nil {
		return fmt.Errorf("listando el directorio: %w", err)
	}

	contacto := func(branchID int64, f sedeFila, tipo string) error {
		if branchID != 0 && tieneContacto[branchID] {
			return nil
		}
		res.ContactosGuardados++
		if branchID != 0 {
			tieneContacto[branchID] = true
		}
		if !aplicar {
			return nil
		}
		return db.Exec(`
			INSERT INTO salvia.entity_branch_contact
				(entity_branch_id, phone, email, opening_hours, type, sector, active)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (entity_branch_id) DO NOTHING`,
			branchID, f.Telefono, f.Correo, f.Horario, tipo, f.Sector, f.Activo).Error
	}

	for _, f := range filas {
		tipo := strings.ToUpper(strings.TrimSpace(f.Tipo))
		f.Sector = models.SectorDeTipoDirectorio(tipo, f.Sector)
		rt := res.PorTipo[tipo]
		if rt == nil {
			rt = &resumenTipo{}
			res.PorTipo[tipo] = rt
		}
		rt.Registros++
		res.Registros++

		omite := func(motivo string) {
			rt.Omitidas++
			res.OmitidasPorMotivo[motivo]++
			if len(res.Omitidas) < maxOmitidasListadas {
				municipio := ""
				if f.Municipio != nil {
					municipio = *f.Municipio
				}
				res.Omitidas = append(res.Omitidas, sedeOmitida{Nombre: f.Nombre, Tipo: tipo, Municipio: municipio, Motivo: motivo})
			}
		}
		yaExiste := func(branchID int64) error {
			rt.SedesYaExistian++
			res.SedesYaExistian++
			return contacto(branchID, f, tipo)
		}

		if id, ok := sedeDe[f.ID]; ok {
			if err := yaExiste(id); err != nil {
				return fmt.Errorf("%s: %w", f.Nombre, err)
			}
			continue
		}
		if tipo == models.DirectoryTypeAlcaldia {
			id := alcaldiaDe[models.DivipolaMunicipio(f.TownCode)]
			if id == 0 {
				omite("no hay sede de alcaldía en ese municipio")
				continue
			}
			if err := yaExiste(id); err != nil {
				return fmt.Errorf("%s: %w", f.Nombre, err)
			}
			continue
		}

		var entityID int64
		if nombreEntidad, ok := entidadPorTipoDirectorio[tipo]; ok {
			clave := claveNombre(nombreEntidad)
			if alias, ok := nombreEnBase[nombreEntidad]; ok {
				clave = claveNombre(alias)
			}
			if entityID = idPorClave[clave]; entityID == 0 {
				omite("la entidad " + nombreEntidad + " no existe: corre antes entidades-acciones")
				continue
			}
		} else {
			sector := ""
			if f.Sector != nil {
				sector = strings.ToUpper(strings.TrimSpace(*f.Sector))
			}
			icode := genericaDelSector(sector)
			if entityID = idPorICode[icode]; entityID == 0 {
				omite("falta la entidad genérica " + icode + ": corre antes sedes-genericas")
				continue
			}
		}

		town := strings.TrimSpace(f.TownCode)
		switch {
		case f.Municipio == nil && tiposNacionales[tipo]:
			town = ""
		case f.Municipio == nil:
			omite("sin municipio")
			continue
		case esHomonimo[claveNombre(*f.Municipio)]:
			omite("el municipio existe en más de un departamento y el directorio no distingue cuál")
			continue
		case town == "":
			omite("el municipio no tiene centro poblado")
			continue
		}

		if id := sedeUnica(entityID, town, f.Nombre); id != 0 {
			res.SedesReutilizadas++
			if err := yaExiste(id); err != nil {
				return fmt.Errorf("%s: %w", f.Nombre, err)
			}
			continue
		}

		nombre := recortaTexto(f.Nombre, maxTextoSede)
		direccion := recortaTexto(f.Direccion, maxTextoSede)
		if len([]rune(strings.TrimSpace(f.Nombre))) > maxTextoSede || len([]rune(strings.TrimSpace(f.Direccion))) > maxTextoSede {
			res.TextosRecortados++
		}
		if direccion == "" {
			direccion = direccionSinRegistrar
		}

		var id int64
		if aplicar {
			err := db.Raw(`
				INSERT INTO salvia.entity_branch
					(entity_branch_i_code, entity_branch_creation_date, entity_branch_update_date,
					 entity_branch_name, entity_branch_description, entity_branch_address,
					 entity_branch_latitude, entity_branch_longitude,
					 entity_branch_town_code, entity_id, entity_branch_source)
				VALUES (?, now(), now(), ?, ?, ?, ?, ?, ?, ?, 's')
				RETURNING entity_branch_id`,
				f.ID, nombre, nombre, direccion, f.Latitud, f.Longitud, town, entityID).Scan(&id).Error
			if err != nil {
				return fmt.Errorf("%s: %w", f.Nombre, err)
			}
		}
		rt.SedesCreadas++
		res.SedesCreadas++
		if err := contacto(id, f, tipo); err != nil {
			return fmt.Errorf("%s: %w", f.Nombre, err)
		}
	}

	// Sedes «Otra ¿cuál?» (gs-…) que nunca tuvieron registro en el directorio.
	var otras []struct {
		ID     int64  `gorm:"column:id"`
		Sector string `gorm:"column:sector"`
	}
	if err := db.Raw(`
		SELECT eb.entity_branch_id AS id, COALESCE(e.entity_sector, '') AS sector
		FROM salvia.entity_branch eb JOIN salvia.entity e ON e.entity_id = eb.entity_id
		WHERE eb.entity_branch_i_code LIKE 'gs-%'`).Scan(&otras).Error; err != nil {
		return fmt.Errorf("listando sedes Otra: %w", err)
	}
	for _, o := range otras {
		if tieneContacto[o.ID] {
			continue
		}
		res.SedesOtraSinRegistro++
		if !aplicar {
			continue
		}
		var sector *string
		if s, ok := models.SectorEntidadADirectorio(o.Sector); ok {
			sector = &s
		}
		if err := db.Exec(`
			INSERT INTO salvia.entity_branch_contact (entity_branch_id, type, sector, active)
			VALUES (?, ?, ?, true) ON CONFLICT (entity_branch_id) DO NOTHING`,
			o.ID, models.DirectoryTypeOtra, sector).Error; err != nil {
			return fmt.Errorf("sede Otra %d: %w", o.ID, err)
		}
	}
	return nil
}

// lockSedesDirectorio evita que dos instancias que arrancan a la vez apliquen la migración.
const lockSedesDirectorio = 7482012

// AplicarSedesDirectorioAlArrancar crea la tabla de contactos y, solo con
// SALVIA_MIGRAR_SEDES_DIRECTORIO=1, migra además las sedes del Directorio. Sin la variable no
// vuelve a crear lo que se borró de entity_branch mientras salvia.directories siga con filas.
// Es idempotente; la simulación y el detalle siguen en el endpoint.
func AplicarSedesDirectorioAlArrancar(db *gorm.DB) error {
	// La misma tabla de migrations/20261211_entity_branch_contacto.sql: EnsureMigraciones se
	// detiene en la primera migración que falla, y sin esta tabla el Directorio no carga.
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS salvia.entity_branch_contact (
			entity_branch_id integer PRIMARY KEY REFERENCES salvia.entity_branch (entity_branch_id) ON DELETE CASCADE,
			phone text, email text, opening_hours text,
			type varchar(2), sector varchar(2),
			active boolean NOT NULL DEFAULT true
		)`).Error; err != nil {
		return fmt.Errorf("creando salvia.entity_branch_contact: %w", err)
	}
	if os.Getenv("SALVIA_MIGRAR_SEDES_DIRECTORIO") != "1" {
		return nil
	}
	res := sedesDirectorioResult{PorTipo: map[string]*resumenTipo{}, OmitidasPorMotivo: map[string]int{}}
	err := db.Transaction(func(tx *gorm.DB) error {
		var libre bool
		if err := tx.Raw(`SELECT pg_try_advisory_xact_lock(?)`, lockSedesDirectorio).Scan(&libre).Error; err != nil {
			return err
		}
		if !libre {
			return nil // otra instancia la está aplicando
		}
		return migraSedesDirectorio(tx, true, &res)
	})
	if err != nil {
		return err
	}
	if res.SedesCreadas+res.ContactosGuardados+res.SedesOtraSinRegistro > 0 {
		log.Printf("[INFO] sedes del Directorio: %d creada(s), %d reutilizada(s), %d contacto(s) guardado(s)",
			res.SedesCreadas, res.SedesReutilizadas, res.ContactosGuardados)
	}
	if len(res.OmitidasPorMotivo) > 0 {
		log.Printf("[INFO] sedes del Directorio omitidas: %v", res.OmitidasPorMotivo)
	}
	return nil
}
