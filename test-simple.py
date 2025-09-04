#!/usr/bin/env python3
"""
🧪 Teste rápido de webhook para n8n
"""

import requests
import json
import time

API_BASE = "http://localhost:8080/api"

def test_api():
    print("🧪 TESTANDO API WHATSAPP PARA N8N")
    print("="*50)
    
    # 1. Testar status
    print("\n1. 📊 Testando status...")
    try:
        response = requests.get(f"{API_BASE}/status")
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   Dados: {json.dumps(result, indent=2, ensure_ascii=False)}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    # 2. Conectar
    print("\n2. 🔌 Testando conexão...")
    try:
        response = requests.post(f"{API_BASE}/connect")
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   Resposta: {result.get('message', 'Conectado')}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    # 3. Configurar webhook
    print("\n3. 🪝 Configurando webhook...")
    webhook_config = {
        "url": "https://webhook.site/unique-url-here",  # Substitua por URL real
        "secret": "minha-chave-teste",
        "events": ["message", "message_sent"],
        "headers": {
            "Authorization": "Bearer token-n8n",
            "Content-Type": "application/json"
        }
    }
    
    try:
        response = requests.post(f"{API_BASE}/webhook/configure", json=webhook_config)
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   ✅ Webhook configurado!")
            print(f"   URL: {webhook_config['url']}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    # 4. Verificar status do webhook
    print("\n4. 📋 Status do webhook...")
    try:
        response = requests.get(f"{API_BASE}/webhook/status")
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   Configurado: {result['data'].get('configured', False)}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    # 5. Testar envio de mensagem
    print("\n5. 📤 Testando envio de mensagem...")
    message_data = {
        "to": "5511999999999@s.whatsapp.net",
        "message": "🤖 Teste de mensagem via API + n8n!"
    }
    
    try:
        response = requests.post(f"{API_BASE}/send/text", json=message_data)
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   ✅ {result.get('message', 'Mensagem enviada')}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    # 6. Testar envio de imagem
    print("\n6. 🖼️ Testando envio de imagem...")
    image_data = {
        "to": "5511999999999@s.whatsapp.net",
        "mediaUrl": "https://picsum.photos/800/600",
        "caption": "📸 Imagem enviada via n8n + WhatsApp API"
    }
    
    try:
        response = requests.post(f"{API_BASE}/send/image", json=image_data)
        print(f"   Status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"   ✅ {result.get('message', 'Imagem enviada')}")
    except Exception as e:
        print(f"   ❌ Erro: {e}")
    
    print("\n" + "="*50)
    print("✅ TESTE COMPLETO!")
    print("="*50)
    print("🔗 Para usar no n8n:")
    print("1. Crie um Webhook Node")
    print("2. Configure URL: https://seu-n8n.com/webhook/whatsapp")
    print("3. Configure webhook na API com essa URL")
    print("4. Use HTTP Request Nodes com os endpoints testados")
    print("\n📚 Consulte: API_DOCUMENTATION.md")

if __name__ == "__main__":
    test_api()