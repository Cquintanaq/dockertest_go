# Análisis de Archivos del Proyecto Prueba Técnica Cloud

Este documento analiza cada archivo del proyecto `prueba-tecnica-cloud`, explicando su propósito y las modificaciones necesarias para pasar de desarrollo local (con Azurite) a producción (con Azure Blob Storage real).

## 1. go.mod

**Propósito:**
- Define el módulo de Go y gestiona las dependencias del proyecto (Gin, Azure SDK, godotenv).

**Modificaciones para producción:**
- No requiere cambios directos. Se recomienda ejecutar `go mod tidy` antes de compilar para asegurar la integridad de las dependencias.

## 2. config.go

**Propósito:**
- Carga variables de entorno de forma segura usando `godotenv`.
- Define constantes como `AZURE_CONNECTION_STRING` y `CONTAINER_NAME`.
- Separa la configuración del resto del código, facilitando cambios sin modificar lógica.

**Modificaciones para producción:**
- No requiere cambios en el código. La cadena de conexión se inyecta vía variable de entorno.
- Asegurarse de que `AZURE_STORAGE_CONNECTION_STRING` apunte a Azure Blob Storage real (ver `.env.example`).

## 3. storage.go

**Propósito:**
- Contiene la lógica de negocio para interactuar con Azure Blob Storage.
- Inicializa el cliente de Blob Storage y crea el contenedor si no existe.
- Expone funciones `save_evidence()` y `get_evidence()` para guardar y recuperar datos JSON.
- Incluye logging para monitoreo y debugging.

**Modificaciones para producción:**
- No requiere cambios en el código. El cliente se inicializa dinámicamente con la cadena de conexión.
- Línea 13-14: Asegurarse de que `AZURE_CONNECTION_STRING` sea la de producción.
- Línea 18: El contenedor se crea automáticamente si no existe, lo cual es útil en desarrollo pero en producción podría requerir permisos específicos.

## 4. main.go

**Propósito:**
- Define la capa HTTP usando el framework Gin.
- Expone endpoints REST: `POST /api/evidence` para crear evidencias y `GET /api/evidence/{id}` para leerlas.
- Usa struct binding para la validación de los datos de entrada (JSON tags).
- Maneja errores HTTP (500, 404).

**Modificaciones para producción:**
- No requiere cambios en el código. Es agnóstico a la infraestructura.
- Para mayor robustez, considerar añadir middleware de logging o CORS si es necesario.

## 6. Dockerfile

**Propósito:**
- Define la imagen Docker para contenerizar la aplicación.
- Utiliza un build multi-stage con Go para compilar un binario estático.
- Genera una imagen final ultraligera.
- Expone el puerto 8000 y ejecuta el binario de la API de forma nativa.

**Modificaciones para producción:**
- No requiere cambios significativos. Es óptimo para producción.
- Al usar Go, la imagen es extremadamente ligera y rápida de arrancar en contenedores o Kubernetes.

## 7. docker-compose.yml

**Propósito:**
- Orquesta contenedores para desarrollo local.
- Define servicios: `api` (la aplicación) y `azurite` (emulador de Azure Storage).
- Configura red interna `cloud-network` y volumen persistente `azurite-data`.
- Expone puertos para acceso local.

**Modificaciones para producción:**
- **Eliminar el servicio `azurite`** (líneas 13-21), ya que en producción se usa Azure Blob Storage real.
- **Modificar el servicio `api`**:
  - Línea 6: Cambiar `AZURE_STORAGE_CONNECTION_STRING` a la cadena de producción (ver `.env.example`).
  - Líneas 7-8: Quitar `depends_on: azurite` y `networks: cloud-network` si no se usa Azurite.
- **Eliminar `networks` y `volumes`** (líneas 23-27) si no se necesita Azurite.
- Para despliegue en Azure (ej. Azure Container Apps), usar `docker-compose` solo para desarrollo o migrar a Azure ARM templates/Bicep.

## 8. .env.example

**Propósito:**
- Plantilla de variables de entorno para desarrollo.
- Incluye la cadena de conexión para Azurite.
- Comentarios explican cómo cambiar para producción.

**Modificaciones para producción:**
- **Línea 2**: Reemplazar la cadena de Azurite con la cadena de conexión real de Azure Blob Storage.
  - Obtener desde Azure Portal > Storage Account > Access Keys > Connection String.
  - Ejemplo: `DefaultEndpointsProtocol=https;AccountName=miCuenta;AccountKey=claveReal;EndpointSuffix=core.windows.net`
- Copiar `.env.example` a `.env` y actualizar la variable.

## 9. README.md

**Propósito:**
- Documentación completa del proyecto.
- Incluye estructura, descripción, instrucciones de ejecución, endpoints, migración a producción y diagrama de arquitectura.

**Modificaciones para producción:**
- No requiere cambios. Ya explica la migración en la sección 5.
- Actualizar si se añaden nuevas dependencias o configuraciones.

## Resumen de Cambios para Producción

1. **Actualizar cadena de conexión:**
   - En `.env.example` (línea 2): Cambiar a cadena de Azure Blob Storage real.
   - En `docker-compose.yml` (línea 6): Usar la nueva cadena.

2. **Modificar docker-compose.yml:**
   - Eliminar servicio `azurite`.
   - Quitar dependencias y redes relacionadas con Azurite.

3. **Despliegue:**
   - Usar Azure Container Registry (ACR) para subir la imagen Docker.
   - Desplegar en Azure App Service, Azure Container Apps o AKS.
   - Configurar variables de entorno en el servicio de Azure.

4. **Seguridad adicional:**
   - Usar Azure Key Vault para gestionar secrets en lugar de variables de entorno directas.
   - Configurar RBAC en Azure Storage para acceso restringido.

5. **Monitoreo:**
   - Añadir logging estructurado y métricas (ej. Application Insights).

El código está diseñado para ser desacoplado, por lo que la mayoría de cambios son en configuración, no en lógica de aplicación.