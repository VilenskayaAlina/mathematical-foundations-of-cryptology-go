package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func mod(x, p int) int {
	r := x % p
	if r < 0 {
		r += p
	}
	return r
}

func invMod(a, p int) int {
	a = mod(a, p)
	if a == 0 {
		panic("нет обратного элемента к 0")
	}
	for x := 1; x < p; x++ {
		if mod(a*x, p) == 1 {
			return x
		}
	}
	panic("обратный элемент не найден (p не простое?)")
}

// Многочлены
// poly[i] = коэффициент при x^i (от младшего к старшему)
func trim(poly []int) []int {
	i := len(poly) - 1
	for i >= 0 && poly[i] == 0 {
		i--
	}
	if i < 0 {
		return []int{}
	}
	return poly[:i+1]
}

func deg(poly []int) int {
	poly = trim(poly)
	if len(poly) == 0 {
		return -1
	}
	return len(poly) - 1
}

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
		res[i] = mod(ai+bi, p)
	}
	return trim(res)
}

func subPoly(a, b []int, p int) []int {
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
		res[i] = mod(ai-bi, p)
	}
	return trim(res)
}

func scalarMulPoly(poly []int, c, p int) []int {
	c = mod(c, p)
	if c == 0 || len(poly) == 0 {
		return []int{}
	}
	res := make([]int, len(poly))
	for i := range poly {
		res[i] = mod(poly[i]*c, p)
	}
	return trim(res)
}

func mulPoly(a, b []int, p int) []int {
	if len(a) == 0 || len(b) == 0 {
		return []int{}
	}
	res := make([]int, len(a)+len(b)-1)
	for i := range a {
		for j := range b {
			res[i+j] = mod(res[i+j]+a[i]*b[j], p)
		}
	}
	return trim(res)
}

// Деление столбиком:
func divPoly(f, g []int, p int) (q, r []int) {
	f = trim(f)
	g = trim(g)
	if len(g) == 0 {
		panic("деление на нулевой многочлен")
	}

	rem := make([]int, len(f))
	copy(rem, f)
	quo := []int{}

	degG := deg(g)
	lcG := g[degG]
	invLcG := invMod(lcG, p)

	for len(rem) > 0 && deg(rem) >= degG {
		degR := deg(rem)
		shift := degR - degG

		coeff := mod(rem[degR]*invLcG, p)
		if len(quo) < shift+1 {
			tmp := make([]int, shift+1)
			copy(tmp, quo)
			quo = tmp
		}
		quo[shift] = mod(quo[shift]+coeff, p)
		for i := 0; i <= degG; i++ {
			rem[i+shift] = mod(rem[i+shift]-coeff*g[i], p)
		}
		rem = trim(rem)
	}
	return trim(quo), trim(rem)
}

// Строковый вывод многочлена
func polyToString(poly []int, p int) string {
	poly = trim(poly)
	if len(poly) == 0 {
		return "0"
	}
	var parts []string
	for i := len(poly) - 1; i >= 0; i-- {
		c := mod(poly[i], p)
		if c == 0 {
			continue
		}
		var part string
		switch i {
		case 0:
			part = fmt.Sprintf("%d", c)
		case 1:
			if c == 1 {
				part = "x"
			} else {
				part = fmt.Sprintf("%d*x", c)
			}
		default:
			if c == 1 {
				part = fmt.Sprintf("x^%d", i)
			} else {
				part = fmt.Sprintf("%d*x^%d", c, i)
			}
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return "0"
	}
	return strings.Join(parts, " + ")
}

var reader = bufio.NewReader(os.Stdin)

func readInt(prompt string) int {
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
			fmt.Println("Нужно ввести целое число.")
			continue
		}
		return v
	}
}

func isPrimeSmall(p int) bool {
	if p < 2 {
		return false
	}
	for d := 2; d*d <= p; d++ {
		if p%d == 0 {
			return false
		}
	}
	return true
}

// Пользователь вводит степень и потом коэффициенты от старшего к свободному
func readPoly(p int, name string) []int {
	for {
		degVal := readInt("Введите степень многочлена " + name + ": ")
		if degVal < 0 {
			fmt.Println("Степень не может быть отрицательной.")
			continue
		}
		fmt.Printf("Введите %d коэффициентов (от старшего к свободному) через пробел для %s:\n", degVal+1, name)

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка чтения. Попробуйте ещё.")
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			fmt.Println("Пустой ввод. Попробуйте ещё.")
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != degVal+1 {
			fmt.Println("Количество коэффициентов не совпадает со степенью. Попробуйте ещё.")
			continue
		}

		coeffHighToLow := make([]int, degVal+1)
		ok := true
		for i, s := range parts {
			v, err := strconv.Atoi(s)
			if err != nil {
				fmt.Println("Все коэффициенты должны быть целыми.")
				ok = false
				break
			}
			coeffHighToLow[i] = mod(v, p)
		}
		if !ok {
			continue
		}
		// внутренняя форма: от свободного к старшему
		coeffLowToHigh := make([]int, len(coeffHighToLow))
		for i := 0; i < len(coeffHighToLow); i++ {
			coeffLowToHigh[i] = coeffHighToLow[len(coeffHighToLow)-1-i]
		}
		return trim(coeffLowToHigh)
	}
}

// Расширенный алгоритм Евклида
type Step struct {
	r []int
	q []int
	s []int
	t []int
}

func extendedGCDPoly(A, B []int, p int) (d, U, V []int, steps []Step) {
	A = trim(A)
	B = trim(B)

	r0 := make([]int, len(A))
	copy(r0, A)
	r1 := make([]int, len(B))
	copy(r1, B)

	s0 := []int{1} // 1
	s1 := []int{}  // 0
	t0 := []int{}  // 0
	t1 := []int{1} // 1

	steps = append(steps, Step{r: r0, q: nil, s: s0, t: t0})
	steps = append(steps, Step{r: r1, q: nil, s: s1, t: t1})

	for len(r1) != 0 {
		q, r2 := divPoly(r0, r1, p)
		s2 := subPoly(s0, mulPoly(q, s1, p), p)
		t2 := subPoly(t0, mulPoly(q, t1, p), p)

		steps = append(steps, Step{r: r2, q: q, s: s2, t: t2})
		r0, r1 = r1, r2
		s0, s1 = s1, s2
		t0, t1 = t1, t2
	}
	d = trim(r0)
	U = trim(s0)
	V = trim(t0)
	// нормируем НОД к приведённому виду
	if len(d) != 0 {
		lc := d[deg(d)]
		inv := invMod(lc, p)
		d = scalarMulPoly(d, inv, p)
		U = scalarMulPoly(U, inv, p)
		V = scalarMulPoly(V, inv, p)
	}

	return
}

func main() {
	fmt.Println("Расширенный алгоритм Евклида для многочленов над GF(p), 2 <= p <= 7")
	p := readInt("Введите p (2...7): ")
	if p < 2 || p > 7 || !isPrimeSmall(p) {
		fmt.Println("p должно быть простым числом из {2,3,5,7}.")
		return
	}

	A := readPoly(p, "A(x)")
	B := readPoly(p, "B(x)")

	fmt.Println("\nA(x) =", polyToString(A, p))
	fmt.Println("B(x) =", polyToString(B, p))

	d, U, V, steps := extendedGCDPoly(A, B, p)

	// Таблица шагов
	fmt.Println("\nТаблица шагов расширенного алгоритма Евклида:")
	fmt.Printf("%-3s | %-25s | %-25s | %-25s | %-25s\n",
		"i", "r_i(x) (остаток)", "q_i(x) (частное)", "s_i(x)", "t_i(x)")
	fmt.Println(strings.Repeat("-", 120))

	for i, st := range steps {
		rStr := polyToString(st.r, p)
		sStr := polyToString(st.s, p)
		tStr := polyToString(st.t, p)
		qStr := "*"
		if i >= 2 && st.q != nil && len(st.q) > 0 {
			qStr = polyToString(st.q, p)
		}
		fmt.Printf("%-3d | %-25s | %-25s | %-25s | %-25s\n",
			i, rStr, qStr, sStr, tStr)
	}

	fmt.Println("\nНОД d(x) =", polyToString(d, p))
	fmt.Println("U(x) =", polyToString(U, p))
	fmt.Println("V(x) =", polyToString(V, p))

	// Проверка A*U + B*V = d
	check := addPoly(mulPoly(A, U, p), mulPoly(B, V, p), p)
	fmt.Println("Проверка A(x)*U(x) + B(x)*V(x) =", polyToString(check, p))
}
