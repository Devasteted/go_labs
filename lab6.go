package main

import (
	"fmt"
	"log"
	"math"
)

type Shape interface {
	fmt.Stringer
	Area() float64
	Perimeter() float64
	Type() string
}

type Circle struct {
	radius float64
}

func NewCircle(radius float64) (Circle, error) {
	if !validDimension(radius) {
		return Circle{}, fmt.Errorf("радиус должен быть положительным конечным числом")
	}
	return Circle{radius: radius}, nil
}

func (c Circle) Area() float64      { return math.Pi * c.radius * c.radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.radius }
func (c Circle) Type() string       { return "Круг" }
func (c Circle) String() string {
	return fmt.Sprintf("%s (радиус %.2f)", c.Type(), c.radius)
}

type Rectangle struct {
	width, height float64
}

func NewRectangle(width, height float64) (Rectangle, error) {
	if !validDimension(width) || !validDimension(height) {
		return Rectangle{}, fmt.Errorf("ширина и высота должны быть положительными конечными числами")
	}
	return Rectangle{width: width, height: height}, nil
}

func (r Rectangle) Area() float64      { return r.width * r.height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.width + r.height) }
func (r Rectangle) Type() string       { return "Прямоугольник" }
func (r Rectangle) String() string {
	return fmt.Sprintf("%s (%.2f × %.2f)", r.Type(), r.width, r.height)
}

type Triangle struct {
	a, b, c float64
}

func NewTriangle(a, b, c float64) (Triangle, error) {
	if !validDimension(a) || !validDimension(b) || !validDimension(c) {
		return Triangle{}, fmt.Errorf("стороны должны быть положительными конечными числами")
	}
	// Упорядочим стороны по убыванию для устойчивой формы формулы Герона.
	if a < b {
		a, b = b, a
	}
	if b < c {
		b, c = c, b
	}
	if a < b {
		a, b = b, a
	}
	if c <= a-b {
		return Triangle{}, fmt.Errorf("сумма двух меньших сторон должна превышать третью")
	}
	return Triangle{a: a, b: b, c: c}, nil
}

func (t Triangle) Area() float64 {
	a, b, c := t.a, t.b, t.c
	return 0.25 * math.Sqrt(a+(b+c)) * math.Sqrt(c-(a-b)) *
		math.Sqrt(c+(a-b)) * math.Sqrt(a+(b-c))
}

func (t Triangle) Perimeter() float64 { return t.a + t.b + t.c }
func (t Triangle) Type() string       { return "Треугольник" }
func (t Triangle) String() string {
	return fmt.Sprintf("%s (стороны %.2f, %.2f, %.2f)", t.Type(), t.a, t.b, t.c)
}

type ColoredShape struct {
	Shape
	color string
}

func NewColoredShape(shape Shape, color string) *ColoredShape {
	return &ColoredShape{Shape: shape, color: color}
}

func (s *ColoredShape) SetColor(color string) {
	s.color = color
}

func (s *ColoredShape) String() string {
	return fmt.Sprintf("%s, цвет %s", s.Shape.String(), s.color)
}

func PrintShapesInfo(shapes []Shape) {
	for _, shape := range shapes {
		fmt.Printf("%s — площадь %.2f, периметр %.2f\n", shape, shape.Area(), shape.Perimeter())
	}
}

func TotalArea(shapes ...Shape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

func validDimension(value float64) bool {
	return value > 0 && !math.IsInf(value, 1)
}

func main() {
	log.SetFlags(0)

	circle, err := NewCircle(2)
	if err != nil {
		log.Fatal(err)
	}
	rectangle, err := NewRectangle(3, 4)
	if err != nil {
		log.Fatal(err)
	}
	triangle, err := NewTriangle(3, 4, 5)
	if err != nil {
		log.Fatal(err)
	}
	square, err := NewRectangle(2, 2)
	if err != nil {
		log.Fatal(err)
	}
	colored := NewColoredShape(square, "красный")
	colored.SetColor("синий")

	shapes := []Shape{circle, rectangle, triangle, colored}
	PrintShapesInfo(shapes)
	fmt.Printf("Суммарная площадь: %.2f\n", TotalArea(shapes...))
}
