package api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"apiwhats/internal/whatsapp"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Handler struct {
	waClient      *whatsapp.Client
	upgrader      websocket.Upgrader
	webhookConfig *WebhookConfig
	uploadDir     string
	instances     map[string]*InstanceInfo
	instancesMux  sync.RWMutex
}

type InstanceInfo struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	Client      *whatsapp.Client `json:"-"`
	Webhook     string           `json:"webhook,omitempty"`
	CreatedAt   time.Time        `json:"createdAt"`
	Messages    int              `json:"messages"`
	Webhooks    int              `json:"webhooks"`
	Uptime      int64            `json:"uptime"`
}

type SendMessageRequest struct {
	To      string `json:"to" binding:"required"`
	Message string `json:"message,omitempty"`
	Type    string `json:"type,omitempty"` // text, image, audio, document, button, list, location, contact

	// Mídia
	MediaURL string `json:"mediaUrl,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
	MimeType string `json:"mimeType,omitempty"`

	// Botões
	Buttons    []WhatsAppButton `json:"buttons,omitempty"`
	ButtonText string           `json:"buttonText,omitempty"`
	FooterText string           `json:"footerText,omitempty"`

	// Lista
	ListTitle  string            `json:"listTitle,omitempty"`
	ListButton string            `json:"listButton,omitempty"`
	Sections   []WhatsAppSection `json:"sections,omitempty"`

	// Localização
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
	LocationName string  `json:"locationName,omitempty"`
	Address      string  `json:"address,omitempty"`

	// Contato
	ContactName  string `json:"contactName,omitempty"`
	ContactPhone string `json:"contactPhone,omitempty"`
}

type WhatsAppButton struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Type  string `json:"type,omitempty"` // reply, call, url
	URL   string `json:"url,omitempty"`
	Phone string `json:"phone,omitempty"`
}

type WhatsAppSection struct {
	Title string        `json:"title"`
	Rows  []WhatsAppRow `json:"rows"`
}

type WhatsAppRow struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type WebhookConfig struct {
	URL     string            `json:"url"`
	Secret  string            `json:"secret,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Events  []string          `json:"events,omitempty"` // message, status, qr, etc
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func SetupRoutes(router *gin.Engine, waClient *whatsapp.Client) {
	handler := &Handler{
		waClient:  waClient,
		uploadDir: "./uploads",
		instances: make(map[string]*InstanceInfo),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Permitir todas as origens para desenvolvimento
			},
		},
	}

	// Criar diretório de uploads
	os.MkdirAll(handler.uploadDir, 0755)

	// Criar instância padrão
	handler.createDefaultInstance(waClient)

	// Grupo de rotas da API
	api := router.Group("/api")
	{
		// Status e autenticação
		api.GET("/status", handler.GetStatus)
		api.POST("/connect", handler.Connect)
		api.POST("/disconnect", handler.Disconnect)
		api.GET("/qr", handler.GetQRCode)

		// Instâncias (Evolution API style)
		api.GET("/instances", handler.GetInstances)
		api.POST("/instances", handler.CreateInstance)
		api.DELETE("/instances/:id", handler.DeleteInstance)
		api.POST("/instances/:id/connect", handler.ConnectInstance)
		api.POST("/instances/:id/disconnect", handler.DisconnectInstance)
		api.GET("/instances/:id/qr", handler.GetInstanceQR)

		// Métricas
		api.GET("/metrics", handler.GetMetrics)

		// Mensagens básicas
		api.POST("/send", handler.SendMessage)
		api.GET("/messages", handler.GetMessages)

		// Mensagens com mídia
		api.POST("/send/text", handler.SendTextMessage)
		api.POST("/send/image", handler.SendImageMessage)
		api.POST("/send/audio", handler.SendAudioMessage)
		api.POST("/send/document", handler.SendDocumentMessage)
		api.POST("/send/location", handler.SendLocationMessage)
		api.POST("/send/contact", handler.SendContactMessage)

		// Mensagens interativas
		api.POST("/send/buttons", handler.SendButtonMessage)
		api.POST("/send/list", handler.SendListMessage)

		// Webhooks
		api.GET("/webhooks", handler.GetWebhooks)
		api.POST("/webhooks", handler.CreateWebhook)
		api.POST("/webhook/configure", handler.ConfigureWebhook)
		api.GET("/webhook/status", handler.GetWebhookStatus)
		api.DELETE("/webhook", handler.DeleteWebhook)
		api.POST("/webhooks/test", handler.TestWebhook)

		// Upload de arquivos
		api.POST("/upload", handler.UploadFile)

		// WebSocket para tempo real
		api.GET("/ws", handler.WebSocketHandler)
	}
}

// GetStatus retorna o status da conexão WhatsApp
func (h *Handler) GetStatus(c *gin.Context) {
	status := h.waClient.GetConnectionStatus()

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    status,
	})
}

// createDefaultInstance cria uma instância padrão
func (h *Handler) createDefaultInstance(waClient *whatsapp.Client) {
	h.instancesMux.Lock()
	defer h.instancesMux.Unlock()

	defaultInstance := &InstanceInfo{
		ID:          "default",
		Name:        "Principal",
		Description: "Instância principal do WhatsApp",
		Status:      "disconnected",
		Client:      waClient,
		CreatedAt:   time.Now(),
		Messages:    0,
		Webhooks:    0,
		Uptime:      0,
	}

	h.instances["default"] = defaultInstance
}

// GetInstances retorna todas as instâncias
func (h *Handler) GetInstances(c *gin.Context) {
	h.instancesMux.RLock()
	defer h.instancesMux.RUnlock()

	instances := make([]*InstanceInfo, 0, len(h.instances))
	for _, instance := range h.instances {
		instances = append(instances, instance)
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    instances,
	})
}

// CreateInstance cria uma nova instância
func (h *Handler) CreateInstance(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		Webhook     string `json:"webhook"`
		AutoConnect bool   `json:"autoConnect"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	// Criar novo cliente WhatsApp
	ctx := context.Background()
	newClient, err := whatsapp.NewClient(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao criar cliente WhatsApp: " + err.Error(),
		})
		return
	}

	h.instancesMux.Lock()
	defer h.instancesMux.Unlock()

	instanceID := fmt.Sprintf("instance_%d", time.Now().Unix())
	newInstance := &InstanceInfo{
		ID:          instanceID,
		Name:        req.Name,
		Description: req.Description,
		Status:      "disconnected",
		Client:      newClient,
		Webhook:     req.Webhook,
		CreatedAt:   time.Now(),
		Messages:    0,
		Webhooks:    0,
		Uptime:      0,
	}

	h.instances[instanceID] = newInstance

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Instância criada com sucesso",
		Data:    newInstance,
	})
}

// DeleteInstance exclui uma instância
func (h *Handler) DeleteInstance(c *gin.Context) {
	instanceID := c.Param("id")

	h.instancesMux.Lock()
	defer h.instancesMux.Unlock()

	instance, exists := h.instances[instanceID]
	if !exists {
		c.JSON(http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Instância não encontrada",
		})
		return
	}

	// Desconectar se estiver conectado
	if instance.Client != nil {
		instance.Client.Disconnect()
	}

	delete(h.instances, instanceID)

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Instância excluída com sucesso",
	})
}

// ConnectInstance conecta uma instância específica
func (h *Handler) ConnectInstance(c *gin.Context) {
	instanceID := c.Param("id")

	h.instancesMux.RLock()
	instance, exists := h.instances[instanceID]
	h.instancesMux.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Instância não encontrada",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := instance.Client.Connect(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao conectar: " + err.Error(),
		})
		return
	}

	instance.Status = "connecting"

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Conexão iniciada com sucesso",
		Data: map[string]interface{}{
			"needsQR": !instance.Client.IsReady(),
		},
	})
}

// DisconnectInstance desconecta uma instância específica
func (h *Handler) DisconnectInstance(c *gin.Context) {
	instanceID := c.Param("id")

	h.instancesMux.RLock()
	instance, exists := h.instances[instanceID]
	h.instancesMux.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Instância não encontrada",
		})
		return
	}

	instance.Client.Disconnect()
	instance.Status = "disconnected"

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Desconectado com sucesso",
	})
}

// GetInstanceQR obtém QR code de uma instância específica
func (h *Handler) GetInstanceQR(c *gin.Context) {
	instanceID := c.Param("id")

	h.instancesMux.RLock()
	instance, exists := h.instances[instanceID]
	h.instancesMux.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, APIResponse{
			Success: false,
			Error:   "Instância não encontrada",
		})
		return
	}

	// Verificar se já está logado
	if instance.Client.IsReady() {
		c.JSON(http.StatusOK, APIResponse{
			Success: true,
			Message: "Já está conectado e autenticado",
		})
		return
	}

	// Aguardar QR code por até 30 segundos
	timeout := time.After(30 * time.Second)
	qrChan := instance.Client.GetQRCode()

	select {
	case qrItem := <-qrChan:
		if qrItem.Event == "code" {
			c.JSON(http.StatusOK, APIResponse{
				Success: true,
				Data: map[string]string{
					"event":   qrItem.Event,
					"qrCode":  qrItem.Code,
					"expires": time.Now().Add(30 * time.Second).Unix(),
				},
			})
		} else {
			c.JSON(http.StatusOK, APIResponse{
				Success: true,
				Message: "Status: " + qrItem.Event,
				Data: map[string]interface{}{
					"event": qrItem.Event,
				},
			})
		}
	case <-timeout:
		c.JSON(http.StatusRequestTimeout, APIResponse{
			Success: false,
			Error:   "Timeout ao aguardar QR code",
		})
	}
}

// GetMetrics retorna métricas do sistema
func (h *Handler) GetMetrics(c *gin.Context) {
	h.instancesMux.RLock()
	defer h.instancesMux.RUnlock()

	totalMessages := 0
	totalWebhooks := 0

	for _, instance := range h.instances {
		totalMessages += instance.Messages
		totalWebhooks += instance.Webhooks
	}

	metrics := map[string]interface{}{
		"instances": len(h.instances),
		"messages":  totalMessages,
		"webhooks":  totalWebhooks,
		"uptime":    time.Now().Unix() % 86400, // Simular uptime
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    metrics,
	})
}

// GetWebhooks retorna todos os webhooks
func (h *Handler) GetWebhooks(c *gin.Context) {
	webhooks := []map[string]interface{}{}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    webhooks,
	})
}

// CreateWebhook cria um novo webhook
func (h *Handler) CreateWebhook(c *gin.Context) {
	var req struct {
		InstanceID string            `json:"instanceId" binding:"required"`
		URL        string            `json:"url" binding:"required"`
		Secret     string            `json:"secret"`
		Events     []string          `json:"events"`
		Headers    map[string]string `json:"headers"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Webhook criado com sucesso",
	})
}

// TestWebhook testa um webhook
func (h *Handler) TestWebhook(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "URL inválida: " + err.Error(),
		})
		return
	}

	// Simular teste de webhook
	testPayload := map[string]interface{}{
		"event": "test",
		"data": map[string]string{
			"message":   "Este é um teste do webhook",
			"timestamp": time.Now().Format(time.RFC3339),
		},
	}

	jsonData, _ := json.Marshal(testPayload)
	resp, err := http.Post(req.URL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Erro ao testar webhook: " + err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: fmt.Sprintf("Webhook testado com sucesso. Status: %d", resp.StatusCode),
	})
}

// Connect inicia a conexão com WhatsApp
func (h *Handler) Connect(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.Connect(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao conectar: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Conexão iniciada com sucesso",
	})
}

// Disconnect desconecta do WhatsApp
func (h *Handler) Disconnect(c *gin.Context) {
	h.waClient.Disconnect()

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Desconectado com sucesso",
	})
}

// GetQRCode retorna o QR code para autenticação
func (h *Handler) GetQRCode(c *gin.Context) {
	// Verificar se já está logado
	if h.waClient.IsReady() {
		c.JSON(http.StatusOK, APIResponse{
			Success: true,
			Message: "Já está conectado e autenticado",
		})
		return
	}

	// Aguardar QR code por até 30 segundos
	timeout := time.After(30 * time.Second)

	select {
	case qr := <-h.waClient.GetQRCode():
		if qr.Event == "code" {
			c.JSON(http.StatusOK, APIResponse{
				Success: true,
				Data: map[string]interface{}{
					"event":   qr.Event,
					"qrCode":  qr.Code,
					"expires": time.Now().Add(30 * time.Second).Unix(),
				},
			})
		} else {
			c.JSON(http.StatusOK, APIResponse{
				Success: true,
				Message: "Status: " + qr.Event,
				Data: map[string]interface{}{
					"event": qr.Event,
				},
			})
		}
	case <-timeout:
		c.JSON(http.StatusRequestTimeout, APIResponse{
			Success: false,
			Error:   "Timeout aguardando QR code",
		})
	}
}

// SendMessage envia uma mensagem
func (h *Handler) SendMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendMessage(ctx, req.To, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar mensagem: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Mensagem enviada com sucesso",
		Data: map[string]string{
			"to":      req.To,
			"message": req.Message,
		},
	})
}

// GetMessages retorna as mensagens recentes
func (h *Handler) GetMessages(c *gin.Context) {
	// Parâmetro opcional para limite de mensagens
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	var messages []interface{}
	timeout := time.After(1 * time.Second) // Timeout curto para não bloquear

	// Coletar mensagens disponíveis
	for i := 0; i < limit; i++ {
		select {
		case msg := <-h.waClient.GetMessages():
			if msgData := h.waClient.MessageToData(msg); msgData != nil {
				messages = append(messages, msgData)
			}
		case <-timeout:
			break
		default:
			break
		}
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    messages,
	})
}

// WebSocketHandler gerencia conexões WebSocket para tempo real
func (h *Handler) WebSocketHandler(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao estabelecer WebSocket: " + err.Error(),
		})
		return
	}
	defer conn.Close()

	// Canal para controlar desconexão
	done := make(chan bool)

	// Goroutine para processar mensagens do cliente
	go func() {
		defer close(done)
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	// Loop principal para enviar atualizações
	for {
		select {
		case <-done:
			return

		case qr := <-h.waClient.GetQRCode():
			// Enviar QR code via WebSocket
			data := map[string]interface{}{
				"type": "qr",
				"data": qr,
			}
			if err := conn.WriteJSON(data); err != nil {
				return
			}

		case msg := <-h.waClient.GetMessages():
			// Enviar mensagem via WebSocket
			if msgData := h.waClient.MessageToData(msg); msgData != nil {
				data := map[string]interface{}{
					"type": "message",
					"data": msgData,
				}
				if err := conn.WriteJSON(data); err != nil {
					return
				}
			}

		case <-time.After(30 * time.Second):
			// Ping periódico para manter conexão viva
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Middleware para logging de requests (opcional)
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Processar request
		c.Next()

		// Log after request
		end := time.Now()
		latency := end.Sub(start)

		if raw != "" {
			path = path + "?" + raw
		}

		// Log em formato JSON estruturado
		logData := gin.H{
			"timestamp": end.Format(time.RFC3339),
			"status":    c.Writer.Status(),
			"method":    c.Request.Method,
			"path":      path,
			"latency":   latency.String(),
			"client_ip": c.ClientIP(),
		}

		if len(c.Errors) > 0 {
			logData["errors"] = c.Errors
		}

		logJSON, _ := json.Marshal(logData)
		gin.DefaultWriter.Write(logJSON)
		gin.DefaultWriter.Write([]byte("\n"))
	}
}

// ===== NOVOS HANDLERS PARA MÍDIA E WEBHOOKS =====

// SendTextMessage envia mensagem de texto simples
func (h *Handler) SendTextMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendTextMessage(ctx, req.To, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar mensagem: " + err.Error(),
		})
		return
	}

	// Disparar webhook se configurado
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":      req.To,
		"message": req.Message,
		"type":    "text",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Mensagem enviada com sucesso",
		Data: map[string]string{
			"to":      req.To,
			"message": req.Message,
			"type":    "text",
		},
	})
}

// SendImageMessage envia imagem
func (h *Handler) SendImageMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	err := h.waClient.SendImageMessage(ctx, req.To, req.MediaURL, req.Caption)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar imagem: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":       req.To,
		"mediaUrl": req.MediaURL,
		"caption":  req.Caption,
		"type":     "image",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Imagem enviada com sucesso",
	})
}

// SendAudioMessage envia áudio/voz
func (h *Handler) SendAudioMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	err := h.waClient.SendAudioMessage(ctx, req.To, req.MediaURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar áudio: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":       req.To,
		"mediaUrl": req.MediaURL,
		"type":     "audio",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Áudio enviado com sucesso",
	})
}

// SendDocumentMessage envia documento
func (h *Handler) SendDocumentMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()

	err := h.waClient.SendDocumentMessage(ctx, req.To, req.MediaURL, req.Filename, req.Caption)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar documento: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":       req.To,
		"mediaUrl": req.MediaURL,
		"filename": req.Filename,
		"caption":  req.Caption,
		"type":     "document",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Documento enviado com sucesso",
	})
}

// SendLocationMessage envia localização
func (h *Handler) SendLocationMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendLocationMessage(ctx, req.To, req.Latitude, req.Longitude, req.LocationName, req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar localização: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":           req.To,
		"latitude":     req.Latitude,
		"longitude":    req.Longitude,
		"locationName": req.LocationName,
		"address":      req.Address,
		"type":         "location",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Localização enviada com sucesso",
	})
}

// SendContactMessage envia contato
func (h *Handler) SendContactMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendContactMessage(ctx, req.To, req.ContactName, req.ContactPhone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar contato: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":           req.To,
		"contactName":  req.ContactName,
		"contactPhone": req.ContactPhone,
		"type":         "contact",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Contato enviado com sucesso",
	})
}

// SendButtonMessage envia mensagem com botões
func (h *Handler) SendButtonMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendButtonMessage(ctx, req.To, req.Message, req.ButtonText, req.FooterText, req.Buttons)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar botões: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":         req.To,
		"message":    req.Message,
		"buttonText": req.ButtonText,
		"footerText": req.FooterText,
		"buttons":    req.Buttons,
		"type":       "buttons",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Botões enviados com sucesso",
	})
}

// SendListMessage envia lista de seleção
func (h *Handler) SendListMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	if !h.waClient.IsReady() {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Cliente não está conectado ou autenticado",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	err := h.waClient.SendListMessage(ctx, req.To, req.Message, req.ListTitle, req.ListButton, req.FooterText, req.Sections)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao enviar lista: " + err.Error(),
		})
		return
	}

	// Disparar webhook
	h.triggerWebhook("message_sent", map[string]interface{}{
		"to":         req.To,
		"message":    req.Message,
		"listTitle":  req.ListTitle,
		"listButton": req.ListButton,
		"footerText": req.FooterText,
		"sections":   req.Sections,
		"type":       "list",
	})

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Lista enviada com sucesso",
	})
}

// UploadFile faz upload de arquivo
func (h *Handler) UploadFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Erro ao fazer upload: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Verificar tamanho do arquivo (16MB max)
	if header.Size > 16*1024*1024 {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Arquivo muito grande (máximo 16MB)",
		})
		return
	}

	// Criar nome único
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := filepath.Join(h.uploadDir, filename)

	// Salvar arquivo
	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao salvar arquivo: " + err.Error(),
		})
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Error:   "Erro ao copiar arquivo: " + err.Error(),
		})
		return
	}

	// URL pública do arquivo
	publicURL := fmt.Sprintf("/uploads/%s", filename)

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Arquivo enviado com sucesso",
		Data: map[string]interface{}{
			"filename":     filename,
			"originalName": header.Filename,
			"size":         header.Size,
			"url":          publicURL,
			"mimeType":     header.Header.Get("Content-Type"),
		},
	})
}

// ===== WEBHOOKS =====

// ConfigureWebhook configura webhook para n8n
func (h *Handler) ConfigureWebhook(c *gin.Context) {
	var config WebhookConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "Dados inválidos: " + err.Error(),
		})
		return
	}

	// Validar URL
	if config.URL == "" {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Error:   "URL do webhook é obrigatória",
		})
		return
	}

	// Definir eventos padrão se não especificado
	if len(config.Events) == 0 {
		config.Events = []string{"message", "message_sent", "qr", "status"}
	}

	h.webhookConfig = &config

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Webhook configurado com sucesso",
		Data:    config,
	})
}

// GetWebhookStatus retorna status do webhook
func (h *Handler) GetWebhookStatus(c *gin.Context) {
	if h.webhookConfig == nil {
		c.JSON(http.StatusOK, APIResponse{
			Success: true,
			Data: map[string]interface{}{
				"configured": false,
				"message":    "Nenhum webhook configurado",
			},
		})
		return
	}

	// Não retornar secret por segurança
	status := map[string]interface{}{
		"configured": true,
		"url":        h.webhookConfig.URL,
		"events":     h.webhookConfig.Events,
		"headers":    h.webhookConfig.Headers,
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    status,
	})
}

// DeleteWebhook remove configuração do webhook
func (h *Handler) DeleteWebhook(c *gin.Context) {
	h.webhookConfig = nil

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Webhook removido com sucesso",
	})
}

// triggerWebhook dispara webhook para evento
func (h *Handler) triggerWebhook(event string, data map[string]interface{}) {
	if h.webhookConfig == nil {
		return
	}

	// Verificar se evento está na lista de eventos configurados
	eventEnabled := false
	for _, e := range h.webhookConfig.Events {
		if e == event {
			eventEnabled = true
			break
		}
	}

	if !eventEnabled {
		return
	}

	// Preparar payload
	payload := map[string]interface{}{
		"event":     event,
		"timestamp": time.Now().Unix(),
		"data":      data,
	}

	// Converter para JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("Erro ao serializar webhook payload: %v\n", err)
		return
	}

	// Enviar em goroutine para não bloquear
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, "POST", h.webhookConfig.URL, bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("Erro ao criar request webhook: %v\n", err)
			return
		}

		// Headers
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "WhatsApp-API-Webhook/1.0")

		// Headers customizados
		for key, value := range h.webhookConfig.Headers {
			req.Header.Set(key, value)
		}

		// Assinatura HMAC se secret está configurado
		if h.webhookConfig.Secret != "" {
			mac := hmac.New(sha256.New, []byte(h.webhookConfig.Secret))
			mac.Write(jsonData)
			signature := hex.EncodeToString(mac.Sum(nil))
			req.Header.Set("X-Webhook-Signature", "sha256="+signature)
		}

		// Fazer request
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Erro ao enviar webhook: %v\n", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			fmt.Printf("Webhook retornou erro: %d\n", resp.StatusCode)
		}
	}()
}
