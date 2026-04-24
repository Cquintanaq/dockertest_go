# Pruebas de Validación de la API de Evidencias

Este documento contiene los comandos `curl` utilizados para probar y validar el funcionamiento de la API de Evidencias corriendo en `http://localhost:8000`.

## Prerrequisitos

- La API debe estar corriendo en el puerto 8000.
- Usar un terminal con `curl` instalado.

## Pruebas de Funcionamiento

### 1. Obtener Evidencia por ID (válido)

```bash
curl http://localhost:8000/api/evidence/529d6b1a-3841-4df9-b2e0-78fdf16ade6b
```

**Respuesta esperada:**
```json
{"id":"529d6b1a-3841-4df9-b2e0-78fdf16ade6b","data":{"name":"test evidence","description":"a test"}}
```

### 2. Crear Nueva Evidencia

```bash
curl -X POST http://localhost:8000/api/evidence \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "test evidence", "description": "a test"}}'
```

**Respuesta esperada:**
```json
{"id":"[nuevo-uuid]","message":"Evidencia guardada correctamente"}
```

### 3. Obtener Evidencia por ID (inválido)

```bash
curl http://localhost:8000/api/evidence/invalid-id
```

**Respuesta esperada:**
```json
{"detail":"Evidencia no encontrada"}
```

### 4. Crear Evidencia con Datos Inválidos (falta campo requerido)

```bash
curl -X POST http://localhost:8000/api/evidence \
  -H "Content-Type: application/json" \
  -d '{"invalid": "data"}'
```

**Respuesta esperada:** Error de validación indicando que el campo `data` es requerido.

### 5. Crear Evidencia con JSON Inválido

```bash
curl -X POST http://localhost:8000/api/evidence \
  -H "Content-Type: application/json" \
  -d 'invalid json'
```

**Respuesta esperada:** `{"detail":"el campo 'data' es requerido y debe ser un objeto JSON válido"}`

### 6. Crear Otra Evidencia Válida

```bash
curl -X POST http://localhost:8000/api/evidence \
  -H "Content-Type: application/json" \
  -d '{"data": {"type": "document", "content": "some content"}}'
```

**Respuesta esperada:**
```json
{"id":"[nuevo-uuid]","message":"Evidencia guardada correctamente"}
```

### 7. Verificar la Nueva Evidencia

Reemplaza `[nuevo-uuid]` con el ID obtenido en la prueba 6.

```bash
curl http://localhost:8000/api/evidence/[nuevo-uuid]
```

**Respuesta esperada:**
```json
{"id":"[nuevo-uuid]","data":{"type":"document","content":"some content"}}
```

## Verificación Adicional

- **Documentación Swagger:** Visita `http://localhost:8000/docs` en un navegador para ver la documentación interactiva de la API.
- **Esquema OpenAPI:** `curl -s http://localhost:8000/openapi.json` para obtener el esquema completo.

## Notas

- Los UUIDs en las respuestas serán únicos para cada ejecución.
- Asegúrate de que la API esté corriendo antes de ejecutar las pruebas.
- Estas pruebas validan la creación, lectura y manejo de errores de la API.