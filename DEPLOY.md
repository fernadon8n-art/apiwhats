# 🚀 Deploy da API WhatsApp no Hetzner VPS com EasyPanel

## 📋 Pré-requisitos

- VPS Hetzner com Ubuntu 20.04+ ou Debian 11+
- EasyPanel instalado
- Domínio apontando para seu VPS (opcional, mas recomendado)
- Pelo menos 1GB RAM e 10GB de espaço

## 🛠️ Passo 1: Preparar o VPS

### 1.1 Atualizar sistema
```bash
sudo apt update && sudo apt upgrade -y
```

### 1.2 Instalar Docker (se não estiver no EasyPanel)
```bash
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER
```

### 1.3 Instalar Docker Compose
```bash
sudo apt install docker-compose-plugin -y
```

## 📦 Passo 2: Deploy via EasyPanel

### 2.1 No EasyPanel Dashboard:

1. **Criar Novo Projeto**
   - Nome: `whatsapp-api`
   - Tipo: `Docker Compose`

2. **Configurar docker-compose.yml**
   ```yaml
   version: '3.8'
   services:
     whatsapp-api:
       image: ghcr.io/seu-usuario/whatsapp-api:latest  # ou build local
       container_name: whatsapp-api
       restart: unless-stopped
       ports:
         - "8080:8080"
       volumes:
         - ./data:/app/data
       environment:
         - GIN_MODE=release
         - PORT=8080
         - TZ=America/Sao_Paulo
   ```

3. **Configurar Domínio** (se tiver):
   - Adicionar domínio no EasyPanel
   - Configurar SSL automático

### 2.2 Deploy Manual (Alternativo)

Se preferir fazer deploy manual:

1. **Clonar repositório no VPS**
```bash
git clone https://github.com/seu-usuario/whatsapp-api.git
cd whatsapp-api
```

2. **Build e executar**
```bash
docker-compose up -d --build
```

## 🔧 Passo 3: Configurações Importantes

### 3.1 Configurar volumes persistentes

Certifique-se de que o diretório `data` seja persistente:
```bash
mkdir -p data
chmod 755 data
```

### 3.2 Variáveis de ambiente

Criar arquivo `.env`:
```env
# Configurações da aplicação
GIN_MODE=release
PORT=8080
TZ=America/Sao_Paulo

# Configurações do banco
DB_PATH=/app/data/whatsapp.db

# Configurações de segurança (opcional)
API_KEY=sua-chave-secreta-aqui
CORS_ORIGINS=https://seu-dominio.com
```

### 3.3 Nginx Proxy (Recomendado)

Se não usar EasyPanel com proxy automático:

```bash
# Instalar nginx
sudo apt install nginx -y

# Configurar site
sudo nano /etc/nginx/sites-available/whatsapp-api
```

Conteúdo do arquivo nginx:
```nginx
server {
    listen 80;
    server_name seu-dominio.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /api/ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
}
```

Ativar site:
```bash
sudo ln -s /etc/nginx/sites-available/whatsapp-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## 🔒 Passo 4: SSL/HTTPS

### 4.1 Com EasyPanel
- SSL é configurado automaticamente

### 4.2 Manual com Certbot
```bash
sudo apt install certbot python3-certbot-nginx -y
sudo certbot --nginx -d seu-dominio.com
```

## 🎯 Passo 5: Acessar e Configurar

1. **Acesse a interface**:
   - HTTP: `http://seu-ip:8080`
   - HTTPS: `https://seu-dominio.com`

2. **Primeiro uso**:
   - Clique em "Conectar"
   - Clique em "Obter QR Code"
   - Escaneie com WhatsApp
   - Pronto para usar!

## 📱 Passo 6: Instalar PWA

### No celular/desktop:
1. Acesse o site
2. Toque em "Adicionar à tela inicial" (Chrome)
3. Ou "Instalar aplicativo" (outros navegadores)

## 📊 Monitoramento

### Logs do container:
```bash
docker-compose logs -f whatsapp-api
```

### Status do serviço:
```bash
curl http://localhost:8080/api/status
```

### Health check:
```bash
docker-compose ps
```

## 🛡️ Segurança Recomendada

### 1. Firewall
```bash
sudo ufw allow ssh
sudo ufw allow 80
sudo ufw allow 443
sudo ufw enable
```

### 2. Fail2Ban
```bash
sudo apt install fail2ban -y
sudo systemctl enable fail2ban
```

### 3. Backups automáticos
```bash
# Criar script de backup
sudo nano /usr/local/bin/backup-whatsapp.sh
```

Conteúdo:
```bash
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups/whatsapp"
mkdir -p $BACKUP_DIR

# Backup do banco de dados
cp /path/to/whatsapp-api/data/whatsapp.db $BACKUP_DIR/whatsapp_$DATE.db

# Manter apenas últimos 7 dias
find $BACKUP_DIR -name "whatsapp_*.db" -mtime +7 -delete
```

### 4. Configurar cron:
```bash
sudo crontab -e
# Adicionar linha para backup diário às 3h
0 3 * * * /usr/local/bin/backup-whatsapp.sh
```

## 🚨 Troubleshooting

### Problema: Container não inicia
```bash
# Verificar logs
docker-compose logs whatsapp-api

# Verificar portas
sudo netstat -tulpn | grep 8080
```

### Problema: QR Code não aparece
1. Verificar se WhatsApp Web não está logado em outro lugar
2. Reiniciar container: `docker-compose restart`
3. Verificar logs de erro

### Problema: Mensagens não enviam
1. Verificar se está logado: `curl http://localhost:8080/api/status`
2. Verificar formato do número (ex: 5511999999999@s.whatsapp.net)
3. Verificar logs da aplicação

### Problema: PWA não instala
1. Verificar se está em HTTPS
2. Verificar se manifest.json está acessível
3. Limpar cache do navegador

## 📞 Suporte

Para problemas específicos:
1. Verificar logs: `docker-compose logs -f`
2. Consultar documentação da whatsmeow
3. Verificar issues no GitHub

## 🔄 Atualizações

Para atualizar a aplicação:
```bash
cd whatsapp-api
git pull
docker-compose down
docker-compose up -d --build
```

## 📈 Otimizações de Performance

### Para tráfego alto:
1. Aumentar recursos do VPS
2. Configurar Redis para cache (futuro)
3. Usar banco PostgreSQL para produção
4. Implementar load balancing

---

## ✅ Checklist Final

- [ ] VPS configurado com Docker
- [ ] EasyPanel instalado e funcionando
- [ ] Aplicação deployada
- [ ] SSL/HTTPS configurado
- [ ] Firewall configurado
- [ ] Backups automáticos configurados
- [ ] PWA instalado no dispositivo
- [ ] Teste de envio/recebimento funcionando

**🎉 Parabéns! Sua API WhatsApp está funcionando!**