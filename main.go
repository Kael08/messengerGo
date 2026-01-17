package main

import (
	"encoding/json"
	"log"
	"messengerGo/database"
	"messengerGo/handlers"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	// Получение строки подключения к БД из переменной окружения
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=messenger sslmode=disable"
		log.Println("Using default database URL")
	}

	log.Printf("Connecting to database...")
	// Инициализация подключения к базе данных
	if err := database.InitDB(dbURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.CloseDB()
	log.Println("Database connected successfully")

	// Создание роутера
	r := mux.NewRouter()

	// Middleware для логирования всех запросов
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			log.Printf("%s %s", req.Method, req.URL.Path)
			next.ServeHTTP(w, req)
		})
	})

	// Корневой маршрут с информацией об API
	r.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"service": "MessengerGo API",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"POST /chats/":              "Создать чат",
				"POST /chats/{id}/messages/": "Отправить сообщение в чат",
				"GET /chats/{id}":           "Получить чат с сообщениями",
				"DELETE /chats/{id}":        "Удалить чат",
			},
		})
	}).Methods("GET")

	// Регистрация маршрутов 
	r.HandleFunc("/chats/{id}/messages/", handlers.CreateMessage).Methods("POST")
	r.HandleFunc("/chats/", handlers.CreateChat).Methods("POST")
	r.HandleFunc("/chats/{id}", handlers.GetChat).Methods("GET")
	r.HandleFunc("/chats/{id}", handlers.DeleteChat).Methods("DELETE")

	// Логирование
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

