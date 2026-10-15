// Лабораторная работа №3. «Циклы и вычисления».
//
// Калькулятор рядов: вычисление sin(x), cos(x), exp(x), π и e через
// бесконечные ряды с заданной точностью ε, сравнение с эталонными
// значениями из пакета math и анализ скорости сходимости.
//
// Запуск:
//
//	go run lab3.go                 // демонстрация с параметрами по умолчанию
//	go run lab3.go -x 2.5 -eps 1e-12
package main

import (
	"flag"
	"fmt"
	"math"
	"strings"
)

// maxIter — аварийный предел числа итераций, чтобы медленный ряд
// (например, Лейбница) не «завис» при очень малом ε.
const maxIter = 50_000_000

// Result — итог вычисления одного ряда.
type Result struct {
	Name      string  // название метода
	Approx    float64 // приближённое значение (сумма ряда)
	Exact     float64 // эталонное значение из пакета math
	Iter      int     // число выполненных итераций
	Converged bool    // достигнута ли точность ε до maxIter
}

// AbsErr возвращает абсолютную погрешность |приближение − точное|.
func (r Result) AbsErr() float64 { return math.Abs(r.Approx - r.Exact) }

// String реализует интерфейс fmt.Stringer.
func (r Result) String() string {
	status := "сошёлся"
	if !r.Converged {
		status = "НЕ сошёлся"
	}
	return fmt.Sprintf("%s = %.15f (точно %.15f, погрешность %.3e, итераций %d, %s)",
		r.Name, r.Approx, r.Exact, r.AbsErr(), r.Iter, status)
}

// ---------------------------------------------------------------------------
// Ряды Тейлора (Маклорена)
// ---------------------------------------------------------------------------

// maclaurin суммирует ряд Σ f⁽ⁿ⁾(0)·xⁿ/n!, где производные в нуле
// повторяются с периодом 4 и заданы массивом deriv.
//
//	sin: 0, 1, 0, −1    cos: 1, 0, −1, 0    exp: 1, 1, 1, 1
//
// Множитель xⁿ/n! считается рекуррентно (power *= x/n), без вызова
// math.Pow и без факториала, который быстро переполнился бы.
// Нулевые члены пропускаются через continue, а когда |xⁿ/n!| < ε,
// цикл прерывается через break.
func maclaurin(name string, x, eps float64, deriv [4]float64, exact float64) Result {
	sum := deriv[0] // член n = 0: f(0)·x⁰/0!
	power := 1.0    // xⁿ/n!
	n := 1
	converged := false

	for ; n <= maxIter; n++ {
		power *= x / float64(n) // обновляем до continue, иначе рекуррентность сломается

		if math.Abs(power) < eps {
			converged = true
			break // оставшиеся члены меньше требуемой точности
		}
		coef := deriv[n%4]
		if coef == 0 {
			continue // у sin и cos каждый второй член равен нулю
		}
		sum += coef * power
	}
	return Result{Name: name, Approx: sum, Exact: exact, Iter: n, Converged: converged}
}

// reduce приводит угол к промежутку [−π, π]: при больших |x| члены xⁿ/n!
// сначала огромны, и ряд теряет точность из-за ошибок округления.
func reduce(x float64) float64 { return math.Remainder(x, 2*math.Pi) }

func SinTaylor(x, eps float64) Result {
	return maclaurin("sin(x), Тейлор", reduce(x), eps, [4]float64{0, 1, 0, -1}, math.Sin(x))
}

func CosTaylor(x, eps float64) Result {
	return maclaurin("cos(x), Тейлор", reduce(x), eps, [4]float64{1, 0, -1, 0}, math.Cos(x))
}

func ExpTaylor(x, eps float64) Result {
	// Для x < 0 ряд знакочередующийся и теряет точность при сложении,
	// поэтому считаем exp(|x|) и при необходимости берём обратное значение.
	r := maclaurin("exp(x), Тейлор", math.Abs(x), eps, [4]float64{1, 1, 1, 1}, math.Exp(x))
	if x < 0 {
		r.Approx = 1 / r.Approx
	}
	return r
}

// ---------------------------------------------------------------------------
// Число π
// ---------------------------------------------------------------------------

// PiLeibniz: π = 4·(1 − 1/3 + 1/5 − 1/7 + …).
// Для знакочередующегося ряда погрешность не больше первого отброшенного
// члена, поэтому останавливаемся, когда 4/(2k+1) < ε. Сходится очень медленно:
// число итераций ≈ 2/ε.
func PiLeibniz(eps float64) Result {
	sum, sign := 0.0, 1.0
	k := 0
	converged := false
	for ; k < maxIter; k++ {
		term := 4 / float64(2*k+1)
		if term < eps {
			converged = true
			break
		}
		sum += sign * term
		sign = -sign
	}
	return Result{Name: "π, Лейбниц", Approx: sum, Exact: math.Pi, Iter: k, Converged: converged}
}

// PiNilakantha: π = 3 + 4/(2·3·4) − 4/(4·5·6) + 4/(6·7·8) − …
// Члены убывают как 1/n³, поэтому ряд сходится гораздо быстрее ряда Лейбница.
func PiNilakantha(eps float64) Result {
	sum, sign := 3.0, 1.0
	k := 1
	converged := false
	for ; k <= maxIter; k++ {
		a := float64(2 * k)
		term := 4 / (a * (a + 1) * (a + 2))
		if term < eps {
			converged = true
			break
		}
		sum += sign * term
		sign = -sign
	}
	return Result{Name: "π, Нилаканта", Approx: sum, Exact: math.Pi, Iter: k, Converged: converged}
}

// ---------------------------------------------------------------------------
// Число e
// ---------------------------------------------------------------------------

// EulerSeries: e = Σ 1/n! = 1 + 1 + 1/2! + 1/3! + …
// Член считается рекуррентно: term_n = term_{n−1} / n.
func EulerSeries(eps float64) Result {
	sum, term := 1.0, 1.0
	n := 1
	converged := false
	for ; n <= maxIter; n++ {
		term /= float64(n)
		if term < eps {
			converged = true
			break
		}
		sum += term
	}
	return Result{Name: "e, Σ 1/n!", Approx: sum, Exact: math.E, Iter: n, Converged: converged}
}

// EulerLimit: e = lim (1 + 1/n)ⁿ — для сравнения медленный способ без ряда.
// n удваивается, пока соседние приближения не станут отличаться меньше чем на ε.
func EulerLimit(eps float64) Result {
	prev := 2.0
	steps := 0
	converged := false
	for n := 2.0; steps < 60; n *= 2 {
		steps++
		cur := math.Pow(1+1/n, n)
		if math.Abs(cur-prev) < eps {
			prev = cur
			converged = true
			break
		}
		prev = cur
	}
	return Result{Name: "e, (1+1/n)ⁿ", Approx: prev, Exact: math.E, Iter: steps, Converged: converged}
}

// ---------------------------------------------------------------------------
// Вывод
// ---------------------------------------------------------------------------

// pad дополняет строку пробелами до ширины w (ширина считается в рунах,
// поэтому кириллица и символы π, ⁿ выравниваются корректно).
func pad(s string, w int) string {
	n := len([]rune(s))
	if n >= w {
		return s
	}
	return s + strings.Repeat(" ", w-n)
}

func line(left, mid, right string, widths []int) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("─", w+2)
	}
	return left + strings.Join(parts, mid) + right
}

func row(cells []string, widths []int) string {
	var b strings.Builder
	b.WriteString("│")
	for i, c := range cells {
		b.WriteString(" " + pad(c, widths[i]) + " │")
	}
	return b.String()
}

// printBox рисует таблицу с рамкой; ширина столбцов подбирается по содержимому.
func printBox(title string, header []string, rows [][]string) {
	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = len([]rune(h))
	}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], len([]rune(c)))
		}
	}

	fmt.Println("\n" + title)
	fmt.Println(line("┌", "┬", "┐", widths))
	fmt.Println(row(header, widths))
	fmt.Println(line("├", "┼", "┤", widths))
	for _, r := range rows {
		fmt.Println(row(r, widths))
	}
	fmt.Println(line("└", "┴", "┘", widths))
}

// PrintTable выводит сравнение результатов: приближённое значение,
// точное значение, погрешность и число итераций.
func PrintTable(title string, results []Result) {
	header := []string{"Метод", "Приближённое", "Точное", "Погрешность", "Итераций", "Статус"}
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		status := "✓"
		if !r.Converged {
			status = "✗ предел"
		}
		rows = append(rows, []string{
			r.Name,
			fmt.Sprintf("%.15f", r.Approx),
			fmt.Sprintf("%.15f", r.Exact),
			fmt.Sprintf("%.3e", r.AbsErr()),
			fmt.Sprintf("%d", r.Iter),
			status,
		})
	}
	printBox(title, header, rows)
}

// PrintConvergence показывает, как число итераций растёт при уменьшении ε.
func PrintConvergence(x float64) {
	type method struct {
		name string
		f    func(eps float64) Result
	}
	methods := []method{
		{"sin(x)", func(e float64) Result { return SinTaylor(x, e) }},
		{"exp(x)", func(e float64) Result { return ExpTaylor(x, e) }},
		{"e, Σ 1/n!", EulerSeries},
		{"π, Нилаканта", PiNilakantha},
		{"π, Лейбниц", PiLeibniz},
	}

	header := []string{"ε"}
	for _, m := range methods {
		header = append(header, m.name)
	}

	var rows [][]string
	for p := 2; p <= 14; p += 2 {
		eps := math.Pow(10, -float64(p))
		cells := []string{fmt.Sprintf("1e-%02d", p)}
		for _, m := range methods {
			r := m.f(eps)
			cell := fmt.Sprintf("%d", r.Iter)
			if !r.Converged {
				cell = "> " + cell
			}
			cells = append(cells, cell)
		}
		rows = append(rows, cells)
	}
	printBox(fmt.Sprintf("Число итераций до достижения точности ε (x = %g)", x), header, rows)
}

func main() {
	x := flag.Float64("x", 1.0, "аргумент для sin, cos, exp")
	eps := flag.Float64("eps", 1e-10, "требуемая точность ε")
	flag.Parse()

	if *eps <= 0 {
		fmt.Println("ε должно быть положительным")
		return
	}

	PrintTable(fmt.Sprintf("Функции через ряд Тейлора (x = %g, ε = %g)", *x, *eps), []Result{
		SinTaylor(*x, *eps),
		CosTaylor(*x, *eps),
		ExpTaylor(*x, *eps),
	})

	PrintTable(fmt.Sprintf("Константы (ε = %g)", *eps), []Result{
		PiLeibniz(*eps),
		PiNilakantha(*eps),
		EulerSeries(*eps),
		EulerLimit(*eps),
	})

	PrintConvergence(*x)

	fmt.Println("\nПример вывода через String():")
	fmt.Println(" ", SinTaylor(*x, *eps))
}
