package main

import (
	"fmt"
	"log"
	"math"
)

// Product represents a product and its unit price.
type Product struct {
	Name  string
	Price float64
}

// String implements the fmt.Stringer interface for Product.
func (p Product) String() string {
	return fmt.Sprintf("%s — %.2f руб.", p.Name, p.Price)
}

// OrderItem represents a product and its quantity.
type OrderItem struct {
	Product  Product
	Quantity int
}

// Order contains a list of order items.
type Order struct {
	Items []OrderItem
}

// Subtotal calculates the order price before applying modifiers.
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

		if !validPrice(total) {
			return 0, fmt.Errorf("переполнение суммы заказа")
		}
	}

	return total, nil
}

// Total calculates the final price using the specified modifier.
// A nil modifier leaves the subtotal unchanged.
func (o Order) Total(modifier PriceModifier) (float64, error) {
	total, err := o.Subtotal()
	if err != nil {
		return 0, err
	}

	if modifier != nil {
		total = modifier(total)
	}

	if !validPrice(total) {
		return 0, fmt.Errorf("модификатор вернул некорректную сумму")
	}

	return total, nil
}

// String implements the fmt.Stringer interface for Order.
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

// PriceModifier represents a function that changes a price.
type PriceModifier func(float64) float64

// validPrice checks that a value is finite and nonnegative.
func validPrice(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

// WithDiscount creates a price modifier that applies a percentage discount.
// It panics if percent is not finite or is outside [0, 100].
func WithDiscount(percent float64) PriceModifier {
	if !validPrice(percent) || percent > 100 {
		panic("discount must be between 0 and 100")
	}

	return func(price float64) float64 {
		return price * (1 - percent/100)
	}
}

// WithTax creates a price modifier that applies a percentage tax.
// It panics if rate is negative or not finite.
func WithTax(rate float64) PriceModifier {
	if !validPrice(rate) {
		panic("tax rate must be finite and nonnegative")
	}

	return func(price float64) float64 {
		return price * (1 + rate/100)
	}
}

// WithRounding creates a modifier that rounds to a given number of decimal places.
// It panics if precision is outside [0, 6].
func WithRounding(precision int) PriceModifier {
	if precision < 0 || precision > 6 {
		panic("precision must be between 0 and 6")
	}

	factor := math.Pow10(precision)

	return func(price float64) float64 {
		return math.Round(price*factor) / factor
	}
}

// WithMinimumPrice creates a modifier that enforces a minimum price.
// It panics if minPrice is negative or not finite.
func WithMinimumPrice(minPrice float64) PriceModifier {
	if !validPrice(minPrice) {
		panic("minimum price must be finite and nonnegative")
	}

	return func(price float64) float64 {
		return math.Max(price, minPrice)
	}
}

// CombineModifiers combines modifiers and applies them from left to right.
// An empty chain returns the original price. Nil elements cause a panic.
func CombineModifiers(modifiers ...PriceModifier) PriceModifier {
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

	// Create a chain of price modifiers.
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

	// Demonstrate that modifier order affects the result.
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

	// The anonymous function captures the bonus variable.
	bonus := 30.0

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

	// Each call creates a closure with its own counter.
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
