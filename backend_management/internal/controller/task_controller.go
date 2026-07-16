package controller

import (
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"myproject/internal/models"
)

type TaskController struct {
	db *gorm.DB
}

func NewTaskController(db *gorm.DB) *TaskController {
	return &TaskController{db: db}
}

func (c *TaskController) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.list(w, r)
	case http.MethodPost:
		c.create(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method tidak didukung")
	}
}

func (c *TaskController) TaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}

	switch r.Method {
	case http.MethodGet:
		c.getByID(w, r, id)
	case http.MethodPut:
		c.update(w, r, id)
	case http.MethodDelete:
		c.delete(w, r, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method tidak didukung")
	}
}

func (c *TaskController) list(w http.ResponseWriter, r *http.Request) {
	var tasks []models.Task
	if err := c.db.WithContext(r.Context()).Preload("AssignedTo").Find(&tasks).Error; err != nil {
		handleDBError(w, err, "gagal mengambil data task")
		return
	}
	type TaskGroupedResponse struct {
		Pending    []TaskResponse `json:"pending"`
		InProgress []TaskResponse `json:"in_progress"`
		Done       []TaskResponse `json:"done"`
	}
	grouped := TaskGroupedResponse{
		Pending:    []TaskResponse{},
		InProgress: []TaskResponse{},
		Done:       []TaskResponse{},
	}

	for _, task := range tasks {
		switch task.Status {
		case "pending":
			grouped.Pending = append(grouped.Pending, c.toResponse(task))
		case "in_progress":
			grouped.InProgress = append(grouped.InProgress, c.toResponse(task))
		case "done":
			grouped.Done = append(grouped.Done, c.toResponse(task))
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": grouped,
	})
}

func (c *TaskController) create(w http.ResponseWriter, r *http.Request) {
	var payload taskPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	if strings.TrimSpace(payload.Title) == "" || strings.TrimSpace(payload.Description) == "" || strings.TrimSpace(payload.Status) == "" || strings.TrimSpace(payload.Deadline) == "" {
		writeError(w, http.StatusBadRequest, "title, description, status, dan deadline wajib diisi")
		return
	}

	if !statusIsValid(payload.Status) {
		writeError(w, http.StatusBadRequest, "status harus salah satu dari pending, in_progress, done")
		return
	}

	parsedDeadline, err := time.Parse("2006-01-02", strings.TrimSpace(payload.Deadline))
	if err != nil {
		writeError(w, http.StatusBadRequest, "deadline harus berformat YYYY-MM-DD")
		return
	}

	if payload.AsignID != nil {
		var user models.User
		if err := c.db.WithContext(r.Context()).First(&user, *payload.AsignID).Error; err != nil {
			handleDBError(w, err, "user penanggung jawab tidak ditemukan")
			return
		}
	}

	task := models.Task{
		Title:       strings.TrimSpace(payload.Title),
		Description: strings.TrimSpace(payload.Description),
		Status:      strings.ToLower(strings.TrimSpace(payload.Status)),
		Deadline:    parsedDeadline,
		AsignID:     payload.AsignID,
	}

	if err := c.db.WithContext(r.Context()).Create(&task).Error; err != nil {
		handleDBError(w, err, "gagal membuat task")
		return
	}

	if err := c.db.WithContext(r.Context()).Preload("AssignedTo").First(&task, task.ID).Error; err != nil {
		handleDBError(w, err, "gagal mengambil task")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "task berhasil dibuat",
		"data":    c.toResponse(task),
	})
}

func (c *TaskController) getByID(w http.ResponseWriter, r *http.Request, id uint) {
	var task models.Task
	if err := c.db.WithContext(r.Context()).Preload("AssignedTo").First(&task, id).Error; err != nil {
		handleDBError(w, err, "task tidak ditemukan")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": c.toResponse(task)})
}

func (c *TaskController) update(w http.ResponseWriter, r *http.Request, id uint) {
	var payload taskPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	if strings.TrimSpace(payload.Title) == "" || strings.TrimSpace(payload.Description) == "" || strings.TrimSpace(payload.Status) == "" || strings.TrimSpace(payload.Deadline) == "" {
		writeError(w, http.StatusBadRequest, "title, description, status, dan deadline wajib diisi")
		return
	}

	if !statusIsValid(payload.Status) {
		writeError(w, http.StatusBadRequest, "status harus salah satu dari pending, in_progress, done")
		return
	}

	parsedDeadline, err := time.Parse("2006-01-02", strings.TrimSpace(payload.Deadline))
	if err != nil {
		writeError(w, http.StatusBadRequest, "deadline harus berformat YYYY-MM-DD")
		return
	}

	if payload.AsignID != nil {
		var user models.User
		if err := c.db.WithContext(r.Context()).First(&user, *payload.AsignID).Error; err != nil {
			handleDBError(w, err, "user penanggung jawab tidak ditemukan")
			return
		}
	}

	var task models.Task
	if err := c.db.WithContext(r.Context()).First(&task, id).Error; err != nil {
		handleDBError(w, err, "task tidak ditemukan")
		return
	}

	task.Title = strings.TrimSpace(payload.Title)
	task.Description = strings.TrimSpace(payload.Description)
	task.Status = strings.ToLower(strings.TrimSpace(payload.Status))
	task.Deadline = parsedDeadline
	task.AsignID = payload.AsignID

	if err := c.db.WithContext(r.Context()).Save(&task).Error; err != nil {
		handleDBError(w, err, "gagal memperbarui task")
		return
	}

	if err := c.db.WithContext(r.Context()).Preload("AssignedTo").First(&task, id).Error; err != nil {
		handleDBError(w, err, "task tidak ditemukan")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "task berhasil diperbarui",
		"data":    c.toResponse(task),
	})
}

func (c *TaskController) delete(w http.ResponseWriter, r *http.Request, id uint) {
	if err := c.db.WithContext(r.Context()).Delete(&models.Task{}, id).Error; err != nil {
		handleDBError(w, err, "gagal menghapus task")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": "task berhasil dihapus"})
}

func (c *TaskController) toResponse(task models.Task) TaskResponse {
	var assigned *UserResponse
	if task.AssignedTo != nil {
		resp := toUserResponse(task.AssignedTo.ID, task.AssignedTo.Nama, task.AssignedTo.Email)
		assigned = &resp
	}

	return toTaskResponse(task.Deadline, task.ID, task.Title, task.Description, task.Status, task.AsignID, assigned)
}
