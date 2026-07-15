package router

import (
	"net/http"

	aichatbotcontroller "myproject/internal/aichatbotcontroller"
	"myproject/internal/controller"
)

func New(userController *controller.UserController, taskController *controller.TaskController, authController *controller.AuthController, aiController *aichatbotcontroller.Controller, authMiddleware func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /api/auth/login", authController.Login)
	mux.Handle("POST /api/aichatbot/chat", authMiddleware(http.HandlerFunc(aiController.Chat)))
	mux.Handle("GET /api/users", authMiddleware(http.HandlerFunc(userController.Users)))
	mux.Handle("POST /api/users", authMiddleware(http.HandlerFunc(userController.Users)))
	mux.Handle("GET /api/users/{id}", authMiddleware(http.HandlerFunc(userController.UserByID)))
	mux.Handle("PUT /api/users/{id}", authMiddleware(http.HandlerFunc(userController.UserByID)))
	mux.Handle("DELETE /api/users/{id}", authMiddleware(http.HandlerFunc(userController.UserByID)))
	mux.Handle("GET /api/users/{id}/tasks", authMiddleware(http.HandlerFunc(userController.UserTasks)))
	mux.Handle("GET /api/tasks", authMiddleware(http.HandlerFunc(taskController.Tasks)))
	mux.Handle("POST /api/tasks", authMiddleware(http.HandlerFunc(taskController.Tasks)))
	mux.Handle("GET /api/tasks/{id}", authMiddleware(http.HandlerFunc(taskController.TaskByID)))
	mux.Handle("PUT /api/tasks/{id}", authMiddleware(http.HandlerFunc(taskController.TaskByID)))
	mux.Handle("DELETE /api/tasks/{id}", authMiddleware(http.HandlerFunc(taskController.TaskByID)))
	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
