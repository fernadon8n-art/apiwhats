# Build stage
FROM golang:1.21-alpine AS builder

# Instalar dependências necessárias
RUN apk add --no-cache git gcc musl-dev sqlite-dev

# Configurar diretório de trabalho
WORKDIR /app

# Copiar go.mod e go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM alpine:latest

# Instalar dependências runtime
RUN apk --no-cache add ca-certificates sqlite tzdata

# Criar usuário não-root
RUN addgroup -g 1000 appgroup && \
    adduser -D -s /bin/sh -u 1000 -G appgroup appuser

# Configurar diretório de trabalho
WORKDIR /app

# Copiar binário do build stage
COPY --from=builder /app/main .

# Copiar arquivos web
COPY --from=builder /app/web ./web

# Criar diretório para dados
RUN mkdir -p data && chown appuser:appgroup data

# Mudar para usuário não-root
USER appuser

# Expor porta
EXPOSE 8080

# Variáveis de ambiente
ENV GIN_MODE=release
ENV PORT=8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/status || exit 1

# Comando para iniciar aplicação
CMD ["./main"]