package main

import (
	"fmt"
)

func extendedGCD(a, b int) (int, int, int) {
	if b == 0 {
		return a, 1, 0
	}
	gcd, u1, v1 := extendedGCD(b, a%b)
	u := v1
	v := u1 - (a/b)*v1
	return gcd, u, v
}

func inverse(a, m int) (int, bool) {
	gcd, u, _ := extendedGCD(a, m)
	if gcd != 1 {
		return 0, false
	}
	return (u%m + m) % m, true
}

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

func main() {
	var a, b, m int

	fmt.Print("Введите a: ")
	fmt.Scan(&a)
	fmt.Print("Введите b: ")
	fmt.Scan(&b)
	fmt.Print("Введите m: ")
	fmt.Scan(&m)
	fmt.Printf("%d * x сравнимо с %d по mod %d \n", a, b, m)

	solutions := solveCongruence(a, b, m)
	if len(solutions) == 0 {
		fmt.Println("Решений нет")
	} else {
		for i, x := range solutions {
			fmt.Printf("x%d = %d + %d*k, k - целое\n", i, x, m)
		}
	}
}
