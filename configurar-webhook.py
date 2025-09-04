#!/usr/bin/env python3
"""
🔧 Script para configurar webhook na instância WhatsApp API
"""

import requests
import json
import sys

def configurar_webhook(webhook_url, secret=None):
    """Configura webhook na API WhatsApp"""
    
    API_BASE = "http://localhost:8080/api"
    
    print("🔧 CONFIGURANDO WEBHOOK NA API WHATSAPP")
    print("="*50)
    
    # Configuração do webhook
    webhook_config = {
        "url": webhook_url,
        "events": ["message", "message_sent", "qr", "status"],
        "headers": {
            "Content-Type": "application/json",
            "User-Agent": "WhatsApp-API-n8n/1.0",
            "X-Source": "n8n-automation"
        }
    }
    
    # Adicionar secret se fornecido
    if secret:
        webhook_config["secret"] = secret
        print(f"🔐 Secret configurado para segurança")
    
    print(f"🌐 URL do webhook: {webhook_url}")
    print(f"📡 Eventos: {', '.join(webhook_config['events'])}")
    
    try:
        # Verificar se API está rodando
        print("\n1. ✅ Verificando se API está online...")
        response = requests.get(f"{API_BASE}/status", timeout=5)
        if response.status_code == 200:
            print("   ✅ API WhatsApp está rodando!")
        else:
            print(f"   ❌ API retornou status {response.status_code}")
            return False
            
    except requests.exceptions.RequestException as e:
        print(f"   ❌ Erro: API não está rodando em localhost:8080")
        print(f"   Execute: python simple-server.py")
        return False
    
    try:
        # Configurar webhook
        print("\n2. 🪝 Configurando webhook...")
        response = requests.post(f"{API_BASE}/webhook/configure", json=webhook_config, timeout=10)
        
        if response.status_code == 200:
            result = response.json()
            print("   ✅ Webhook configurado com sucesso!")
            print(f"   📋 Resposta: {result.get('message', 'Configurado')}")
            
            # Verificar status
            print("\n3. 📊 Verificando status do webhook...")
            status_response = requests.get(f"{API_BASE}/webhook/status", timeout=5)
            if status_response.status_code == 200:
                status_data = status_response.json()
                if status_data['data'].get('configured'):
                    print("   ✅ Webhook ativo e funcionando!")
                    print(f"   📡 URL: {status_data['data'].get('url')}")
                    print(f"   🎯 Eventos: {', '.join(status_data['data'].get('events', []))}")
                else:
                    print("   ⚠️ Webhook não está ativo")
            
            return True
            
        else:
            print(f"   ❌ Erro {response.status_code}: {response.text}")
            return False
            
    except requests.exceptions.RequestException as e:
        print(f"   ❌ Erro de conexão: {e}")
        return False

def main():
    print("🚀 CONFIGURADOR DE WEBHOOK PARA N8N")
    print("="*60)
    
    # Verificar argumentos
    if len(sys.argv) < 2:
        print("❌ Usage: python configurar-webhook.py <webhook-url> [secret]")
        print("\n📝 Exemplos:")
        print("python configurar-webhook.py https://meu-n8n.com/webhook/whatsapp")
        print("python configurar-webhook.py https://meu-n8n.com/webhook/whatsapp minha-chave-secreta")
        print("\n💡 Para n8n local:")
        print("python configurar-webhook.py http://localhost:5678/webhook/whatsapp")
        sys.exit(1)
    
    webhook_url = sys.argv[1]
    secret = sys.argv[2] if len(sys.argv) > 2 else None
    
    # Validar URL
    if not webhook_url.startswith(('http://', 'https://')):
        print("❌ URL deve começar com http:// ou https://")
        sys.exit(1)
    
    # Configurar webhook
    if configurar_webhook(webhook_url, secret):
        print("\n" + "="*60)
        print("🎉 WEBHOOK CONFIGURADO COM SUCESSO!")
        print("="*60)
        print("✅ Próximos passos:")
        print("1. Importe o workflow: workflow-n8n-completo.json")
        print("2. Ative o workflow no n8n")
        print("3. Teste enviando mensagens para o WhatsApp")
        print("4. Verifique os logs do n8n")
        print("\n📱 Teste enviando:")
        print("• 'oi' - Menu principal")
        print("• 'preços' - Ver valores")
        print("• 'cardápio' - Ver produtos")
        print("• 'localização' - Endereço")
        print("• 'catálogo' - Lista de produtos")
        
    else:
        print("\n❌ FALHA NA CONFIGURAÇÃO")
        print("Verifique se:")
        print("• API WhatsApp está rodando (python simple-server.py)")
        print("• URL do webhook está correta")
        print("• n8n está acessível na URL fornecida")

if __name__ == "__main__":
    main()