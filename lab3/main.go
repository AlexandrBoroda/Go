package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab3/mathutils"
	"lab3/stringutils"
)

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 2. Факториал введённого числа (с использованием mathutils)
// ─────────────────────────────────────────────────────────────
func task2_factorial(reader *bufio.Reader) {
	fmt.Println("=== Задание 2: Факториал числа ===")
	fmt.Print("  Введите целое число: ")

	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	n, err := strconv.Atoi(line)
	if err != nil {
		fmt.Println("  Ошибка: не целое число")
		fmt.Println()
		return
	}

	result := mathutils.Factorial(n)
	fmt.Printf("  %d! = %d\n\n", n, result)
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 3. Переворот строки (с использованием stringutils)
// ─────────────────────────────────────────────────────────────
func task3_reverse(reader *bufio.Reader) {
	fmt.Println("=== Задание 3: Переворот строки ===")
	fmt.Print("  Введите строку: ")

	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	reversed := stringutils.Reverse(line)
	fmt.Println("  Оригинал:", line)
	fmt.Println("  Реверс  :", reversed)
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 4. Массив из 5 целых чисел
// ─────────────────────────────────────────────────────────────
func task4_array() {
	fmt.Println("=== Задание 4: Массив из 5 чисел ===")

	arr := [5]int{10, 20, 30, 40, 50}

	fmt.Println("  arr  =", arr)

	fmt.Print("  arr через range: ")
	for _, v := range arr {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 5. Срез из массива + добавление и удаление
// ─────────────────────────────────────────────────────────────
func task5_sliceOps() {
	fmt.Println("=== Задание 5: Операции со срезом ===")

	arr := [5]int{10, 20, 30, 40, 50}
	fmt.Println("  Исходный массив:", arr)

	slice := arr[1:4]
	fmt.Println("  arr[1:4]      :", slice)

	// ДОБАВЛЕНИЕ: append создаёт НОВЫЙ срез (может перевыделить память)
	slice = append(slice, 60, 70)
	fmt.Println("  После append  :", slice)

	index := 2
	slice = append(slice[:index], slice[index+1:]...)
	fmt.Println("  После удаления индекса 2:", slice)

	slice = slice[1:]
	fmt.Println("  После удаления первого :", slice)
	fmt.Println()
}

// ─────────────────────────────────────────────────────────────
// ЗАДАНИЕ 6. Самая длинная строка в срезе
// ─────────────────────────────────────────────────────────────
func longestString(words []string) string {
	if len(words) == 0 {
		return ""
	}
	longest := words[0]
	for _, w := range words {
		if len(w) > len(longest) {
			longest = w
		}
	}
	return longest
}

func task6_longest() {
	fmt.Println("=== Задание 6: Самая длинная строка ===")

	words := []string{"яблоко", "банан", "апельсин", "груша", "мандарин"}
	fmt.Println("  Срез:", words)

	longest := longestString(words)
	fmt.Printf("  Самая длинная: %q (%d символов)\n\n", longest, len([]rune(longest)))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Задание 1: Пакет mathutils создан ===")
	fmt.Println("  Проверка: mathutils.Factorial(5) =", mathutils.Factorial(5))
	fmt.Println()

	task2_factorial(reader)
	task3_reverse(reader)
	task4_array()
	task5_sliceOps()
	task6_longest()

}
