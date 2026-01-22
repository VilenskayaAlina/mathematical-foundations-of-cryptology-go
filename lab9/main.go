package main

import (
	"fmt"
	"sort"
)

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Критерий Вильсона(лаб2)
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

// Является ли число g первообразным корнем по модулю n
func isPrimitiveRoot(g, n int) bool {
	if gcd(g, n) != 1 {
		return false
	}
	eyler := Eyler{m: n}
	phi := eyler.result()

	for i := 1; i*i <= phi; i++ {
		if phi%i == 0 {
			divisors := []int{i}
			if i != phi/i {
				divisors = append(divisors, phi/i)
			}

			for _, d := range divisors {
				if d == phi {
					continue
				}
				if modExp(g, d, n) == 1 {
					return false
				}
			}
		}
	}

	return true
}

// Поиск всех первообразных корней по модулю n
func findPrimitiveRoots(n int) []int {
	if n <= 1 {
		return []int{}
	}

	var roots []int

	for g := 1; g < n; g++ {
		if gcd(g, n) == 1 && isPrimitiveRoot(g, n) {
			roots = append(roots, g)
		}
	}

	sort.Ints(roots)
	return roots
}

// Формирование приведенной системы вычетов
func generateReducedResidueSystem(g, n int) []int {
	if !isPrimitiveRoot(g, n) {
		return []int{}
	}

	eyler := Eyler{m: n}
	phi := eyler.result()

	var system []int

	current := 1
	for i := 0; i < phi; i++ {
		system = append(system, current)
		current = (current * g) % n
	}

	return system
}

func main() {
	var n int
	fmt.Print("Введите модуль n: ")
	fmt.Scan(&n)
	if n <= 1 {
		fmt.Println("Модуль должен быть больше 1")
		return
	}

	roots := findPrimitiveRoots(n)

	if len(roots) == 0 {
		fmt.Printf("Для модуля %d первообразные корни не найдены\n", n)
		return
	}

	fmt.Printf("\nПервообразные корни по модулю %d:\n", n)
	for _, root := range roots {
		fmt.Printf("%d ", root)
	}
	fmt.Printf("\n\n")
	
	for _, root := range roots {
		system := generateReducedResidueSystem(root, n)
		fmt.Printf("Приведенная система вычетов для корня %d:\n", root)
		fmt.Printf("%v\n\n", system)
	}
}
