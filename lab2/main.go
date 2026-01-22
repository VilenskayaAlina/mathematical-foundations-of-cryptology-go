package main

import (
	"fmt"
)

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

func main() {
	var n int
	fmt.Print("Введите число n: ")
	fmt.Scan(&n)
	fmt.Printf("Простые числа до %d:\n", n)
	for i := 2; i <= n; i++ {
		if isPrimeWilson(i) {
			fmt.Print(i, " ")
		}
	}
	fmt.Println()
}
