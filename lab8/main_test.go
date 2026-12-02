package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "modernc.org/sqlite"
)

// Вспомогательная функция для подготовки тестовой БД
func setupTestApp(t *testing.T) *App {
	// In-memory база данных (живёт только во время теста)
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	app := &App{DB: db}
	app.InitDB()
	return app
}

func TestCreateAndGetUser(t *testing.T) {
	app := setupTestApp(t)

	// 1. Тестируем POST /users
	body := bytes.NewBufferString(`{"name": "Иван", "age": 30}`)
	req := httptest.NewRequest("POST", "/users", body)
	w := httptest.NewRecorder()
	app.CreateUser(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Ожидался статус 201, получен %d", w.Code)
	}

	// 2. Тестируем GET /users/{id}
	reqGet := httptest.NewRequest("GET", "/users/1", nil)
	reqGet.SetPathValue("id", "1") // Эмулируем переменную пути
	wGet := httptest.NewRecorder()
	app.GetUser(wGet, reqGet)

	if wGet.Code != http.StatusOK {
		t.Errorf("Ожидался статус 200, получен %d", wGet.Code)
	}

	var user User
	json.NewDecoder(wGet.Body).Decode(&user)
	if user.Name != "Иван" || user.Age != 30 {
		t.Errorf("Неверные данные пользователя: %+v", user)
	}
}

func TestValidation(t *testing.T) {
	app := setupTestApp(t)

	// Пробуем создать пользователя с пустым именем
	body := bytes.NewBufferString(`{"name": "", "age": 25}`)
	req := httptest.NewRequest("POST", "/users", body)
	w := httptest.NewRecorder()
	app.CreateUser(w, req)

	// Ожидаем ошибку 400
	if w.Code != http.StatusBadRequest {
		t.Errorf("Ожидался статус 400, получен %d", w.Code)
	}
}
