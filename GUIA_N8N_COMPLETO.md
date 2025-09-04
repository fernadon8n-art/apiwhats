# 🚀 **GUIA COMPLETO: WhatsApp API + n8n**

## 📋 **Passo a Passo para Configurar Tudo**

### **🔧 Passo 1: Preparar Ambiente**

#### 1.1 API WhatsApp rodando
```bash
# Já está rodando em http://localhost:8080
python simple-server.py
```

#### 1.2 Instalar n8n (se não tiver)
```bash
# Via NPM
npm install n8n -g

# Ou via NPX (recomendado)
npx n8n
```

#### 1.3 Acessar n8n
- **URL**: http://localhost:5678
- **Primeiro acesso**: Criar conta admin

---

### **🪝 Passo 2: Configurar Webhook no n8n**

#### 2.1 Importar Workflow
1. Abra n8n: http://localhost:5678
2. Clique em **"Import from file"**
3. Selecione: `workflow-n8n-completo.json`
4. Workflow será importado com todos os nodes

#### 2.2 Configurar URLs nos Nodes
**IMPORTANTE**: Substitua `localhost:8080` pelo IP real se necessário

Nodes que precisam de ajuste:
- **📸 Enviar Imagem**: `http://localhost:8080/api/send/image`
- **📍 Enviar Localização**: `http://localhost:8080/api/send/location`
- **👤 Enviar Contato**: `http://localhost:8080/api/send/contact`
- **📋 Enviar Lista**: `http://localhost:8080/api/send/list`
- **🔘 Enviar Botões**: `http://localhost:8080/api/send/buttons`
- **💬 Enviar Texto**: `http://localhost:8080/api/send/text`

#### 2.3 Ativar Workflow
1. Clique no switch **"Active"** no canto superior direito
2. Webhook será ativado automaticamente
3. **Copie a URL do webhook** que aparece no node "🪝 Webhook WhatsApp"

**Exemplo de URL**: `http://localhost:5678/webhook/whatsapp`

---

### **⚙️ Passo 3: Configurar Webhook na API**

#### 3.1 Método Automático (Recomendado)
```bash
# Configurar webhook automaticamente
python configurar-webhook.py http://localhost:5678/webhook/whatsapp

# Com secret (mais seguro)
python configurar-webhook.py http://localhost:5678/webhook/whatsapp minha-chave-secreta
```

#### 3.2 Método Manual (curl)
```bash
curl -X POST http://localhost:8080/api/webhook/configure \
  -H "Content-Type: application/json" \
  -d '{
    "url": "http://localhost:5678/webhook/whatsapp",
    "secret": "minha-chave-secreta",
    "events": ["message", "message_sent", "qr", "status"],
    "headers": {
      "Content-Type": "application/json",
      "X-Source": "n8n-automation"
    }
  }'
```

#### 3.3 Verificar Configuração
```bash
curl -X GET http://localhost:8080/api/webhook/status
```

---

### **🧪 Passo 4: Testar Sistema Completo**

#### 4.1 Verificar se tudo está funcionando
1. ✅ API rodando: http://localhost:8080
2. ✅ n8n rodando: http://localhost:5678
3. ✅ Workflow ativo no n8n
4. ✅ Webhook configurado na API

#### 4.2 Simular Mensagem Recebida
```bash
# Simular mensagem "oi" recebida
curl -X POST http://localhost:5678/webhook/whatsapp \
  -H "Content-Type: application/json" \
  -d '{
    "event": "message",
    "timestamp": 1672531200,
    "data": {
      "id": "msg_001",
      "from": "5511999999999@s.whatsapp.net",
      "to": "me",
      "message": "oi",
      "type": "text",
      "timestamp": "2025-09-03T19:00:00Z",
      "isGroup": false
    }
  }'
```

#### 4.3 Verificar Logs
- **n8n**: Aba "Executions" - ver se workflow executou
- **API**: Terminal onde está rodando `simple-server.py`

---

### **📱 Passo 5: Testar Mensagens Reais**

**Envie estas mensagens para testar:**

| Mensagem | Resposta Esperada |
|----------|-------------------|
| `oi` | Menu com botões |
| `preços` | Lista de preços |
| `cardápio` | Imagem do cardápio |
| `localização` | Localização GPS |
| `contato` | Cartão de contato |
| `catálogo` | Lista de produtos |
| `horário` | Horário de funcionamento |
| `entrega` | Info de entrega |

---

### **🔧 Passo 6: Personalizar Automação**

#### 6.1 Editar Respostas
No node **"🤖 Processar Mensagem"**:
- Modifique as respostas automáticas
- Adicione novas palavras-chave
- Altere URLs de imagens
- Ajuste localização

#### 6.2 Adicionar Novos Tipos
1. Crie novo `if` node
2. Configure condição
3. Adicione HTTP Request node
4. Conecte ao fluxo

#### 6.3 Integrar com CRM/Database
- Adicione nodes do seu banco de dados
- Configure webhooks para outros sistemas
- Integre com Google Sheets, Airtable, etc.

---

### **🚀 Passo 7: Deploy Produção**

#### 7.1 VPS Hetzner + EasyPanel
```bash
# Fazer upload do projeto
git push origin main

# No servidor
docker-compose up -d --build

# Configurar webhook para URL pública
python configurar-webhook.py https://seu-dominio.com/webhook/whatsapp
```

#### 7.2 n8n em Produção
- Use n8n cloud: https://app.n8n.cloud
- Ou instale n8n no servidor
- Configure URL pública no webhook

---

### **📊 Passo 8: Monitoramento**

#### 8.1 Logs da API
```bash
# Logs em tempo real
tail -f logs/api.log

# Ou via Docker
docker-compose logs -f whatsapp-api
```

#### 8.2 Logs do n8n
- Interface web: Aba "Executions"
- Logs detalhados de cada execução

#### 8.3 Health Checks
```bash
# Status API
curl http://localhost:8080/api/status

# Status webhook
curl http://localhost:8080/api/webhook/status
```

---

### **❗ Troubleshooting**

#### API não responde
```bash
# Verificar se está rodando
ps aux | grep python
netstat -tulpn | grep 8080

# Reiniciar
python simple-server.py
```

#### n8n não executa
1. Verificar se workflow está ativo
2. Verificar URL do webhook
3. Ver logs de execução
4. Testar node por node

#### Webhook não funciona
1. Verificar configuração: `curl http://localhost:8080/api/webhook/status`
2. Verificar conectividade entre n8n e API
3. Verificar logs de ambos os sistemas

#### Mensagens não chegam
1. Verificar se WhatsApp está conectado
2. Verificar formato do número (com @s.whatsapp.net)
3. Verificar se API está autenticada

---

### **🎯 Casos de Uso Avançados**

#### E-commerce Automatizado
```javascript
// No Function node
if (message.includes('comprar')) {
  // Processar pedido
  // Calcular frete
  // Enviar confirmação
}
```

#### Atendimento com IA
```javascript
// Integrar com OpenAI
const aiResponse = await callAI(message);
return [{ json: { to: from, message: aiResponse } }];
```

#### CRM Integration
```javascript
// Salvar lead no CRM
const lead = {
  phone: from,
  message: message,
  timestamp: new Date()
};
// Enviar para CRM via API
```

---

## ✅ **Checklist Final**

- [ ] ✅ API WhatsApp rodando
- [ ] ✅ n8n instalado e rodando
- [ ] ✅ Workflow importado e ativo
- [ ] ✅ Webhook configurado na API
- [ ] ✅ Teste de mensagem funcionando
- [ ] ✅ Logs sendo monitorados
- [ ] ✅ Respostas personalizadas
- [ ] ✅ Deploy em produção (opcional)

---

## 🎉 **Parabéns!**

**Seu sistema de automação WhatsApp + n8n está funcionando!**

🔗 **Links úteis:**
- Interface API: http://localhost:8080
- Interface n8n: http://localhost:5678
- Documentação: API_DOCUMENTATION.md
- Workflows: workflow-n8n-completo.json

**🚀 Agora você tem um sistema completo de automação WhatsApp!**