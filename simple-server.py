#!/usr/bin/env python3
"""
Servidor de teste simples para demonstrar a API WhatsApp
Execute: python simple-server.py
"""

import http.server
import socketserver
import json
import urllib.parse
import os
import webbrowser
import threading
import time
from datetime import datetime

PORT = 8080

class WhatsAppAPIHandler(http.server.SimpleHTTPRequestHandler):
    
    def __init__(self, *args, **kwargs):
        self.messages = []
        self.connected = False
        self.logged_in = False
        super().__init__(*args, **kwargs)
    
    def do_GET(self):
        parsed_path = urllib.parse.urlparse(self.path)
        
        # API Routes
        if parsed_path.path == '/api/status':
            self.send_json_response({
                "success": True,
                "data": {
                    "connected": self.connected,
                    "loggedIn": self.logged_in
                }
            })
        elif parsed_path.path == '/api/qr':
            self.send_json_response({
                "success": True,
                "data": {
                    "event": "code",
                    "code": "2@demo-qr-code-for-testing-only"
                }
            })
        elif parsed_path.path == '/api/messages':
            self.send_json_response({
                "success": True,
                "data": self.get_demo_messages()
            })
        # Serve static files
        elif parsed_path.path == '/' or parsed_path.path == '/index.html':
            self.serve_file('web/index.html', 'text/html')
        elif parsed_path.path.startswith('/static/'):
            file_path = 'web' + parsed_path.path
            self.serve_static_file(file_path)
        elif parsed_path.path == '/manifest.json':
            self.serve_file('web/manifest.json', 'application/json')
        elif parsed_path.path == '/service-worker.js':
            self.serve_file('web/service-worker.js', 'application/javascript')
        else:
            self.send_error(404)
    
    def do_POST(self):
        parsed_path = urllib.parse.urlparse(self.path)
        
        if parsed_path.path == '/api/connect':
            self.connected = True
            time.sleep(1)  # Simular delay
            self.logged_in = True
            self.send_json_response({
                "success": True,
                "message": "Conectado com sucesso!"
            })
        elif parsed_path.path == '/api/disconnect':
            self.connected = False
            self.logged_in = False
            self.send_json_response({
                "success": True,
                "message": "Desconectado com sucesso!"
            })
        elif parsed_path.path == '/api/send':
            content_length = int(self.headers['Content-Length'])
            post_data = self.rfile.read(content_length)
            
            try:
                data = json.loads(post_data.decode('utf-8'))
                # Simular envio de mensagem
                self.add_demo_message(data.get('to', ''), data.get('message', ''), True)
                self.send_json_response({
                    "success": True,
                    "message": "Mensagem enviada com sucesso!",
                    "data": data
                })
            except Exception as e:
                self.send_json_response({
                    "success": False,
                    "error": f"Erro ao processar dados: {str(e)}"
                }, 400)
        else:
            self.send_error(404)
    
    def send_json_response(self, data, status_code=200):
        self.send_response(status_code)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Access-Control-Allow-Methods', 'GET, POST, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type')
        self.end_headers()
        
        response = json.dumps(data, ensure_ascii=False, indent=2)
        self.wfile.write(response.encode('utf-8'))
    
    def serve_file(self, file_path, content_type):
        try:
            with open(file_path, 'r', encoding='utf-8') as f:
                content = f.read()
            
            self.send_response(200)
            self.send_header('Content-Type', content_type)
            self.end_headers()
            self.wfile.write(content.encode('utf-8'))
        except FileNotFoundError:
            self.send_error(404)
        except Exception as e:
            print(f"Erro ao servir arquivo {file_path}: {e}")
            self.send_error(500)
    
    def serve_static_file(self, file_path):
        try:
            # Determinar tipo de conteúdo
            if file_path.endswith('.css'):
                content_type = 'text/css'
            elif file_path.endswith('.js'):
                content_type = 'application/javascript'
            elif file_path.endswith('.png'):
                content_type = 'image/png'
            elif file_path.endswith('.jpg') or file_path.endswith('.jpeg'):
                content_type = 'image/jpeg'
            else:
                content_type = 'text/plain'
            
            mode = 'rb' if content_type.startswith('image/') else 'r'
            encoding = None if content_type.startswith('image/') else 'utf-8'
            
            with open(file_path, mode, encoding=encoding) as f:
                content = f.read()
            
            self.send_response(200)
            self.send_header('Content-Type', content_type)
            self.end_headers()
            
            if isinstance(content, str):
                self.wfile.write(content.encode('utf-8'))
            else:
                self.wfile.write(content)
                
        except FileNotFoundError:
            self.send_error(404)
        except Exception as e:
            print(f"Erro ao servir arquivo estático {file_path}: {e}")
            self.send_error(500)
    
    def get_demo_messages(self):
        return [
            {
                "id": "demo_1",
                "from": "5511999999999@s.whatsapp.net",
                "to": "me",
                "message": "Olá! Esta é uma mensagem de demonstração.",
                "type": "text",
                "timestamp": datetime.now().isoformat(),
                "isGroup": False
            },
            {
                "id": "demo_2", 
                "from": "5511888888888@s.whatsapp.net",
                "to": "me",
                "message": "A API WhatsApp está funcionando perfeitamente!",
                "type": "text",
                "timestamp": datetime.now().isoformat(),
                "isGroup": False
            }
        ]
    
    def add_demo_message(self, to, message, sent=True):
        # Simular adição de mensagem enviada
        demo_msg = {
            "id": f"demo_{len(self.messages) + 1}",
            "from": "me" if sent else to,
            "to": to if sent else "me",
            "message": message,
            "type": "text",
            "timestamp": datetime.now().isoformat(),
            "isGroup": False
        }
        self.messages.append(demo_msg)
    
    def do_OPTIONS(self):
        self.send_response(200)
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Access-Control-Allow-Methods', 'GET, POST, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type')
        self.end_headers()

def open_browser():
    """Abrir navegador após delay"""
    time.sleep(2)
    webbrowser.open(f'http://localhost:{PORT}')

if __name__ == "__main__":
    os.chdir(os.path.dirname(os.path.abspath(__file__)))
    
    print("=" * 50)
    print("🤖 WhatsApp API - Servidor de Demonstração")
    print("=" * 50)
    print(f"🌐 Servidor rodando em: http://localhost:{PORT}")
    print(f"📱 Interface PWA: http://localhost:{PORT}")
    print(f"🔌 API Demo: http://localhost:{PORT}/api")
    print()
    print("⚠️  Este é um servidor de DEMONSTRAÇÃO")
    print("   Para produção, use o servidor Go completo")
    print()
    print("⏹️  Para parar: Ctrl+C")
    print("=" * 50)
    
    # Abrir navegador em thread separada
    threading.Thread(target=open_browser, daemon=True).start()
    
    # Iniciar servidor
    try:
        with socketserver.TCPServer(("", PORT), WhatsAppAPIHandler) as httpd:
            httpd.serve_forever()
    except KeyboardInterrupt:
        print("\n🛑 Servidor parado pelo usuário")
    except Exception as e:
        print(f"\n❌ Erro no servidor: {e}")