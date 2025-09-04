# Ícones PWA - Estes são placeholders SVG que podem ser convertidos para PNG

## Para criar os ícones reais, use estas cores e elementos:
- Cor principal: #25D366 (Verde WhatsApp)
- Ícone: Símbolo do WhatsApp ou "WA" estilizado
- Tamanhos: 192x192px e 512x512px

## Comando para gerar ícones (se tiver ImageMagick):
# convert -size 192x192 -background "#25D366" -fill white -gravity center label:"WA" icon-192x192.png
# convert -size 512x512 -background "#25D366" -fill white -gravity center label:"WA" icon-512x512.png

## SVG base para conversão:
<svg width="192" height="192" xmlns="http://www.w3.org/2000/svg">
  <rect width="192" height="192" fill="#25D366" rx="24"/>
  <text x="96" y="120" font-family="Arial, sans-serif" font-size="72" font-weight="bold" text-anchor="middle" fill="white">WA</text>
</svg>