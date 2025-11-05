package models

import "gorm.io/gorm"

// Mascota representa los datos básicos de una mascota.
type Mascota struct {
	gorm.Model
	Nombre          string    `json:"nombre"`
	Especie         string    `json:"especie"`
	Raza            string    `json:"raza"`
	FechaNacimiento string    `json:"fecha_nacimiento"`
	Sexo            string    `json:"sexo"`
	Cuidados        []Cuidado `json:"cuidados" gorm:"foreignKey=MascotaID"` // 🔗 Relación uno-a-muchos
}

