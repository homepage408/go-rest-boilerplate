package di

import (
	"context"

	"github.com/homepage408/go-rest-boilerplate/config"
	handler "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/handlers"
	validator "github.com/homepage408/go-rest-boilerplate/internal/delivery/http/validator"
	infrastructure "github.com/homepage408/go-rest-boilerplate/internal/infrastructure"
	repository "github.com/homepage408/go-rest-boilerplate/internal/repository"
	sqlc "github.com/homepage408/go-rest-boilerplate/internal/repository/postgres"
	usecase "github.com/homepage408/go-rest-boilerplate/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

// dependency injection
type Application struct {
	Cfg       config.Config
	DB        *pgxpool.Pool
	Redis     *redis.Client
	MQ        *amqp.Connection
	Validator *validator.Validator
	// logger logger.Logger
	// routes *Routes // HTTP + GraphQL routes

	//handler
	Handler       *handler.AuthHandler
	HealthHandler *handler.HealthHandler
}

func New(ctx context.Context, cfg config.Config) (*Application, func(), error) {
	// database
	db, err := infrastructure.InitDB(ctx, cfg.Database)
	if err != nil {
		return nil, nil, err
	}

	// validator
	validator := validator.New()

	// Redis
	// _, err = infrastructure.InitRedis(ctx, cfg.Redis.URL)
	// if err != nil {
	// 	return nil, nil, err
	// }

	// message broker (Rabbit Mq)
	// _, err = infrastructure.InitRabbitMQ(cfg.RabbitMq.URL)
	// if err != nil {
	// 	return nil, nil, err
	// }

	queries := sqlc.New(db)

	AuthRepository := repository.NewAuth(queries)
	AuthUsecase := usecase.NewAuthUSecase(AuthRepository, &cfg)
	AuthHandler := handler.NewAuthHandler(AuthUsecase, validator, &cfg)
	HealthHandler := handler.NewHealthHandler(cfg, db)

	app := &Application{
		Cfg:       cfg,
		DB:        db,
		Validator: validator,
		// redis: redis,
		// mq:    rabbitMq.Conn,

		// Handler
		Handler:       &AuthHandler,
		HealthHandler: HealthHandler,
	}

	cleanup := func() {
		db.Close()
		// redis.Close()
		// rabbitMq.Conn.Close()
	}

	return app, cleanup, nil
}
