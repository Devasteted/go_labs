package main

import (
	"fmt"
	"log"
	"math"
)

// Product хранит название товара и его цену за единицу.
type Product struct {
	Name  string
	Price float64
}

// String реализует fmt.Stringer и выводит цену товара с двумя знаками после запятой.
func (p Product) String() string {
	return fmt.Sprintf("%s — %.2f руб.", p.Name, p.Price)
}

// OrderItem связывает товар с его количеством в заказе.
type OrderItem struct {
	Product  Product
	Quantity int
}

// Order хранит список позиций заказа.
type Order struct {
	Items []OrderItem
}

// Subtotal проверяет позиции и складывает их стоимость до применения модификаторов.
func (o Order) Subtotal() (float64, error) {
	total := 0.0

	for i, item := range o.Items {
		if !validPrice(item.Product.Price) {
			return 0, fmt.Errorf(
				"позиция %d: цена должна быть конечной и неотрицательной",
				i+1,
			)
		}

		if item.Quantity <= 0 {
			return 0, fmt.Errorf(
				"позиция %d: количество должно быть положительным",
				i+1,
			)
		}

		total += item.Product.Price * float64(item.Quantity)

		// Даже при допустимых ценах умножение или сложение может дать бесконечность.
		if !validPrice(total) {
			return 0, fmt.Errorf("переполнение суммы заказа")
		}
	}

	return total, nil
}

// Total применяет модификатор к сумме заказа и проверяет результат.
func (o Order) Total(modifier PriceModifier) (float64, error) {
	total, err := o.Subtotal()
	if err != nil {
		return 0, err
	}

	// Если модификатор не задан, итог равен исходной сумме.
	if modifier != nil {
		total = modifier(total)
	}

	if !validPrice(total) {
		return 0, fmt.Errorf("модификатор вернул некорректную сумму")
	}

	return total, nil
}

// String реализует fmt.Stringer и выводит число позиций и сумму до применения модификаторов.
func (o Order) String() string {
	total, err := o.Subtotal()
	if err != nil {
		return fmt.Sprintf("Некорректный заказ: %v", err)
	}

	return fmt.Sprintf(
		"Заказ: позиций %d, сумма %.2f руб.",
		len(o.Items),
		total,
	)
}

// PriceModifier принимает текущую сумму и возвращает изменённую.
type PriceModifier func(float64) float64

// validPrice допускает только конечные неотрицательные значения.
func validPrice(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

// WithDiscount создаёт функцию, которая уменьшает сумму на заданный процент.
// Скидка должна быть конечным числом от 0 до 100, иначе возникает panic.
func WithDiscount(percent float64) PriceModifier {
	if !validPrice(percent) || percent > 100 {
		panic("discount must be between 0 and 100")
	}

	return func(price float64) float64 {
		return price * (1 - percent/100)
	}
}

// WithTax создаёт функцию, которая увеличивает сумму на заданный процент.
// Ставка должна быть конечной и неотрицательной, иначе возникает panic.
func WithTax(rate float64) PriceModifier {
	if !validPrice(rate) {
		panic("tax rate must be finite and nonnegative")
	}

	return func(price float64) float64 {
		return price * (1 + rate/100)
	}
}

// WithRounding создаёт функцию округления до заданного числа знаков после запятой.
// Допустимая точность от 0 до 6 знаков, иначе возникает panic.
func WithRounding(precision int) PriceModifier {
	if precision < 0 || precision > 6 {
		panic("precision must be between 0 and 6")
	}

	factor := math.Pow10(precision)

	return func(price float64) float64 {
		// Сдвигаем запятую, округляем до целого и возвращаем исходный масштаб.
		return math.Round(price*factor) / factor
	}
}

// WithMinimumPrice создаёт функцию, которая повышает сумму до минимума при необходимости.
// Минимум должен быть конечным и неотрицательным, иначе возникает panic.
func WithMinimumPrice(minPrice float64) PriceModifier {
	if !validPrice(minPrice) {
		panic("minimum price must be finite and nonnegative")
	}

	return func(price float64) float64 {
		return math.Max(price, minPrice)
	}
}

// CombineModifiers применяет функции по порядку, передавая результат каждой следующей.
// Пустая цепочка возвращает исходную сумму. Модификатор nil вызывает panic.
func CombineModifiers(modifiers ...PriceModifier) PriceModifier {
	// Копируем срез, чтобы последующие изменения исходного списка не влияли на цепочку.
	chain := append([]PriceModifier(nil), modifiers...)

	for _, modifier := range chain {
		if modifier == nil {
			panic("modifier must not be nil")
		}
	}

	return func(price float64) float64 {
		for _, modifier := range chain {
			price = modifier(price)
		}

		return price
	}
}

func main() {
	order := Order{
		Items: []OrderItem{
			{
				Product: Product{
					Name:  "Тетрадь",
					Price: 120,
				},
				Quantity: 3,
			},
			{
				Product: Product{
					Name:  "Ручка",
					Price: 80,
				},
				Quantity: 2,
			},
		},
	}

	fmt.Println("Состав заказа:")

	for _, item := range order.Items {
		fmt.Printf("%v × %d\n", item.Product, item.Quantity)
	}

	fmt.Println(order)
	fmt.Println()

	// Применяем скидку, налог, минимальную цену и округление в этом порядке.
	chain := CombineModifiers(
		WithDiscount(10),
		WithTax(20),
		WithMinimumPrice(500),
		WithRounding(2),
	)

	total, err := order.Total(chain)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Расчёт стоимости:")
	fmt.Println("Скидка: 10%")
	fmt.Println("Налог: 20%")
	fmt.Println("Минимальная цена: 500 руб.")

	fmt.Printf("Итоговая сумма: %.2f руб.\n", total)
	fmt.Println()

	// На одной цене сравниваем результаты двух порядков применения функций.
	first := CombineModifiers(
		WithDiscount(50),
		WithMinimumPrice(80),
	)

	second := CombineModifiers(
		WithMinimumPrice(80),
		WithDiscount(50),
	)

	fmt.Println("Проверка порядка модификаторов для цены 100 руб.:")
	fmt.Printf("Сначала скидка, затем минимум: %.2f руб.\n", first(100))
	fmt.Printf("Сначала минимум, затем скидка: %.2f руб.\n", second(100))
	fmt.Println()

	bonus := 30.0

	// Замыкание захватывает переменную bonus и при каждом вызове берёт её текущее значение.
	withBonus := PriceModifier(func(price float64) float64 {
		if price < bonus {
			return 0
		}

		return price - bonus
	})

	fmt.Println("Пример анонимной функции и захвата переменной:")
	fmt.Printf("Бонус 30 руб.: %.2f руб.\n", withBonus(total))

	bonus = 50

	fmt.Printf("Бонус изменён на 50 руб.: %.2f руб.\n", withBonus(total))
	fmt.Println()

	// Каждый вызов newCounter создаёт отдельную переменную count для своего счётчика.
	newCounter := func() func() int {
		count := 0

		return func() int {
			count++
			return count
		}
	}

	counterA := newCounter()
	counterB := newCounter()

	fmt.Println("Пример независимых замыканий:")
	fmt.Printf("Счётчик A: %d\n", counterA())
	fmt.Printf("Счётчик A: %d\n", counterA())
	fmt.Printf("Счётчик B: %d\n", counterB())
}
