package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЯ 1-3. TCP Сервер (с graceful shutdown) и Клиент
// ═════════════════════════════════════════════════════════════

var (
	activeTCPConnections sync.Map // Потокобезопасная мапа для хранения активных соединений
	tcpWg                sync.WaitGroup
)

func startTCPServer(ctx context.Context, port string) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("TCP: Ошибка запуска: %v", err)
	}
	fmt.Println("✅ TCP Сервер запущен на", port)

	// Горутина для Graceful Shutdown
	go func() {
		<-ctx.Done() // Ждём сигнала отмены
		fmt.Println("⏳ TCP: Начинаем graceful shutdown...")
		listener.Close() // Перестаём принимать новые соединения

		// Закрываем все активные соединения
		activeTCPConnections.Range(func(key, value any) bool {
			conn := value.(net.Conn)
			fmt.Println("   Закрываем соединение:", conn.RemoteAddr())
			conn.Close()
			return true
		})
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return // Сервер выключается
			default:
				log.Println("TCP: Ошибка Accept:", err)
				continue
			}
		}

		// Задание 3: Асинхронная обработка (горутина на клиента)
		tcpWg.Add(1)
		activeTCPConnections.Store(conn.RemoteAddr().String(), conn)
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer tcpWg.Done()
	defer func() {
		activeTCPConnections.Delete(conn.RemoteAddr().String())
		conn.Close()
	}()

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Println("TCP: Ошибка чтения:", err)
			}
			return
		}

		fmt.Printf("📩 [TCP Server] Получено от %s: %s", conn.RemoteAddr(), msg)

		// Отправляем подтверждение
		reply := "ACK: Сообщение получено!\n"
		conn.Write([]byte(reply))
	}
}

func runTCPClient(addr string) {
	fmt.Println("\n--- Запуск TCP Клиента ---")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("TCP Client: Ошибка подключения: %v", err)
	}
	defer conn.Close()

	// Отправляем сообщение
	msg := "Привет, сервер!\n"
	fmt.Printf("📤 [TCP Client] Отправляем: %s", msg)
	conn.Write([]byte(msg))

	// Ожидаем ответ
	reply, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Printf("📥 [TCP Client] Получен ответ: %s", reply)
	fmt.Println("--- TCP Клиент завершил работу ---\n")
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЯ 4-5. HTTP Сервер, Middleware, Маршрутизация
// ═════════════════════════════════════════════════════════════

// Middleware для логирования
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r) // Передаём запрос дальше
		fmt.Printf("🌐 [HTTP] %s %s | Время: %v\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func startHTTPServer(ctx context.Context, port string) {
	mux := http.NewServeMux()

	// Задание 4: GET /hello
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Разрешён только GET", http.StatusMethodNotAllowed)
			return
		}
		fmt.Fprint(w, "Привет от HTTP-сервера!")
	})

	// Задание 4: POST /data
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Разрешён только POST", http.StatusMethodNotAllowed)
			return
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Ошибка JSON", http.StatusBadRequest)
			return
		}
		fmt.Printf("📦 [HTTP Server] Получен JSON: %v\n", payload)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "JSON получен")
	})

	// Задание 6: Страница для тестирования чата
	mux.HandleFunc("/chat", serveChatHTML)
	// WebSocket эндпоинт
	mux.HandleFunc("/ws", serveWebSocket)

	// Оборачиваем всё в Middleware
	handler := loggingMiddleware(mux)

	server := &http.Server{Addr: port, Handler: handler}

	// Graceful Shutdown для HTTP
	go func() {
		<-ctx.Done()
		fmt.Println("⏳ HTTP: Начинаем graceful shutdown...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdownCtx)
	}()

	fmt.Println("✅ HTTP Сервер запущен на", port)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP: Ошибка запуска: %v", err)
	}
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 6. WebSockets (Чат)
// ═════════════════════════════════════════════════════════════

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Разрешаем всем
}

// Хаб для управления клиентами
type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
}

func newHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *Hub) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for client := range h.clients {
				client.Close()
			}
			return
		case conn := <-h.register:
			h.clients[conn] = true
			fmt.Println("💬 [WS] Новый клиент подключился")
		case conn := <-h.unregister:
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
				fmt.Println("💬 [WS] Клиент отключился")
			}
		case message := <-h.broadcast:
			for conn := range h.clients {
				if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
					delete(h.clients, conn)
					conn.Close()
				}
			}
		}
	}
}

func serveWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS Upgrade error:", err)
		return
	}
	// Регистрируем клиента в хабе (нам нужен глобальный хаб)
	globalHub.register <- conn

	// Читаем сообщения от клиента
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			globalHub.unregister <- conn
			break
		}
		// Отправляем всем
		globalHub.broadcast <- msg
	}
}

// HTML-страница для тестирования WebSocket прямо в браузере
func serveChatHTML(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head><title>Go Chat</title></head>
	<body>
		<h2>Чат на WebSockets</h2>
		<div id="log" style="border:1px solid black; width:400px; height:200px; overflow:auto;"></div>
		<input type="text" id="msg" placeholder="Введите сообщение...">
		<button onclick="send()">Отправить</button>
		<script>
			var ws = new WebSocket("ws://" + window.location.host + "/ws");
			ws.onmessage = function(event) {
				var log = document.getElementById("log");
				log.innerHTML += "<div>" + event.data + "</div>";
				log.scrollTop = log.scrollHeight;
			};
			function send() {
				var input = document.getElementById("msg");
				if (input.value) {
					ws.send(input.value);
					input.value = "";
				}
			}
			document.getElementById("msg").addEventListener("keyup", function(e) {
				if (e.key === "Enter") send();
			});
		</script>
	</body>
	</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

var globalHub *Hub

// ═════════════════════════════════════════════════════════════
// MAIN
// ═════════════════════════════════════════════════════════════

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Инициализация хаба для WebSocket
	globalHub = newHub()
	go globalHub.run(ctx)

	// Запуск TCP сервера
	go startTCPServer(ctx, ":8080")

	// Даём серверу полсекунды, чтобы запуститься
	time.Sleep(500 * time.Millisecond)

	// Запуск TCP клиента (подключается к нашему же серверу)
	runTCPClient("localhost:8080")

	// Запуск HTTP сервера (и WebSocket)
	go startHTTPServer(ctx, ":8081")

	fmt.Println("\n🚀 Всё запущено!")
	fmt.Println("👉 HTTP: http://localhost:8081/hello")
	fmt.Println("👉 Чат: http://localhost:8081/chat")
	fmt.Println("Нажмите Ctrl+C для остановки серверов...")

	// Ожидание сигнала завершения (Ctrl+C)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\n🛑 Получен сигнал остановки. Завершаем работу...")
	cancel() // Отменяем контекст — серверы начнут graceful shutdown

	// Ждём, пока TCP сервер завершит все соединения
	tcpWg.Wait()
	fmt.Println("👋 Все серверы остановлены. До свидания!")
}
