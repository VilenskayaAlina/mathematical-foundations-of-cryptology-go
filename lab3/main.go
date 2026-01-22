package main

import (
	"fmt"
)

// Функция gcd вычисляет наибольший общий делитель (НОД) двух чисел
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Функция phi вычисляет значение функции Эйлера φ(n)
// Считает количество чисел от 1 до n, которые взаимно просты с n
func phi(n int) int {
	count := 0
	for i := 1; i <= n; i++ {
		if gcd(i, n) == 1 {
			count++
		}
	}
	return count
}

func main() {
	var n int

	// Просим пользователя ввести число
	fmt.Print("Введите целое число n: ")
	fmt.Scan(&n)

	// Проверяем, что число положительное
	if n <= 0 {
		fmt.Println("Число должно быть положительным!")
		return
	}

	// Вычисляем и выводим значение функции Эйлера
	fmt.Printf("φ(%d) = %d\n", n, phi(n))
}
