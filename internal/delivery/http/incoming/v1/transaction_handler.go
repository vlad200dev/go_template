package v1

import (
	"simple_project/internal/dto"
	"simple_project/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type TransactionHandler struct {
	transactionService *usecase.TransactionService
}

func NewTransactionHandler(transactionService *usecase.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

func (h *TransactionHandler) CreateTransactionalSave(c *fiber.Ctx) error {
	var payload dto.UserAndClient

	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if err := payload.Validate(); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.transactionService.CreateTransaction(c.UserContext(), &payload); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "user and client created successfully"})
}
