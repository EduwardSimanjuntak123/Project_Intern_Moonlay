package aichatbotcontroller

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"myproject/internal/config"
	"myproject/internal/models"
)

type Controller struct {
	db     *gorm.DB
	cfg    config.Config
	client *http.Client
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Message string `json:"message"`
	Source  string `json:"source,omitempty"`
}

type openAIChatRequest struct {
	Model       string          `json:"model"`
	Temperature float64         `json:"temperature"`
	Messages    []openAIMessage `json:"messages"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
}

func New(db *gorm.DB, cfg config.Config) *Controller {
	return &Controller{
		db:     db,
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Controller) Chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method tidak didukung")
		return
	}

	if c.cfg.LLMAPIKey == "" {
		writeError(w, http.StatusBadRequest, "LLM_API_KEY belum diisi")
		return
	}

	var payload ChatRequest
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	question := strings.TrimSpace(payload.Message)
	if question == "" {
		writeError(w, http.StatusBadRequest, "message wajib diisi")
		return
	}

	contextText, err := c.buildDatabaseContext(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("gagal membaca konteks database: %v", err))
		return
	}

	answer, err := c.askLLM(r.Context(), question, contextText)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ChatResponse{
		Message: answer,
		Source:  "database-context + llm",
	})
}

func (c *Controller) buildDatabaseContext(ctx context.Context) (string, error) {
	var userCount int64
	if err := c.db.WithContext(ctx).Model(&models.User{}).Count(&userCount).Error; err != nil {
		return "", err
	}

	var taskCount int64
	if err := c.db.WithContext(ctx).Model(&models.Task{}).Count(&taskCount).Error; err != nil {
		return "", err
	}

	var users []models.User
	if err := c.db.WithContext(ctx).Order("id desc").Limit(5).Find(&users).Error; err != nil {
		return "", err
	}

	var tasks []models.Task
	if err := c.db.WithContext(ctx).Preload("AssignedTo").Order("id desc").Limit(5).Find(&tasks).Error; err != nil {
		return "", err
	}

	userLines := make([]string, 0, len(users))
	for _, user := range users {
		userLines = append(userLines, fmt.Sprintf("- User #%d: %s (%s)", user.ID, user.Nama, user.Email))
	}

	taskLines := make([]string, 0, len(tasks))
	for _, task := range tasks {
		assigned := "unassigned"
		if task.AssignedTo != nil {
			assigned = fmt.Sprintf("%s (%s)", task.AssignedTo.Nama, task.AssignedTo.Email)
		}
		taskLines = append(taskLines, fmt.Sprintf("- Task #%d: %s | status=%s | deadline=%s | assigned=%s", task.ID, task.Title, task.Status, task.Deadline.Format("2006-01-02"), assigned))
	}

	sort.Strings(userLines)
	sort.Strings(taskLines)

	return fmt.Sprintf(
		"Database context:\n- total users: %d\n- total tasks: %d\n- recent users:\n%s\n- recent tasks:\n%s\n",
		userCount,
		taskCount,
		strings.Join(userLines, "\n"),
		strings.Join(taskLines, "\n"),
	), nil
}

func (c *Controller) askLLM(ctx context.Context, question, contextText string) (string, error) {
	prompt := fmt.Sprintf(
		"Kamu adalah asisten database untuk aplikasi task management. Jawab hanya berdasarkan konteks database berikut. Jika data tidak cukup, katakan kamu tidak punya datanya. Jangan pernah mengarang.\n\n%s\nPertanyaan user: %s",
		contextText,
		question,
	)

	body := openAIChatRequest{
		Model:       c.cfg.LLMModel,
		Temperature: 0.2,
		Messages: []openAIMessage{
			{Role: "system", Content: "Kamu asisten backend yang hanya boleh menggunakan konteks database yang diberikan."},
			{Role: "user", Content: prompt},
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(c.cfg.LLMBaseURL, "/") + "/v1/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.LLMAPIKey)

	res, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		return "", fmt.Errorf("llm request gagal dengan status %s", res.Status)
	}

	var decoded openAIChatResponse
	if err := json.NewDecoder(res.Body).Decode(&decoded); err != nil {
		return "", err
	}

	if len(decoded.Choices) == 0 {
		return "", fmt.Errorf("llm tidak mengembalikan jawaban")
	}

	return strings.TrimSpace(decoded.Choices[0].Message.Content), nil
}
