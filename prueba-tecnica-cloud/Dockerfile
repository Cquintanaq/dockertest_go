# Etapa de construcción (Build Stage)
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Descargar dependencias
COPY go.mod go.sum* ./
RUN go mod download

# Copiar el código y compilar un binario estático
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api-server .

# Etapa final (Imagen ultraligera)
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/api-server .

EXPOSE 8000

CMD ["./api-server"]