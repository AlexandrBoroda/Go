package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 1. Карта с именами и возрастами + добавление + вывод
// ─────────────────────────────────────────────────────────────
func task1_mapBasics() {
	fmt.Println("=== Задание 1: Карта имён и возрастов ===")

	// Создаём карту: ключ — string (имя), значение — int (возраст)
	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
	}

	// Добавляем нового человека
	ages["Галина"] = 28

	// Выводим все записи. range по карте даёт ключ и значение
	for name, age := range ages {
		fmt.Printf("  %s — %d лет\n", name, age)
	}
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 2. Функция среднего возраста по карте
// ─────────────────────────────────────────────────────────────
func averageAge(ages map[string]int) float64 {
	if len(ages) == 0 {
		return 0 // защита от деления на ноль
	}

	sum := 0
	for _, age := range ages {
		sum += age
	}
	return float64(sum) / float64(len(ages))
}

func task2_averageAge() {
	fmt.Println("=== Задание 2: Средний возраст ===")

	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
	}

	avg := averageAge(ages)
	fmt.Printf("  Средний возраст: %.2f лет\n\n", avg)
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 3. Удаление записи из карты по имени
// ─────────────────────────────────────────────────────────────
func deleteByName(ages map[string]int, name string) {
	delete(ages, name) // встроенная функция delete
}

func task3_deleteFromMap() {
	fmt.Println("=== Задание 3: Удаление из карты ===")

	ages := map[string]int{
		"Анна":   25,
		"Борис":  30,
		"Виктор": 22,
	}

	fmt.Println("  До удаления:")
	for name, age := range ages {
		fmt.Printf("    %s — %d\n", name, age)
	}

	deleteByName(ages, "Борис")

	fmt.Println("  После удаления Бориса:")
	for name, age := range ages {
		fmt.Printf("    %s — %d\n", name, age)
	}

	// Проверка существования ключа через "comma ok"
	if _, ok := ages["Борис"]; !ok {
		fmt.Println("  Борис успешно удалён (проверено через ok)")
	}
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 4. Ввод строки и вывод в верхнем регистре
// ─────────────────────────────────────────────────────────────
func task4_upperCase(reader *bufio.Reader) {
	fmt.Println("=== Задание 4: Верхний регистр ===")

	fmt.Print("  Введите строку: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text) // убираем \n и пробелы по краям

	fmt.Println("  В верхнем регистре:", strings.ToUpper(text))
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 5. Сумма нескольких введённых чисел
// ─────────────────────────────────────────────────────────────
func task5_sumNumbers(reader *bufio.Reader) {
	fmt.Println("=== Задание 5: Сумма чисел ===")

	fmt.Print("  Введите числа через пробел: ")
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	// strings.Fields разбивает строку по любым пробелам
	parts := strings.Fields(line)

	sum := 0
	for _, p := range parts {
		// strconv.Atoi — строка в int
		n, err := strconv.Atoi(p)
		if err != nil {
			fmt.Println("  Пропущено (не число):", p)
			continue
		}
		sum += n
	}
	fmt.Println("  Сумма:", sum)
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 6. Массив целых чисел в обратном порядке
// ─────────────────────────────────────────────────────────────
func reverseSlice(nums []int) []int {
	// Создаём новый срез той же длины
	reversed := make([]int, len(nums))
	for i, v := range nums {
		// Кладём элемент с конца
		reversed[len(nums)-1-i] = v
	}
	return reversed
}

func task6_reverse(reader *bufio.Reader) {
	fmt.Println("=== Задание 6: Обратный порядок ===")

	fmt.Print("  Введите числа через пробел: ")
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	parts := strings.Fields(line)
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err == nil {
			nums = append(nums, n)
		}
	}

	fmt.Println("  Исходный срез :", nums)
	fmt.Println("  Обратный срез :", reverseSlice(nums))
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// MAIN — точка входа, вызывает все задания по порядку
// ─────────────────────────────────────────────────────────────
func main() {
	// Один общий reader для консольного ввода.
	// bufio.NewReader(os.Stdin) читает ввод построчно и корректно работает с кириллицей.
	reader := bufio.NewReader(os.Stdin)

	task1_mapBasics()
	task2_averageAge()
	task3_deleteFromMap()
	task4_upperCase(reader)
	task5_sumNumbers(reader)
	task6_reverse(reader)

}
