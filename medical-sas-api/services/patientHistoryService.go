package services

import (
	"io"
	"mime/multipart"
	"os"
)

type FileService interface {
	SaveFile(file *multipart.FileHeader, dst string) error
}

type LocalFileService struct{}

func (s *LocalFileService) SaveFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, src)
	return err
}
