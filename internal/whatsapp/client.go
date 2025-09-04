package whatsapp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

type Client struct {
	WAClient       *whatsmeow.Client
	EventHandlers  []func(interface{})
	QRChan         chan QRChannelItem
	MessageChan    chan *events.Message
	IsConnected    bool
	IsLoggedIn     bool
	mu             sync.RWMutex
	connectionLock sync.Mutex
}

type QRChannelItem struct {
	Event string `json:"event"`
	Code  string `json:"code,omitempty"`
}

type MessageData struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	IsGroup   bool      `json:"isGroup"`
	GroupName string    `json:"groupName,omitempty"`
	MediaURL  string    `json:"mediaUrl,omitempty"`
	Caption   string    `json:"caption,omitempty"`
	Filename  string    `json:"filename,omitempty"`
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

func NewClient(ctx context.Context) (*Client, error) {
	// Configurar logger
	dbLog := waLog.Stdout("Database", "WARN", true)
	clientLog := waLog.Stdout("Client", "INFO", true)

	// Criar diretório de dados se não existir
	if _, err := os.Stat("data"); os.IsNotExist(err) {
		os.Mkdir("data", 0755)
	}

	// Inicializar banco SQLite
	container, err := sqlstore.New(ctx, "sqlite3", "file:data/whatsapp.db?_foreign_keys=on&_journal_mode=WAL", dbLog)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar container do banco: %v", err)
	}

	// Obter device store
	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao obter device store: %v", err)
	}

	// Criar cliente WhatsApp
	waClient := whatsmeow.NewClient(deviceStore, clientLog)

	client := &Client{
		WAClient:    waClient,
		QRChan:      make(chan QRChannelItem, 10),
		MessageChan: make(chan *events.Message, 100),
		IsConnected: false,
		IsLoggedIn:  false,
	}

	// Configurar event handler
	waClient.AddEventHandler(client.eventHandler)

	return client, nil
}

func (c *Client) Connect(ctx context.Context) error {
	c.connectionLock.Lock()
	defer c.connectionLock.Unlock()

	if c.IsConnected {
		return nil
	}

	if c.WAClient.Store.ID == nil {
		// Novo login - gerar QR code
		qrChan, err := c.WAClient.GetQRChannel(ctx)
		if err != nil {
			return fmt.Errorf("erro ao obter canal QR: %v", err)
		}

		err = c.WAClient.Connect()
		if err != nil {
			return fmt.Errorf("erro ao conectar: %v", err)
		}

		// Processar eventos QR em goroutine
		go func() {
			for evt := range qrChan {
				qrItem := QRChannelItem{
					Event: evt.Event,
					Code:  evt.Code,
				}

				select {
				case c.QRChan <- qrItem:
				default:
					// Canal cheio, ignorar
				}

				if evt.Event == "success" {
					c.mu.Lock()
					c.IsLoggedIn = true
					c.mu.Unlock()
					break
				}
			}
		}()
	} else {
		// Já logado, apenas conectar
		err := c.WAClient.Connect()
		if err != nil {
			return fmt.Errorf("erro ao conectar: %v", err)
		}
		c.mu.Lock()
		c.IsLoggedIn = true
		c.mu.Unlock()
	}

	c.mu.Lock()
	c.IsConnected = true
	c.mu.Unlock()

	return nil
}

func (c *Client) Disconnect() {
	c.connectionLock.Lock()
	defer c.connectionLock.Unlock()

	if !c.IsConnected {
		return
	}

	c.WAClient.Disconnect()

	c.mu.Lock()
	c.IsConnected = false
	c.IsLoggedIn = false
	c.mu.Unlock()
}

func (c *Client) SendTextMessage(ctx context.Context, to, message string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Criar mensagem
	msg := &waE2E.Message{
		Conversation: &message,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar mensagem: %v", err)
	}

	return nil
}

// SendMessage mantém compatibilidade
func (c *Client) SendMessage(ctx context.Context, to, message string) error {
	return c.SendTextMessage(ctx, to, message)
}

// SendImageMessage envia imagem
func (c *Client) SendImageMessage(ctx context.Context, to, imageURL, caption string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Baixar imagem
	imageData, err := c.downloadMedia(imageURL)
	if err != nil {
		return fmt.Errorf("erro ao baixar imagem: %v", err)
	}

	// Upload da imagem
	uploaded, err := c.WAClient.Upload(ctx, imageData, whatsmeow.MediaImage)
	if err != nil {
		return fmt.Errorf("erro ao fazer upload da imagem: %v", err)
	}

	// Criar mensagem de imagem
	imageMsg := &waE2E.ImageMessage{
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		MimeType:      &uploaded.MediaType,
		FileEncSha256: uploaded.FileEncSHA256,
		FileSha256:    uploaded.FileSHA256,
		FileLength:    &uploaded.FileLength,
	}

	if caption != "" {
		imageMsg.Caption = &caption
	}

	msg := &waE2E.Message{
		ImageMessage: imageMsg,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar imagem: %v", err)
	}

	return nil
}

// SendAudioMessage envia áudio
func (c *Client) SendAudioMessage(ctx context.Context, to, audioURL string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Baixar áudio
	audioData, err := c.downloadMedia(audioURL)
	if err != nil {
		return fmt.Errorf("erro ao baixar áudio: %v", err)
	}

	// Upload do áudio
	uploaded, err := c.WAClient.Upload(ctx, audioData, whatsmeow.MediaAudio)
	if err != nil {
		return fmt.Errorf("erro ao fazer upload do áudio: %v", err)
	}

	// Criar mensagem de áudio
	audioMsg := &waE2E.AudioMessage{
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		MimeType:      &uploaded.MediaType,
		FileEncSha256: uploaded.FileEncSHA256,
		FileSha256:    uploaded.FileSHA256,
		FileLength:    &uploaded.FileLength,
		Ptt:           proto.Bool(true), // Voice message
	}

	msg := &waE2E.Message{
		AudioMessage: audioMsg,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar áudio: %v", err)
	}

	return nil
}

// SendDocumentMessage envia documento
func (c *Client) SendDocumentMessage(ctx context.Context, to, documentURL, filename, caption string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Baixar documento
	documentData, err := c.downloadMedia(documentURL)
	if err != nil {
		return fmt.Errorf("erro ao baixar documento: %v", err)
	}

	// Upload do documento
	uploaded, err := c.WAClient.Upload(ctx, documentData, whatsmeow.MediaDocument)
	if err != nil {
		return fmt.Errorf("erro ao fazer upload do documento: %v", err)
	}

	// Criar mensagem de documento
	documentMsg := &waE2E.DocumentMessage{
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		MimeType:      &uploaded.MediaType,
		FileEncSha256: uploaded.FileEncSHA256,
		FileSha256:    uploaded.FileSHA256,
		FileLength:    &uploaded.FileLength,
		FileName:      &filename,
	}

	if caption != "" {
		documentMsg.Caption = &caption
	}

	msg := &waE2E.Message{
		DocumentMessage: documentMsg,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar documento: %v", err)
	}

	return nil
}

// SendLocationMessage envia localização
func (c *Client) SendLocationMessage(ctx context.Context, to string, latitude, longitude float64, locationName, address string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Criar mensagem de localização
	locationMsg := &waE2E.LocationMessage{
		DegreesLatitude:  &latitude,
		DegreesLongitude: &longitude,
	}

	if locationName != "" {
		locationMsg.Name = &locationName
	}

	if address != "" {
		locationMsg.Address = &address
	}

	msg := &waE2E.Message{
		LocationMessage: locationMsg,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar localização: %v", err)
	}

	return nil
}

// SendContactMessage envia contato
func (c *Client) SendContactMessage(ctx context.Context, to, contactName, contactPhone string) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Criar vCard
	vcard := fmt.Sprintf("BEGIN:VCARD\nVERSION:3.0\nFN:%s\nTEL:%s\nEND:VCARD", contactName, contactPhone)

	// Criar mensagem de contato
	contactMsg := &waE2E.ContactMessage{
		DisplayName: &contactName,
		Vcard:       &vcard,
	}

	msg := &waE2E.Message{
		ContactMessage: contactMsg,
	}

	// Enviar mensagem
	_, err = c.WAClient.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("erro ao enviar contato: %v", err)
	}

	return nil
}

// SendButtonMessage envia mensagem com botões (experimental)
func (c *Client) SendButtonMessage(ctx context.Context, to, message, buttonText, footerText string, buttons []WhatsAppButton) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Por enquanto, enviar como texto simples com opções
	// WhatsApp Business API suporta botões, mas whatsmeow tem limitações
	buttonTexts := make([]string, len(buttons))
	for i, btn := range buttons {
		buttonTexts[i] = fmt.Sprintf("%d. %s", i+1, btn.Text)
	}

	fullMessage := fmt.Sprintf("%s\n\n%s\n\n%s", message, strings.Join(buttonTexts, "\n"), footerText)

	// Enviar como mensagem de texto
	return c.SendTextMessage(ctx, to, fullMessage)
}

// SendListMessage envia lista de seleção (experimental)
func (c *Client) SendListMessage(ctx context.Context, to, message, listTitle, listButton, footerText string, sections []WhatsAppSection) error {
	if !c.IsLoggedIn {
		return fmt.Errorf("cliente não está logado")
	}

	// Parse JID
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("JID inválido: %v", err)
	}

	// Converter seções para texto
	var listText strings.Builder
	listText.WriteString(fmt.Sprintf("%s\n\n*%s*\n\n", message, listTitle))

	for _, section := range sections {
		listText.WriteString(fmt.Sprintf("📋 *%s*\n", section.Title))
		for i, row := range section.Rows {
			listText.WriteString(fmt.Sprintf("%d. %s", i+1, row.Title))
			if row.Description != "" {
				listText.WriteString(fmt.Sprintf(" - %s", row.Description))
			}
			listText.WriteString("\n")
		}
		listText.WriteString("\n")
	}

	if footerText != "" {
		listText.WriteString(fmt.Sprintf("\n_%s_", footerText))
	}

	// Enviar como mensagem de texto
	return c.SendTextMessage(ctx, to, listText.String())
}

// downloadMedia baixa mídia de URL
func (c *Client) downloadMedia(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro HTTP: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) GetQRCode() <-chan QRChannelItem {
	return c.QRChan
}

func (c *Client) GetMessages() <-chan *events.Message {
	return c.MessageChan
}

func (c *Client) IsReady() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.IsConnected && c.IsLoggedIn
}

func (c *Client) GetConnectionStatus() map[string]bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return map[string]bool{
		"connected": c.IsConnected,
		"loggedIn":  c.IsLoggedIn,
	}
}

func (c *Client) eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		// Processar mensagem recebida
		select {
		case c.MessageChan <- v:
		default:
			// Canal cheio, ignorar mensagem
		}

	case *events.Receipt:
		// Confirmar recebimento de mensagem

	case *events.Presence:
		// Status de presença (online/offline/typing)

	case *events.ChatPresence:
		// Presença em chat específico

	case *events.Connected:
		c.mu.Lock()
		c.IsConnected = true
		c.mu.Unlock()

	case *events.Disconnected:
		c.mu.Lock()
		c.IsConnected = false
		c.IsLoggedIn = false
		c.mu.Unlock()

	case *events.LoggedOut:
		c.mu.Lock()
		c.IsLoggedIn = false
		c.mu.Unlock()
	}
}

func (c *Client) MessageToData(msg *events.Message) *MessageData {
	if msg == nil || msg.Message == nil {
		return nil
	}

	data := &MessageData{
		ID:        msg.Info.ID,
		From:      msg.Info.Sender.String(),
		To:        msg.Info.Chat.String(),
		Type:      "text",
		Timestamp: msg.Info.Timestamp,
		IsGroup:   msg.Info.IsGroup,
	}

	// Extrair conteúdo da mensagem
	if msg.Message.GetConversation() != "" {
		data.Message = msg.Message.GetConversation()
	} else if msg.Message.GetExtendedTextMessage() != nil {
		data.Message = msg.Message.GetExtendedTextMessage().GetText()
	} else {
		data.Message = "[Mensagem não suportada]"
		data.Type = "unsupported"
	}

	// Se for grupo, obter nome do grupo
	if data.IsGroup {
		// Implementar busca do nome do grupo se necessário
		data.GroupName = "Grupo"
	}

	return data
}
