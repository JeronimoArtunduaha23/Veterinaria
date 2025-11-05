package routes

import (
	"backend-go/database"
	"backend-go/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CuidadoRoutes(r *gin.Engine) {

	// ✅ Obtener todos los cuidados
	r.GET("/api/cuidados", func(c *gin.Context) {
		var cuidados []models.Cuidado
		database.DB.Find(&cuidados)
		c.JSON(http.StatusOK, cuidados)
	})

	// ✅ Obtener cuidados de una mascota específica
	r.GET("/api/cuidados/mascota/:id", func(c *gin.Context) {
		mascotaID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
			return
		}

		var cuidados []models.Cuidado
		database.DB.Where("mascota_id = ?", mascotaID).Find(&cuidados)
		c.JSON(http.StatusOK, cuidados)
	})

	// ✅ Crear un nuevo cuidado (asociado a mascota)
	r.POST("/api/cuidados", func(c *gin.Context) {
		var nuevo models.Cuidado
		if err := c.ShouldBindJSON(&nuevo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verificar que la mascota exista antes de guardar
		var mascota models.Mascota
		if err := database.DB.First(&mascota, nuevo.MascotaID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
			return
		}

		// Guardar el cuidado
		database.DB.Create(&nuevo)
		c.JSON(http.StatusOK, nuevo)
	})

	// ✏️ Actualizar un cuidado existente
	r.PUT("/api/cuidados/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
			return
		}

		var existente models.Cuidado
		if err := database.DB.First(&existente, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cuidado no encontrado"})
			return
		}

		var actualizado models.Cuidado
		if err := c.ShouldBindJSON(&actualizado); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Mantener el ID original
		actualizado.ID = existente.ID

		database.DB.Model(&existente).Updates(actualizado)
		c.JSON(http.StatusOK, actualizado)
	})

	// 🗑️ Eliminar un cuidado
	r.DELETE("/api/cuidados/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
			return
		}

		var cuidado models.Cuidado
		if err := database.DB.First(&cuidado, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cuidado no encontrado"})
			return
		}

		database.DB.Delete(&cuidado)
		c.JSON(http.StatusOK, gin.H{"message": "Cuidado eliminado correctamente"})
	})
}