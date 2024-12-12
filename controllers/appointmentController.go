package controllers

import (
    "medical-sas-api/services/implementations"
    "time"

    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
)

type AppointmentController struct {
    Service *implementations.AppointmentService
}

func (controller *AppointmentController) CreateAppointment(c *fiber.Ctx) error {
    var req struct {
        OrganizationID uuid.UUID `json:"organization_id"`
        PatientID      uuid.UUID `json:"patient_id"`
        UserID         uuid.UUID `json:"user_id"`
        DateTime       time.Time `json:"date_time"`
        Notes          string    `json:"notes"`
    }
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }
    appointment, err := controller.Service.CreateAppointment(req.OrganizationID, req.PatientID, req.UserID, req.DateTime, req.Notes)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(appointment)
}

func (controller *AppointmentController) GetAppointmentByID(c *fiber.Ctx) error {
    id, err := uuid.Parse(c.Params("id"))
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
    }
    appointment, err := controller.Service.GetAppointmentByID(id)
    if err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Appointment not found"})
    }
    return c.JSON(appointment)
}
