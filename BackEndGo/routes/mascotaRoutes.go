package routes

import (
	"backend-go/database"
	"backend-go/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MascotaRoutes define las rutas relacionadas con las mascotas.
func MascotaRoutes(r *gin.Engine) {
	// 🟢 Obtener todas las mascotas
	r.GET("/api/mascotas", func(c *gin.Context) {
		var mascotas []models.Mascota
		database.DB.Find(&mascotas)
		c.JSON(http.StatusOK, mascotas)
	})

	// 🟡 Crear una nueva mascota
	r.POST("/api/mascotas", func(c *gin.Context) {
		var nuevaMascota models.Mascota
		if err := c.ShouldBindJSON(&nuevaMascota); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		database.DB.Create(&nuevaMascota)
		c.JSON(http.StatusOK, nuevaMascota)
	})

	// 🔵 Editar una mascota existente
	r.PUT("/api/mascotas/:id", func(c *gin.Context) {
		id := c.Param("id")
		var mascota models.Mascota

		// Buscar la mascota
		if err := database.DB.First(&mascota, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
			return
		}

		// Leer los nuevos datos
		var datosActualizados models.Mascota
		if err := c.ShouldBindJSON(&datosActualizados); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Actualizar campos
		mascota.Nombre = datosActualizados.Nombre
		mascota.Especie = datosActualizados.Especie
		mascota.Raza = datosActualizados.Raza
		mascota.FechaNacimiento = datosActualizados.FechaNacimiento
		mascota.Sexo = datosActualizados.Sexo

		database.DB.Save(&mascota)
		c.JSON(http.StatusOK, mascota)
	})

	// 🔴 Eliminar una mascota
	r.DELETE("/api/mascotas/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
			return
		}

		var mascota models.Mascota
		if err := database.DB.First(&mascota, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
			return
		}

		// Eliminar mascota
		database.DB.Delete(&mascota)
		c.JSON(http.StatusOK, gin.H{"message": "Mascota eliminada correctamente"})
	})
}

