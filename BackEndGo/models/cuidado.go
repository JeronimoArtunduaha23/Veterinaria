package models

// Cuidado representa un cuidado asociado a una mascota.
type Cuidado struct {
	ID          uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	Tipo        string `json:"tipo"`
	Descripcion string `json:"descripcion"`
	Fecha       string `json:"fecha"`
	MascotaID   uint   `json:"mascotaId"` // 🔗 Relación con Mascota (clave foránea)
}


