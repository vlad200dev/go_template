package v1

import (
	"github.com/gofiber/fiber/v2"
)

func SetupUserRoutes(router fiber.Router, handler *UserHandler) {
	users := router.Group("/v1/users")
	users.Post("/", handler.CreateUser)
	users.Get("/:id", handler.GetUser)
	users.Put("/:id", handler.UpdateUser)
	users.Delete("/:id", handler.DeleteUser)
	users.Get("/", handler.ListUsers)
}

func SetupProfileRoutes(router fiber.Router, handler *ProfileHandler) {
	users := router.Group("/v1/profiles")
	users.Post("/", handler.CreateProfile)
	users.Get("/:id", handler.GetProfile)
	users.Put("/:id", handler.UpdateProfile)
	users.Delete("/:id", handler.DeleteProfile)
	users.Get("/", handler.ListProfiles)
}

func SetupTransactionRoutes(router fiber.Router, handler *TransactionHandler) {
	users := router.Group("/v1/transaction")
	users.Post("/", handler.CreateTransactionalSave)
}
