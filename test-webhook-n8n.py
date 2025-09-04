#!/usr/bin/env python3
"""
🧪 Script de teste específico para Webhooks n8n
Simula cenários reais de uso com n8n
"""

import requests
import json
import time
from http.server import HTTPServer, BaseHTTPRequestHandler
import threading
import urllib.parse

# Configurações
API_BASE = "http://localhost:8080/api"
WEBHOOK_PORT = 3000
WEBHOOK_URL = f"http://localhost:{WEBHOOK_PORT}/webhook"

class WebhookHandler(BaseHTTPRequestHandler):
    """Handler para simular webhook do n8n"""
    
    def do_POST(self):
        content_length = int(self.headers['Content-Length'])
        post_data = self.rfile.read(content_length)
        
        try:
            webhook_data = json.loads(post_data.decode('utf-8'))
            
            print("\n" + "="*60)
            print("🪝 WEBHOOK RECEBIDO DO WHATSAPP API")
            print("="*60)
            print(f"📅 Timestamp: {time.strftime('%Y-%m-%d %H:%M:%S')}")
            print(f"🔗 Path: {self.path}")
            print(f"📦 Headers:")
            for header, value in self.headers.items():
                print(f"   {header}: {value}")
            
            print(f"\n📄 Payload JSON:")
            print(json.dumps(webhook_data, indent=2, ensure_ascii=False))
            
            # Simular processamento do n8n
            if webhook_data.get('event') == 'message':
                print("\n🤖 SIMULANDO RESPOSTA AUTOMÁTICA (n8n)")
                message_data = webhook_data.get('data', {})
                from_number = message_data.get('from')
                message_text = message_data.get('message', '').lower()
                
                # Auto-resposta baseada no conteúdo
                if 'preço' in message_text or 'valor' in message_text:
                    auto_response = {
                        "to": from_number,
                        "message": "💰 Nossos preços começam em R$ 99. Gostaria de mais informações?"
                    }
                elif 'cardápio' in message_text:
                    auto_response = {
                        "to": from_number,
                        "mediaUrl": "https://picsum.photos/800/600",
                        "caption": "🍕 Aqui está nosso cardápio!"
                    }
                elif 'localização' in message_text:
                    auto_response = {
                        "to": from_number,
                        "latitude": -23.5505,
                        "longitude": -46.6333,
                        "locationName": "Nossa Loja",
                        "address": "São Paulo, SP"
                    }
                else:
                    auto_response = {
                        "to": from_number,
                        "message": "👋 Olá! Sou um bot automático. Digite 'preço', 'cardápio' ou 'localização'."
                    }
                
                print(f"📤 Enviando resposta: {json.dumps(auto_response, indent=2, ensure_ascii=False)}")
                
                # Enviar resposta de volta para a API
                try:
                    if 'mediaUrl' in auto_response:
                        endpoint = "/send/image"
                    elif 'latitude' in auto_response:
                        endpoint = "/send/location"
                    else:
                        endpoint = "/send/text"
                    
                    response = requests.post(f"{API_BASE}{endpoint}", json=auto_response)
                    print(f"✅ Resposta enviada: {response.status_code}")
                except Exception as e:
                    print(f"❌ Erro ao enviar resposta: {e}")
            
            # Responder ao webhook
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "message": "webhook processed"}).encode())
            
        except Exception as e:
            print(f"❌ Erro ao processar webhook: {e}")
            self.send_response(400)
            self.end_headers()
    
    def log_message(self, format, *args):
        # Suprimir logs padrão do servidor
        pass

def start_webhook_server():
    """Inicia servidor de webhook simulando n8n"""
    server = HTTPServer(('localhost', WEBHOOK_PORT), WebhookHandler)
    print(f"🌐 Servidor webhook iniciado em: {WEBHOOK_URL}")
    server.serve_forever()

def test_webhook_configuration():
    """Testa configuração de webhook"""
    print("\n" + "="*60)
    print("🔧 CONFIGURANDO WEBHOOK")
    print("="*60)
    
    webhook_config = {
        "url": WEBHOOK_URL,
        "secret": "minha-chave-secreta-teste",
        "events": ["message", "message_sent", "qr", "status"],
        "headers": {
            "Authorization": "Bearer token-teste",
            "X-Source": "n8n-test"
        }
    }
    
    try:
        response = requests.post(f"{API_BASE}/webhook/configure", json=webhook_config)
        print(f"📡 Status: {response.status_code}")
        if response.headers.get('content-type', '').startswith('application/json'):
            result = response.json()
            print(f"✅ Webhook configurado: {json.dumps(result, indent=2, ensure_ascii=False)}")
        else:
            print(f"📄 Resposta: {response.text}")
        return True
    except Exception as e:
        print(f"❌ Erro ao configurar webhook: {e}")
        return False

def test_webhook_status():
    """Verifica status do webhook"""
    print("\n📊 VERIFICANDO STATUS DO WEBHOOK")
    try:
        response = requests.get(f"{API_BASE}/webhook/status")
        result = response.json()
        print(f"✅ Status: {json.dumps(result, indent=2, ensure_ascii=False)}")
    except Exception as e:
        print(f"❌ Erro: {e}")

def simulate_whatsapp_messages():
    """Simula recebimento de mensagens do WhatsApp"""
    print("\n" + "="*60)
    print("📱 SIMULANDO MENSAGENS RECEBIDAS")
    print("="*60)
    
    # Lista de mensagens para testar
    test_messages = [
        {
            "event": "message",
            "timestamp": int(time.time()),
            "data": {
                "id": "msg_001",
                "from": "5511999999999@s.whatsapp.net",
                "to": "me",
                "message": "Qual o preço do produto?",
                "type": "text",
                "timestamp": time.strftime('%Y-%m-%dT%H:%M:%SZ'),
                "isGroup": False
            }
        },
        {
            "event": "message",
            "timestamp": int(time.time()),
            "data": {
                "id": "msg_002",
                "from": "5511888888888@s.whatsapp.net", 
                "to": "me",
                "message": "Quero ver o cardápio",
                "type": "text",
                "timestamp": time.strftime('%Y-%m-%dT%H:%M:%SZ'),
                "isGroup": False
            }
        },
        {
            "event": "message",
            "timestamp": int(time.time()),
            "data": {
                "id": "msg_003",
                "from": "5511777777777@s.whatsapp.net",
                "to": "me", 
                "message": "Onde fica a loja? Preciso da localização",
                "type": "text",
                "timestamp": time.strftime('%Y-%m-%dT%H:%M:%SZ'),
                "isGroup": False
            }
        }
    ]
    
    for i, message in enumerate(test_messages, 1):
        print(f"\n📨 Simulando mensagem {i}/3...")
        print(f"De: {message['data']['from']}")
        print(f"Mensagem: {message['data']['message']}")
        
        try:
            # Simular envio do webhook pela API
            response = requests.post(WEBHOOK_URL, json=message)
            print(f"✅ Webhook disparado: {response.status_code}")
            time.sleep(2)  # Aguardar processamento
        except Exception as e:
            print(f"❌ Erro: {e}")

def test_all_message_types():
    """Testa todos os tipos de mensagem"""
    print("\n" + "="*60)
    print("🧪 TESTANDO TODOS OS TIPOS DE MENSAGEM")
    print("="*60)
    
    test_number = "5511999999999@s.whatsapp.net"
    
    tests = [
        {
            "name": "Texto",
            "endpoint": "/send/text",
            "data": {
                "to": test_number,
                "message": "🤖 Mensagem de teste do n8n!"
            }
        },
        {
            "name": "Imagem",
            "endpoint": "/send/image", 
            "data": {
                "to": test_number,
                "mediaUrl": "https://picsum.photos/800/600",
                "caption": "🖼️ Imagem enviada via n8n"
            }
        },
        {
            "name": "Localização",
            "endpoint": "/send/location",
            "data": {
                "to": test_number,
                "latitude": -23.5505,
                "longitude": -46.6333,
                "locationName": "São Paulo",
                "address": "São Paulo, SP, Brasil"
            }
        },
        {
            "name": "Contato",
            "endpoint": "/send/contact",
            "data": {
                "to": test_number,
                "contactName": "Suporte n8n",
                "contactPhone": "5511888888888"
            }
        },
        {
            "name": "Botões",
            "endpoint": "/send/buttons",
            "data": {
                "to": test_number,
                "message": "Escolha uma opção:",
                "buttonText": "Selecionar",
                "footerText": "Teste n8n",
                "buttons": [
                    {"id": "btn1", "text": "Opção 1", "type": "reply"},
                    {"id": "btn2", "text": "Ligar", "type": "call", "phone": "5511999999999"},
                    {"id": "btn3", "text": "Site", "type": "url", "url": "https://n8n.io"}
                ]
            }
        }
    ]
    
    for test in tests:
        print(f"\n📤 Testando {test['name']}...")
        try:
            response = requests.post(f"{API_BASE}{test['endpoint']}", json=test['data'])
            print(f"✅ {test['name']}: {response.status_code}")
            if response.headers.get('content-type', '').startswith('application/json'):
                result = response.json()
                if result.get('success'):
                    print(f"   ✅ {result.get('message', 'Sucesso')}")
                else:
                    print(f"   ❌ {result.get('error', 'Erro desconhecido')}")
        except Exception as e:
            print(f"❌ Erro em {test['name']}: {e}")
        
        time.sleep(1)

def main():
    print("=" * 80)
    print("🧪 TESTE COMPLETO DE WEBHOOK PARA N8N")
    print("=" * 80)
    print("Este script vai:")
    print("1. 🌐 Iniciar servidor de webhook (simulando n8n)")
    print("2. 🔧 Configurar webhook na API WhatsApp")
    print("3. 📱 Simular mensagens recebidas")
    print("4. 🤖 Demonstrar respostas automáticas")
    print("5. 📤 Testar envio de todos os tipos de mídia")
    print("=" * 80)
    
    # Iniciar servidor webhook em thread separada
    webhook_thread = threading.Thread(target=start_webhook_server, daemon=True)
    webhook_thread.start()
    
    time.sleep(2)  # Aguardar servidor iniciar
    
    # Verificar se API está rodando
    try:
        response = requests.get(f"{API_BASE}/status")
        print(f"✅ API WhatsApp está rodando: {response.status_code}")
    except:
        print("❌ API WhatsApp não está rodando!")
        print("Execute: python simple-server.py")
        return
    
    # Executar testes
    if test_webhook_configuration():
        test_webhook_status()
        time.sleep(2)
        
        print("\n🎬 Iniciando simulação de mensagens em 3 segundos...")
        time.sleep(3)
        
        simulate_whatsapp_messages()
        
        print("\n⏳ Aguardando 5 segundos antes dos testes de envio...")
        time.sleep(5)
        
        test_all_message_types()
    
    print("\n" + "="*80)
    print("🎉 TESTE COMPLETADO!")
    print("="*80)
    print("📝 PRÓXIMOS PASSOS PARA n8n REAL:")
    print("1. Instale n8n: npm install n8n -g")
    print("2. Execute: npx n8n")
    print("3. Crie Webhook Node com URL: http://seu-ip:8080/webhook/whatsapp")
    print("4. Configure a API: POST /api/webhook/configure")
    print("5. Use os endpoints testados acima nos HTTP Request Nodes")
    print("\n📚 Consulte: API_DOCUMENTATION.md")
    print("🔧 Workflows prontos: n8n-examples.json")
    
    print(f"\n🌐 Servidor webhook ainda rodando em: {WEBHOOK_URL}")
    print("Pressione Ctrl+C para parar")
    
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n👋 Encerrando teste...")

if __name__ == "__main__":
    main()