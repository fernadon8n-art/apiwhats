@echo off
echo ===============================================
echo    🤖 WhatsApp API - Iniciando servidor...
echo ===============================================
echo.

REM Verificar se Docker está instalado
docker --version >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo ❌ Docker não encontrado! Instale o Docker Desktop primeiro.
    echo 📥 Download: https://www.docker.com/products/docker-desktop
    pause
    exit /b 1
)

echo ✅ Docker encontrado!
echo.

REM Criar diretório de dados se não existir
if not exist "data" mkdir data

echo 🔨 Construindo e iniciando containers...
docker-compose up -d --build

if %ERRORLEVEL% equ 0 (
    echo.
    echo ✅ Servidor iniciado com sucesso!
    echo.
    echo 🌐 Acesse: http://localhost:8080
    echo 📱 Interface PWA: http://localhost:8080
    echo 🔌 API: http://localhost:8080/api
    echo.
    echo 📋 Para parar o servidor:
    echo    docker-compose down
    echo.
    echo 📊 Para ver logs:
    echo    docker-compose logs -f
    echo.
    
    REM Aguardar um pouco e tentar abrir no navegador
    timeout /t 3 /nobreak >nul
    start http://localhost:8080
) else (
    echo ❌ Erro ao iniciar servidor!
    echo 📋 Verifique os logs: docker-compose logs
)

pause