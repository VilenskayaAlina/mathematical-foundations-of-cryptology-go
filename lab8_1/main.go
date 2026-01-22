package main

import (
	"fmt"
)

// НОД - для проверки взаимной простоты, Ферма
func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Проверка простоты числа
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// Быстрое возведение в степень по модулю
func modExp(a, k, m int) int {
	// по определению: mod 1 всегда 0
	if m == 1 {
		return 0
	}
	result := 1
	// приведём a к диапазону [0, m-1]
	a = ((a % m) + m) % m

	for k > 0 {
		// если k нечётное, то учитываем текущий множитель
		if k%2 == 1 {
			result = (result * a) % m
		}

		// уменьшаем степень вдвое
		k = k >> 1
		// квадратируем основание
		a = (a * a) % m
	}
	return result
}

// Расширенный алгоритм Евклида (для вычисления обратного элемента)
func extendedGCD(a, b int) (g, x, y int) {
	r0, r1 := a, b
	x0, x1 := 1, 0
	y0, y1 := 0, 1

	for r1 != 0 {
		q := r0 / r1

		r2 := r0 - q*r1
		x2 := x0 - q*x1
		y2 := y0 - q*y1

		r0, r1 = r1, r2
		x0, x1 = x1, x2
		y0, y1 = y1, y2
	}

	return r0, x0, y0
}

// Обратный элемент по модулю
func inverse(a, m int) (int, error) {
	g, u, _ := extendedGCD(a, m)
	if g != 1 {
		return 0, fmt.Errorf("обратного элемента не существует, НОД(%d, %d) = %d", a, m, g)
	}
	// приводим к положительному остатку
	return (u%m + m) % m, nil
}

// Китайская теорема об остатках
// Проверка попарной взаимной простоты модулей
func areCoprime(mods []int) bool {
	for i := 0; i < len(mods); i++ {
		for j := i + 1; j < len(mods); j++ {
			g, _, _ := extendedGCD(mods[i], mods[j])
			if g != 1 {
				return false
			}
		}
	}
	return true
}

func solveCRT(equations [][2]int) (int, int, error) {
	n := len(equations)
	// соберём модули
	mods := make([]int, n)
	for i, eq := range equations {
		mods[i] = eq[1]
	}
	// проверяем, что все модули попарно взаимно просты
	if !areCoprime(mods) {
		return 0, 0, fmt.Errorf("модули не взаимно просты")
	}
	// общий модуль
	M := 1
	for _, eq := range equations {
		M *= eq[1]
	}
	x := 0 // искомое решение
	for i, eq := range equations {
		a := eq[0]                // остаток
		m := eq[1]                // модуль
		Mi := M / m               // частичный модуль
		Ni, err := inverse(Mi, m) // обратный элемент Mi по модулю m

		if err != nil {
			return 0, 0, fmt.Errorf("ошибка для уравнения %d: %v", i+1, err)
		}
		x += a * Mi * Ni
	}
	// приводим к стандартному остатку
	x %= M
	if x < 0 {
		x += M
	}

	return x, M, nil
}

// Факторизация модуля
type factor struct {
	p int // простое
	e int // степень
}

func factorize(n int) []factor {
	var res []factor
	d := 2
	for d*d <= n {
		if n%d == 0 {
			e := 0
			for n%d == 0 {
				n /= d
				e++
			}
			res = append(res, factor{p: d, e: e})
		}
		d++
	}
	if n > 1 { // остаток — простое
		res = append(res, factor{p: n, e: 1})
	}
	return res
}

// Малая теорема Ферма
func computeResiduePrime(a, k, m int) int {
	// если не взаимно просты, то теорема Ферма неприменима
	if gcd(a, m) != 1 {
		return modExp(a, k, m)
	}
	// сокращаем показатель
	exp := k % (m - 1)
	if exp < 0 {
		exp += (m - 1)
	}
	return modExp(a, exp, m)
}

// Вычет для составного модуля
func computeResidueComposite(a, k, m int) (int, error) {
	// раскладываем m
	factors := factorize(m)
	// готовим систему сравнений
	equations := make([][2]int, len(factors))

	for i, f := range factors {
		// вычисляем модуль p^e
		mod := 1
		for j := 0; j < f.e; j++ {
			mod *= f.p
		}
		// считаем остаток a^k (mod p^e)
		r := modExp(a, k, mod)

		equations[i] = [2]int{r, mod}
	}

	x, M, err := solveCRT(equations)
	if err != nil {
		return 0, err
	}
	if M != m {
		return 0, fmt.Errorf("ошибка: произведение модулей (%d) не равно исходному m (%d)", M, m)
	}
	return x, nil
}

func main() {
	var a, k, m int
	fmt.Print("Введите основание a: ")
	fmt.Scan(&a)
	fmt.Print("Введите показатель степени k: ")
	fmt.Scan(&k)
	fmt.Print("Введите модуль m: ")
	fmt.Scan(&m)

	if m <= 0 {
		fmt.Println("Ошибка: модуль m должен быть положительным!")
		return
	}
	fmt.Printf("Модуль m = %d\n", m)

	// новая проверка простоты
	if isPrime(m) {
		fmt.Printf("Модуль %d является простым числом.\n", m)
		result := computeResiduePrime(a, k, m)
		fmt.Printf("Вычет %d^%d (mod %d) = %d \n",
			a, k, m, result)

	} else {
		fmt.Printf("Модуль %d является составным числом.\n", m)
		result, err := computeResidueComposite(a, k, m)
		if err != nil {
			fmt.Printf("Ошибка при применении китайской теоремы: %v\n", err)
			fmt.Println("Вычисляем вычет напрямую через быстрое возведение в степень.")
			result = modExp(a, k, m)
			fmt.Printf("Вычет %d^%d (mod %d) = %d\n", a, k, m, result)
			return
		}
		fmt.Printf("Вычет %d^%d (mod %d) = %d\n", a, k, m, result)
	}
}
