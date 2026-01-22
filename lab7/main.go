package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Step struct {
	r int
	q int
	x int
	y int
}

func readInt(prompt string) int {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(prompt)
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка чтения. Попробуйте ещё.")
			continue
		}
		line = strings.TrimSpace(line)
		v, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Нужно ввести целое число. Повторите ввод.")
			continue
		}
		return v
	}
}

// Расширенный алгоритм Евклида
func extendedGCD(a, b int) (gcd, x, y int) {
	r0, r1 := a, b
	x0, x1 := 1, 0
	y0, y1 := 0, 1

	for r1 != 0 {
		q := r0 / r1
		r2 := r0 - q*r1
		x2 := x0 - q*x1
		y2 := y0 - q*y1

		// сдвиг
		r0, r1 = r1, r2
		x0, x1 = x1, x2
		y0, y1 = y1, y2
	}

	return r0, x0, y0
}

// Вычисляем обратный элемент по модулю
func inverse(a, m int) (int, error) {
	gcd, u, _ := extendedGCD(a, m)
	if gcd != 1 {
		return 0, fmt.Errorf("обратного элемента не существует, НОД(%d, %d) = %d", a, m, gcd)
	}
	// Приводим результат к положительному остатку
	return (u%m + m) % m, nil
}

// Функция для проверки взаимной простоты модулей
func areCoprime(mods []int) bool {
	for i := 0; i < len(mods); i++ {
		for j := i + 1; j < len(mods); j++ {
			gcd, _, _ := extendedGCD(mods[i], mods[j])
			if gcd != 1 {
				return false
			}
		}
	}
	return true
}

// Функция для решения системы сравнений китайской теоремой об остатках
func solveCRT(equations [][2]int) (int, int, error) {
	n := len(equations)

	// Извлекаем модули для проверки взаимной простоты
	mods := make([]int, n)
	for i, eq := range equations {
		mods[i] = eq[1]
	}

	// Проверяем, что модули взаимно просты
	if !areCoprime(mods) {
		return 0, 0, fmt.Errorf("модули не являются взаимно простыми")
	}

	// Вычисляем полный модуль M
	M := 1
	for _, eq := range equations {
		M *= eq[1]
	}

	// Вычисляем решение по формуле
	x := 0
	for i, eq := range equations {
		a, m := eq[0], eq[1]
		Mi := M / m

		// Находим обратный элемент Ni для Mi по модулю m
		Ni, err := inverse(Mi, m)
		if err != nil {
			return 0, 0, fmt.Errorf("ошибка для уравнения %d: %v", i+1, err)
		}

		x += a * Mi * Ni
	}

	// Приводим решение к каноническому виду
	x = x % M
	if x < 0 {
		x += M
	}

	return x, M, nil
}

func main() {

	n := readInt("Введите количество уравнений в системе: ")

	if n < 1 {
		fmt.Println("Ошибка: количество уравнений должно быть положительным!")
		return
	}

	// Ввод уравнений
	equations := make([][2]int, n)
	fmt.Println("\nВведите уравнения x ≡ a (mod m)\n(a и m для каждого уравнения):")

	for i := 0; i < n; i++ {
		fmt.Printf("\nУравнение %d:\n", i+1)
		a := readInt("  Введите a: ")
		m := readInt("  Введите m: ")

		if m <= 0 {
			fmt.Println("Ошибка: модуль должен быть положительным!")
			return
		}

		// Приводим a к диапазону [0, m-1]
		a = a % m
		if a < 0 {
			a += m
		}

		equations[i] = [2]int{a, m}
	}

	fmt.Println("\nВведенная система сравнений:")
	for _, eq := range equations {
		fmt.Printf("x ≡ %d (mod %d)\n", eq[0], eq[1])
	}

	solution, modulus, err := solveCRT(equations)

	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		return
	}

	fmt.Printf("Решение: x ≡ %d (mod %d)\n", solution, modulus)

}
