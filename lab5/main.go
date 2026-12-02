package main

import (
	"fmt"
	"math"
)

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 1 и 2. Структура Person + методы Print и Birthday
// ═════════════════════════════════════════════════════════════

type Person struct {
	Name string
	Age  int
}

func (p Person) Print() {
	fmt.Printf("  %s, %d лет\n", p.Name, p.Age)
}

func (p *Person) Birthday() {
	p.Age++
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 3 и 4. Circle, Rectangle и их Area
// ═════════════════════════════════════════════════════════════

type Circle struct {
	Radius float64
}

// Area — метод Circle. Он превращает Circle в Shape.
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 4. Интерфейс Shape
// ═════════════════════════════════════════════════════════════

// Shape — это "контракт": любой тип, у которого есть метод
// Area() float64, автоматически удовлетворяет этому интерфейсу.
type Shape interface {
	Area() float64
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 5. Функция, принимающая срез Shape
// ═════════════════════════════════════════════════════════════

func printAreas(shapes []Shape) {
	for _, s := range shapes {
		// %T покажет конкретный тип (main.Circle или main.Rectangle)
		fmt.Printf("  %-15T площадь = %.2f\n", s, s.Area())
	}
}

// ═════════════════════════════════════════════════════════════
// ЗАДАНИЕ 6. Интерфейс Stringer + структура Book
// ═════════════════════════════════════════════════════════════

// Stringer — наш собственный интерфейс.
// По сигнатуре совпадает со стандартным fmt.Stringer,
// поэтому fmt.Println будет использовать его автоматически.
type Stringer interface {
	String() string
}

type Book struct {
	Title  string
	Author string
	Year   int
}

// String делает Book совместимым с интерфейсом Stringer.
func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s, %d г.", b.Title, b.Author, b.Year)
}

// ═════════════════════════════════════════════════════════════
// MAIN
// ═════════════════════════════════════════════════════════════

func main() {
	fmt.Println("=== Задания 1-2: Person, Print, Birthday ===")

	p := Person{Name: "Иван", Age: 25}
	fmt.Println("  До дня рождения:")
	p.Print()

	p.Birthday()
	p.Birthday()

	fmt.Println("  После двух дней рождения:")
	p.Print()
	fmt.Println()

	fmt.Println("=== Задание 3: Circle и его площадь ===")
	c := Circle{Radius: 5.0}
	fmt.Printf("  Круг радиусом %.1f, площадь = %.2f\n\n", c.Radius, c.Area())

	fmt.Println("=== Задания 4-5: Интерфейс Shape ===")
	r := Rectangle{Width: 4.0, Height: 6.0}

	shapes := []Shape{c, r}
	printAreas(shapes)
	fmt.Println()

	fmt.Println("=== Задание 6: Stringer и Book ===")
	b := Book{Title: "Мастер и Маргарита", Author: "М. Булгаков", Year: 1967}
	fmt.Println("  Через fmt.Println:", b)
	fmt.Println("  Через .String()  :", b.String())
	fmt.Println("  Через %v         :", fmt.Sprintf("%v", b))
	fmt.Println()
}
