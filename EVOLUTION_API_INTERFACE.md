# 🎯 Interface Evolution API - WhatsApp Manager

## 📋 Resumo

Implementei uma **interface web completa estilo Evolution API** para gerenciar suas instâncias WhatsApp, webhooks e mensagens através de uma interface moderna e intuitiva.

## ✨ Funcionalidades Implementadas

### 🎨 Interface Evolution Style
- **Dashboard** com métricas em tempo real
- **Gerenciamento de Instâncias** (criar, conectar, desconectar, excluir)
- **Configuração de Webhooks** via interface web
- **Central de Mensagens** com diferentes tipos de mídia
- **Logs do Sistema** em tempo real
- **Configurações** avançadas

### 🚀 Características Principais

#### Dashboard
- ✅ Métricas em tempo real (instâncias ativas, mensagens, webhooks)
- ✅ Gráfico de atividade das últimas 24 horas
- ✅ Status de conexão geral
- ✅ Tempo de uptime do sistema

#### Gerenciamento de Instâncias
- ✅ **Criar novas instâncias** com nome e descrição
- ✅ **Conectar/Desconectar** instâncias individualmente
- ✅ **QR Code** específico para cada instância
- ✅ **Configuração de webhook** por instância
- ✅ **Status visual** (conectado, conectando, desconectado)
- ✅ **Métricas por instância** (mensagens, webhooks, uptime)

#### Webhooks
- ✅ **Configuração completa** via interface web
- ✅ **Seleção de eventos** (mensagens, status, QR, conexão, etc.)
- ✅ **Headers customizados** em formato JSON
- ✅ **Secret para validação HMAC**
- ✅ **Teste de webhook** direto da interface
- ✅ **Listagem e gerenciamento** de todos os webhooks

#### Central de Mensagens
- ✅ **Envio de mensagens** de todos os tipos:
  - 💬 Texto simples
  - 📸 Imagens com legenda
  - 🎵 Áudios
  - 📄 Documentos
  - 📍 Localização (latitude/longitude)
  - 👤 Contatos (vCard)
  - 🔘 Botões interativos
  - 📋 Listas de seleção
- ✅ **Filtros avançados** por instância, tipo, busca
- ✅ **Histórico de mensagens** em tempo real

#### Logs e Monitoramento
- ✅ **Logs em tempo real** via WebSocket
- ✅ **Diferentes níveis** (info, warning, error, success)
- ✅ **Download de logs** em arquivo txt
- ✅ **Limpeza de logs** via interface

## 🌐 Como Usar

### 1. Iniciar o Servidor
```bash
cd c:\Users\fbzn8\Desktop\apiwhats
go run main.go
```

### 2. Acessar a Interface
- **URL Principal**: http://localhost:8080
- **Interface Evolution**: http://localhost:8080/evolution
- **Interface Antiga**: http://localhost:8080/old

### 3. Principais Funcionalidades

#### Criar uma Nova Instância
1. Vá para a seção **"Instâncias"**
2. Clique em **"Nova Instância"**
3. Preencha:
   - Nome da instância (ex: "Atendimento", "Vendas")
   - Descrição (opcional)
   - Webhook URL (opcional)
   - Conectar automaticamente (checkbox)
4. Clique em **"Criar Instância"**

#### Conectar uma Instância
1. Na lista de instâncias, clique em **"Conectar"**
2. Se necessário, clique em **"QR Code"**
3. Escaneie o código com seu WhatsApp
4. A instância ficará **"Conectada"** automaticamente

#### Configurar Webhook
1. Clique em **"Webhook"** na instância desejada
2. Configure:
   - URL do webhook
   - Secret (opcional)
   - Eventos desejados
   - Headers customizados (JSON)
3. Teste o webhook antes de salvar
4. Clique em **"Salvar"**

#### Enviar Mensagens
1. Vá para **"Mensagens"**
2. Clique em **"Enviar Mensagem"**
3. Selecione:
   - Instância
   - Tipo de mensagem
   - Destinatário (formato: 5511999999999@s.whatsapp.net)
   - Conteúdo específico do tipo
4. Clique em **"Enviar"**

## 🎯 Principais Vantagens

### ✅ Igual à Evolution API
- Interface **idêntica** à Evolution API original
- **Múltiplas instâncias** gerenciadas separadamente
- **Webhooks configuráveis** por instância via web
- **Dashboard completo** com métricas
- **Logs em tempo real**

### ✅ Funcionalidades Avançadas
- **Todos os tipos de mídia** suportados
- **Configuração via interface** (sem necessidade de API calls)
- **Teste de webhooks** integrado
- **Filtros e busca** nas mensagens
- **Download de logs**
- **Responsive design** (funciona no mobile)

### ✅ Facilidade de Uso
- **Sem necessidade de Postman** ou curl
- **Interface visual** para tudo
- **QR Codes** gerados automaticamente
- **Status visual** das conexões
- **Notificações** de sucesso/erro

## 🔧 API Endpoints Implementados

### Instâncias
- `GET /api/instances` - Listar instâncias
- `POST /api/instances` - Criar instância
- `DELETE /api/instances/:id` - Excluir instância
- `POST /api/instances/:id/connect` - Conectar instância
- `POST /api/instances/:id/disconnect` - Desconectar instância
- `GET /api/instances/:id/qr` - Obter QR Code da instância

### Webhooks
- `GET /api/webhooks` - Listar webhooks
- `POST /api/webhooks` - Criar webhook
- `POST /api/webhooks/test` - Testar webhook

### Métricas
- `GET /api/metrics` - Métricas do sistema

### Mensagens (todos os tipos implementados)
- `POST /api/send` - Enviar mensagem
- `POST /api/send/text` - Enviar texto
- `POST /api/send/image` - Enviar imagem
- `POST /api/send/audio` - Enviar áudio
- `POST /api/send/document` - Enviar documento
- `POST /api/send/location` - Enviar localização
- `POST /api/send/contact` - Enviar contato
- `POST /api/send/buttons` - Enviar botões
- `POST /api/send/list` - Enviar lista

## 📱 Exemplo de Uso Completo

### 1. Criar Instância "Atendimento"
```json
{
  "name": "Atendimento",
  "description": "Instância para atendimento ao cliente",
  "webhook": "https://seu-webhook.com/whatsapp",
  "autoConnect": true
}
```

### 2. Configurar Webhook para n8n
```json
{
  "instanceId": "atendimento_123",
  "url": "https://seu-n8n.com/webhook/whatsapp",
  "secret": "minha-chave-secreta",
  "events": ["message", "status"],
  "headers": {
    "Authorization": "Bearer seu-token",
    "X-Custom": "valor-customizado"
  }
}
```

### 3. Enviar Mensagem com Botões
```json
{
  "to": "5511999999999@s.whatsapp.net",
  "type": "buttons",
  "message": "Olá! Como posso ajudar?",
  "buttonText": "Escolher Opção",
  "footerText": "Atendimento 24h",
  "buttons": [
    {"id": "btn1", "text": "💰 Ver Preços", "type": "reply"},
    {"id": "btn2", "text": "📞 Falar com Vendedor", "type": "call", "phone": "5511999999999"},
    {"id": "btn3", "text": "🌐 Visitar Site", "type": "url", "url": "https://meusite.com"}
  ]
}
```

## 🎉 Resultado Final

Agora você tem uma **interface completa estilo Evolution API** que permite:

1. ✅ **Criar instâncias** via interface web
2. ✅ **Configurar webhooks** para n8n diretamente na interface
3. ✅ **Gerenciar múltiplas instâncias** WhatsApp
4. ✅ **Enviar todos os tipos de mensagens** via interface
5. ✅ **Monitorar logs e métricas** em tempo real
6. ✅ **QR Codes** individuais por instância

**🌐 Acesse: http://localhost:8080 e comece a usar!**

## 🚀 Próximos Passos

Para usar em produção:
1. Configure o `.env` com suas preferências
2. Compile o binário: `go build -o whatsapp-api main.go`
3. Configure nginx como proxy reverso
4. Configure SSL/HTTPS
5. Configure backup automático do banco SQLite

**🎯 Sua API agora é igual à Evolution API original!**