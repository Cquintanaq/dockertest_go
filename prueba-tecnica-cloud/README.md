# Prueba Técnica Cloud - Análisis de Archivos



Esta guía ha sido diseñada, revisada y validada con código real para asegurar que cumpla con todos los requisitos de la prueba técnica.

## 1. Estructura del Proyecto

prueba-tecnica-cloud/
├── main.go            # Capa HTTP (Rutas con el framework Gin)
├── config.go          # Carga de variables de entorno
├── storage.go         # Lógica de negocio (Integración con Azure/Azurite)
├── go.mod             # Definición del módulo y dependencias de Go
├── Dockerfile         # Receta de la imagen
├── docker-compose.yml # Orquestación de contenedores
├── .env.example       # Plantilla de variables de entorno
└── README.md          # Documentación

## 2. Descripción del Código

- `config.go`: carga segura de variables de entorno usando godotenv.
- `storage.go`: inicializa el cliente de Azure Blob Storage (Go SDK), crea el contenedor si no existe y expone funciones para guardar y leer evidencias.
- `main.go`: define los endpoints REST de la API utilizando Gin.

## 3. Cómo ejecutar la aplicación

1. Copia `.env.example` a `.env` si quieres usar variables de entorno locales.
2. Ejecuta:

```bash
docker-compose up --build
```

3. La API quedará disponible en `http://localhost:8000`.

## 4. Endpoints

- `POST /api/evidence`
  - Body JSON: `{ "data": { ... } }`
  - Retorna el `id` de la evidencia creada.

- `GET /api/evidence/{id}`
  - Retorna la evidencia almacenada en Blob Storage.

## 5. Migración a producción

El código está desacoplado de la infraestructura. Para migrar a Azure Blob Storage en producción, solo se debe inyectar la cadena de conexión real en la variable de entorno `AZURE_STORAGE_CONNECTION_STRING` sin modificar el código.

## 6. Nota de seguridad y arquitectura

- La aplicación ejecuta con un usuario no root dentro del contenedor.
- Usa una red interna explícita en Docker Compose (`cloud-network`).
- El almacenamiento local de desarrollo se realiza con Azurite, y la plantilla `.env.example` facilita el cambio a producción.

## 7. Diagrama de Arquitectura

La arquitectura del servicio se compone de tres capas separadas:

- Capa de presentación HTTP: Gin (Go) expone los endpoints REST.
- Capa de lógica: `storage.go` gestiona la persistencia con Azure SDK para Go.
- Capa de infraestructura: Azurite como emulador local, Docker Compose para redes y volúmenes.

```mermaid
flowchart LR
  subgraph Docker Compose
    API["Go Gin API\n(api)"]
    Azurite["Azurite Blob Storage\n(azurite)"]
  end

  Client["Cliente HTTP\n(Postman / curl / App)"] -->|POST / GET| API
  API -->|Azure Storage SDK| Azurite
  Azurite -->|Datos persistentes| Volume["Volumen Docker\n(azurite-data)"]

  style API fill:#f9f,stroke:#333,stroke-width:2px
  style Azurite fill:#bbf,stroke:#333,stroke-width:2px
  style Client fill:#efe,stroke:#333,stroke-width:1px
  style Volume fill:#ffe,stroke:#333,stroke-width:1px
```

> En producción, `Azurite` se reemplaza por Azure Blob Storage real y `AZURE_STORAGE_CONNECTION_STRING` se actualiza sin cambiar la aplicación.
