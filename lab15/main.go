package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Возвращаем a по модулю p в диапазоне [0, p)
func modInt(a, p int) int {
	a %= p
	if a < 0 {
		a += p
	}
	return a
}

// Возвращаем степень многочлена
func degree(poly []int) int {
	for i := len(poly) - 1; i >= 0; i-- {
		if poly[i] != 0 {
			return i
		}
	}
	return -1
}

// Удаляем ведущие нули
func normalize(poly []int) []int {
	d := degree(poly)
	if d == -1 {
		return []int{}
	}
	return poly[:d+1]
}

// Сложение многочленов по модулю p
func addPoly(a, b []int, p int) []int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	res := make([]int, n)
	for i := 0; i < n; i++ {
		ai, bi := 0, 0
		if i < len(a) {
			ai = a[i]
		}
		if i < len(b) {
			bi = b[i]
		}
		res[i] = modInt(ai+bi, p)
	}
	return normalize(res)
}

// Умножение многочленов по модулю p
func mulPoly(a, b []int, p int) []int {
	if degree(a) == -1 || degree(b) == -1 {
		return []int{}
	}
	res := make([]int, len(a)+len(b)-1)
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			res[i+j] = modInt(res[i+j]+a[i]*b[j], p)
		}
	}
	return normalize(res)
}

// Обратный элемент к a по модулю p (p-простое)
func modInverse(a, p int) int {
	a = modInt(a, p)
	if a == 0 {
		panic("нет обратного для 0")
	}
	for x := 1; x < p; x++ {
		if modInt(a*x, p) == 1 {
			return x
		}
	}
	panic("обратный элемент не найден")
}

// Остаток от деления poly на mod по модулю p
func modPoly(poly, mod []int, p int) []int {
	mod = normalize(mod)
	if degree(mod) == -1 {
		panic("деление на нулевой многочлен")
	}
	res := make([]int, len(poly))
	copy(res, poly)
	res = normalize(res)

	dMod := degree(mod)
	leadMod := mod[dMod]
	invLeadMod := modInverse(leadMod, p)

	for degree(res) >= dMod {
		dRes := degree(res)
		leadRes := res[dRes]
		factor := modInt(leadRes*invLeadMod, p)
		diffDeg := dRes - dMod

		// res -= factor * x^{diffDeg} * mod
		for i := 0; i <= dMod; i++ {
			res[i+diffDeg] = modInt(res[i+diffDeg]-factor*mod[i], p)
		}
		res = normalize(res)
	}
	return res
}

// Целочисленное возведение в степень
func intPow(a, b int) int {
	res := 1
	for b > 0 {
		if b&1 == 1 {
			res *= a
		}
		a *= a
		b >>= 1
	}
	return res
}

// Проверка неприводимости многочлена g по модулю p
// делим g на все нетривиальные делители меньшей степени.
func isIrreducible(g []int, p int) bool {
	g = normalize(g)
	n := degree(g)
	if n <= 0 {
		// константы и нулевой не считаем
		return false
	}
	if n == 1 {
		// линейные многочлены всегда неприводимы
		return true
	}

	// пробуем делить на все многочлены степени от 1 до n-1
	for k := 1; k <= n-1; k++ {
		// количество возможных наборов коэффициентов длины k+1 (по модулю p)
		total := intPow(p, k+1)
		for mask := 0; mask < total; mask++ {
			coeff := make([]int, k+1)
			tmp := mask
			for i := 0; i <= k; i++ {
				coeff[i] = tmp % p
				tmp /= p
			}
			// убираем ведущие нули, тогда degree даст настоящую степень
			coeff = normalize(coeff)
			if degree(coeff) != k {
				continue
			}

			rem := modPoly(g, coeff, p)
			if degree(rem) == -1 {
				return false
			}
		}
	}
	return true
}

// Из номера элемента (0..p^n-1) делаем многочлен степени < n через базу p
func indexToPoly(idx, n, p int) []int {
	coeff := make([]int, n)
	for i := 0; i < n; i++ {
		coeff[i] = idx % p
		idx /= p
	}
	return normalize(coeff)
}

// Из многочлена степени < n делаем номер (по базе p)
func polyToIndex(poly []int, n, p int) int {
	poly = normalize(poly)
	res := 0
	base := 1
	for i := 0; i < n; i++ {
		c := 0
		if i < len(poly) {
			c = modInt(poly[i], p)
		}
		res += c * base
		base *= p
	}
	return res
}

// Читаемое представление многочлена
func polyToString(poly []int, p int) string {
	poly = normalize(poly)
	if degree(poly) == -1 {
		return "0"
	}
	var parts []string
	for i := len(poly) - 1; i >= 0; i-- {
		c := modInt(poly[i], p)
		if c == 0 {
			continue
		}
		var term string
		// коэффициент
		if i == 0 {
			term = fmt.Sprintf("%d", c)
		} else {
			if c == 1 {
				term = "x"
			} else {
				term = fmt.Sprintf("%d*x", c)
			}
			if i > 1 {
				term += fmt.Sprintf("^%d", i)
			}
		}
		parts = append(parts, term)
	}
	if len(parts) == 0 {
		return "0"
	}
	return strings.Join(parts, " + ")
}

// Выводим таблицу Кэли по номерам элементов
func printTable(name string, table [][]int) {
	fmt.Println(name)
	size := len(table)

	// заголовок
	fmt.Printf("    ")
	for j := 0; j < size; j++ {
		fmt.Printf("%3d", j)
	}
	fmt.Println()
	fmt.Printf("   %s\n", strings.Repeat("---", size+1))

	for i := 0; i < size; i++ {
		fmt.Printf("%3d|", i)
		for j := 0; j < size; j++ {
			fmt.Printf("%3d", table[i][j])
		}
		fmt.Println()
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)

	fmt.Println("Построение поля GF(p)[x]/(g(x)) и таблиц Кэли для + и *.")
	fmt.Println("Коэффициенты многочленов задаются по модулю p.")

	var p int
	fmt.Print("Введите простое p (2..7): ")
	_, err := fmt.Fscan(in, &p)
	if err != nil {
		fmt.Println("Ошибка ввода p:", err)
		return
	}
	if p < 2 || p > 7 {
		fmt.Println("p должно быть целым числом от 2 до 7.")
		return
	}

	var deg int
	fmt.Print("Введите степень многочлена g(x): ")
	_, err = fmt.Fscan(in, &deg)
	if err != nil {
		fmt.Println("Ошибка ввода степени:", err)
		return
	}
	if deg < 1 {
		fmt.Println("Степень многочлена должна быть >= 1.")
		return
	}

	g := make([]int, deg+1)
	fmt.Printf("Введите %d коэффициентов g(x) по модулю %d, от свободного члена до коэффициента при x^%d:\n",
		deg+1, p, deg)

	for i := 0; i <= deg; i++ {
		_, err = fmt.Fscan(in, &g[i])
		if err != nil {
			fmt.Println("Ошибка ввода коэффициента:", err)
			return
		}
		g[i] = modInt(g[i], p)
	}

	if degree(g) != deg {
		fmt.Println("Старший коэффициент не должен быть равен 0.")
		return
	}

	// Выводим введённый многочлен
	fmt.Println("\nВведённый многочлен g(x):")
	fmt.Println("g(x) =", polyToString(g, p))

	fmt.Println("\nПроверяем, что g(x) неприводим над GF(p)...")
	if !isIrreducible(g, p) {
		fmt.Println("Многочлен g(x) приводим над GF(p). Выберите другой многочлен.")
		return
	}
	fmt.Println("Многочлен g(x) неприводим над GF(p). Можно строить поле.")

	n := deg
	size := intPow(p, n)
	if size > 256 {
		fmt.Printf("Размер поля p^n = %d. Таблицы Кэли будут размером %d x %d, что слишком много для вывода.\n",
			size, size, size)
		fmt.Println("Уменьшите степень многочлена или выберите меньшее p.")
		return
	}

	// Перечень элементов поля как многочлены степени < n
	elements := make([][]int, size)
	for i := 0; i < size; i++ {
		elements[i] = indexToPoly(i, n, p)
	}

	fmt.Println("\nПеречень элементов поля (номер -> многочлен):")
	for i := 0; i < size; i++ {
		fmt.Printf("%3d -> %s\n", i, polyToString(elements[i], p))
	}

	// Таблицы Кэли
	addTable := make([][]int, size)
	mulTable := make([][]int, size)

	for i := 0; i < size; i++ {
		addRow := make([]int, size)
		mulRow := make([]int, size)
		for j := 0; j < size; j++ {
			// сложение — просто по коэффициентам
			sum := addPoly(elements[i], elements[j], p)
			addRow[j] = polyToIndex(sum, n, p)

			// умножение — через многочлены с последующим делением по модулю g(x)
			prod := mulPoly(elements[i], elements[j], p)
			prodMod := modPoly(prod, g, p)
			mulRow[j] = polyToIndex(prodMod, n, p)
		}
		addTable[i] = addRow
		mulTable[i] = mulRow
	}

	fmt.Println()
	printTable("Таблица Кэли для сложения (+) (номера элементов):", addTable)
	fmt.Println()
	printTable("Таблица Кэли для умножения (*) (номера элементов):", mulTable)
}
