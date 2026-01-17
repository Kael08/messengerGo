package handlers

import (
	"encoding/json"
	"messengerGo/database"
	"messengerGo/models"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gorilla/mux"
)

// CreateChatRequest представляет запрос на создание чата
type CreateChatRequest struct {
	Title string `json:"title"`
}

// CreateMessageRequest представляет запрос на создание сообщения
type CreateMessageRequest struct {
	Text string `json:"text"`
}

// GetChatResponse представляет ответ при получении чата
type GetChatResponse struct {
	models.Chat
	Messages []models.Message `json:"messages"`
}

// CreateChat обрабатывает POST /chats/
func CreateChat(w http.ResponseWriter, r *http.Request) {
	var req CreateChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Валидация и очистка title
	title := strings.TrimSpace(req.Title)
	if title == "" {
		http.Error(w, "Title must be between 1 and 200 characters", http.StatusBadRequest)
		return
	}
	// Используем utf8.RuneCountInString для подсчета символов
	if utf8.RuneCountInString(title) > 200 {
		http.Error(w, "Title must be between 1 and 200 characters", http.StatusBadRequest)
		return
	}

	chat := models.Chat{
		Title:     title,
		CreatedAt: time.Now(),
	}

	if err := database.DB.Create(&chat).Error; err != nil {
		http.Error(w, "Failed to create chat", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(chat)
}

// CreateMessage обрабатывает POST /chats/{id}/messages/
func CreateMessage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}

	// Проверка существования чата
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Валидация и очистка text
	text := strings.TrimSpace(req.Text)
	if text == "" {
		http.Error(w, "Text must be between 1 and 5000 characters", http.StatusBadRequest)
		return
	}
	// Используем utf8.RuneCountInString для подсчета символов 
	if utf8.RuneCountInString(text) > 5000 {
		http.Error(w, "Text must be between 1 and 5000 characters", http.StatusBadRequest)
		return
	}

	message := models.Message{
		ChatID:    chatID,
		Text:      text,
		CreatedAt: time.Now(),
	}

	if err := database.DB.Create(&message).Error; err != nil {
		http.Error(w, "Failed to create message", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(message)
}

// GetChat обрабатывает GET /chats/{id}
func GetChat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	// Получение параметра limit из query
	limitStr := r.URL.Query().Get("limit")
	limit := 20 // значение по умолчанию
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	// Получение последних N сообщений
	var messages []models.Message
	database.DB.Where("chat_id = ?", chatID).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages)

	// Разворачиваем порядок для правильной сортировки (по возрастанию created_at)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	response := GetChatResponse{
		Chat:     chat,
		Messages: messages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteChat обрабатывает DELETE /chats/{id}
func DeleteChat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid chat ID", http.StatusBadRequest)
		return
	}

	// Проверка существования чата
	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		http.Error(w, "Chat not found", http.StatusNotFound)
		return
	}

	// Удаление чата (сообщения удалятся каскадно из-за constraint в модели)
	if err := database.DB.Delete(&chat).Error; err != nil {
		http.Error(w, "Failed to delete chat", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

