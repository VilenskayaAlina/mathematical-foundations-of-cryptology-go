package main

import (
	"fmt"
	"sort"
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

// Поиск всех делителей числа m
func divisors(m int) []int {
	var ds []int
	for d := 1; d <= m; d++ {
		if m%d == 0 {
			ds = append(ds, d)
		}
	}
	return ds
}

// 1. АДДИТИВНАЯ ГРУППА (Z_m, +)
// Подгруппа в (Z_m, +)
func additiveSubgroup(d, m int) []int {
	size := m / d
	h := make([]int, size)
	val := 0
	for i := 0; i < size; i++ {
		h[i] = val
		val = (val + d) % m
	}
	// уже отсортированы
	return h
}

// Смежные классы по подгруппе H в (Z_m, +)
// Классы вида: a + H, где a ∈ Z_m
func additiveCosets(H []int, m int) [][]int {
	used := make([]bool, m) // помечаем, какие элементы уже попали в какой-то класс
	var cosets [][]int

	for a := 0; a < m; a++ {
		if used[a] {
			continue
		}
		// строим смежный класс a + H
		coset := make([]int, len(H))
		for i, h := range H {
			x := (a + h) % m
			coset[i] = x
		}
		// помечаем элементы класса как использованные
		for _, x := range coset {
			used[x] = true
		}
		sort.Ints(coset)
		cosets = append(cosets, coset)
	}
	return cosets
}

// 2. МУЛЬТИПЛИКАТИВНАЯ ГРУППА (Z_m^*, *)
// Поиск всех обратимых элементов (единиц) по модулю m
func multiplicativeUnits(m int) []int {
	var units []int
	for a := 1; a < m; a++ {
		if gcd(a, m) == 1 {
			units = append(units, a)
		}
	}
	return units
}

// Подгруппа в (Z_m^*, *), порождённая ОДНИМ элементом g.
func multiplicativeSubgroupFromOneGenerator(generator, m int) []int {
	set := make(map[int]bool)
	var elems []int

	x := 1 % m
	for {
		if set[x] {
			break
		}
		set[x] = true
		elems = append(elems, x)
		x = (x * generator) % m
	}

	sort.Ints(elems)
	return elems
}

// Подгруппа в (Z_m^*, *), порождённая набором gens.
func multiplicativeSubgroupFromGenerators(gens []int, m int) []int {
	set := make(map[int]bool)
	set[1%m] = true

	changed := true
	for changed {
		changed = false
		// копию ключей делаем, чтобы не итерироваться по растущей map во время добавления
		currentElems := make([]int, 0, len(set))
		for x := range set {
			currentElems = append(currentElems, x)
		}
		for _, x := range currentElems {
			for _, g := range gens {
				y := (x * g) % m
				if !set[y] {
					set[y] = true
					changed = true
				}
			}
		}
	}

	elems := make([]int, 0, len(set))
	for x := range set {
		elems = append(elems, x)
	}
	sort.Ints(elems)
	return elems
}

// Смежные классы по подгруппе H в (Z_m^*, *)
// Классы вида: aH = {a*h (mod m) | h ∈ H}, где a ∈ Z_m^*
func multiplicativeCosets(H []int, units []int, m int) [][]int {
	used := make(map[int]bool) // какие элементы уже попали в какой-то класс
	var cosets [][]int

	for _, a := range units {
		if used[a] {
			continue
		}
		var coset []int
		for _, h := range H {
			x := (a * h) % m
			coset = append(coset, x)
		}
		for _, x := range coset {
			used[x] = true
		}
		sort.Ints(coset)
		cosets = append(cosets, coset)
	}

	return cosets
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

	// 1. Аддитивная группа (Z_m, +)
	fmt.Printf("\nАддитивная группа (Z_%d, +)\n", m)
	fmt.Println("Подгруппы и их смежные классы:")

	ds := divisors(m)
	// Для каждого делителя d строим подгруппу H_d
	for _, d := range ds {
		H := additiveSubgroup(d, m)

		fmt.Printf("\nПодгруппа, порождённая элементом [%d]: H = {", d)
		for i, x := range H {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%d", x)
		}
		fmt.Println("}")

		// Смежные классы по H
		cosets := additiveCosets(H, m)
		fmt.Println("Смежные классы (a + H):")
		for i, c := range cosets {
			fmt.Printf("Класс %d: {", i+1)
			for j, x := range c {
				if j > 0 {
					fmt.Print(", ")
				}
				fmt.Printf("%d", x)
			}
			fmt.Println("}")
		}
	}

	// 2. Мультипликативная группа (Z_m^*, *)
	fmt.Printf("\nМультипликативная группа (Z_%d^*, *)\n", m)

	units := multiplicativeUnits(m)
	if len(units) == 0 {
		fmt.Println("В Z_m^* нет элементов (нет чисел 1..m-1, взаимно простых с m).")
		return
	}

	fmt.Print("Обратимые элементы (единицы) по модулю m: {")
	for i, u := range units {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d", u)
	}
	fmt.Println("}")

	// Поиск подгрупп в (Z_m^*, *):
	subgroupMap := make(map[string]bool)
	var subgroups [][]int

	n := len(units)
	threshold := 12

	if n <= threshold {
		// ПОЛНЫЙ перебор: все подмножества единиц как возможные множества образующих эл-тов
		// сначала явно добавим тривиальную подгруппу {1}
		trivial := []int{1 % m}
		keyTrivial := fmt.Sprint(trivial)
		subgroupMap[keyTrivial] = true
		subgroups = append(subgroups, trivial)

		// перебор всех непустых подмножеств как наборов образующих элементов
		for mask := 1; mask < (1 << n); mask++ {
			var gens []int
			for i := 0; i < n; i++ {
				if mask&(1<<i) != 0 {
					gens = append(gens, units[i])
				}
			}
			H := multiplicativeSubgroupFromGenerators(gens, m)
			key := fmt.Sprint(H)
			if !subgroupMap[key] {
				subgroupMap[key] = true
				subgroups = append(subgroups, H)
			}
		}
	} else {
		// Только циклические подгруппы <a> (иначе 2^n будет слишком большим)
		for _, a := range units {
			H := multiplicativeSubgroupFromOneGenerator(a, m)
			key := fmt.Sprint(H)
			if !subgroupMap[key] {
				subgroupMap[key] = true
				subgroups = append(subgroups, H)
			}
		}
	}

	fmt.Println("\nПодгруппы и их смежные классы в (Z_m^*, *):")
	for idx, H := range subgroups {
		fmt.Printf("\nПодгруппа %d: H = {", idx+1)
		for i, x := range H {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%d", x)
		}
		fmt.Println("}")

		cosets := multiplicativeCosets(H, units, m)
		fmt.Println("Смежные классы (aH):")
		for i, c := range cosets {
			fmt.Printf("Класс %d: {", i+1)
			for j, x := range c {
				if j > 0 {
					fmt.Print(", ")
				}
				fmt.Printf("%d", x)
			}
			fmt.Println("}")
		}
	}
}
