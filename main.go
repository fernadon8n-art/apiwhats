package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"apiwhats/internal/api"
	"apiwhats/internal/whatsapp"
)

func main() {
	// Inicializar cliente WhatsApp
	client := whatsapp.NewClient()

	// Configurar Gin
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Middleware CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Servir arquivos estáticos
	r.Static("/static", "./web/static")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/evolution", "./web/evolution.html")
	r.StaticFile("/manifest.json", "./web/manifest.json")
	r.StaticFile("/service-worker.js", "./web/service-worker.js")

	// Configurar rotas da API
	api.SetupRoutes(r, client)

	// Iniciar servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Servidor iniciado na porta %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Erro ao iniciar o servidor:", err)
	}
}