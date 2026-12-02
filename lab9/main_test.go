package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "modernc.org/sqlite"
)

// Вспомогательная функция для создания временной БД в памяти
func setupTestDB() *sql.DB {
	// "file::memory:?cache=shared" создает БД в оперативной памяти.
	// Она исчезнет, как только тесты завершатся.
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		panic(err)
	}
	app := &App{DB: db}
	app.InitDB() // Создаем таблицу
	return db
}

// Тест проверяет авторизацию: без токена сервер должен вернуть 401
func TestAuthMiddleware(t *testing.T) {
	req := httptest.NewRequest("GET", "/users", nil)
	w := httptest.NewRecorder()

	dummyHandler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}

	protectedHandler := authMiddleware(dummyHandler)
	protectedHandler(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Без токена ожидался статус 401, получен %d", w.Code)
	}
}

// Тест проверяет полный цикл: Клиент -> Сервер
func TestClientServerInteraction(t *testing.T) {
	// Поднимаем тестовый сервер на временной БД
	app := &App{DB: setupTestDB()}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{"token": SecretToken})
	})
	mux.HandleFunc("POST /users", authMiddleware(app.CreateUser))
	mux.HandleFunc("GET /users", authMiddleware(app.GetUsers))

	// httptest.NewServer создает настоящий сервер на случайном свободном порту
	server := httptest.NewServer(mux)
	defer server.Close() // Выключаем сервер после теста

	// Настраиваем нашего клиента на этот тестовый сервер
	client := &APIClient{
		BaseURL: server.URL,
		HTTP:    &http.Client{},
	}

	// 1. Проверяем логин
	err := client.Login()
	if err != nil || client.Token != SecretToken {
		t.Fatal("Клиент не смог авторизоваться")
	}

	// 2. Проверяем создание пользователя (POST)
	newUser := User{Name: "Тестовый Юзер", Age: 99}
	data, status, _ := client.Request("POST", "/users", newUser)
	if status != http.StatusCreated {
		t.Errorf("Ожидался статус 201, получен %d. Ответ: %s", status, data)
	}

	// 3. Проверяем чтение (GET)
	data, status, _ = client.Request("GET", "/users", nil)
	if status != http.StatusOK {
		t.Errorf("Ожидался статус 200, получен %d", status)
	}

	// Проверяем, что в ответе действительно есть наш юзер
	var users []User
	json.Unmarshal(data, &users)
	if len(users) != 1 || users[0].Name != "Тестовый Юзер" {
		t.Errorf("Данные не совпадают: %+v", users)
	}
}
