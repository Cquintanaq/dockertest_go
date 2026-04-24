package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EvidencePayload struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

func main() {
	LoadConfig()

	if err := InitStorage(); err != nil {
		log.Printf("Error al inicializar storage: %v", err)
	}

	r := gin.Default()

	r.POST("/api/evidence", func(c *gin.Context) {
		log.Println("Recibida petición POST en /api/evidence")
		var payload EvidencePayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "el campo 'data' es requerido y debe ser un objeto JSON válido"})
			return
		}

		evidenceID, err := SaveEvidence(payload.Data)
		if err != nil {
			log.Printf("Error interno al crear evidencia: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}

		log.Printf("Petición POST completada con éxito. ID: %s", evidenceID)
		c.JSON(http.StatusOK, gin.H{"id": evidenceID, "message": "Evidencia guardada correctamente"})
	})

	r.GET("/api/evidence/:id", func(c *gin.Context) {
		id := c.Param("id")
		log.Printf("Recibida petición GET en /api/evidence/%s", id)

		data, err := GetEvidence(id)
		if err != nil {
			log.Printf("Evidencia no encontrada para el ID: %s", id)
			c.JSON(http.StatusNotFound, gin.H{"detail": "Evidencia no encontrada"})
			return
		}

		log.Printf("Petición GET completada con éxito. ID: %s", id)
		c.JSON(http.StatusOK, gin.H{"id": id, "data": data})
	})

	log.Println("Iniciando servidor en el puerto 8000...")
	if err := r.Run(":8000"); err != nil {
		log.Fatalf("Error crítico al iniciar el servidor: %v", err)
	}
}