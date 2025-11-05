package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"backend-go/database"
	"backend-go/models"
	"backend-go/routes"
)

func main() {
	router := gin.Default()

	// 🔓 Configurar CORS para permitir peticiones desde tu frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 🗄️ Conectar base de datos
	database.Conectar()

	// 🧩 Migrar modelos (crear tablas y relaciones)
	err := database.DB.AutoMigrate(&models.Mascota{}, &models.Cuidado{})
	if err != nil {
		panic("❌ Error al migrar modelos: " + err.Error())
	}

	// 🚀 Registrar rutas
	routes.MascotaRoutes(router)
	routes.CuidadoRoutes(router)

	// 🌍 Iniciar servidor
	router.Run(":8080")
}

