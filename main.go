package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"apiwhats/internal/api"
	"apiwhats/internal/whatsapp"

	"github.com/gin-gonic/gin"
)

func main() {
	// Inicializar cliente WhatsApp com contexto
	ctx := context.Background()
	client, err := whatsapp.NewClient(ctx)
	if err != nil {
		log.Fatal("Erro ao inicializar cliente WhatsApp:", err)
	}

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
	r.Static("/uploads", "./uploads")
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
	log.Printf("Interface disponível em: http://localhost:%s", port)
	log.Printf("API endpoints em: http://localhost:%s/api", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Erro ao iniciar o servidor:", err)
	}
}
