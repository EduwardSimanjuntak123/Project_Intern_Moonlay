package controller

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"myproject/internal/config"
	"myproject/internal/models"
	"myproject/internal/utils"
)

type AuthController struct {
	db      *gorm.DB
	secret  string
	expires time.Duration
}

type loginResponse struct {
	Token     string       `json:"token"`
	TokenType string       `json:"token_type"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
}

func NewAuthController(db *gorm.DB, cfg config.Config) *AuthController {
	return &AuthController{
		db:      db,
		secret:  cfg.JWTSecret,
		expires: time.Duration(cfg.JWTExpireHours) * time.Hour,
	}
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method tidak didukung")
		return
	}

	var payload loginPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	if strings.TrimSpace(payload.Email) == "" || strings.TrimSpace(payload.Password) == "" {
		writeError(w, http.StatusBadRequest, "email dan password wajib diisi")
		return
	}

	var user models.User
	if err := c.db.WithContext(r.Context()).Where("email = ?", strings.TrimSpace(payload.Email)).First(&user).Error; err != nil {
		handleDBError(w, err, "email atau password salah")
		return
	}

	if err := utils.CheckPassword(user.Password, payload.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	expiresAt := time.Now().Add(c.expires)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   user.ID,
		"email": user.Email,
		"nama":  user.Nama,
		"exp":   expiresAt.Unix(),
	})

	tokenString, err := token.SignedString([]byte(c.secret))
	if err != nil {
		handleDBError(w, err, "gagal membuat token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "login berhasil",
		"data": loginResponse{
			Token:     tokenString,
			TokenType: "Bearer",
			ExpiresAt: expiresAt,
			User:      toUserResponse(user.ID, user.Nama, user.Email),
		},
	})
}
