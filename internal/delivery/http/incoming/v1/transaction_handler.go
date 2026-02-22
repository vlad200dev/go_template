package v1

import (
	"simple_project/internal/delivery/http/common"
	"simple_project/internal/delivery/http/middleware"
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

// CreateTransactionalSave godoc
// @Summary      Create transaction with user and client
// @Description  Returns payload
// @Tags         transaction
// @Accept       json
// @Produce      json
// @Success      200  {object}  dto.UserAndClientResponseSwagger
// @Failure      404  {object}  dto.UserAndClientResponseSwagger
// @Security     BearerAuth
// @Router       /transaction [post]
func (h *TransactionHandler) CreateTransactionalSave(c *fiber.Ctx) error {
	var payload dto.UserAndClient

	if err := c.BodyParser(&payload); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, "invalid request body")
	}

	if err := payload.Validate(); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusBadRequest, err.Error())
	}

	if err := h.transactionService.CreateTransaction(c.UserContext(), &payload); err != nil {
		return common.JSONError(c, middleware.GetTraceID(c.UserContext()), fiber.StatusInternalServerError, err.Error())
	}

	return common.JSONResponse[any](
		c,
		middleware.GetTraceID(c.UserContext()),
		fiber.StatusOK,
		nil,
		map[string]any{
			"message": "user and client created successfully",
		},
	)
}
