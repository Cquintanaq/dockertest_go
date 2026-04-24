package main

import (
	"os"
	"log"

	"github.com/joho/godotenv"
)

var (
	AzureConnectionString string
	ContainerName         string
)

func LoadConfig() {
	_ = godotenv.Load() // Intenta cargar el archivo .env si existe
	AzureConnectionString = os.Getenv("AZURE_STORAGE_CONNECTION_STRING")
	ContainerName = os.Getenv("CONTAINER_NAME")
	if ContainerName == "" {
		ContainerName = "evidences"
	}

	if AzureConnectionString == "" {
		log.Println("WARNING: AZURE_STORAGE_CONNECTION_STRING no está configurada. Las operaciones de Storage fallarán.")
	}
}