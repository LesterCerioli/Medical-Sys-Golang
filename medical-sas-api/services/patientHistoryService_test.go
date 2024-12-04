package tests

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"testing"

	"medical-sas-api/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveFile(t *testing.T) {
	fileService := &services.LocalFileService{}

	t.Run("successful file save", func(t *testing.T) {
		srcFile, err := os.CreateTemp("", "srcFile")
		require.NoError(t, err)
		fmt.Printf("Arquivo temporário criado: %s\n", srcFile.Name())
		defer os.Remove(srcFile.Name())

		_, err = srcFile.WriteString("test content")
		require.NoError(t, err)
		srcFile.Close()

		_, err = os.Stat(srcFile.Name())
		if os.IsNotExist(err) {
			t.Fatalf("Arquivo não existe no caminho: %s", srcFile.Name())
		}

		fileHeader := createMultipartFileHeader(t, srcFile.Name())
		fmt.Printf("FileHeader criado: %+v\n", fileHeader)

		dstFile := filepath.Join(os.TempDir(), "dstFile")
		fmt.Printf("Destino esperado: %s\n", dstFile)
		defer os.Remove(dstFile)

		err = fileService.SaveFile(fileHeader, dstFile)
		require.NoError(t, err)

		dstContent, err := os.ReadFile(dstFile)
		require.NoError(t, err)
		assert.Equal(t, "test content", string(dstContent))
	})

}

func createMultipartFileHeader(t *testing.T, filePath string) *multipart.FileHeader {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("Arquivo não encontrado: %s", filePath)
	}

	file, err := os.Open(filePath)
	require.NoError(t, err)
	defer file.Close()

	fileContents, err := io.ReadAll(file)
	require.NoError(t, err)

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	require.NoError(t, err)

	_, err = part.Write(fileContents)
	require.NoError(t, err)
	writer.Close()

	req := multipart.NewReader(body, writer.Boundary())
	form, err := req.ReadForm(32 << 20) // 32 MB
	require.NoError(t, err)

	return form.File["file"][0]
}
