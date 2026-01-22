package main

import (
	"fmt"
)

// критерий Вильсона(лаб2)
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

func (e *Eyler) result() int {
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

func main() {
	var m int
	fmt.Println("Введите число m: ")
	fmt.Scan(&m)

	e := Eyler{m: m}
	fmt.Printf("Функция Эйлера для %d = %d\n", m, e.result())

}
