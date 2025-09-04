#!/bin/bash

echo "==============================================="
echo "   🤖 WhatsApp API - Iniciando servidor..."
echo "==============================================="
echo

# Verificar se Docker está instalado
if ! command -v docker &> /dev/null; then
    echo "❌ Docker não encontrado! Instale o Docker primeiro."
    echo "📥 Ubuntu/Debian: sudo apt install docker.io docker-compose"
    echo "📥 CentOS/RHEL: sudo yum install docker docker-compose"
    exit 1
fi

echo "✅ Docker encontrado!"
echo

# Criar diretório de dados se não existir
mkdir -p data

echo "🔨 Construindo e iniciando containers..."
docker-compose up -d --build

if [ $? -eq 0 ]; then
    echo
    echo "✅ Servidor iniciado com sucesso!"
    echo
    echo "🌐 Acesse: http://localhost:8080"
    echo "📱 Interface PWA: http://localhost:8080"
    echo "🔌 API: http://localhost:8080/api"
    echo
    echo "📋 Para parar o servidor:"
    echo "   docker-compose down"
    echo
    echo "📊 Para ver logs:"
    echo "   docker-compose logs -f"
    echo
    
    # Tentar abrir no navegador (Linux)
    if command -v xdg-open &> /dev/null; then
        sleep 3
        xdg-open http://localhost:8080
    fi
else
    echo "❌ Erro ao iniciar servidor!"
    echo "📋 Verifique os logs: docker-compose logs"
fi