package main

import (
	"fmt"
	"log"
)

// a^e по модулю mod
func powMod(a, e, mod int64) int64 {
	a %= mod
	if a < 0 {
		a += mod
	}
	var res int64 = 1
	for e > 0 {
		if e&1 == 1 {
			res = (res * a) % mod
		}
		a = (a * a) % mod
		e >>= 1
	}
	return res
}

// Символ Лежандра (a/p)
func legendreSymbol(a, p int64) int {
	if p <= 2 || p%2 == 0 {
		log.Println("Предупреждение: p должно быть нечётным простым числом.")
	}
	a %= p
	if a == 0 {
		// Если a делится на p, символ Лежандра равен 0
		return 0
	}
	exp := (p - 1) / 2
	r := powMod(a, exp, p)
	if r == 1 {
		return 1
	}
	if r == p-1 { //то же, что -1 (mod p)
		return -1
	}
	return 0
}

// Символ Якоби (a/n)
func jacobiSymbol(a, n int64) int {
	if n <= 0 || n%2 == 0 {
		log.Println("Ошибка: n должно быть нечётным положительным числом.")
		return 0
	}
	a %= n
	if a < 0 {
		a += n
	}
	result := 1
	for a != 0 {
		for a%2 == 0 {
			a /= 2

			r := n % 8
			if r == 3 || r == 5 {
				result = -result
			}
		}
		// Теперь a нечётное

		a, n = n, a // меняем местами a и n
		if a%4 == 3 && n%4 == 3 {
			result = -result
		}
		// Сокращаем a по модулю n
		a %= n
	}
	// Если в конце n = 1, то результат текущий знак,
	// иначе символ Якоби равен 0
	if n == 1 {
		return result
	}
	return 0
}

func main() {
	var a, p int64

	fmt.Println("Вычисление символа Лежандра (a/p)")
	fmt.Print("Введите a: ")
	if _, err := fmt.Scan(&a); err != nil {
		log.Fatal("Ошибка ввода a:", err)
	}

	fmt.Print("Введите нечётное простое p: ")
	if _, err := fmt.Scan(&p); err != nil {
		log.Fatal("Ошибка ввода p:", err)
	}

	leg := legendreSymbol(a, p)
	fmt.Printf("Символ Лежандра (%d/%d) = %d\n\n", a, p, leg)

	var a2, n int64

	fmt.Println("Вычисление символа Якоби (a/n)")
	fmt.Print("Введите a: ")
	if _, err := fmt.Scan(&a2); err != nil {
		log.Fatal("Ошибка ввода a:", err)
	}

	fmt.Print("Введите нечётное положительное n: ")
	if _, err := fmt.Scan(&n); err != nil {
		log.Fatal("Ошибка ввода n:", err)
	}

	jac := jacobiSymbol(a2, n)
	fmt.Printf("Символ Якоби (%d/%d) = %d\n", a, n, jac)
}
