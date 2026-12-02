package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 1. Три параллельные функции с time.Sleep
// ═════════════════════════════════════════════════════════════

func factorialTask(n int) {
	fmt.Println("  [Факториал] Начало...")
	time.Sleep(1 * time.Second) // имитация долгой работы
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	fmt.Printf("  [Факториал] %d! = %d\n", n, result)
}

func randomTask() {
	fmt.Println("  [Случайные числа] Начало...")
	time.Sleep(1 * time.Second)
	rand.Seed(time.Now().UnixNano())
	fmt.Print("  [Случайные числа] ")
	for i := 0; i < 5; i++ {
		fmt.Print(rand.Intn(100), " ")
	}
	fmt.Println()
}

func sumSeriesTask(n int) {
	fmt.Println("  [Сумма ряда] Начало...")
	time.Sleep(1 * time.Second)
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	fmt.Printf("  [Сумма ряда] 1+2+...+%d = %d\n", n, sum)
}

func task1_goroutines() {
	fmt.Println("=== Задание 1: Три параллельные горутины ===")

	// WaitGroup нужен, чтобы main дождался всех горутин.
	// Без него main завершится сразу, и горутины не успеют отработать.
	var wg sync.WaitGroup

	wg.Add(3) // говорим: ждём 3 горутины

	go func() {
		defer wg.Done() // сигнал "я закончил"
		factorialTask(7)
	}()

	go func() {
		defer wg.Done()
		randomTask()
	}()

	go func() {
		defer wg.Done()
		sumSeriesTask(10)
	}()

	// Если раскомментировать — увидишь, что без WaitGroup
	// программа может завершиться до вывода всех горутин
	// fmt.Println("  (main завершается, не дождавшись горутин)")

	wg.Wait() // блокируемся, пока все три не вызовут Done()
	fmt.Println()
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 2. Каналы: Фибоначчи через два потока
// ═════════════════════════════════════════════════════════════

func fibonacciGenerator(ch chan<- int, n int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a // отправляем число в канал
		a, b = b, a+b
	}
	close(ch) // ВАЖНО: закрываем канал после отправки всех чисел
}

func task2_channels() {
	fmt.Println("=== Задание 2: Каналы и Фибоначчи ===")

	ch := make(chan int) // небуферизированный канал

	// Генератор в отдельной горутине
	go fibonacciGenerator(ch, 10)

	// Читаем из канала, пока он не закрыт.
	// range автоматически завершится, когда канал закроют.
	fmt.Print("  Первые 10 чисел Фибоначчи: ")
	for num := range ch {
		fmt.Print(num, " ")
	}
	fmt.Println("\n")
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 3. select: случайные числа + чётность
// ═════════════════════════════════════════════════════════════

func randomNumbers(ch chan<- int, count int) {
	for i := 0; i < count; i++ {
		ch <- rand.Intn(100)
		time.Sleep(100 * time.Millisecond)
	}
	close(ch)
}

func evenOddClassifier(in <-chan int, out chan<- string) {
	for num := range in {
		if num%2 == 0 {
			out <- fmt.Sprintf("  %d — ЧЁТНОЕ", num)
		} else {
			out <- fmt.Sprintf("  %d — НЕЧЁТНОЕ", num)
		}
	}
	close(out)
}

func task3_select() {
	fmt.Println("=== Задание 3: select для двух каналов ===")

	chNums := make(chan int)
	chMsgs := make(chan string)

	go randomNumbers(chNums, 6)
	go evenOddClassifier(chNums, chMsgs)

	// select блокируется, пока не получит данные из одного из каналов.
	// Если оба готовы — выбирает случайный.
	// Если оба закрыты — range завершается.
	for chMsgs != nil {
		select {
		case msg, ok := <-chMsgs:
			if !ok {
				chMsgs = nil // канал закрыт, прекращаем чтение
				continue
			}
			fmt.Println(msg)
		case <-time.After(1 * time.Second):
			fmt.Println("  [таймаут] ждём данные...")
		}
	}
	fmt.Println()
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 4. Мьютексы: защита счётчика
// ═════════════════════════════════════════════════════════════

func incrementWithMutex(counter *int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		mu.Lock()
		*counter++
		mu.Unlock()
	}
}

func incrementWithoutMutex(counter *int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		*counter++ // ГОНКА! Может потерять инкременты
	}
}

func task4_mutex() {
	fmt.Println("=== Задание 4: Мьютексы ===")

	// --- БЕЗ мьютекса ---
	var counterBad int
	var wg1 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg1.Add(1)
		go incrementWithoutMutex(&counterBad, &wg1)
	}
	wg1.Wait()
	fmt.Printf("  Без мьютекса: %d (ожидалось 5000)\n", counterBad)

	// --- С мьютексом ---
	var counterGood int
	var mu sync.Mutex
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go incrementWithMutex(&counterGood, &mu, &wg2)
	}
	wg2.Wait()
	fmt.Printf("  С мьютексом:  %d (ожидалось 5000)\n", counterGood)
	fmt.Println()
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 5. Многопоточный калькулятор
// ═════════════════════════════════════════════════════════════

type CalcRequest struct {
	A, B  float64
	Op    string
	Reply chan float64 // канал для ответа клиенту
}

func calculatorServer(requests <-chan CalcRequest) {
	for req := range requests {
		var result float64
		switch req.Op {
		case "+":
			result = req.A + req.B
		case "-":
			result = req.A - req.B
		case "*":
			result = req.A * req.B
		case "/":
			if req.B == 0 {
				fmt.Println("  [Сервер] Деление на ноль!")
				result = math.NaN()
			} else {
				result = req.A / req.B
			}
		default:
			fmt.Println("  [Сервер] Неизвестная операция:", req.Op)
			result = math.NaN()
		}
		req.Reply <- result
	}
}

func task5_calculator() {
	fmt.Println("=== Задание 5: Многопоточный калькулятор ===")

	requests := make(chan CalcRequest)
	go calculatorServer(requests)

	// Клиенты — 4 параллельных запроса
	type op struct {
		a, b float64
		op   string
	}
	ops := []op{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
	}

	var wg sync.WaitGroup
	for _, o := range ops {
		wg.Add(1)
		go func(a, b float64, operation string) {
			defer wg.Done()
			reply := make(chan float64)
			requests <- CalcRequest{A: a, B: b, Op: operation, Reply: reply}
			res := <-reply
			fmt.Printf("  %.1f %s %.1f = %.2f\n", a, operation, b, res)
		}(o.a, o.b, o.op)
	}
	wg.Wait()
	close(requests)
	fmt.Println()
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 6. Пул воркеров
// ═════════════════════════════════════════════════════════════

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		reversed := reverseString(job)
		results <- fmt.Sprintf("  [воркер %d] %q -> %q", id, job, reversed)
		time.Sleep(200 * time.Millisecond) // имитация работы
	}
}

func task6_workerPool() {
	fmt.Println("=== Задание 6: Пул воркеров ===")

	// В реальной задаче читали бы из файла.
	// Здесь — имитация: срез строк как "задачи".
	tasks := []string{
		"hello",
		"world",
		"golang",
		"concurrency",
		"goroutine",
		"channel",
		"mutex",
		"worker",
	}

	numWorkers := 3 // в реальности — ввод пользователя
	fmt.Printf("  Воркеров: %d, задач: %d\n", numWorkers, len(tasks))

	jobs := make(chan string, len(tasks))
	results := make(chan string, len(tasks))

	// Запускаем пул воркеров
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Отправляем задачи
	for _, t := range tasks {
		jobs <- t
	}
	close(jobs)

	// Собираем результаты в отдельной горутине,
	// чтобы не блокировать отправку задач
	go func() {
		wg.Wait()
		close(results)
	}()

	// Выводим результаты
	for r := range results {
		fmt.Println(r)
	}
	fmt.Println()
}

// ═════════════════════════════════════════════════════════════
// MAIN
// ═════════════════════════════════════════════════════════════

func main() {
	rand.Seed(time.Now().UnixNano())

	task1_goroutines()
	task2_channels()
	task3_select()
	task4_mutex()
	task5_calculator()
	task6_workerPool()

	fmt.Println("Все задания выполнены ✅")
}
