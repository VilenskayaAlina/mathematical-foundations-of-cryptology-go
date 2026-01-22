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
		// Если нод != 1, обратного элемента не существует
		return 0, false
	}
	// Приводим результат к положительному остатку
	return (u%m + m) % m, true
}

func main() {
	var a, m int

	fmt.Print("Введите число a: ")
	fmt.Scan(&a)

	fmt.Print("Введите модуль m: ")
	fmt.Scan(&m)

	if inv, ok := inverse(a, m); ok {
		fmt.Printf("Обратный элемент к числу %d по модулю %d равен %d\n", a, m, inv)
	} else {
		fmt.Println("Обратного элемента не существует, так как числа не взаимно просты.")
	}
}
