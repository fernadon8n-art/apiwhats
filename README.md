# 🤖 API WhatsApp com whatsmeow

> **API completa do WhatsApp com interface PWA para gerenciamento de mensagens**

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://docker.com/)
[![PWA](https://img.shields.io/badge/PWA-Ready-5A0FC8?style=flat)](https://web.dev/progressive-web-apps/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## 🚀 Características

- ✅ **API REST completa** para WhatsApp
- ✅ **TODOS os tipos de mídia** (texto, imagem, áudio, documento, localização, contato)
- ✅ **Botões e listas interativas** (convertidos para texto)
- ✅ **Webhooks para n8n** com assinatura HMAC
- ✅ **Upload de arquivos** até 16MB
- ✅ **Interface PWA** moderna e responsiva  
- ✅ **Autenticação QR Code** automática
- ✅ **WebSocket** para mensagens em tempo real
- ✅ **Deploy fácil** com Docker + EasyPanel
- ✅ **Banco SQLite** integrado
- ✅ **Notificações Push** (PWA)
- ✅ **Rate limiting** e segurança
- ✅ **Logs estruturados**

## 📱 Demo

![WhatsApp API Interface](docs/screenshot.png)

### Funcionalidades principais:
- 📤 **Enviar TODOS os tipos**: texto, imagem, áudio, documento, localização, contato
- 🔘 **Botões e listas** interativas (formato texto)
- 📥 **Receber mensagens** em tempo real via WebSocket
- 🪝 **Webhooks para n8n** com eventos customizáveis
- 📁 **Upload de arquivos** com URL pública
- 🔒 **QR Code** para autenticação segura
- 💬 **Interface de chat** intuitiva
- 📱 **Instalável como app** (PWA)
- 🌐 **Funciona offline** (PWA)
- 🔐 **Assinatura HMAC** para webhooks

## 🛠️ Tecnologias

- **Backend**: Go + Gin + whatsmeow
- **Frontend**: HTML5 + Bootstrap 5 + Vanilla JS
- **Database**: SQLite
- **Containerização**: Docker + Docker Compose  
- **PWA**: Service Worker + Web App Manifest
- **WebSocket**: Gorilla WebSocket

## ⚡ Início Rápido

### 1. Clonar repositório
```bash
git clone https://github.com/seu-usuario/whatsapp-api.git
cd whatsapp-api
```

### 2. Executar com Docker
```bash
docker-compose up -d --build
```

### 3. Acessar aplicação
```
http://localhost:8080
```

### 4. Configurar WhatsApp
1. Clique em "Conectar"
2. Clique em "Obter QR Code"  
3. Escaneie com WhatsApp
4. Pronto para usar! 🎉

## 📚 Documentação da API

### 🔗 **[Documentação Completa](API_DOCUMENTATION.md)**

### Enviar mensagem de texto
```http
POST /api/send/text
Content-Type: application/json

{
  "to": "5511999999999@s.whatsapp.net",
  "message": "Olá! Esta é uma mensagem da API."
}
```

### Enviar imagem
```http
POST /api/send/image
Content-Type: application/json

{
  "to": "5511999999999@s.whatsapp.net",
  "mediaUrl": "https://example.com/image.jpg",
  "caption": "Veja esta imagem!"
}
```

### Enviar documento
```http
POST /api/send/document
Content-Type: application/json

{
  "to": "5511999999999@s.whatsapp.net",
  "mediaUrl": "https://example.com/doc.pdf",
  "filename": "Relatório.pdf",
  "caption": "Segue o documento"
}
```

### Configurar webhook para n8n
```http
POST /api/webhook/configure
Content-Type: application/json

{
  "url": "https://seu-n8n.com/webhook/whatsapp",
  "secret": "sua-chave-secreta",
  "events": ["message", "message_sent"]
}
```

### WebSocket (tempo real)
```javascript
const ws = new WebSocket('ws://localhost:8080/api/ws');
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Nova mensagem:', data);
};
```

## 🌐 Deploy na Hetzner VPS

### Com EasyPanel (Recomendado)

1. **Instalar EasyPanel** na VPS
2. **Criar novo projeto** Docker
3. **Usar docker-compose.yml** fornecido
4. **Configurar domínio** e SSL
5. **Deploy automático** ✅

Veja o [guia completo de deploy](DEPLOY.md).

### Deploy manual
```bash
# No servidor
git clone https://github.com/seu-usuario/whatsapp-api.git
cd whatsapp-api
docker-compose up -d --build
```

## 📁 Estrutura do Projeto

```
apiwhats/
├── main.go                 # Aplicação principal
├── go.mod                  # Dependências Go  
├── internal/
│   ├── whatsapp/          # Cliente WhatsApp
│   │   └── client.go      # Lógica whatsmeow
│   └── api/               # Handlers REST API
│       └── handlers.go    # Endpoints
├── web/                   # Frontend PWA
│   ├── index.html         # Interface principal
│   ├── manifest.json      # Manifesto PWA
│   ├── service-worker.js  # Service Worker
│   └── static/
│       ├── app.js         # JavaScript principal  
│       └── styles.css     # Estilos CSS
├── Dockerfile             # Container Docker
├── docker-compose.yml     # Orquestração
├── nginx.conf             # Proxy reverso
└── DEPLOY.md             # Guia de deploy
```

## ⚙️ Configuração

### Variáveis de ambiente

```env
# .env
GIN_MODE=release
PORT=8080
TZ=America/Sao_Paulo
DB_PATH=data/whatsapp.db
```

### Volumes Docker

```yaml
volumes:
  - ./data:/app/data        # Banco SQLite + sessões
  - ./logs:/app/logs        # Logs da aplicação
```

## 🔒 Segurança

- ✅ **Headers segurança** (CSP, HSTS, etc)
- ✅ **Rate limiting** nos endpoints
- ✅ **Validação entrada** completa
- ✅ **CORS** configurado
- ✅ **SQLite** com prepared statements
- ✅ **Logs estruturados**

## 📊 Monitoramento

### Health Check
```bash
curl http://localhost:8080/api/status
```

### Logs Docker
```bash
docker-compose logs -f whatsapp-api
```

### Metrics (Futuro)
- Prometheus + Grafana
- Alerting automático
- Dashboard de performance

## 🛠️ Desenvolvimento

### Executar localmente
```bash
# Instalar dependências
go mod download

# Executar aplicação
go run main.go
```

### Build para produção
```bash
CGO_ENABLED=1 go build -o main .
```

### Testes
```bash
go test ./...
```

## 🤝 Contribuindo

1. Fork o projeto
2. Crie sua feature branch (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -am 'Adicionar nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para detalhes.

## ⚠️ Disclaimer

Este projeto é para fins educacionais e de automação pessoal. Use com responsabilidade e respeite os Termos de Serviço do WhatsApp.

## 🙋‍♂️ Suporte

- 📖 [Documentação completa](docs/)
- 🐛 [Reportar bugs](issues)
- 💬 [Discussões](discussions)
- 📧 Email: seu-email@exemplo.com

---

<div align="center">

**⭐ Se este projeto foi útil, deixe uma estrela!**

[![GitHub stars](https://img.shields.io/github/stars/seu-usuario/whatsapp-api?style=social)](https://github.com/seu-usuario/whatsapp-api/stargazers)

</div>