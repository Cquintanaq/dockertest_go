package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/google/uuid"
)

var client *azblob.Client

func InitStorage() error {
	if AzureConnectionString == "" {
		return errors.New("la cadena de conexión AZURE_STORAGE_CONNECTION_STRING no está configurada")
	}

	var err error
	client, err = azblob.NewClientFromConnectionString(AzureConnectionString, nil)
	if err != nil {
		return err
	}

	ctx := context.Background()
	_, err = client.CreateContainer(ctx, ContainerName, nil)
	if err != nil {
		log.Printf("Nota al crear contenedor (puede que ya exista): %v", err)
	} else {
		log.Printf("Contenedor '%s' creado exitosamente.", ContainerName)
	}

	return nil
}

func SaveEvidence(data map[string]interface{}) (string, error) {
	if client == nil {
		return "", errors.New("cliente de Blob Storage no inicializado")
	}

	evidenceID := uuid.New().String()
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	ctx := context.Background()
	_, err = client.UploadBuffer(ctx, ContainerName, evidenceID, jsonData, &azblob.UploadBufferOptions{})
	if err != nil {
		return "", err
	}

	log.Printf("Evidencia %s guardada.", evidenceID)
	return evidenceID, nil
}

func GetEvidence(evidenceID string) (map[string]interface{}, error) {
	if client == nil {
		return nil, errors.New("cliente de Blob Storage no inicializado")
	}

	ctx := context.Background()
	resp, err := client.DownloadStream(ctx, ContainerName, evidenceID, nil)
	if err != nil {
		return nil, err // Puede significar 404 Not Found
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return data, nil
}