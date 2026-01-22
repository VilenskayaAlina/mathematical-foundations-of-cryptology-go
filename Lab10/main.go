package main

import (
	"fmt"
)

// Функции из предыдущих заданий
// Критерий Вильсона
func isPrimeWilson(p int) bool {
	if p < 2 {
		return false
	}
	factMod := 1
	for i := 2; i <= p-1; i++ {
		factMod = (factMod * i) % p
	}
	return factMod == p-1
}

// Получение списка простых чисел до m
func getPrimesUpTo(m int) []int {
	var primes []int
	for i := 2; i <= m; i++ {
		if isPrimeWilson(i) {
			primes = append(primes, i)
		}
	}
	return primes
}

type Eyler struct {
	m int
}

// Разложение числа m на простые множители
func (e *Eyler) decomp() []int {
	primes := getPrimesUpTo(e.m)
	n := e.m
	var factors []int

	for n > 1 {
		for _, p := range primes {
			if n%p == 0 {
				factors = append(factors, p)
				n /= p
				break
			}
		}
	}
	return factors
}

// Подсчет количества повторений элемента
func counter(arr []int, val int) int {
	count := 0
	for _, v := range arr {
		if v == val {
			count++
		}
	}
	return count
}

// Уникальные элементы списка
func unique(arr []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, v := range arr {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Возведение в степень
func pow(base, exp int) int {
	res := 1
	for i := 0; i < exp; i++ {
		res *= base
	}
	return res
}

// Вычисление функции Эйлера
func (e *Eyler) result() int {
	if e.m == 1 {
		return 1
	}
	decomp := e.decomp()
	if len(decomp) == 0 {
		return 0
	}

	first := unique(decomp)
	res := 1
	for _, p := range first {
		count := counter(decomp, p)
		res *= (pow(p, count) - pow(p, count-1))
	}
	return res
}

// Расширенный алгоритм Евклида
func extendedGCD(a, b int) (int, int, int) {
	if b == 0 {
		return a, 1, 0
	}
	gcd, u1, v1 := extendedGCD(b, a%b)
	u := v1
	v := u1 - (a/b)*v1
	return gcd, u, v
}

// Обратный элемент по модулю
func inverse(a, m int) (int, bool) {
	gcd, u, _ := extendedGCD(a, m)
	if gcd != 1 {
		return 0, false
	}
	return (u%m + m) % m, true
}

// Решение линейного сравнения
func solveCongruence(a, b, m int) []int {
	a = a % m
	b = b % m
	d, _, _ := extendedGCD(a, m)
	solutions := []int{}

	if d == 1 {
		// Если a и m взаимно простые, просто находим обратный элемент
		aInv, _ := inverse(a, m)
		x := (b * aInv) % m
		solutions = append(solutions, x)
	} else {
		// Если d > 1
		if b%d != 0 {
			// решений нет
			return solutions
		}
		a1 := a / d
		b1 := b / d
		m1 := m / d
		aInv, _ := inverse(a1, m1)
		x0 := (b1 * aInv) % m1

		for i := 0; i < d; i++ {
			x := (x0 + i*m1) % m
			if x < 0 {
				x += m
			}
			solutions = append(solutions, x)
		}
	}

	return solutions
}

// Функция для решения a^x ≡ b (mod m)
func solveExponentCongruence(a, b, m int) []int {
	// Проверяем простоту модуля
	if isPrimeWilson(m) {
		return solveExponentCongruencePrime(a, b, m)
	}
	return solveExponentCongruenceComposite(a, b, m)
}

// Решение для простого модуля
func solveExponentCongruencePrime(a, b, p int) []int {
	var solutions []int
	a = a % p
	b = b % p

	if a == 0 {
		if b == 0 {
			for x := 1; x < p; x++ {
				solutions = append(solutions, x)
			}
		}
		return solutions
	}

	if b == 0 {
		return solutions //нет решений
	}

	for x := 0; x < p-1; x++ {
		if modExp(a, x, p) == b {
			solutions = append(solutions, x)
		}
	}

	return solutions
}

// Решение для составного модуля
func solveExponentCongruenceComposite(a, b, m int) []int {
	var solutions []int
	a = a % m
	b = b % m

	if a == 0 {
		if b == 0 {
			for x := 1; x < m; x++ {
				solutions = append(solutions, x)
			}
		}
		return solutions
	}

	if b == 0 {
		return solutions //нет решений
	}

	for x := 0; x < m; x++ {
		if modExp(a, x, m) == b {
			solutions = append(solutions, x)
		}
	}

	return solutions
}

// Функция для решения x^a ≡ b (mod m)
func solveBaseCongruence(a, b, m int) []int {
	var solutions []int

	b = b % m

	for x := 0; x < m; x++ {
		if modExp(x, a, m) == b {
			solutions = append(solutions, x)
		}
	}

	return solutions
}

// Быстрое возведение в степень по модулю
func modExp(base, exponent, modulus int) int {
	if modulus == 1 {
		return 0
	}

	result := 1
	base = base % modulus

	for exponent > 0 {
		if exponent%2 == 1 {
			result = (result * base) % modulus
		}
		exponent = exponent >> 1
		base = (base * base) % modulus
	}
	return result
}

func main() {
	var choice int
	fmt.Println("Выберите тип сравнения:")
	fmt.Println("1. a^x ≡ b (mod m) - x в степени")
	fmt.Println("2. x^a ≡ b (mod m) - x в основании")
	fmt.Print("Ваш выбор: ")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		var a, b, m int
		fmt.Print("Введите a: ")
		fmt.Scan(&a)
		fmt.Print("Введите b: ")
		fmt.Scan(&b)
		fmt.Print("Введите m: ")
		fmt.Scan(&m)

		fmt.Printf("Сравнение: %d^x ≡ %d (mod %d)\n", a, b, m)

		solutions := solveExponentCongruence(a, b, m)

		if len(solutions) == 0 {
			fmt.Println("Решений нет")
		} else {
			fmt.Printf("Всего решений: %d\n", len(solutions))
			for i, x := range solutions {
				fmt.Printf("x%d = %d\n", i+1, x)
			}
		}

	case 2:
		var a, b, m int
		fmt.Print("Введите a (показатель степени): ")
		fmt.Scan(&a)
		fmt.Print("Введите b: ")
		fmt.Scan(&b)
		fmt.Print("Введите m: ")
		fmt.Scan(&m)

		fmt.Printf("Сравнение: x^%d ≡ %d (mod %d)\n", a, b, m)

		solutions := solveBaseCongruence(a, b, m)

		if len(solutions) == 0 {
			fmt.Println("Решений нет")
		} else {
			fmt.Printf("Всего решений: %d\n", len(solutions))
			for i, x := range solutions {
				fmt.Printf("x%d = %d\n", i+1, x)
			}
		}

	default:
		fmt.Println("Неверный выбор")
	}
}
