package main

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync" // ОБНОВЛЕНО: Добавлен для WaitGroup
	"time"

	_ "modernc.org/sqlite"
)

const SecretToken = "my-super-secret-token-123"

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type App struct {
	DB *sql.DB
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer "+SecretToken {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"Неавторизованный доступ (неверный токен)"}`))
			return
		}
		next(w, r)
	}
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (app *App) InitDB() {
	query := `CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, age INTEGER);`
	app.DB.Exec(query)
}

func (app *App) GetUsers(w http.ResponseWriter, r *http.Request) {
	rows, _ := app.DB.Query("SELECT id, name, age FROM users")
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Age)
		users = append(users, u)
	}
	respondJSON(w, http.StatusOK, users)
}

func (app *App) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var u User
	err := app.DB.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
	if err == sql.ErrNoRows {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "Пользователь не найден"})
		return
	}
	respondJSON(w, http.StatusOK, u)
}

func (app *App) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u User
	json.NewDecoder(r.Body).Decode(&u)
	res, _ := app.DB.Exec("INSERT INTO users (name, age) VALUES (?, ?)", u.Name, u.Age)
	id, _ := res.LastInsertId()
	u.ID = int(id)
	respondJSON(w, http.StatusCreated, u)
}

func (app *App) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app.DB.Exec("DELETE FROM users WHERE id = ?", id)
	w.WriteHeader(http.StatusNoContent)
}

func runServer() {
	// ОБНОВЛЕНО: Проверяем, свободен ли порт перед запуском сервера
	listener, err := net.Listen("tcp", ":8083")
	if err != nil {
		fmt.Println("⚠️  Порт 8083 занят (сервер уже запущен в другом окне).")
		fmt.Println("⚙️  Эта программа будет работать только как КЛИЕНТ.")
		return
	}
	listener.Close() // Закрываем, чтобы http.ListenAndServe мог занять порт

	db, _ := sql.Open("sqlite", "lab9_users.db")
	app := &App{DB: db}
	app.InitDB()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{"token": SecretToken})
	})

	mux.HandleFunc("GET /users", authMiddleware(app.GetUsers))
	mux.HandleFunc("GET /users/{id}", authMiddleware(app.GetUser))
	mux.HandleFunc("POST /users", authMiddleware(app.CreateUser))
	mux.HandleFunc("DELETE /users/{id}", authMiddleware(app.DeleteUser))

	go func() {
		fmt.Println("⚙️  Сервер запущен на :8083 (в фоне)")
		http.ListenAndServe(":8083", mux)
	}()
}

type APIClient struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func (c *APIClient) Request(method, path string, body interface{}) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, _ := http.NewRequest(method, c.BaseURL+path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respData, _ := io.ReadAll(resp.Body)
	return respData, resp.StatusCode, nil
}

func (c *APIClient) Login() error {
	data, status, err := c.Request("POST", "/login", nil)
	if err != nil || status != 200 {
		return fmt.Errorf("ошибка сервера при логине")
	}
	var res map[string]string
	json.Unmarshal(data, &res)
	c.Token = res["token"]
	return nil
}

func prettyPrint(data []byte) {
	var out bytes.Buffer
	json.Indent(&out, data, "", "  ")
	fmt.Println(out.String())
}

func main() {
	runServer()
	time.Sleep(500 * time.Millisecond)

	client := &APIClient{
		BaseURL: "http://localhost:8083",
		HTTP:    &http.Client{Timeout: 5 * time.Second},
	}

	fmt.Println("\n🔐 Авторизация...")
	if err := client.Login(); err != nil {
		log.Fatal("Не удалось авторизоваться:", err)
	}
	fmt.Println("✅ Успешно! Токен получен.")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n╔══════════════════════════════╗")
		fmt.Println("║       УПРАВЛЕНИЕ API         ║")
		fmt.Println("╠══════════════════════════════╣")
		fmt.Println("║ 1. Показать всех (GET)       ║")
		fmt.Println("║ 2. Найти по ID (GET)         ║")
		fmt.Println("║ 3. Добавить (POST)           ║")
		fmt.Println("║ 4. Удалить (DELETE)          ║")
		fmt.Println("║ 5. Параллельные запросы (5)  ║") // ОБНОВЛЕНО
		fmt.Println("║ 0. Выход                     ║")
		fmt.Println("╚══════════════════════════════╝")
		fmt.Print("Выберите действие: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			data, status, _ := client.Request("GET", "/users", nil)
			if status == 200 {
				fmt.Println("📋 Список пользователей:")
				prettyPrint(data)
			} else {
				fmt.Println("❌ Ошибка:", string(data))
			}
		case "2":
			fmt.Print("Введите ID: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)
			data, status, _ := client.Request("GET", "/users/"+id, nil)
			if status == 200 {
				prettyPrint(data)
			} else {
				fmt.Println("❌ Ошибка:", string(data))
			}
		case "3":
			fmt.Print("Введите имя: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Введите возраст: ")
			ageStr, _ := reader.ReadString('\n')
			age, _ := strconv.Atoi(strings.TrimSpace(ageStr))

			newUser := User{Name: name, Age: age}
			data, status, _ := client.Request("POST", "/users", newUser)
			if status == 201 {
				fmt.Println("✅ Пользователь добавлен:")
				prettyPrint(data)
			} else {
				fmt.Println("❌ Ошибка:", string(data))
			}
		case "4":
			fmt.Print("Введите ID для удаления: ")
			id, _ := reader.ReadString('\n')
			id = strings.TrimSpace(id)
			data, status, _ := client.Request("DELETE", "/users/"+id, nil)
			if status == 204 {
				fmt.Println("🗑️  Пользователь успешно удален.")
			} else {
				fmt.Println("❌ Ошибка:", string(data))
			}

		// ОБНОВЛЕНО: Пункт 5 - Демонстрация многопоточности
		case "5":
			fmt.Println("🚀 Запускаем 5 параллельных клиентов...")
			var wg sync.WaitGroup

			// Запускаем 5 горутин (как будто 5 разных людей нажали кнопку одновременно)
			for i := 1; i <= 5; i++ {
				wg.Add(1)
				go func(clientID int) {
					defer wg.Done()
					// Каждый клиент запрашивает список
					_, status, err := client.Request("GET", "/users", nil)
					if err == nil && status == 200 {
						fmt.Printf("  [Клиент %d] Успешно получил данные (статус %d)\n", clientID, status)
					} else {
						fmt.Printf("  [Клиент %d] Ошибка запроса\n", clientID)
					}
				}(i)
			}
			wg.Wait() // Ждём, пока все 5 клиентов закончат
			fmt.Println("✅ Все 5 клиентов получили ответы!")

		case "0":
			fmt.Println("👋 Выход.")
			return
		default:
			fmt.Println("⚠️  Неверный выбор.")
		}
	}
}
