package services

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type FileService interface {
	SaveFile(file *multipart.FileHeader, dst string) error
}

type LocalFileService struct{}

type LogEntryPatientHistory struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	Filename  string    `json:"file"`
	Status    string    `json:"status"`
	Error     string    `json:"error,omitempty"`
}

func writeLog(log LogEntryPatientHistory) error {

	file, err := os.OpenFile("data/patientHistory_logs.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer file.Close()

	logData, err := json.Marshal(log)
	if err != nil {
		return err
	}

	logData = append(logData, '\n')
	_, err = file.Write(logData)
	return err
}

func (s *LocalFileService) SaveFile(file *multipart.FileHeader, dst string) error {
	if _, err := os.Stat(filepath.Dir(dst)); os.IsNotExist(err) {
		return fmt.Errorf("diretório de destino não existe: %v", err)
	}

	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("erro ao abrir arquivo: %v", err)
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo de destino: %v", err)
	}
	defer out.Close()

	_, err = io.Copy(out, src)
	if err != nil {
		return fmt.Errorf("erro ao copiar arquivo: %v", err)
	}
	return nil
}
