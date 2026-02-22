package main

import (
	"context"
	"errors"
	"simple_project/internal/configs"
	handler "simple_project/internal/delivery/http/incoming/v1"
	"simple_project/internal/delivery/http/middleware"
	"simple_project/internal/delivery/http/outgoing"
	"simple_project/internal/delivery/kafka"
	"simple_project/internal/domain/client"
	"simple_project/internal/domain/profile"
	"simple_project/internal/domain/user"
	"simple_project/internal/infrastructure"
	"simple_project/internal/usecase"
	logging "simple_project/internal/util"
	util "simple_project/internal/util"
	"simple_project/migration"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	swagger "github.com/swaggo/fiber-swagger"

	_ "simple_project/internal/docs"
)

type App struct {
	Fiber         *fiber.App
	DB            *pgxpool.Pool
	Redis         *infrastructure.RedisClient
	KafkaConsumer *kafka.KafkaConsumer
	KafkaProducer *kafka.KafkaProducer
}

func NewAppDI(cfg *configs.AppProps) (*App, error) {
	log := logging.NewLogger(logging.INFO)

	if err := migration.RunMigrations(cfg); err != nil {
		return nil, err
	}

	db, err := infrastructure.NewPostgresConnection(cfg)
	if err != nil {
		return nil, err
	}

	// --- HTTP Client ---
	httpClient := configs.NewDefaultHTTPClient()

	// --- HTTP Kafka Client ---
	kafkaConsumer := kafka.NewConsumer(cfg)
	kafkaProducer := kafka.NewProducer(cfg)

	// --- Redis client ---
	redisClient, err := infrastructure.NewRedisClient(cfg)
	if err != nil {
		return nil, err
	}

	// --- Transaction Manager ---
	txManager := util.NewPgTransactionManager(db)

	// --- Repositories ---
	userRepo := user.NewPostgresUserRepository(db)
	profileRepo := profile.NewPostgresProfileRepository(db)
	clientRepo := client.NewPostgresClientRepository(db)

	// --- Domain Services ---
	userDomainService := user.NewUserService(userRepo)
	profileDomainService := profile.NewProfileService(profileRepo, userDomainService)

	// --- Outgoing ---
	mockoonClient := outgoing.NewExternalMockoonService(httpClient, cfg.MockoonBaseURL)

	// --- Usecase / Application layer ---
	redisService := usecase.NewRedisService(redisClient)
	userAppService := usecase.NewUserGeneralService(userDomainService, redisService)
	profileAppService := usecase.NewProfileGeneralService(profileDomainService)
	mockoonService := usecase.NewExternalService(mockoonClient)
	transactionService := usecase.NewTransactionService(txManager, userRepo, clientRepo, mockoonService, kafkaProducer)
	authService := usecase.NewAuthService(userRepo, redisClient, cfg)

	// --- Handlers ---
	userHandler := handler.NewUserHandler(userAppService)
	profileHandler := handler.NewProfileHandler(profileAppService)
	transactionHandler := handler.NewTransactionHandler(transactionService)
	authHandler := handler.NewAuthHandler(authService)

	// --- HTTP ---
	app := fiber.New(fiber.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, fiber.ErrRequestTimeout) {
				return c.Status(fiber.StatusRequestTimeout).
					JSON(fiber.Map{"error": "request timeout"})
			}
			return fiber.DefaultErrorHandler(c, err)
		},
	})

	// --- Middlewares ---
	app.Use(middleware.TraceID())
	app.Use(middleware.RequestTimeout(5 * time.Second))
	app.Use(middleware.RequestBodyLogger(log))
	app.Use(middleware.ResponseBodyLogger(log))
	app.Use(middleware.RequestTimeLogger(log))

	// --- HTTP Routes ---
	v1 := app.Group("/auth")
	v1.Post("/login", authHandler.InitAuthentication)

	api := app.Group("/api", middleware.AuthMiddleware(redisClient, cfg))
	handler.SetupUserRoutes(api, userHandler)
	handler.SetupProfileRoutes(api, profileHandler)
	handler.SetupTransactionRoutes(api, transactionHandler)

	// --- Swagger ---
	if cfg.Env != "prod" {
		app.Get("/docs/*", swagger.WrapHandler)
	}

	return &App{
		Fiber:         app,
		DB:            db,
		Redis:         redisClient,
		KafkaConsumer: kafkaConsumer,
		KafkaProducer: kafkaProducer,
	}, nil
}
