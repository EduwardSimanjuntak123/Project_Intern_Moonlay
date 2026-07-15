package controller

import (
	"net/http"
	"strings"

	"gorm.io/gorm"

	"myproject/internal/models"
	"myproject/internal/utils"
)

type UserController struct {
	db *gorm.DB
}

func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

func (c *UserController) Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		c.list(w, r)
	case http.MethodPost:
		c.create(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method tidak didukung")
	}
}

func (c *UserController) UserByID(w http.ResponseWriter, r *http.Request) {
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

func (c *UserController) UserTasks(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}

	var user models.User
	if err := c.db.WithContext(r.Context()).First(&user, id).Error; err != nil {
		handleDBError(w, err, "user tidak ditemukan")
		return
	}

	var tasks []models.Task
	if err := c.db.WithContext(r.Context()).Preload("AssignedTo").Where("asign_id = ?", id).Find(&tasks).Error; err != nil {
		handleDBError(w, err, "gagal mengambil task user")
		return
	}

	responses := make([]TaskResponse, 0, len(tasks))
	for _, task := range tasks {
		var assigned *UserResponse
		if task.AssignedTo != nil {
			resp := toUserResponse(task.AssignedTo.ID, task.AssignedTo.Nama, task.AssignedTo.Email)
			assigned = &resp
		}
		responses = append(responses, toTaskResponse(task.Deadline, task.ID, task.Title, task.Description, task.Status, task.AsignID, assigned))
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": responses})
}

func (c *UserController) list(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	if err := c.db.WithContext(r.Context()).Find(&users).Error; err != nil {
		handleDBError(w, err, "gagal mengambil data user")
		return
	}

	responses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, toUserResponse(user.ID, user.Nama, user.Email))
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": responses})
}

func (c *UserController) create(w http.ResponseWriter, r *http.Request) {
	var payload userPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	if strings.TrimSpace(payload.Nama) == "" || strings.TrimSpace(payload.Email) == "" || strings.TrimSpace(payload.Password) == "" {
		writeError(w, http.StatusBadRequest, "nama, email, dan password wajib diisi")
		return
	}

	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		handleDBError(w, err, "gagal memproses password")
		return
	}

	user := models.User{
		Nama:     strings.TrimSpace(payload.Nama),
		Email:    strings.TrimSpace(payload.Email),
		Password: hashedPassword,
	}

	if err := c.db.WithContext(r.Context()).Create(&user).Error; err != nil {
		handleDBError(w, err, "gagal membuat user")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "user berhasil dibuat",
		"data":    toUserResponse(user.ID, user.Nama, user.Email),
	})
}

func (c *UserController) getByID(w http.ResponseWriter, r *http.Request, id uint) {
	var user models.User
	if err := c.db.WithContext(r.Context()).First(&user, id).Error; err != nil {
		handleDBError(w, err, "user tidak ditemukan")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": toUserResponse(user.ID, user.Nama, user.Email)})
}

func (c *UserController) update(w http.ResponseWriter, r *http.Request, id uint) {
	var payload userPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	if strings.TrimSpace(payload.Nama) == "" || strings.TrimSpace(payload.Email) == "" || strings.TrimSpace(payload.Password) == "" {
		writeError(w, http.StatusBadRequest, "nama, email, dan password wajib diisi")
		return
	}

	var user models.User
	if err := c.db.WithContext(r.Context()).First(&user, id).Error; err != nil {
		handleDBError(w, err, "user tidak ditemukan")
		return
	}

	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		handleDBError(w, err, "gagal memproses password")
		return
	}

	user.Nama = strings.TrimSpace(payload.Nama)
	user.Email = strings.TrimSpace(payload.Email)
	user.Password = hashedPassword

	if err := c.db.WithContext(r.Context()).Save(&user).Error; err != nil {
		handleDBError(w, err, "gagal memperbarui user")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "user berhasil diperbarui",
		"data":    toUserResponse(user.ID, user.Nama, user.Email),
	})
}

func (c *UserController) delete(w http.ResponseWriter, r *http.Request, id uint) {
	if err := c.db.WithContext(r.Context()).Delete(&models.User{}, id).Error; err != nil {
		handleDBError(w, err, "gagal menghapus user")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"message": "user berhasil dihapus"})
}
