package models

import "time"

// MapeoActor es una fila del consolidado del Mapeo de actores (cooperación,
// OSC-OBC, estabilización y medidas de emergencia). Cada columna del Excel queda
// en Datos con el nombre del diccionario de datos; las otras columnas son las que
// sirven para filtrar. La fila de origen es la llave: volver a cargar no duplica.
type MapeoActor struct {
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Categoria     string    `gorm:"type:varchar(30);not null;uniqueIndex:ux_mapeo_actor_fila,priority:1;index" json:"categoria"`
	ArchivoOrigen string    `gorm:"type:text;not null;uniqueIndex:ux_mapeo_actor_fila,priority:2" json:"archivoOrigen"`
	HojaOrigen    string    `gorm:"type:text;not null;uniqueIndex:ux_mapeo_actor_fila,priority:3" json:"hojaOrigen"`
	FilaExcel     int       `gorm:"not null;uniqueIndex:ux_mapeo_actor_fila,priority:4" json:"filaExcel"`
	Departamento  string    `gorm:"type:text;not null;default:'';index" json:"departamento"`
	Municipio     string    `gorm:"type:text;not null;default:''" json:"municipio"`
	Nombre        string    `gorm:"type:text;not null;default:''" json:"nombre"`
	Telefono      string    `gorm:"type:text;not null;default:''" json:"telefono"`
	Correo        string    `gorm:"type:text;not null;default:''" json:"correo"`
	Datos         string    `gorm:"type:jsonb;not null;default:'{}'" json:"datos"`
	UpdatedAt     time.Time `gorm:"not null;default:now()" json:"updatedAt"`
}

func (MapeoActor) TableName() string { return "salvia.mapeo_actores" }

// DataLoad registra qué archivo de datos se cargó al arrancar y con qué huella.
// Si el archivo no cambió, el arranque no vuelve a escribirlo.
type DataLoad struct {
	Nombre     string    `gorm:"type:varchar(80);primaryKey" json:"nombre"`
	Checksum   string    `gorm:"type:varchar(64);not null" json:"checksum"`
	Filas      int       `gorm:"not null" json:"filas"`
	AplicadoEn time.Time `gorm:"not null;default:now()" json:"aplicadoEn"`
}

func (DataLoad) TableName() string { return "salvia.data_load" }
