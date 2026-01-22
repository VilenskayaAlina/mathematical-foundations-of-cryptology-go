package main

import (
	"fmt"
)

// НОД
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// Нахождение порядка элемента a в аддитивной группе (Z_m, +)
func additiveOrder(a, m int) int {
	if a == 0 {
		return 1
	}
	d := gcd(a, m)
	return m / d
}

// Нахождение порядка элемента a в мультипликативной группе (Z_m^*, *)
func multiplicativeOrder(a, m, groupOrder int) int {
	current := 1 % m
	for k := 1; k <= groupOrder; k++ {
		current = (current * a) % m
		if current == 1 {
			return k
		}
	}
	// Теоретически до сюда не должны дойти, если a взаимно просто с m.
	return -1
}

func main() {
	var m int

	fmt.Print("Введите m (натуральное число): ")
	_, err := fmt.Scan(&m)
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}

	if m <= 0 {
		fmt.Println("m должно быть положительным целым числом.")
		return
	}

	// 1. Порядки в аддитивной группе Z_m+
	fmt.Println("\nПорядки элементов в аддитивной группе (Z_m, +):")
	for a := 0; a < m; a++ {
		o := additiveOrder(a, m)
		fmt.Printf("Элемент [%d]  ->  порядок = %d\n", a, o)
	}

	// Поиск образующих элементов в (Z_m, +).
	additiveGenerators := []int{}
	for a := 0; a < m; a++ {
		if additiveOrder(a, m) == m {
			additiveGenerators = append(additiveGenerators, a)
		}
	}

	fmt.Println("\nОбразующие элементы аддитивной группы (Z_m, +):")
	if len(additiveGenerators) == 0 {
		fmt.Println("Образующих элементов не найдено.")
	} else {
		fmt.Print("Элементы порядка m: ")
		for i, g := range additiveGenerators {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("[%d]", g)
		}
		fmt.Println()
	}

	// 2. Порядки в мультипликативной группе Z_m*
	fmt.Println("\nПорядки элементов в мультипликативной группе (Z_m^*, *):")

	// Сначала найдём все обратимые элементы (единицы) по модулю m.
	units := []int{}
	for a := 1; a < m; a++ {
		if gcd(a, m) == 1 {
			units = append(units, a)
		}
	}

	if len(units) == 0 {
		fmt.Println("В Z_m^* нет элементов (нет чисел 1..m-1, взаимно простых с m).")
		return
	}
	groupOrder := len(units) // |Z_m^*|

	// Вывод порядков для всех элементов из Z_m^*
	for _, a := range units {
		o := multiplicativeOrder(a, m, groupOrder)
		if o == -1 {
			fmt.Printf("Ошибка.\n")
		} else {
			fmt.Printf("Элемент [%d]  ->  порядок = %d\n", a, o)
		}
	}

	// Поиск образующих элементов в (Z_m^*, *)
	multiplicativeGenerators := []int{}
	for _, a := range units {
		o := multiplicativeOrder(a, m, groupOrder)
		if o == groupOrder {
			multiplicativeGenerators = append(multiplicativeGenerators, a)
		}
	}

	fmt.Println("\nОбразующие элементы мультипликативной группы (Z_m^*, *):")
	if len(multiplicativeGenerators) == 0 {
		fmt.Printf("Группа Z_%d^* не является циклической (нет элементов порядка %d).\n", m, groupOrder)
	} else {
		fmt.Printf("Группа Z_%d^* циклическая. Элементы порядка %d: ", m, groupOrder)
		for i, g := range multiplicativeGenerators {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("[%d]", g)
		}
		fmt.Println()
	}
}
