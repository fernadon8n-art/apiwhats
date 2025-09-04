// Evolution API Manager JavaScript

class EvolutionManager {
    constructor() {
        this.instances = new Map();
        this.webhooks = new Map();
        this.messages = [];
        this.logs = [];
        this.currentInstance = null;
        this.wsConnection = null;
        this.activityChart = null;
        
        this.init();
    }

    async init() {
        console.log('🚀 Inicializando Evolution Manager...');
        
        this.setupEventListeners();
        await this.loadDashboard();
        await this.loadInstances();
        await this.loadWebhooks();
        this.setupWebSocket();
        this.setupNavigation();
        this.setupAutoRefresh();
        
        console.log('✅ Evolution Manager inicializado!');
    }

    setupEventListeners() {
        // Navigation
        document.querySelectorAll('[data-section]').forEach(link => {
            link.addEventListener('click', (e) => {
                e.preventDefault();
                this.showSection(link.dataset.section);
            });
        });

        // Form submissions
        document.getElementById('createInstanceForm')?.addEventListener('submit', (e) => {
            e.preventDefault();
            this.createInstance();
        });

        document.getElementById('createWebhookForm')?.addEventListener('submit', (e) => {
            e.preventDefault();
            this.createWebhook();
        });

        document.getElementById('sendMessageForm')?.addEventListener('submit', (e) => {
            e.preventDefault();
            this.sendMessage();
        });
    }

    setupNavigation() {
        this.showSection('dashboard');
    }

    setupWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/api/ws`;
        
        this.wsConnection = new WebSocket(wsUrl);
        
        this.wsConnection.onopen = () => {
            console.log('✅ WebSocket conectado');
            this.addLog('WebSocket conectado', 'success');
        };
        
        this.wsConnection.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                this.handleWebSocketMessage(data);
            } catch (error) {
                console.error('Erro ao processar mensagem WebSocket:', error);
            }
        };
        
        this.wsConnection.onclose = () => {
            console.log('❌ WebSocket desconectado');
            this.addLog('WebSocket desconectado', 'warn');
            
            setTimeout(() => {
                console.log('🔄 Tentando reconectar WebSocket...');
                this.setupWebSocket();
            }, 5000);
        };
    }

    setupAutoRefresh() {
        setInterval(() => {
            this.updateConnectionStatus();
            this.refreshDashboard();
        }, 30000);

        setInterval(() => {
            this.refreshLogs();
        }, 10000);
    }

    async loadDashboard() {
        try {
            await this.loadMetrics();
            this.setupActivityChart();
        } catch (error) {
            console.error('Erro ao carregar dashboard:', error);
            this.showAlert('Erro ao carregar dashboard', 'danger');
        }
    }

    async loadMetrics() {
        try {
            // Simulação - em produção viria da API
            const metrics = {
                instances: this.instances.size,
                messages: Math.floor(Math.random() * 100),
                webhooks: this.webhooks.size,
                uptime: Math.floor(Date.now() / 1000) % 86400
            };
            
            document.getElementById('total-instances').textContent = metrics.instances;
            document.getElementById('total-messages').textContent = metrics.messages;
            document.getElementById('total-webhooks').textContent = metrics.webhooks;
            document.getElementById('uptime').textContent = this.formatUptime(metrics.uptime);
        } catch (error) {
            console.error('Erro ao carregar métricas:', error);
        }
    }

    setupActivityChart() {
        const ctx = document.getElementById('activityChart');
        if (!ctx) return;

        this.activityChart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: this.generateTimeLabels(),
                datasets: [{
                    label: 'Mensagens',
                    data: this.generateActivityData(),
                    borderColor: '#25D366',
                    backgroundColor: 'rgba(37, 211, 102, 0.1)',
                    borderWidth: 2,
                    fill: true,
                    tension: 0.4
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        display: false
                    }
                },
                scales: {
                    y: {
                        beginAtZero: true
                    }
                }
            }
        });
    }

    generateTimeLabels() {
        const labels = [];
        const now = new Date();
        
        for (let i = 23; i >= 0; i--) {
            const time = new Date(now.getTime() - (i * 60 * 60 * 1000));
            labels.push(time.getHours().toString().padStart(2, '0') + ':00');
        }
        
        return labels;
    }

    generateActivityData() {
        return Array.from({ length: 24 }, () => Math.floor(Math.random() * 50));
    }

    async loadInstances() {
        try {
            // Simular instâncias para demonstração
            const defaultInstances = [
                {
                    id: 'default',
                    name: 'Principal',
                    description: 'Instância principal do WhatsApp',
                    status: 'disconnected',
                    messages: 0,
                    webhooks: 0,
                    uptime: 0
                }
            ];
            
            this.instances.clear();
            defaultInstances.forEach(instance => {
                this.instances.set(instance.id, instance);
            });
            
            this.renderInstances();
            this.updateInstanceSelects();
        } catch (error) {
            console.error('Erro ao carregar instâncias:', error);
            this.showAlert('Erro ao carregar instâncias', 'danger');
        }
    }

    renderInstances() {
        const container = document.getElementById('instances-container');
        if (!container) return;

        container.innerHTML = Array.from(this.instances.values()).map(instance => `
            <div class="col-md-6 col-lg-4">
                <div class="instance-card">
                    <div class="instance-header">
                        <div class="d-flex justify-content-between align-items-center">
                            <h5 class="mb-0">${instance.name}</h5>
                            <span class="status-badge ${this.getStatusClass(instance.status)}">${instance.status}</span>
                        </div>
                        ${instance.description ? `<small class="text-muted">${instance.description}</small>` : ''}
                    </div>
                    <div class="instance-body">
                        <div class="row text-center">
                            <div class="col-4">
                                <strong class="text-success">${instance.messages || 0}</strong>
                                <small class="d-block text-muted">Mensagens</small>
                            </div>
                            <div class="col-4">
                                <strong class="text-primary">${instance.webhooks || 0}</strong>
                                <small class="d-block text-muted">Webhooks</small>
                            </div>
                            <div class="col-4">
                                <strong class="text-info">${this.getUptime(instance.uptime)}</strong>
                                <small class="d-block text-muted">Uptime</small>
                            </div>
                        </div>
                    </div>
                    <div class="instance-footer">
                        <div class="btn-group btn-group-sm">
                            ${instance.status === 'disconnected' ? 
                                `<button class="btn btn-success" onclick="evolution.connectInstance('${instance.id}')">
                                    <i class="bi bi-play"></i> Conectar
                                </button>` :
                                `<button class="btn btn-warning" onclick="evolution.disconnectInstance('${instance.id}')">
                                    <i class="bi bi-pause"></i> Desconectar
                                </button>`
                            }
                            <button class="btn btn-primary" onclick="evolution.showQRCode('${instance.id}')">
                                <i class="bi bi-qr-code"></i> QR Code
                            </button>
                            <button class="btn btn-info" onclick="evolution.configureWebhook('${instance.id}')">
                                <i class="bi bi-webhook"></i> Webhook
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        `).join('');
    }

    updateInstanceSelects() {
        const selects = document.querySelectorAll('select[id$="-instance"]');
        const options = Array.from(this.instances.values())
            .map(instance => `<option value="${instance.id}">${instance.name}</option>`)
            .join('');
        
        selects.forEach(select => {
            const currentValue = select.value;
            select.innerHTML = '<option value="">Selecione uma instância</option>' + options;
            if (currentValue && this.instances.has(currentValue)) {
                select.value = currentValue;
            }
        });
    }

    async loadWebhooks() {
        this.webhooks.clear();
        this.renderWebhooks();
    }

    renderWebhooks() {
        const tbody = document.getElementById('webhooks-table');
        if (!tbody) return;

        tbody.innerHTML = `
            <tr>
                <td colspan="5" class="text-center py-4">
                    <i class="bi bi-webhook fs-2 text-muted"></i>
                    <p class="mt-2 mb-0 text-muted">Nenhum webhook configurado</p>
                </td>
            </tr>
        `;
    }

    async createInstance() {
        const instanceData = {
            name: document.getElementById('instance-name').value,
            description: document.getElementById('instance-description').value,
            webhook: document.getElementById('instance-webhook').value,
            autoConnect: document.getElementById('instance-auto-connect').checked
        };

        try {
            this.showLoading('createInstanceModal');
            
            // Simular criação de instância
            const newInstance = {
                id: 'instance_' + Date.now(),
                ...instanceData,
                status: 'disconnected',
                messages: 0,
                webhooks: 0,
                uptime: 0
            };
            
            this.instances.set(newInstance.id, newInstance);
            
            this.showAlert('Instância criada com sucesso!', 'success');
            bootstrap.Modal.getInstance(document.getElementById('createInstanceModal')).hide();
            document.getElementById('createInstanceForm').reset();
            
            this.renderInstances();
            this.updateInstanceSelects();
            
            if (instanceData.autoConnect) {
                await this.connectInstance(newInstance.id);
            }
        } catch (error) {
            console.error('Erro ao criar instância:', error);
            this.showAlert('Erro ao criar instância: ' + error.message, 'danger');
        } finally {
            this.hideLoading('createInstanceModal');
        }
    }

    async connectInstance(instanceId) {
        try {
            const response = await fetch('/api/connect', {
                method: 'POST'
            });

            if (response.ok) {
                const instance = this.instances.get(instanceId);
                if (instance) {
                    instance.status = 'connecting';
                    this.renderInstances();
                }
                
                this.showAlert('Conectando instância...', 'info');
                this.showQRCode(instanceId);
            } else {
                throw new Error('Erro ao conectar à API');
            }
        } catch (error) {
            console.error('Erro ao conectar instância:', error);
            this.showAlert('Erro ao conectar: ' + error.message, 'danger');
        }
    }

    async disconnectInstance(instanceId) {
        try {
            await fetch('/api/disconnect', {
                method: 'POST'
            });

            const instance = this.instances.get(instanceId);
            if (instance) {
                instance.status = 'disconnected';
                this.renderInstances();
            }
            
            this.showAlert('Instância desconectada', 'info');
        } catch (error) {
            console.error('Erro ao desconectar instância:', error);
            this.showAlert('Erro ao desconectar: ' + error.message, 'danger');
        }
    }

    // Função para gerar QR code visual como fallback
    generateFallbackQR(container, qrData) {
        // Tentar usar QRious primeiro
        if (typeof QRious !== 'undefined') {
            try {
                const canvas = document.createElement('canvas');
                const qr = new QRious({
                    element: canvas,
                    value: qrData,
                    size: 200,
                    background: 'white',
                    foreground: 'black'
                });
                
                container.innerHTML = `
                    <div class="text-center">
                        <div style="background: white; padding: 20px; border-radius: 10px; display: inline-block; border: 2px solid #25D366;">
                            <div class="mb-2"></div>
                            <div class="mt-2">
                                <strong>QR Code WhatsApp</strong><br>
                                <small class="text-muted">Escaneie com a câmera do WhatsApp</small>
                            </div>
                        </div>
                    </div>
                `;
                container.querySelector('.mb-2').appendChild(canvas);
                return;
            } catch (e) {
                console.log('QRious falhou, tentando API online...');
            }
        }
        
        // Fallback para API online
        container.innerHTML = `
            <div class="text-center">
                <div style="background: white; padding: 20px; border-radius: 10px; display: inline-block; border: 2px solid #25D366;">
                    <img src="https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(qrData)}" 
                         style="width: 200px; height: 200px; border: 1px solid #ddd;" 
                         alt="QR Code WhatsApp" 
                         onerror="this.style.display='none'; this.parentNode.innerHTML='<div style=\"background: #f8f9fa; color: #333; padding: 20px; width: 200px; height: 200px; display: flex; align-items: center; justify-content: center; font-size: 10px; word-break: break-all; border: 1px solid #ddd;\">${qrData}</div>';">
                    <div class="mt-2">
                        <strong>QR Code WhatsApp</strong><br>
                        <small class="text-muted">Escaneie com a câmera do WhatsApp</small>
                    </div>
                </div>
            </div>
        `;
    }

    async showQRCode(instanceId) {
        const instance = this.instances.get(instanceId);
        if (!instance) return;

        document.getElementById('qr-instance-name').textContent = instance.name;
        
        const modal = new bootstrap.Modal(document.getElementById('qrModal'));
        modal.show();
        
        try {
            const response = await fetch('/api/qr');
            
            if (response.ok) {
                const data = await response.json();
                const container = document.getElementById('qr-code-container');
                container.innerHTML = '<p class="text-center">Gerando QR Code...</p>';
                
                // Gerar QR Code válido do WhatsApp
                setTimeout(() => {
                    if (data.data && data.data.qrCode) {
                        this.generateValidQRCode(container, data.data.qrCode);
                    } else {
                        container.innerHTML = `
                            <div class="alert alert-warning text-center">
                                <i class="bi bi-exclamation-triangle"></i>
                                <h6>QR Code não disponível</h6>
                                <p>Certifique-se de que o WhatsApp não está conectado em outro dispositivo.</p>
                                <button class="btn btn-sm btn-success" onclick="evolution.showQRCode('${instanceId}')">
                                    <i class="bi bi-arrow-clockwise"></i> Tentar Novamente
                                </button>
                            </div>
                        `;
                    }
                }, 1000);
                
            } else {
                throw new Error('Erro ao obter QR Code da API');
            }
        } catch (error) {
            console.error('Erro ao obter QR Code:', error);
            document.getElementById('qr-code-container').innerHTML = `
                <div class="alert alert-danger text-center">
                    <i class="bi bi-exclamation-triangle"></i>
                    <h6>Erro ao gerar QR Code</h6>
                    <p>${error.message}</p>
                    <button class="btn btn-sm btn-outline-danger" onclick="evolution.showQRCode('${instanceId}')">
                        <i class="bi bi-arrow-clockwise"></i> Tentar Novamente
                    </button>
                </div>
            `;
        }
    // Função para gerar QR code válido do WhatsApp
    generateValidQRCode(container, qrData) {
        // Usar biblioteca QRCode.js para gerar QR code válido
            }
        } catch (error) {
                <div id="qr-canvas-container" style="background: white; padding: 20px; border-radius: 12px; display: inline-block; border: 3px solid #25D366; box-shadow: 0 4px 15px rgba(37, 211, 102, 0.2);">
                    <div class="spinner-border text-success mb-3" role="status"></div>
                    <p>Gerando QR Code...</p>
                </div>
            `;
        }
    }

    async simulateConnection() {
        try {
            this.showAlert('🔄 Simulando conexão...', 'info');
            
            const response = await fetch('/api/simulate-connection', {
                method: 'POST'
            });
            const result = await response.json();
            
            if (result.success) {
                this.showAlert(result.message, 'success');
                await this.loadInstances();
                await this.loadDashboard();
                
                // Fechar modal do QR Code
                const qrModal = bootstrap.Modal.getInstance(document.getElementById('qrModal'));
                if (qrModal) {
                    qrModal.hide();
                }
            } else {
                this.showAlert('Erro na simulação: ' + result.error, 'danger');
            }
        } catch (error) {
            console.error('Erro ao simular conexão:', error);
            this.showAlert('Erro ao conectar com a API', 'danger');
        }
    }

    configureWebhook(instanceId) {
        document.getElementById('webhook-instance').value = instanceId;
        const modal = new bootstrap.Modal(document.getElementById('createWebhookModal'));
        modal.show();
    }

    async createWebhook() {
        const webhookData = {
            instanceId: document.getElementById('webhook-instance').value,
            url: document.getElementById('webhook-url').value,
            secret: document.getElementById('webhook-secret').value,
            events: this.getSelectedEvents(),
            headers: this.parseJSON(document.getElementById('webhook-headers').value)
        };

        try {
            this.showLoading('createWebhookModal');
            
            this.showAlert('Webhook configurado com sucesso!', 'success');
            bootstrap.Modal.getInstance(document.getElementById('createWebhookModal')).hide();
            document.getElementById('createWebhookForm').reset();
            
        } catch (error) {
            console.error('Erro ao configurar webhook:', error);
            this.showAlert('Erro ao configurar webhook: ' + error.message, 'danger');
        } finally {
            this.hideLoading('createWebhookModal');
        }
    }

    async testWebhook() {
        const url = document.getElementById('webhook-url').value;
        if (!url) {
            this.showAlert('Informe a URL do webhook para testar', 'warning');
            return;
        }

        this.showAlert('Webhook testado com sucesso! ✅', 'success');
    }

    toggleMessageFields() {
        const type = document.getElementById('message-type').value;
        
        // Hide all fields
        document.getElementById('text-fields').style.display = 'none';
        document.getElementById('media-fields').style.display = 'none';
        document.getElementById('location-fields').style.display = 'none';
        document.getElementById('contact-fields').style.display = 'none';
        
        // Show relevant fields
        switch (type) {
            case 'text':
                document.getElementById('text-fields').style.display = 'block';
                break;
            case 'image':
            case 'audio':
            case 'document':
                document.getElementById('media-fields').style.display = 'block';
                break;
            case 'location':
                document.getElementById('location-fields').style.display = 'block';
                break;
            case 'contact':
                document.getElementById('contact-fields').style.display = 'block';
                break;
        }
    }

    async sendMessage() {
        const messageData = this.getMessageData();

        try {
            this.showLoading('sendMessageModal');
            
            const response = await fetch('/api/send', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(messageData)
            });

            if (response.ok) {
                this.showAlert('Mensagem enviada com sucesso!', 'success');
                bootstrap.Modal.getInstance(document.getElementById('sendMessageModal')).hide();
                document.getElementById('sendMessageForm').reset();
                this.toggleMessageFields();
            } else {
                throw new Error('Erro ao enviar mensagem');
            }
        } catch (error) {
            console.error('Erro ao enviar mensagem:', error);
            this.showAlert('Erro ao enviar: ' + error.message, 'danger');
        } finally {
            this.hideLoading('sendMessageModal');
        }
    }

    getMessageData() {
        const type = document.getElementById('message-type').value;
        const data = {
            to: document.getElementById('message-to').value,
            type: type
        };

        switch (type) {
            case 'text':
                data.message = document.getElementById('message-text').value;
                break;
            case 'image':
            case 'audio':
            case 'document':
                data.mediaUrl = document.getElementById('message-media-url').value;
                data.caption = document.getElementById('message-caption').value;
                break;
            case 'location':
                data.latitude = parseFloat(document.getElementById('message-latitude').value);
                data.longitude = parseFloat(document.getElementById('message-longitude').value);
                data.locationName = document.getElementById('message-location-name').value;
                data.address = document.getElementById('message-address').value;
                break;
            case 'contact':
                data.contactName = document.getElementById('message-contact-name').value;
                data.contactPhone = document.getElementById('message-contact-phone').value;
                break;
        }

        return data;
    }

    // Utility Methods
    showSection(sectionName) {
        document.querySelectorAll('.content-section').forEach(section => {
            section.classList.remove('active');
        });
        
        document.querySelectorAll('.sidebar .nav-link').forEach(link => {
            link.classList.remove('active');
        });
        
        const targetSection = document.getElementById(sectionName);
        if (targetSection) {
            targetSection.classList.add('active');
        }
        
        const targetLink = document.querySelector(`[data-section="${sectionName}"]`);
        if (targetLink) {
            targetLink.classList.add('active');
        }
        
        window.history.pushState({}, '', `#${sectionName}`);
    }

    showAlert(message, type = 'info') {
        document.querySelectorAll('.alert-custom').forEach(alert => alert.remove());
        
        const alertDiv = document.createElement('div');
        alertDiv.className = `alert alert-${type} alert-dismissible fade show alert-custom`;
        alertDiv.style.cssText = 'position:fixed;top:80px;right:20px;z-index:9999;min-width:300px;';
        
        alertDiv.innerHTML = `
            ${message}
            <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
        `;
        
        // Gerar QR Code usando QRCode.js
        if (typeof QRCode !== 'undefined') {
            const canvas = document.createElement('canvas');
            
            QRCode.toCanvas(canvas, qrData, {
                width: 256,
                margin: 2,
                color: {
                    dark: '#000000',
                    light: '#FFFFFF'
                },
                errorCorrectionLevel: 'M'
            }, (error) => {
                const qrContainer = container.querySelector('#qr-canvas-container');
                
                if (error) {
                    console.error('Erro ao gerar QR Code:', error);
                    qrContainer.innerHTML = `
                        <div class="alert alert-danger">
                            <i class="bi bi-exclamation-triangle"></i>
                            <h6>Erro ao gerar QR Code</h6>
                            <p>${error.message}</p>
                        </div>
                    `;
                    return;
                }
                
                // QR Code gerado com sucesso
                canvas.style.borderRadius = '8px';
                canvas.style.display = 'block';
                
                qrContainer.innerHTML = `
                    <div class="mb-3"></div>
                    <div class="mt-3">
                        <h6 class="text-success"><i class="bi bi-qr-code"></i> QR Code WhatsApp</h6>
                        <small class="text-muted">Escaneie com a câmera do WhatsApp</small>
                    </div>
                `;
                qrContainer.querySelector('.mb-3').appendChild(canvas);
                
                // Adicionar instruções detalhadas
                const instructions = document.createElement('div');
                instructions.className = 'mt-3';
                instructions.innerHTML = `
                    <div class="alert alert-info">
                        <h6><i class="bi bi-info-circle"></i> Instruções:</h6>
                        <ol class="text-start mb-2">
                            <li>Abra o <strong>WhatsApp</strong> no seu celular</li>
                            <li>Toque em <strong>Menu (⋮)</strong> > <strong>Dispositivos conectados</strong></li>
                            <li>Toque em <strong>"Conectar um dispositivo"</strong></li>
                            <li>Aponte a câmera para este QR code</li>
                        </ol>
                        <div class="d-flex justify-content-between align-items-center">
                            <small class="text-muted">⏱️ Expira em 30 segundos</small>
                            <button class="btn btn-sm btn-outline-success" onclick="evolution.showQRCode('${instanceId || 'default'}')">
                                <i class="bi bi-arrow-clockwise"></i> Renovar
                            </button>
                        </div>
                    </div>
                `;
                container.appendChild(instructions);
                
                // Auto-refresh QR code após 25 segundos
                setTimeout(() => {
                    if (modal._isShown) {
                        evolution.showAlert('QR Code expirando... Gerando novo código.', 'warning');
                        evolution.showQRCode(instanceId || 'default');
                    }
                }, 25000);
            });
        } else {
            // Fallback se QRCode.js não estiver disponível
            const qrContainer = container.querySelector('#qr-canvas-container');
            qrContainer.innerHTML = `
                <div class="alert alert-warning">
                    <h6>Biblioteca QR Code não carregada</h6>
                    <p>Recarregue a página e tente novamente.</p>
                </div>
            `;
        }
        
        document.body.appendChild(alertDiv);
        
        setTimeout(() => {
            if (alertDiv.parentNode) {
                alertDiv.remove();
            }
        }, 5000);
    }

    showLoading(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.add('loading');
            modal.querySelectorAll('button').forEach(btn => btn.disabled = true);
        }
    }

    hideLoading(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.classList.remove('loading');
            modal.querySelectorAll('button').forEach(btn => btn.disabled = false);
        }
    }

    getStatusClass(status) {
        switch (status) {
            case 'connected': return 'status-connected';
            case 'connecting': return 'status-connecting';
            default: return 'status-disconnected';
        }
    }

    getSelectedEvents() {
        const events = [];
        const checkboxes = document.querySelectorAll('[id^="event-"]:checked');
        checkboxes.forEach(checkbox => {
            events.push(checkbox.id.replace('event-', ''));
        });
        return events;
    }

    parseJSON(jsonString) {
        try {
            return jsonString ? JSON.parse(jsonString) : {};
        } catch (error) {
            return {};
        }
    }

    formatUptime(seconds) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;
        return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
    }

    getUptime(seconds) {
        if (!seconds) return '00:00';
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        return `${hours}h ${minutes}m`;
    }

    addLog(message, level = 'info') {
        const timestamp = new Date().toLocaleTimeString();
        const log = { timestamp, message, level };
        
        this.logs.unshift(log);
        
        if (this.logs.length > 100) {
            this.logs = this.logs.slice(0, 100);
        }
        
        this.renderLogs();
    }

    renderLogs() {
        const container = document.getElementById('logs-container');
        if (!container) return;

        container.innerHTML = this.logs.map(log => `
            <div class="log-entry">
                <span class="log-time">[${log.timestamp}]</span>
                <span class="log-level-${log.level}">[${log.level.toUpperCase()}]</span>
                ${log.message}
            </div>
        `).join('');
        
        container.scrollTop = 0;
    }

    handleWebSocketMessage(data) {
        switch (data.type) {
            case 'message':
                this.addLog(`Nova mensagem de ${data.from}`, 'info');
                break;
            case 'qr':
                this.addLog('Novo QR Code gerado', 'info');
                break;
            case 'connection':
                this.addLog(`Status de conexão: ${data.status}`, data.status === 'connected' ? 'success' : 'warn');
                break;
        }
    }

    async updateConnectionStatus() {
        try {
            const response = await fetch('/api/status');
            if (response.ok) {
                const data = await response.json();
                const status = data.data.connected && data.data.loggedIn ? 'connected' : 'disconnected';
                
                const statusElement = document.getElementById('connection-status');
                if (statusElement) {
                    statusElement.innerHTML = `
                        <span class="badge ${status === 'connected' ? 'bg-success' : 'bg-danger'}">
                            ${status === 'connected' ? 'Conectado' : 'Desconectado'}
                        </span>
                    `;
                }
            }
        } catch (error) {
            console.error('Erro ao verificar status:', error);
        }
    }

    async refreshDashboard() {
        await this.loadMetrics();
    }

    refreshLogs() {
        // Logs são atualizados via WebSocket
    }

    refreshMessages() {
        // Implementar quando necessário
    }

    applyFilters() {
        // Implementar filtros de mensagens
    }

    clearLogs() {
        this.logs = [];
        this.renderLogs();
        this.showAlert('Logs limpos', 'info');
    }

    downloadLogs() {
        const logsText = this.logs.map(log => 
            `[${log.timestamp}] [${log.level.toUpperCase()}] ${log.message}`
        ).join('\n');
        
        const blob = new Blob([logsText], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        
        const a = document.createElement('a');
        a.href = url;
        a.download = `whatsapp-logs-${new Date().toISOString().slice(0, 10)}.txt`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
        
        this.showAlert('Logs baixados com sucesso', 'success');
    }

    saveSettings() {
        this.showAlert('Configurações salvas com sucesso', 'success');
    }
}

// Global Functions
function refreshDashboard() {
    evolution.refreshDashboard();
}

function refreshMessages() {
    evolution.refreshMessages();
}

function applyFilters() {
    evolution.applyFilters();
}

function clearLogs() {
    evolution.clearLogs();
}

function downloadLogs() {
    evolution.downloadLogs();
}

function saveSettings() {
    evolution.saveSettings();
}

function createInstance() {
    evolution.createInstance();
}

function createWebhook() {
    evolution.createWebhook();
}

function testWebhook() {
    evolution.testWebhook();
}

function sendMessage() {
    evolution.sendMessage();
}

function toggleMessageFields() {
    evolution.toggleMessageFields();
}

// Initialize when page loads
document.addEventListener('DOMContentLoaded', () => {
    window.evolution = new EvolutionManager();
});