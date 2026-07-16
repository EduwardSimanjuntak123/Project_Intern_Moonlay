package app

import (
	"fmt"
	"log"
	"net/http"

	aichatbotcontroller "myproject/internal/aichatbotcontroller"
	"myproject/internal/config"
	"myproject/internal/controller"
	"myproject/internal/db"
	"myproject/internal/middleware"
	"myproject/internal/router"
)

func Run() error {

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	database, err := db.Open(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := db.Close(database); closeErr != nil {
			log.Printf("gagal menutup database: %v", closeErr)
		}
	}()

	userController := controller.NewUserController(database)
	taskController := controller.NewTaskController(database)
	authController := controller.NewAuthController(database, cfg)
	aiController := aichatbotcontroller.New(database, cfg)
	authMiddleware := middleware.JWTAuth(cfg.JWTSecret)

	server := router.New(
		userController,
		taskController,
		authController,
		aiController,
		authMiddleware,
	)

	server = middleware.CORS(server)
	server = middleware.Logger(server)

	address := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("server berjalan di %s", address)
	return http.ListenAndServe(address, server)
}
