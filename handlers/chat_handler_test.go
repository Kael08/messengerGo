package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"messengerGo/database"
	"messengerGo/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) {
	// Используем тестовую БД
	testDBURL := "host=localhost user=postgres password=postgres dbname=messenger_test sslmode=disable"
	err := database.InitDB(testDBURL)
	if err != nil {
		t.Skipf("Skipping test: database connection failed: %v", err)
		return
	}

	// Очистка БД перед тестами
	database.DB.Exec("TRUNCATE TABLE messages, chats RESTART IDENTITY CASCADE")
}

func teardownTestDB(t *testing.T) {
	if database.DB != nil {
		database.CloseDB()
	}
}

func TestCreateChat(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB(t)

	router := mux.NewRouter()
	router.HandleFunc("/chats/", CreateChat).Methods("POST")

	t.Run("successful chat creation", func(t *testing.T) {
		reqBody := CreateChatRequest{Title: "Test Chat"}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var chat models.Chat
		err := json.Unmarshal(w.Body.Bytes(), &chat)
		require.NoError(t, err)
		assert.NotZero(t, chat.ID)
		assert.Equal(t, "Test Chat", chat.Title)
	})

	t.Run("empty title", func(t *testing.T) {
		reqBody := CreateChatRequest{Title: ""}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("title too long", func(t *testing.T) {
		longTitle := make([]byte, 201)
		for i := range longTitle {
			longTitle[i] = 'a'
		}
		reqBody := CreateChatRequest{Title: string(longTitle)}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestCreateMessage(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB(t)

	// Создаем чат для теста
	chat := models.Chat{Title: "Test Chat"}
	database.DB.Create(&chat)

	router := mux.NewRouter()
	router.HandleFunc("/chats/{id}/messages/", CreateMessage).Methods("POST")

	t.Run("successful message creation", func(t *testing.T) {
		reqBody := CreateMessageRequest{Text: "Test Message"}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/1/messages/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var message models.Message
		err := json.Unmarshal(w.Body.Bytes(), &message)
		require.NoError(t, err)
		assert.NotZero(t, message.ID)
		assert.Equal(t, chat.ID, message.ChatID)
		assert.Equal(t, "Test Message", message.Text)
	})

	t.Run("chat not found", func(t *testing.T) {
		reqBody := CreateMessageRequest{Text: "Test Message"}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/999/messages/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("empty text", func(t *testing.T) {
		reqBody := CreateMessageRequest{Text: ""}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/chats/1/messages/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetChat(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB(t)

	// Создаем чат и сообщения
	chat := models.Chat{Title: "Test Chat"}
	database.DB.Create(&chat)

	for i := 0; i < 5; i++ {
		message := models.Message{
			ChatID: chat.ID,
			Text:   fmt.Sprintf("Message %d", i),
		}
		database.DB.Create(&message)
	}

	router := mux.NewRouter()
	router.HandleFunc("/chats/{id}", GetChat).Methods("GET")

	t.Run("successful get chat", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/chats/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response GetChatResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, chat.ID, response.Chat.ID)
		assert.Equal(t, chat.Title, response.Chat.Title)
		assert.Len(t, response.Messages, 5)
	})

	t.Run("chat not found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/chats/999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("get chat with limit parameter", func(t *testing.T) {
		testChat := models.Chat{Title: "Test Chat With Many Messages"}
		database.DB.Create(&testChat)

		var allMessages []models.Message
		for i := 1; i <= 23; i++ {
			message := models.Message{
				ChatID: testChat.ID,
				Text:   fmt.Sprintf("Message %d", i),
			}
			database.DB.Create(&message)
			allMessages = append(allMessages, message)
		}

		// Запрашиваем последние 20 сообщений
		req := httptest.NewRequest("GET", fmt.Sprintf("/chats/%d?limit=20", testChat.ID), nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response GetChatResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, testChat.ID, response.Chat.ID)
		assert.Len(t, response.Messages, 20)

		// Получаем все сообщения напрямую из БД для сравнения
		var allMessagesFromDB []models.Message
		database.DB.Where("chat_id = ?", testChat.ID).Order("created_at ASC").Find(&allMessagesFromDB)

		assert.Len(t, allMessagesFromDB, 23, "Should have 23 messages in DB")
		if len(allMessagesFromDB) >= 23 {
			expectedLast20 := allMessagesFromDB[3:23]
			// Проверяем, что возвращенные сообщения совпадают с ожидаемыми
			assert.Equal(t, len(expectedLast20), len(response.Messages))
			for i := 0; i < len(expectedLast20) && i < len(response.Messages); i++ {
				assert.Equal(t, expectedLast20[i].ID, response.Messages[i].ID)
			}
		}
	})
}

func TestDeleteChat(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB(t)

	// Создаем чат и сообщения
	chat := models.Chat{Title: "Test Chat"}
	database.DB.Create(&chat)

	message := models.Message{
		ChatID: chat.ID,
		Text:   "Test Message",
	}
	database.DB.Create(&message)

	router := mux.NewRouter()
	router.HandleFunc("/chats/{id}", DeleteChat).Methods("DELETE")

	t.Run("successful delete chat", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/chats/1", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)

		// Проверяем, что чат удален
		var deletedChat models.Chat
		err := database.DB.First(&deletedChat, chat.ID).Error
		assert.Error(t, err)

		// Проверяем, что сообщения тоже удалены каскадно
		var deletedMessage models.Message
		err = database.DB.First(&deletedMessage, message.ID).Error
		assert.Error(t, err)
	})

	t.Run("chat not found", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/chats/999", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

