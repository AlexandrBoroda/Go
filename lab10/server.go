package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Секретный ключ для подписи JWT (в реальном проекте его хранят в переменных окружения)
var jwtKey = []byte("my_secret_jwt_key_123")

// Структура данных, которая будет храниться внутри токена
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Middleware: Проверка JWT токена и ролей (Задание 5)
func jwtAuthMiddleware(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Получаем заголовок Authorization
		tokenStr := r.Header.Get("Authorization")
		if len(tokenStr) < 7 || tokenStr[:7] != "Bearer " {
			http.Error(w, "Требуется токен (Authorization: Bearer <token>)", http.StatusUnauthorized)
			return
		}
		tokenStr = tokenStr[7:] // Отрезаем "Bearer "

		// Парсим и проверяем токен
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Невалидный или просроченный токен", http.StatusUnauthorized)
			return
		}

		// Проверка роли (если роль требуется)
		if requiredRole != "" && claims.Role != requiredRole {
			http.Error(w, "Доступ запрещен (недостаточно прав)", http.StatusForbidden)
			return
		}

		// Если всё ок — пропускаем запрос дальше
		next(w, r)
	}
}

// Middleware: Защита от CSRF (Задание 6)
// Суть: для POST/PUT/DELETE запросов токен в заголовке должен совпадать с токеном в куке
func csrfMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			cookie, err := r.Cookie("csrf_token")
			if err != nil {
				http.Error(w, "CSRF кука не найдена", http.StatusForbidden)
				return
			}
			headerToken := r.Header.Get("X-CSRF-Token")
			if cookie.Value != headerToken {
				http.Error(w, "Ошибка CSRF защиты (токены не совпадают)", http.StatusForbidden)
				return
			}
		}
		next(w, r)
	}
}

// Вспомогательная функция для генерации случайной строки
func generateRandomString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Основная функция запуска защищенного сервера
func startSecureServer() {
	mux := http.NewServeMux()

	// 1. Логин: выдает JWT и устанавливает сессионные куки (Задания 5 и 6)
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		username := r.FormValue("username")
		if username == "" {
			http.Error(w, "Имя пользователя обязательно", http.StatusBadRequest)
			return
		}

		// В реальности здесь была бы проверка пароля
		role := "user"
		if username == "admin" {
			role = "admin"
		}

		// Создаем JWT токен (живет 15 минут)
		expirationTime := time.Now().Add(15 * time.Minute)
		claims := &Claims{
			Username: username,
			Role:     role,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expirationTime),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString(jwtKey)

		// Устанавливаем CSRF-куку (Задание 6)
		csrfToken := generateRandomString(16)
		http.SetCookie(w, &http.Cookie{
			Name:     "csrf_token",
			Value:    csrfToken,
			HttpOnly: false, // Клиент (JS) должен прочитать её
			Path:     "/",
		})

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"token":"%s", "csrf_token":"%s", "role":"%s"}`, tokenString, csrfToken, role)
	})

	// 2. Защищенный маршрут (Только для авторизованных)
	mux.HandleFunc("GET /profile", jwtAuthMiddleware("", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Добро пожаловать в ваш профиль!")
	}))

	// 3. Защищенный маршрут (Только для роли admin)
	mux.HandleFunc("GET /admin", jwtAuthMiddleware("admin", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Добро пожаловать в секретную админку!")
	}))

	// 4. Маршрут с CSRF защитой
	mux.HandleFunc("POST /update", csrfMiddleware(jwtAuthMiddleware("", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Данные успешно обновлены (CSRF и JWT проверены).")
	})))

	fmt.Println("✅ Secure Web API запущен на http://localhost:8084")
	log.Fatal(http.ListenAndServe(":8084", mux))
}

// ТОЧКА ВХОДА
func main() {
	// 1. Запускаем веб-сервер в ФОНЕ (в отдельной горутине)
	// Слово "go" заставляет функцию выполняться параллельно
	go startSecureServer()

	// 2. Даем серверу 500 миллисекунд, чтобы он успел запуститься и занять порт
	time.Sleep(500 * time.Millisecond)

	// 3. Запускаем консольное меню в основном потоке
	// (функция cliMain находится в файле main.go)
	cliMain()
}
