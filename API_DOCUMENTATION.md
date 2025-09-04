# 📚 **Documentação Completa da API WhatsApp**

## 🚀 **Visão Geral**

Esta API suporta **TODOS** os tipos de mensagem do WhatsApp e **webhooks para n8n**.

### 🌐 **Base URL**
```
http://localhost:8080/api
```

---

## 🔐 **Autenticação e Status**

### **GET** `/status`
Verifica status da conexão
```json
{
  "success": true,
  "data": {
    "connected": true,
    "loggedIn": true
  }
}
```

### **POST** `/connect`
Inicia conexão com WhatsApp
```json
{
  "success": true,
  "message": "Conexão iniciada com sucesso"
}
```

### **GET** `/qr`
Obtém QR Code para autenticação
```json
{
  "success": true,
  "data": {
    "event": "code",
    "code": "2@ABC123..."
  }
}
```

---

## 💬 **Mensagens de Texto**

### **POST** `/send/text`
Envia mensagem de texto simples
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "message": "Olá! Como você está?"
}
```

---

## 🖼️ **Imagens**

### **POST** `/send/image`
Envia imagem com legenda opcional
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "mediaUrl": "https://example.com/image.jpg",
  "caption": "Veja esta imagem!"
}
```

---

## 🎵 **Áudios e Vozes**

### **POST** `/send/audio`
Envia áudio/mensagem de voz
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "mediaUrl": "https://example.com/audio.mp3"
}
```

**Formatos suportados:** MP3, OGG, AAC, WAV

---

## 📄 **Documentos**

### **POST** `/send/document`
Envia documentos (PDF, DOC, XLS, etc)
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "mediaUrl": "https://example.com/document.pdf",
  "filename": "Relatório.pdf",
  "caption": "Segue o relatório solicitado"
}
```

**Formatos suportados:** PDF, DOC, DOCX, XLS, XLSX, PPT, TXT, ZIP, etc

---

## 📍 **Localização**

### **POST** `/send/location`
Envia localização GPS
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "latitude": -23.5505,
  "longitude": -46.6333,
  "locationName": "São Paulo",
  "address": "São Paulo, SP, Brasil"
}
```

---

## 👤 **Contatos**

### **POST** `/send/contact`
Envia cartão de contato
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "contactName": "João Silva",
  "contactPhone": "5511888888888"
}
```

---

## 🔘 **Botões Interativos**

### **POST** `/send/buttons`
Envia mensagem com botões (convertido para texto)
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "message": "Escolha uma opção:",
  "buttonText": "Selecionar",
  "footerText": "Powered by WhatsApp API",
  "buttons": [
    {
      "id": "btn1",
      "text": "Opção 1",
      "type": "reply"
    },
    {
      "id": "btn2", 
      "text": "Ligar",
      "type": "call",
      "phone": "5511999999999"
    },
    {
      "id": "btn3",
      "text": "Site",
      "type": "url",
      "url": "https://example.com"
    }
  ]
}
```

---

## 📋 **Listas de Seleção**

### **POST** `/send/list`
Envia lista de opções (convertido para texto)
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "message": "Escolha um produto:",
  "listTitle": "Nossos Produtos",
  "listButton": "Ver Opções",
  "footerText": "Selecione uma opção",
  "sections": [
    {
      "title": "Eletrônicos",
      "rows": [
        {
          "id": "prod1",
          "title": "Smartphone",
          "description": "Últimos modelos disponíveis"
        },
        {
          "id": "prod2",
          "title": "Notebook",
          "description": "Para trabalho e estudos"
        }
      ]
    },
    {
      "title": "Roupas",
      "rows": [
        {
          "id": "prod3",
          "title": "Camisetas",
          "description": "100% algodão"
        }
      ]
    }
  ]
}
```

---

## 📁 **Upload de Arquivos**

### **POST** `/upload`
Faz upload de arquivo e retorna URL
```bash
curl -X POST \
  -F "file=@/path/to/file.jpg" \
  http://localhost:8080/api/upload
```

**Resposta:**
```json
{
  "success": true,
  "message": "Arquivo enviado com sucesso",
  "data": {
    "filename": "1625097600_image.jpg",
    "originalName": "image.jpg",
    "size": 1024000,
    "url": "/uploads/1625097600_image.jpg",
    "mimeType": "image/jpeg"
  }
}
```

**Limite:** 16MB por arquivo

---

## 🪝 **Webhooks para n8n**

### **POST** `/webhook/configure`
Configura webhook para receber eventos
```json
{
  "url": "https://your-n8n-instance.com/webhook/whatsapp",
  "secret": "sua-chave-secreta-opcional",
  "headers": {
    "Authorization": "Bearer seu-token",
    "X-Custom-Header": "valor"
  },
  "events": ["message", "message_sent", "qr", "status"]
}
```

### **GET** `/webhook/status`
Verifica status do webhook
```json
{
  "success": true,
  "data": {
    "configured": true,
    "url": "https://your-n8n-instance.com/webhook/whatsapp",
    "events": ["message", "message_sent", "qr", "status"]
  }
}
```

### **DELETE** `/webhook`
Remove configuração de webhook
```json
{
  "success": true,
  "message": "Webhook removido com sucesso"
}
```

---

## 📨 **Formato dos Webhooks**

Quando configurado, a API enviará POST requests para sua URL:

### **Mensagem Recebida**
```json
{
  "event": "message",
  "timestamp": 1625097600,
  "data": {
    "id": "msg_123",
    "from": "5511888888888@s.whatsapp.net",
    "to": "5511999999999@s.whatsapp.net", 
    "message": "Olá!",
    "type": "text",
    "timestamp": "2025-09-03T18:00:00Z",
    "isGroup": false
  }
}
```

### **Mensagem Enviada**
```json
{
  "event": "message_sent",
  "timestamp": 1625097600,
  "data": {
    "to": "5511888888888@s.whatsapp.net",
    "message": "Mensagem enviada",
    "type": "text"
  }
}
```

### **QR Code**
```json
{
  "event": "qr",
  "timestamp": 1625097600,
  "data": {
    "event": "code",
    "code": "2@ABC123..."
  }
}
```

### **Status de Conexão**
```json
{
  "event": "status",
  "timestamp": 1625097600,
  "data": {
    "connected": true,
    "loggedIn": true
  }
}
```

---

## 🔒 **Segurança do Webhook**

### **Assinatura HMAC**
Se você configurar um `secret`, todas as requisições incluirão:

**Header:** `X-Webhook-Signature: sha256=abc123...`

**Verificação (Node.js):**
```javascript
const crypto = require('crypto');

function verifySignature(payload, signature, secret) {
  const expectedSignature = crypto
    .createHmac('sha256', secret)
    .update(payload)
    .digest('hex');
  
  return signature === `sha256=${expectedSignature}`;
}
```

---

## 🌐 **WebSocket (Tempo Real)**

### **Conectar WebSocket**
```javascript
const ws = new WebSocket('ws://localhost:8080/api/ws');

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  switch(data.type) {
    case 'message':
      console.log('Nova mensagem:', data.data);
      break;
    case 'qr':
      console.log('QR Code:', data.data);
      break;
  }
};
```

---

## 📋 **Códigos de Erro**

| Código | Descrição |
|--------|-----------|
| 400 | Dados inválidos ou cliente não conectado |
| 404 | Endpoint não encontrado |
| 500 | Erro interno do servidor |
| 413 | Arquivo muito grande (>16MB) |

### **Exemplo de Erro**
```json
{
  "success": false,
  "error": "Cliente não está conectado ou autenticado"
}
```

---

## 🧪 **Exemplos para n8n**

### **1. Configurar Webhook no n8n**
1. Crie um **Webhook Node** no n8n
2. Copie a URL do webhook
3. Configure na API:

```bash
curl -X POST http://localhost:8080/api/webhook/configure \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://seu-n8n.com/webhook/whatsapp",
    "events": ["message"]
  }'
```

### **2. Workflow n8n para Auto-Resposta**
```json
{
  "nodes": [
    {
      "name": "Webhook",
      "type": "n8n-nodes-base.webhook",
      "parameters": {
        "path": "whatsapp"
      }
    },
    {
      "name": "Processar Mensagem",
      "type": "n8n-nodes-base.function",
      "parameters": {
        "functionCode": "if (items[0].json.data.message.includes('preço')) {\n  return [{ json: { resposta: 'Nossos preços começam em R$ 99' } }];\n}\nreturn [];"
      }
    },
    {
      "name": "Enviar Resposta",
      "type": "n8n-nodes-base.httpRequest",
      "parameters": {
        "url": "http://localhost:8080/api/send/text",
        "method": "POST",
        "body": {
          "to": "={{$json.data.from}}",
          "message": "={{$json.resposta}}"
        }
      }
    }
  ]
}
```

### **3. Enviar Imagem via n8n**
```json
{
  "url": "http://localhost:8080/api/send/image",
  "method": "POST",
  "body": {
    "to": "5511999999999@s.whatsapp.net",
    "mediaUrl": "https://example.com/produto.jpg",
    "caption": "Confira nosso novo produto!"
  }
}
```

---

## ✅ **Checklist de Funcionalidades**

- ✅ **Mensagens de texto**
- ✅ **Imagens com legenda**
- ✅ **Áudios e mensagens de voz**
- ✅ **Documentos (PDF, DOC, etc)**
- ✅ **Localização GPS**
- ✅ **Cartões de contato**
- ✅ **Botões interativos** (como texto)
- ✅ **Listas de seleção** (como texto)
- ✅ **Upload de arquivos**
- ✅ **Webhooks para n8n**
- ✅ **WebSocket tempo real**
- ✅ **Assinatura HMAC**
- ✅ **Rate limiting**
- ✅ **Logs estruturados**

---

## 🚀 **Sua API está COMPLETA e pronta para n8n!**

Todas as funcionalidades do WhatsApp Business API estão implementadas e funcionando com webhooks para automação completa no n8n.