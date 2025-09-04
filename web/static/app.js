class WhatsAppAPI {
    constructor() {
        this.apiBase = '/api';
        this.websocket = null;
        this.isConnected = false;
        this.isLoggedIn = false;
        
        this.init();
    }

    init() {
        this.bindEvents();
        this.checkStatus();
        this.registerServiceWorker();
        this.connectWebSocket();
    }

    // Registrar Service Worker para PWA
    async registerServiceWorker() {
        if ('serviceWorker' in navigator) {
            try {
                await navigator.serviceWorker.register('/service-worker.js');
                console.log('Service Worker registrado com sucesso');
            } catch (error) {
                console.error('Erro ao registrar Service Worker:', error);
            }
        }
    }

    // Conectar WebSocket para tempo real
    connectWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/api/ws`;
        
        this.websocket = new WebSocket(wsUrl);
        
        this.websocket.onopen = () => {
            console.log('WebSocket conectado');
        };
        
        this.websocket.onmessage = (event) => {
            const data = JSON.parse(event.data);
            this.handleWebSocketMessage(data);
        };
        
        this.websocket.onclose = () => {
            console.log('WebSocket desconectado. Tentando reconectar...');
            setTimeout(() => this.connectWebSocket(), 5000);
        };
        
        this.websocket.onerror = (error) => {
            console.error('Erro no WebSocket:', error);
        };
    }

    handleWebSocketMessage(data) {
        switch (data.type) {
            case 'qr':
                this.displayQRCode(data.data);
                break;
            case 'message':
                this.addMessageToList(data.data);
                this.showNotification('Nova mensagem', data.data.message);
                break;
            case 'status':
                this.updateConnectionStatus(data.data);
                break;
        }
    }

    bindEvents() {
        // Botões de conexão
        document.getElementById('btn-connect').addEventListener('click', () => this.connect());
        document.getElementById('btn-disconnect').addEventListener('click', () => this.disconnect());
        document.getElementById('btn-qr').addEventListener('click', () => this.getQRCode());
        
        // Formulário de envio
        document.getElementById('send-message-form').addEventListener('submit', (e) => {
            e.preventDefault();
            this.sendMessage();
        });
        
        // Botão de atualizar mensagens
        document.getElementById('btn-refresh').addEventListener('click', () => this.refreshMessages());
        
        // Verificar status periodicamente
        setInterval(() => this.checkStatus(), 10000);
    }

    async makeRequest(endpoint, options = {}) {
        const url = `${this.apiBase}${endpoint}`;
        const defaultOptions = {
            headers: {
                'Content-Type': 'application/json',
            },
        };
        
        try {
            const response = await fetch(url, { ...defaultOptions, ...options });
            const data = await response.json();
            
            if (!response.ok) {
                throw new Error(data.error || 'Erro na requisição');
            }
            
            return data;
        } catch (error) {
            console.error('Erro na requisição:', error);
            throw error;
        }
    }

    async checkStatus() {
        try {
            const response = await this.makeRequest('/status');
            const status = response.data;
            
            this.isConnected = status.connected;
            this.isLoggedIn = status.loggedIn;
            
            this.updateConnectionStatus(status);
            this.updateUI();
        } catch (error) {
            console.error('Erro ao verificar status:', error);
            this.isConnected = false;
            this.isLoggedIn = false;
            this.updateUI();
        }
    }

    updateConnectionStatus(status) {
        const statusElement = document.getElementById('connection-status');
        const icon = statusElement.querySelector('i');
        
        if (status.connected && status.loggedIn) {
            icon.className = 'bi bi-circle-fill text-success';
            statusElement.innerHTML = '<i class="bi bi-circle-fill text-success"></i> Conectado';
        } else if (status.connected) {
            icon.className = 'bi bi-circle-fill text-warning';
            statusElement.innerHTML = '<i class="bi bi-circle-fill text-warning"></i> Aguardando login';
        } else {
            icon.className = 'bi bi-circle-fill text-danger';
            statusElement.innerHTML = '<i class="bi bi-circle-fill text-danger"></i> Desconectado';
        }
    }

    updateUI() {
        const connectBtn = document.getElementById('btn-connect');
        const disconnectBtn = document.getElementById('btn-disconnect');
        const sendBtn = document.getElementById('btn-send');
        
        connectBtn.disabled = this.isConnected;
        disconnectBtn.disabled = !this.isConnected;
        sendBtn.disabled = !this.isLoggedIn;
    }

    async connect() {
        try {
            this.showLoading('Conectando...');
            await this.makeRequest('/connect', { method: 'POST' });
            this.showAlert('Conexão iniciada com sucesso!', 'success');
            
            // Aguardar um pouco e verificar status
            setTimeout(() => this.checkStatus(), 2000);
        } catch (error) {
            this.showAlert(`Erro ao conectar: ${error.message}`, 'danger');
        } finally {
            this.hideLoading();
        }
    }

    async disconnect() {
        try {
            await this.makeRequest('/disconnect', { method: 'POST' });
            this.showAlert('Desconectado com sucesso!', 'success');
            this.clearQRCode();
            this.checkStatus();
        } catch (error) {
            this.showAlert(`Erro ao desconectar: ${error.message}`, 'danger');
        }
    }

    async getQRCode() {
        try {
            this.showLoading('Obtendo QR Code...');
            const response = await this.makeRequest('/qr');
            
            if (response.data && response.data.qrCode) {
                this.displayQRCode(response.data);
            } else {
                this.showAlert(response.message || 'QR Code não disponível', 'info');
            }
        } catch (error) {
            this.showAlert(`Erro ao obter QR Code: ${error.message}`, 'danger');
        } finally {
            this.hideLoading();
        }
    }

    displayQRCode(qrData) {
        const container = document.getElementById('qr-container');
        const qrCodeDiv = document.getElementById('qr-code');
        
        if (qrData.qrCode) {
            // Limpar QR code anterior
            qrCodeDiv.innerHTML = '';
            
            // Gerar QR code válido do WhatsApp
            QRCode.toCanvas(qrData.qrCode, { 
                width: 256,
                margin: 2,
                color: {
                    dark: '#000000',
                    light: '#FFFFFF'
                }
            }, (error, canvas) => {
                if (error) {
                    console.error('Erro ao gerar QR Code:', error);
                    qrCodeDiv.innerHTML = `
                        <div class="alert alert-danger">
                            <i class="bi bi-exclamation-triangle"></i>
                            Erro ao gerar QR Code: ${error.message}
                        </div>
                    `;
                    return;
                }
                
                canvas.style.border = '2px solid #25D366';
                canvas.style.borderRadius = '8px';
                qrCodeDiv.appendChild(canvas);
                
                // Adicionar instruções
                const instructions = document.createElement('div');
                instructions.className = 'mt-3 text-center';
                instructions.innerHTML = `
                    <div class="alert alert-info">
                        <h6><i class="bi bi-info-circle"></i> Como conectar:</h6>
                        <ol class="text-start mb-0">
                            <li>Abra o WhatsApp no seu celular</li>
                            <li>Toque em <strong>Menu</strong> (⋮) > <strong>Dispositivos conectados</strong></li>
                            <li>Toque em <strong>"Conectar um dispositivo"</strong></li>
                            <li>Aponte a câmera para este QR code</li>
                        </ol>
                        <small class="text-muted">QR Code expira em 30 segundos</small>
                    </div>
                `;
                qrCodeDiv.appendChild(instructions);
            });
            
            container.style.display = 'block';
            container.classList.add('fade-in');
            
            this.showAlert('QR Code válido gerado! Escaneie com seu WhatsApp.', 'success');
            
            // Auto-refresh QR code após 25 segundos
            setTimeout(() => {
                if (container.style.display !== 'none') {
                    this.showAlert('QR Code expirando... Gerando novo código.', 'warning');
                    this.getQRCode();
                }
            }, 25000);
            
        } else if (qrData.event === 'success') {
            this.clearQRCode();
            this.showAlert('Login realizado com sucesso!', 'success');
            this.checkStatus();
        } else if (qrData.event === 'timeout') {
            this.clearQRCode();
            this.showAlert('QR Code expirou. Clique novamente para gerar um novo.', 'warning');
        }
    }

    clearQRCode() {
        const container = document.getElementById('qr-container');
        container.style.display = 'none';
        document.getElementById('qr-code').innerHTML = '';
    }

    async sendMessage() {
        const phoneInput = document.getElementById('phone-number');
        const messageInput = document.getElementById('message-text');
        
        const phone = phoneInput.value.trim();
        const message = messageInput.value.trim();
        
        if (!phone || !message) {
            this.showAlert('Preencha todos os campos!', 'danger');
            return;
        }
        
        try {
            this.showLoading('Enviando mensagem...');
            
            await this.makeRequest('/send', {
                method: 'POST',
                body: JSON.stringify({
                    to: phone,
                    message: message
                })
            });
            
            this.showAlert('Mensagem enviada com sucesso!', 'success');
            messageInput.value = '';
            
        } catch (error) {
            this.showAlert(`Erro ao enviar mensagem: ${error.message}`, 'danger');
        } finally {
            this.hideLoading();
        }
    }

    async refreshMessages() {
        try {
            const response = await this.makeRequest('/messages?limit=20');
            const messages = response.data || [];
            
            this.displayMessages(messages);
            
            if (messages.length === 0) {
                this.showAlert('Nenhuma mensagem nova encontrada.', 'info');
            }
        } catch (error) {
            this.showAlert(`Erro ao buscar mensagens: ${error.message}`, 'danger');
        }
    }

    displayMessages(messages) {
        const container = document.getElementById('messages-container');
        
        if (messages.length === 0) {
            container.innerHTML = `
                <div class="text-muted text-center py-4">
                    <i class="bi bi-chat-square-dots fs-1"></i>
                    <p class="mt-2">Nenhuma mensagem ainda...</p>
                </div>
            `;
            return;
        }
        
        container.innerHTML = '';
        
        messages.forEach(message => {
            this.addMessageToList(message);
        });
    }

    addMessageToList(message) {
        const container = document.getElementById('messages-container');
        
        // Se o container tem placeholder, remover
        if (container.querySelector('.text-muted')) {
            container.innerHTML = '';
        }
        
        const messageDiv = document.createElement('div');
        messageDiv.className = `message-item ${message.isGroup ? 'message-group' : ''}`;
        
        const time = new Date(message.timestamp).toLocaleString('pt-BR');
        const fromDisplay = message.isGroup ? 
            `${message.groupName || 'Grupo'} (${message.from})` : 
            message.from;
        
        messageDiv.innerHTML = `
            <div class="message-header">
                <span class="message-from">${fromDisplay}</span>
                <span class="message-time">${time}</span>
            </div>
            <div class="message-content">${this.escapeHtml(message.message)}</div>
        `;
        
        messageDiv.classList.add('fade-in');
        container.insertBefore(messageDiv, container.firstChild);
        
        // Limitar a 50 mensagens na tela
        while (container.children.length > 50) {
            container.removeChild(container.lastChild);
        }
    }

    showAlert(message, type = 'info') {
        const container = document.getElementById('alerts-container');
        const alertDiv = document.createElement('div');
        
        alertDiv.className = `alert alert-${type} alert-dismissible fade show`;
        alertDiv.innerHTML = `
            ${message}
            <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
        `;
        
        container.appendChild(alertDiv);
        
        // Remover automaticamente após 5 segundos
        setTimeout(() => {
            if (alertDiv.parentNode) {
                alertDiv.remove();
            }
        }, 5000);
    }

    showLoading(text = 'Carregando...') {
        document.getElementById('loading-text').textContent = text;
        const modal = new bootstrap.Modal(document.getElementById('loading-modal'));
        modal.show();
    }

    hideLoading() {
        const modal = bootstrap.Modal.getInstance(document.getElementById('loading-modal'));
        if (modal) {
            modal.hide();
        }
    }

    showNotification(title, body) {
        if (Notification.permission === 'granted') {
            new Notification(title, {
                body: body,
                icon: '/static/icon-192x192.png',
                badge: '/static/icon-192x192.png'
            });
        }
    }

    escapeHtml(unsafe) {
        return unsafe
            .replace(/&/g, "&amp;")
            .replace(/</g, "&lt;")
            .replace(/>/g, "&gt;")
            .replace(/"/g, "&quot;")
            .replace(/'/g, "&#039;");
    }
}

// Solicitar permissão para notificações
if ('Notification' in window && Notification.permission === 'default') {
    Notification.requestPermission();
}

// Inicializar aplicação quando o DOM estiver pronto
document.addEventListener('DOMContentLoaded', () => {
    window.whatsappAPI = new WhatsAppAPI();
});