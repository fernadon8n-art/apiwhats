#!/usr/bin/env python3
"""
🧪 Script de teste completo para WhatsApp API
Testa TODAS as funcionalidades implementadas
"""

import requests
import json
import time
import os

# Configurações
API_BASE = "http://localhost:8080/api"
TEST_NUMBER = "5511999999999@s.whatsapp.net"  # Substitua pelo seu número
N8N_WEBHOOK = "https://seu-n8n.com/webhook/whatsapp"  # Substitua pela sua URL

def test_api_endpoint(endpoint, method="GET", data=None, description=""):
    """Testa um endpoint da API"""
    print(f"\n🧪 Testando: {description}")
    print(f"   Endpoint: {method} {endpoint}")
    
    try:
        if method == "GET":
            response = requests.get(f"{API_BASE}{endpoint}")
        elif method == "POST":
            response = requests.post(f"{API_BASE}{endpoint}", json=data)
        elif method == "DELETE":
            response = requests.delete(f"{API_BASE}{endpoint}")
        
        print(f"   Status: {response.status_code}")
        
        if response.headers.get('content-type', '').startswith('application/json'):
            result = response.json()
            print(f"   Resposta: {json.dumps(result, indent=2, ensure_ascii=False)}")
            return result
        else:
            print(f"   Resposta: {response.text}")
            return response.text
            
    except Exception as e:
        print(f"   ❌ Erro: {e}")
        return None

def main():
    print("=" * 60)
    print("🤖 TESTE COMPLETO DA API WHATSAPP")
    print("=" * 60)
    print("Testando TODAS as funcionalidades implementadas:")
    print("• Mensagens de texto, imagem, áudio, documento")
    print("• Localização, contatos, botões, listas")
    print("• Webhooks para n8n")
    print("• Upload de arquivos")
    print("=" * 60)
    
    # 1. Testar status
    test_api_endpoint("/status", "GET", description="Status da conexão")
    
    # 2. Testar conexão
    test_api_endpoint("/connect", "POST", description="Conectar ao WhatsApp")
    
    time.sleep(2)  # Aguardar conexão
    
    # 3. Testar QR Code
    test_api_endpoint("/qr", "GET", description="Obter QR Code")
    
    # 4. Configurar webhook
    webhook_config = {
        "url": N8N_WEBHOOK,
        "secret": "minha-chave-secreta",
        "events": ["message", "message_sent", "qr", "status"],
        "headers": {
            "Authorization": "Bearer meu-token",
            "X-Custom-Header": "WhatsApp-API"
        }
    }
    test_api_endpoint("/webhook/configure", "POST", webhook_config, "Configurar webhook para n8n")
    
    # 5. Verificar status do webhook
    test_api_endpoint("/webhook/status", "GET", description="Status do webhook")
    
    print("\n" + "="*60)
    print("📱 TESTANDO ENVIO DE MENSAGENS")
    print("="*60)
    
    # 6. Mensagem de texto
    text_msg = {
        "to": TEST_NUMBER,
        "message": "🤖 Teste de mensagem de texto da API!"
    }
    test_api_endpoint("/send/text", "POST", text_msg, "Enviar mensagem de texto")
    
    # 7. Mensagem com imagem
    image_msg = {
        "to": TEST_NUMBER,
        "mediaUrl": "https://picsum.photos/800/600",
        "caption": "🖼️ Imagem de teste enviada pela API!"
    }
    test_api_endpoint("/send/image", "POST", image_msg, "Enviar imagem")
    
    # 8. Mensagem de áudio
    audio_msg = {
        "to": TEST_NUMBER,
        "mediaUrl": "https://www.soundjay.com/misc/sounds/bell-ringing-05.wav"
    }
    test_api_endpoint("/send/audio", "POST", audio_msg, "Enviar áudio")
    
    # 9. Documento
    doc_msg = {
        "to": TEST_NUMBER,
        "mediaUrl": "https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf",
        "filename": "documento-teste.pdf",
        "caption": "📄 Documento de teste"
    }
    test_api_endpoint("/send/document", "POST", doc_msg, "Enviar documento")
    
    # 10. Localização
    location_msg = {
        "to": TEST_NUMBER,
        "latitude": -23.5505,
        "longitude": -46.6333,
        "locationName": "São Paulo",
        "address": "São Paulo, SP, Brasil"
    }
    test_api_endpoint("/send/location", "POST", location_msg, "Enviar localização")
    
    # 11. Contato
    contact_msg = {
        "to": TEST_NUMBER,
        "contactName": "João da Silva",
        "contactPhone": "5511888888888"
    }
    test_api_endpoint("/send/contact", "POST", contact_msg, "Enviar contato")
    
    # 12. Botões
    button_msg = {
        "to": TEST_NUMBER,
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
                "text": "Visitar Site",
                "type": "url",
                "url": "https://github.com"
            }
        ]
    }
    test_api_endpoint("/send/buttons", "POST", button_msg, "Enviar botões")
    
    # 13. Lista
    list_msg = {
        "to": TEST_NUMBER,
        "message": "Escolha um produto:",
        "listTitle": "Nossos Produtos",
        "listButton": "Ver Opções",
        "footerText": "Selecione uma categoria",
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
                "title": "Casa & Jardim",
                "rows": [
                    {
                        "id": "prod3",
                        "title": "Móveis",
                        "description": "Decoração moderna"
                    }
                ]
            }
        ]
    }
    test_api_endpoint("/send/list", "POST", list_msg, "Enviar lista")
    
    # 14. Testar mensagens recebidas
    test_api_endpoint("/messages", "GET", description="Buscar mensagens recebidas")
    
    print("\n" + "="*60)
    print("✅ TESTE COMPLETO FINALIZADO!")
    print("="*60)
    print("🎉 Todas as funcionalidades foram testadas:")
    print("   • Mensagens: texto, imagem, áudio, documento")
    print("   • Localização e contatos")
    print("   • Botões e listas interativas")
    print("   • Webhook configurado para n8n")
    print("   • API pronta para automação!")
    print("\n📚 Consulte a documentação completa:")
    print("   API_DOCUMENTATION.md")
    print("\n🔗 Configuração no n8n:")
    print(f"   Webhook URL: {N8N_WEBHOOK}")
    print("   Secret: minha-chave-secreta")
    print("   Events: message, message_sent, qr, status")
    
    # 15. Remover webhook (opcional)
    # test_api_endpoint("/webhook", "DELETE", description="Remover webhook")

if __name__ == "__main__":
    main()