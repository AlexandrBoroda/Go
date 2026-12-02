package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // Драйвер БД подключается "вслепую"
)

// ═════════════════════════════════════════════════════════════
// 1. МОДЕЛИ ДАННЫХ И ВАЛИДАЦИЯ
// ═════════════════════════════════════════════════════════════

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// Валидация при создании и обновлении
func (u *User) Validate() error {
	if strings.TrimSpace(u.Name) == "" {
		return errors.New("имя не может быть пустым")
	}
	if u.Age < 0 || u.Age > 150 {
		return errors.New("возраст должен быть от 0 до 150")
	}
	return nil
}

// ═════════════════════════════════════════════════════════════
// 2. ЦЕНТРАЛИЗОВАННАЯ ОБРАБОТКА ОШИБОК И ОТВЕТОВ
// ═════════════════════════════════════════════════════════════

type APIError struct {
	Message string `json:"error"`
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, APIError{Message: message})
}

// ═════════════════════════════════════════════════════════════
// 3. РАБОТА С БАЗОЙ ДАННЫХ
// ═════════════════════════════════════════════════════════════

type App struct {
	DB *sql.DB
}

func (app *App) InitDB() error {
	// Создаём таблицу, если её нет
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	);`
	_, err := app.DB.Exec(query)
	return err
}

// ═════════════════════════════════════════════════════════════
// 4. HTTP ХЕНДЛЕРЫ (CRUD)
// ═════════════════════════════════════════════════════════════

// GET /users — с пагинацией и фильтрацией по имени
func (app *App) GetUsers(w http.ResponseWriter, r *http.Request) {
	// Пагинация
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	// Фильтрация
	nameFilter := r.URL.Query().Get("name")
	query := "SELECT id, name, age FROM users WHERE 1=1"
	var args []interface{}

	if nameFilter != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+nameFilter+"%")
	}

	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := app.DB.Query(query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка БД")
		return
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Age)
		users = append(users, u)
	}
	respondJSON(w, http.StatusOK, users)
}

// GET /users/{id}
func (app *App) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // Встроенный роутинг Go 1.22+
	var u User
	err := app.DB.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "Пользователь не найден")
		return
	}
	respondJSON(w, http.StatusOK, u)
}

// POST /users
func (app *App) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}
	if err := u.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := app.DB.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка при создании")
		return
	}
	id, _ := res.LastInsertId()
	u.ID = int(id)
	respondJSON(w, http.StatusCreated, u)
}

// PUT /users/{id}
func (app *App) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondError(w, http.StatusBadRequest, "Неверный формат JSON")
		return
	}
	if err := u.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := app.DB.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", u.Name, u.Age, id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка при обновлении")
		return
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		respondError(w, http.StatusNotFound, "Пользователь не найден")
		return
	}
	u.ID, _ = strconv.Atoi(id)
	respondJSON(w, http.StatusOK, u)
}

// DELETE /users/{id}
func (app *App) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := app.DB.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка при удалении")
		return
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		respondError(w, http.StatusNotFound, "Пользователь не найден")
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204
}

// ═════════════════════════════════════════════════════════════
// MAIN — ЗАПУСК СЕРВЕРА
// ═════════════════════════════════════════════════════════════

func main() {
	db, err := sql.Open("sqlite", "users.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &App{DB: db}
	if err := app.InitDB(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	// Роутинг с методами (Go 1.22+)
	mux.HandleFunc("GET /users", app.GetUsers)
	mux.HandleFunc("GET /users/{id}", app.GetUser)
	mux.HandleFunc("POST /users", app.CreateUser)
	mux.HandleFunc("PUT /users/{id}", app.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", app.DeleteUser)

	fmt.Println("✅ REST API запущен на http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", mux))
}
