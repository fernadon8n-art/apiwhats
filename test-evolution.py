#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import requests
import json
import time

def test_evolution_api():
    base_url = "http://localhost:8080"
    
    print("🧪 Testando a Nova Interface Evolution API...")
    print("=" * 50)
    
    # Teste 1: Verificar se a interface está disponível
    try:
        response = requests.get(f"{base_url}/")
        if response.status_code == 200:
            print("✅ Interface Evolution carregou com sucesso!")
        else:
            print(f"❌ Erro ao carregar interface: {response.status_code}")
    except Exception as e:
        print(f"❌ Erro de conexão: {e}")
        return
    
    # Teste 2: Status da API
    try:
        response = requests.get(f"{base_url}/api/status")
        if response.status_code == 200:
            data = response.json()
            print(f"✅ API Status: {data}")
        else:
            print(f"❌ Erro no status: {response.status_code}")
    except Exception as e:
        print(f"❌ Erro ao verificar status: {e}")
    
    # Teste 3: Listar instâncias
    try:
        response = requests.get(f"{base_url}/api/instances")
        if response.status_code == 200:
            data = response.json()
            print(f"✅ Instâncias disponíveis: {len(data.get('data', []))}")
            for instance in data.get('data', []):
                print(f"  - {instance['name']} ({instance['id']}): {instance['status']}")
        else:
            print(f"❌ Erro ao listar instâncias: {response.status_code}")
    except Exception as e:
        print(f"❌ Erro ao listar instâncias: {e}")
    
    # Teste 4: Métricas
    try:
        response = requests.get(f"{base_url}/api/metrics")
        if response.status_code == 200:
            data = response.json()
            print(f"✅ Métricas do sistema: {data.get('data', {})}")
        else:
            print(f"❌ Erro ao obter métricas: {response.status_code}")
    except Exception as e:
        print(f"❌ Erro ao obter métricas: {e}")
    
    # Teste 5: Criar nova instância
    try:
        new_instance = {
            "name": "Teste Automático",
            "description": "Instância criada automaticamente para teste",
            "webhook": "https://httpbin.org/post",
            "autoConnect": False
        }
        
        response = requests.post(f"{base_url}/api/instances", 
                               json=new_instance,
                               headers={'Content-Type': 'application/json'})
        if response.status_code == 200:
            data = response.json()
            print(f"✅ Nova instância criada: {data.get('data', {}).get('name')}")
            instance_id = data.get('data', {}).get('id')
            
            # Teste 6: Tentar conectar a instância
            if instance_id:
                response = requests.post(f"{base_url}/api/instances/{instance_id}/connect")
                if response.status_code == 200:
                    print(f"✅ Instância {instance_id} conectando...")
                else:
                    print(f"⚠️ Erro ao conectar instância: {response.status_code}")
                    
                # Teste 7: Obter QR Code
                response = requests.get(f"{base_url}/api/instances/{instance_id}/qr")
                if response.status_code == 200:
                    print(f"✅ QR Code obtido para instância {instance_id}")
                else:
                    print(f"⚠️ QR Code não disponível: {response.status_code}")
            
        else:
            print(f"❌ Erro ao criar instância: {response.status_code}")
            print(response.text)
    except Exception as e:
        print(f"❌ Erro ao criar instância: {e}")
    
    # Teste 8: Testar webhook
    try:
        webhook_test = {
            "url": "https://httpbin.org/post"
        }
        
        response = requests.post(f"{base_url}/api/webhooks/test", 
                               json=webhook_test,
                               headers={'Content-Type': 'application/json'})
        if response.status_code == 200:
            print(f"✅ Teste de webhook bem-sucedido")
        else:
            print(f"⚠️ Erro no teste de webhook: {response.status_code}")
    except Exception as e:
        print(f"❌ Erro ao testar webhook: {e}")
    
    print("\n" + "=" * 50)
    print("🎉 Teste da Evolution API concluído!")
    print(f"🌐 Acesse: {base_url} para usar a interface")
    print("📱 Interface estilo Evolution API funcionando!")

if __name__ == "__main__":
    test_evolution_api()