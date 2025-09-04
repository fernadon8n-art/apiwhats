@echo off
echo ===============================================
echo    🚀 Instalando Go e executando projeto...
echo ===============================================
echo.

REM Verificar se Go já está instalado
go version >nul 2>&1
if %ERRORLEVEL% equ 0 (
    echo ✅ Go já está instalado!
    goto :run_project
)

echo 📥 Baixando Go 1.21.5 para Windows...

REM Criar diretório temporário
mkdir temp 2>nul

REM Baixar Go usando PowerShell
powershell -Command "& {[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12; Invoke-WebRequest -Uri 'https://go.dev/dl/go1.21.5.windows-amd64.zip' -OutFile 'temp\go.zip'}"

if not exist "temp\go.zip" (
    echo ❌ Erro ao baixar Go!
    echo 📋 Baixe manualmente: https://go.dev/dl/
    pause
    exit /b 1
)

echo 📦 Extraindo Go...
powershell -Command "Expand-Archive -Path 'temp\go.zip' -DestinationPath 'temp\' -Force"

REM Mover Go para local apropriado
if not exist "C:\Go" (
    move "temp\go" "C:\Go"
    echo ✅ Go instalado em C:\Go
) else (
    echo ⚠️  Go já existe em C:\Go
)

REM Adicionar Go ao PATH para esta sessão
set PATH=%PATH%;C:\Go\bin
echo ✅ Go adicionado ao PATH

REM Limpar arquivos temporários
rmdir /s /q temp 2>nul

:run_project
echo.
echo 🔧 Preparando projeto...

REM Criar diretório de dados
if not exist "data" mkdir data

REM Inicializar módulo Go se necessário
if not exist "go.sum" (
    echo 📦 Baixando dependências...
    go mod download
)

echo.
echo 🚀 Iniciando servidor WhatsApp API...
echo.
echo 🌐 Acesse: http://localhost:8080
echo 📱 Interface PWA disponível no navegador
echo 🔌 API endpoints: http://localhost:8080/api
echo.
echo ⚠️  Para parar o servidor, pressione Ctrl+C
echo.

REM Aguardar um pouco e abrir navegador
start /b timeout /t 3 /nobreak >nul && start http://localhost:8080

REM Executar aplicação
go run main.go