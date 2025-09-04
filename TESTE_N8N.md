# 🧪 COMANDOS PARA TESTAR API WHATSAPP + N8N

## 📊 1. Verificar Status da API
```bash
curl -X GET http://localhost:8080/api/status
```

## 🔌 2. Conectar ao WhatsApp
```bash
curl -X POST http://localhost:8080/api/connect \
  -H "Content-Type: application/json"
```

## 🪝 3. Configurar Webhook para n8n
```bash
curl -X POST http://localhost:8080/api/webhook/configure \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://seu-n8n.com/webhook/whatsapp",
    "secret": "minha-chave-secreta", 
    "events": ["message", "message_sent", "qr", "status"],
    "headers": {
      "Authorization": "Bearer seu-token-n8n",
      "X-Source": "whatsapp-api"
    }
  }'
```

## 📋 4. Verificar Status do Webhook
```bash
curl -X GET http://localhost:8080/api/webhook/status
```

## 📤 5. ENVIAR MENSAGENS (Para usar no n8n)

### Texto Simples
```bash
curl -X POST http://localhost:8080/api/send/text \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "message": "🤖 Mensagem automática do n8n!"
  }'
```

### Imagem com Legenda
```bash
curl -X POST http://localhost:8080/api/send/image \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "mediaUrl": "https://picsum.photos/800/600",
    "caption": "📸 Imagem enviada automaticamente!"
  }'
```

### Localização
```bash
curl -X POST http://localhost:8080/api/send/location \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "latitude": -23.5505,
    "longitude": -46.6333,
    "locationName": "São Paulo",
    "address": "São Paulo, SP, Brasil"
  }'
```

### Contato
```bash
curl -X POST http://localhost:8080/api/send/contact \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "contactName": "Suporte Técnico",
    "contactPhone": "5511888888888"
  }'
```

### Documento
```bash
curl -X POST http://localhost:8080/api/send/document \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "mediaUrl": "https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf",
    "filename": "documento.pdf",
    "caption": "📄 Documento automatizado"
  }'
```

### Botões (convertido para texto)
```bash
curl -X POST http://localhost:8080/api/send/buttons \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "message": "Escolha uma opção:",
    "buttonText": "Selecionar",
    "footerText": "Atendimento Automatizado",
    "buttons": [
      {"id": "btn1", "text": "💰 Preços", "type": "reply"},
      {"id": "btn2", "text": "📞 Ligar", "type": "call", "phone": "5511999999999"},
      {"id": "btn3", "text": "🌐 Site", "type": "url", "url": "https://exemplo.com"}
    ]
  }'
```

### Lista de Opções (convertida para texto)
```bash
curl -X POST http://localhost:8080/api/send/list \
  -H "Content-Type: application/json" \
  -d '{
    "to": "5511999999999@s.whatsapp.net",
    "message": "Escolha um produto:",
    "listTitle": "Catálogo",
    "listButton": "Ver Produtos",
    "footerText": "Loja Automatizada",
    "sections": [
      {
        "title": "Eletrônicos",
        "rows": [
          {"id": "prod1", "title": "Smartphone", "description": "Últimos modelos"},
          {"id": "prod2", "title": "Notebook", "description": "Para trabalho"}
        ]
      },
      {
        "title": "Casa",
        "rows": [
          {"id": "prod3", "title": "Móveis", "description": "Decoração"}
        ]
      }
    ]
  }'
```

## 🎯 COMO USAR NO N8N:

### 1. Criar Webhook Node
- **URL**: `https://seu-n8n.com/webhook/whatsapp`
- **Method**: POST
- **Response**: JSON

### 2. HTTP Request Node (para enviar mensagens)
- **URL**: `http://localhost:8080/api/send/text`
- **Method**: POST
- **Body**: JSON
- **Headers**: `Content-Type: application/json`

### 3. Function Node (para processar mensagens)
```javascript
// Processar mensagem recebida
const message = items[0].json.data.message.toLowerCase();
const from = items[0].json.data.from;

let response = {};

if (message.includes('preço')) {
  response = {
    to: from,
    message: '💰 Nossos preços começam em R$ 99!'
  };
} else if (message.includes('cardápio')) {
  response = {
    to: from,
    mediaUrl: 'https://exemplo.com/cardapio.jpg',
    caption: '🍕 Nosso cardápio!'
  };
} else {
  response = {
    to: from,
    message: '👋 Olá! Como posso ajudar?'
  };
}

return [{ json: response }];
```

## 🔒 SEGURANÇA:
- Use HTTPS em produção
- Configure secret no webhook para validação
- Use headers de autenticação
- Rate limiting já implementado

## 🚀 PRÓXIMOS PASSOS:
1. ✅ API está rodando em http://localhost:8080
2. ✅ Teste os comandos curl acima
3. ✅ Configure seu n8n com os endpoints
4. ✅ Implemente a lógica de automação
5. ✅ Deploy na VPS Hetzner quando pronto

## 📚 DOCUMENTAÇÃO COMPLETA:
- API_DOCUMENTATION.md - Todos os endpoints
- n8n-examples.json - Workflows prontos