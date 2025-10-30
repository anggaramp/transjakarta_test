package main

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"test_TJ/shared/core/repository/repository_impl"
	"test_TJ/shared/core/service/location_service/location_service_impl"
	"test_TJ/shared/data_source/postgresql"
	"test_TJ/shared/event/rabbitmq_event/publisher"
	"test_TJ/shared/handler/location_handler"
	"test_TJ/shared/util"
)

func main() {

	var dsn string

	err, config := util.LoadConfig("../shared/config/env.yaml")

	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	dsn = fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.Database.Host,
		config.Database.Port,
		config.Database.User,
		config.Database.Password,
		config.Database.Name,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{}, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("connection db  failed: %v", err)
	}

	postgresDatasource := postgresql.NewPostgresql(db)

	if err := postgresDatasource.AutoMigration(); err != nil {
		log.Fatalf("migrate failed: %v", err)
	}
	newPublisher := publisher.NewPublisher(config)

	locationRepo := repository_impl.NewRepository(postgresDatasource)
	locationService := location_service_impl.NewService(locationRepo, newPublisher)
	locationHandler := location_handler.NewLocationHandler(locationService)

	app := fiber.New()

	locationHandler.RegisterRoutes(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(app.Listen(":" + port))
}
