package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Triangle stores the lengths of the three sides.
type Triangle struct {
	A float64
	B float64
	C float64
}

// exists checks the triangle inequality.
func (t Triangle) exists() bool {
	if t.A <= 0 || t.B <= 0 || t.C <= 0 {
		return false
	}

	return t.A+t.B > t.C &&
		t.A+t.C > t.B &&
		t.B+t.C > t.A
}

// perimeter calculates the sum of the sides.
func (t Triangle) perimeter() float64 {
	return t.A + t.B + t.C
}

// area calculates the area using Heron's formula.
func (t Triangle) area() float64 {
	p := t.perimeter() / 2

	return math.Sqrt(p * (p - t.A) * (p - t.B) * (p - t.C))
}

// equal compares real numbers with a small relative tolerance.
func equal(a, b float64) bool {
	const epsilon = 1e-9

	return math.Abs(a-b) <= epsilon*math.Max(math.Abs(a), math.Abs(b))
}

// sideType determines the triangle type by its sides.
func (t Triangle) sideType() string {
	switch {
	case equal(t.A, t.B) && equal(t.B, t.C):
		return "равносторонний"
	case equal(t.A, t.B) || equal(t.A, t.C) || equal(t.B, t.C):
		return "равнобедренный"
	default:
		return "разносторонний"
	}
}

// angleType determines the triangle type using the Pythagorean theorem.
func (t Triangle) angleType() string {
	a, b, c := t.A, t.B, t.C

	// Put the longest side in c.
	if a > c {
		a, c = c, a
	}
	if b > c {
		b, c = c, b
	}

	sumSquares := a*a + b*b
	longestSquare := c * c

	switch {
	case equal(sumSquares, longestSquare):
		return "прямоугольный"
	case sumSquares > longestSquare:
		return "остроугольный"
	default:
		return "тупоугольный"
	}
}

// printInfo displays the calculation results.
func (t Triangle) printInfo() {
	fmt.Println("\nРезультаты:")
	fmt.Printf("Стороны: %.2f, %.2f, %.2f\n", t.A, t.B, t.C)
	fmt.Printf("Периметр: %.2f\n", t.perimeter())
	fmt.Printf("Площадь: %.2f\n", t.area())
	fmt.Printf("Тип по сторонам: %s\n", t.sideType())
	fmt.Printf("Тип по углам: %s\n", t.angleType())
}

// readSide reads a positive side length from one line.
func readSide(reader *bufio.Reader, name string) (float64, bool) {
	for {
		fmt.Printf("Введите сторону %s: ", name)

		text, err := reader.ReadString('\n')
		if err != nil && len(text) == 0 {
			return 0, false
		}

		text = strings.TrimSpace(text)
		text = strings.ReplaceAll(text, ",", ".")

		value, parseErr := strconv.ParseFloat(text, 64)
		if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			fmt.Println("Ошибка: введите число.")
			continue
		}

		if value <= 0 {
			fmt.Println("Ошибка: длина стороны должна быть больше нуля.")
			continue
		}

		// This limit keeps intermediate calculations within float64 range.
		if value > 1e75 {
			fmt.Println("Ошибка: введено слишком большое число.")
			continue
		}

		return value, true
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Калькулятор треугольника")

	for {
		fmt.Println("\nВведите длины сторон треугольника.")

		a, ok := readSide(reader, "A")
		if !ok {
			fmt.Println("\nВвод завершён.")
			return
		}

		b, ok := readSide(reader, "B")
		if !ok {
			fmt.Println("\nВвод завершён.")
			return
		}

		c, ok := readSide(reader, "C")
		if !ok {
			fmt.Println("\nВвод завершён.")
			return
		}

		triangle := Triangle{A: a, B: b, C: c}

		if triangle.exists() {
			triangle.printInfo()
		} else {
			fmt.Println("\nТреугольник с такими сторонами не существует.")
		}

		fmt.Print("\nПроверить ещё один треугольник? (y/n): ")
		answer, err := reader.ReadString('\n')
		if err != nil && len(answer) == 0 {
			fmt.Println("\nРабота программы завершена.")
			return
		}

		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "y" && answer != "Y" {
			fmt.Println("Работа программы завершена.")
			break
		}
	}
}
