package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserResponse struct {
	ID    uint   `json:"id"`
	Nama  string `json:"nama"`
	Email string `json:"email"`
}

type TaskResponse struct {
	ID           uint          `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	Status       string        `json:"status"`
	Deadline     string        `json:"deadline"`
	AsignID      *uint         `json:"asign_id,omitempty"`
	AssignedUser *UserResponse `json:"assigned_user,omitempty"`
}

type userPayload struct {
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type taskPayload struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Deadline    string `json:"deadline"`
	AsignID     *uint  `json:"asign_id"`
}

type loginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": message})
}

func parseID(r *http.Request, key string) (uint, error) {
	value := strings.TrimSpace(r.PathValue(key))
	if value == "" {
		return 0, errors.New("id kosong")
	}

	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(parsed), nil
}

func statusIsValid(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending", "in_progress", "done":
		return true
	default:
		return false
	}
}

func toUserResponse(id uint, nama, email string) UserResponse {
	return UserResponse{ID: id, Nama: nama, Email: email}
}

func toTaskResponse(taskTime time.Time, id uint, title, description, status string, asignID *uint, assignedUser *UserResponse) TaskResponse {
	return TaskResponse{
		ID:           id,
		Title:        title,
		Description:  description,
		Status:       status,
		Deadline:     taskTime.Format("2006-01-02"),
		AsignID:      asignID,
		AssignedUser: assignedUser,
	}
}

func handleDBError(w http.ResponseWriter, err error, fallback string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, fallback)
		return
	}

	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate key") || strings.Contains(message, "unique") {
		writeError(w, http.StatusConflict, "data sudah ada")
		return
	}

	writeError(w, http.StatusInternalServerError, fallback)
}
