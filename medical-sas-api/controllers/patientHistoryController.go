package controllers

import (
	"fmt"
	"medical-sas-api/services"
	"medical-sas-api/utils"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

type PatientHistoryController struct {
	fileService  services.FileService
	responseUtil utils.ResponseUtil
}

func NewPatientHistoryController(fs services.FileService, ru utils.ResponseUtil) *PatientHistoryController {
	return &PatientHistoryController{fileService: fs, responseUtil: ru}
}

func (phc *PatientHistoryController) UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return phc.responseUtil.RespondWithJSON(c, fiber.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	filePath := filepath.Join("uploads", file.Filename)

	if err := phc.fileService.SaveFile(file, filePath); err != nil {
		return phc.responseUtil.RespondWithJSON(c, fiber.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return phc.responseUtil.RespondWithJSON(c, fiber.StatusOK, map[string]string{"message": fmt.Sprintf("File %s uploaded successfully!", file.Filename)})
}
