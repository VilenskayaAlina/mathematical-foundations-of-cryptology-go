package main

import (
	"fmt"
	"math"
	"os"
)

// Точка на эллиптической кривой
type ECPoint struct {
	x int64
	y int64
}

// Если на бесконечности
var infinityPoint = ECPoint{-1, -1}

// Возвращаем остаток по модулю p
func modInt(value, p int64) int64 {
	res := value % p
	if res < 0 {
		res += p
	}
	return res
}

// Расширенный алгоритм Евклида
func extendedGCD(a, b int64) (int64, int64, int64) {
	if b == 0 {
		return a, 1, 0
	}
	g, x1, y1 := extendedGCD(b, a%b)
	x := y1
	y := x1 - (a/b)*y1
	return g, x, y
}

// Вычисляем обратный элемент к value по модулю p
func inverseMod(value, p int64) int64 {
	value = modInt(value, p)
	g, x, _ := extendedGCD(value, p)
	if g != 1 && g != -1 {
		return -1 // обратного нет
	}
	return modInt(x, p)
}

// Проверка простоты
func isPrimeInt(n int64) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	limit := int64(math.Sqrt(float64(n)))
	for d := int64(3); d <= limit; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

// Проверяем невырожденность кривой:
func isCurveNonSingular(p, a, b int64) bool {
	discriminant := modInt(4*a*a*a+27*b*b, p)
	return discriminant != 0
}

// Сложение точек эллиптической кривой над F_p
func addPoints(p, a, b int64, P, Q ECPoint) ECPoint {
	// работа с точкой на бесконечности
	if P == infinityPoint {
		return Q
	}
	if Q == infinityPoint {
		return P
	}
	x1, y1 := P.x, P.y
	x2, y2 := Q.x, Q.y

	// вертикальная прямая: P + Q = O
	if x1 == x2 && (y1 != y2 || y1 == 0) {
		return infinityPoint
	}
	var lambda int64
	// случай удвоения точки
	if x1 == x2 && y1 == y2 {
		if y1 == 0 {
			return infinityPoint
		}
		// лямбда = (3x1^2 + a) / (2y1) mod p
		numerator := modInt(3*x1*x1+a, p)
		denominator := modInt(2*y1, p)
		inv := inverseMod(denominator, p)
		if inv == -1 {
			return infinityPoint
		}
		lambda = modInt(numerator*inv, p)
	} else {
		// сложение разных точек
		// лямбда = (y2 - y1) / (x2 - x1) mod p
		numerator := modInt(y2-y1, p)
		denominator := modInt(x2-x1, p)
		inv := inverseMod(denominator, p)
		if inv == -1 {
			return infinityPoint
		}
		lambda = modInt(numerator*inv, p)
	}

	// координаты результата
	x3 := modInt(lambda*lambda-x1-x2, p)
	y3 := modInt(lambda*(x1-x3)-y1, p)
	return ECPoint{x3, y3}
}

// Список всех точек на кривой над F_p, включая точку на бесконечности
func enumeratePointsOnCurve(p, a, b int64) []ECPoint {
	points := make([]ECPoint, 0)
	points = append(points, infinityPoint) // добавляем точку на бесконечности

	for x := int64(0); x < p; x++ {
		right := modInt(x*x*x+a*x+b, p)
		for y := int64(0); y < p; y++ {
			if modInt(y*y, p) == right {
				points = append(points, ECPoint{x, y})
			}
		}
	}
	return points
}

// Проверяем, лежит ли точка на кривой (или это точка на бесконечности)
func pointBelongsToCurve(p, a, b int64, P ECPoint) bool {
	if P == infinityPoint {
		return true
	}
	left := modInt(P.y*P.y, p)
	right := modInt(P.x*P.x*P.x+a*P.x+b, p)
	return left == right
}

// Порядок точки P: минимальное n > 0 такое, что nP = O
func pointOrder(p, a, b int64, P ECPoint) int64 {
	if P == infinityPoint {
		return 1
	}
	current := P
	order := int64(1)

	for current != infinityPoint {
		current = addPoints(p, a, b, current, P)
		order++
		//защита от зацикливания
		if order > p*3 {
			break
		}
	}
	return order
}

func main() {
	fmt.Println("Исследование эллиптической кривой над F_p")
	fmt.Println("Форма кривой:  y^2 = x^3 + a x + b (mod p)")
	fmt.Println()

	// Ввод параметров кривой
	var primeP, coeffA, coeffB int64
	fmt.Println("Введите параметры p, a, b (p — простое > 3).")
	fmt.Print("p a b: ")
	_, err := fmt.Fscan(os.Stdin, &primeP, &coeffA, &coeffB)
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}
	if !isPrimeInt(primeP) || primeP <= 3 {
		fmt.Println("Ошибка: p должно быть простым числом и строго больше 3.")
		return
	}
	coeffA = modInt(coeffA, primeP)
	coeffB = modInt(coeffB, primeP)

	// Проверка невырожденности
	if !isCurveNonSingular(primeP, coeffA, coeffB) {
		fmt.Println("\nКривая вырождена: 4a^3 + 27b^2 ≡ 0 (mod p).")
		fmt.Println("Для такой кривой нельзя корректно определять группу точек эллиптической кривой.")
		return
	}

	fmt.Println("\nЗадана кривая:")
	fmt.Printf("E: y^2 = x^3 + %d x + %d (mod %d)\n", coeffA, coeffB, primeP)

	// Поиск всех точек над F_p
	fmt.Println("\n[1] Перебор всех точек кривой над F_p ...")
	allPoints := enumeratePointsOnCurve(primeP, coeffA, coeffB)
	groupOrder := int64(len(allPoints))
	fmt.Printf("Число точек на E(F_%d), включая точку бесконечности: %d\n", primeP, groupOrder)

	// Ввод точки P
	fmt.Println("\n[2] Ввод точки P на кривой.")
	fmt.Println("Если нужна точка на бесконечности, введите координаты: -1 -1")
	fmt.Print("x_P y_P: ")

	var xInput, yInput int64
	_, err = fmt.Fscan(os.Stdin, &xInput, &yInput)
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}

	var P ECPoint
	if xInput == -1 && yInput == -1 {
		P = infinityPoint
	} else {
		P = ECPoint{modInt(xInput, primeP), modInt(yInput, primeP)}
	}

	// Проверка принадлежности точки
	if !pointBelongsToCurve(primeP, coeffA, coeffB, P) {
		fmt.Println("\nТочка P не лежит на заданной кривой.")
		if P != infinityPoint {
			left := modInt(P.y*P.y, primeP)
			right := modInt(P.x*P.x*P.x+coeffA*P.x+coeffB, primeP)
			fmt.Printf("Проверка: y^2 (mod p) = %d, x^3 + a x + b (mod p) = %d\n", left, right)
		}
		return
	}

	// Порядок точки
	fmt.Println("\n[3] Вычисление порядка точки P.")
	var ordP int64
	if P == infinityPoint {
		ordP = 1
		fmt.Println("P - точка на бесконечности, её порядок равен 1.")
	} else {
		ordP = pointOrder(primeP, coeffA, coeffB, P)
		fmt.Printf("Порядок точки P = (%d, %d): %d\n", P.x, P.y, ordP)
	}

	// Вывод всех точек
	fmt.Println("\n[4] Список всех точек кривой над F_p:")
	for _, pt := range allPoints {
		if pt == infinityPoint {
			fmt.Println("  O (точка на бесконечности)")
		} else {
			fmt.Printf("  (%d, %d)\n", pt.x, pt.y)
		}
	}
	fmt.Printf("Итого точек (включая O): %d\n", groupOrder)

	// Порядок над расширением F_{p^r}
	fmt.Println("\n[5] Порядок кривой над расширением поля F_{p^r}.")
	fmt.Print("Введите степень расширения r (целое число, r >= 1): ")

	var extDegree int64
	_, err = fmt.Fscan(os.Stdin, &extDegree)
	if err != nil {
		fmt.Println("Ошибка ввода:", err)
		return
	}
	if extDegree < 1 {
		fmt.Println("r должно быть >= 1.")
		return
	}

	if extDegree == 1 {
		fmt.Printf("\n#E(F_%d^%d) = #E(F_%d) = %d\n", primeP, extDegree, primeP, groupOrder)
		return
	}

	// След Фробениуса: t = p + 1 - #E(F_p)
	trace := primeP + 1 - groupOrder
	fmt.Printf("\nСлед Фробениуса t для F_%d: t = %d + 1 - %d = %d\n", primeP, primeP, groupOrder, trace)

	// p^r
	pToR := int64(1)
	for i := int64(0); i < extDegree; i++ {
		pToR *= primeP
	}

	// Характеристический полином: T^2 - tT + p
	charDisc := trace*trace - 4*primeP
	fmt.Printf("Характеристический полином: T^2 - %d T + %d\n", trace, primeP)

	var curveOrderExt int64

	if charDisc < 0 {
		// Комплексные корни
		sqrtP := math.Sqrt(float64(primeP))
		cosArg := float64(trace) / (2.0 * sqrtP)
		if cosArg > 1 {
			cosArg = 1
		}
		if cosArg < -1 {
			cosArg = -1
		}
		theta := math.Acos(cosArg)

		alphaPlusBetaPower := 2.0 * math.Pow(sqrtP, float64(extDegree)) * math.Cos(float64(extDegree)*theta)
		curveOrderExt = pToR + 1 - int64(math.Round(alphaPlusBetaPower))

		fmt.Println("\nКорни характеристического полинома комплексные.")
		fmt.Printf("theta ≈ %.10f (радиан)\n", theta)
	} else {
		// Действительные корни
		sqrtDisc := math.Sqrt(float64(charDisc))
		alpha := (float64(trace) + sqrtDisc) / 2.0
		beta := (float64(trace) - sqrtDisc) / 2.0

		alphaPow := math.Pow(alpha, float64(extDegree))
		betaPow := math.Pow(beta, float64(extDegree))
		curveOrderExt = pToR + 1 - int64(math.Round(alphaPow+betaPow))

		fmt.Println("\nКорни характеристического полинома действительные.")
		fmt.Printf("alpha ≈ %.10f\n", alpha)
		fmt.Printf("beta  ≈ %.10f\n", beta)
	}

	fmt.Printf("\nОценка порядка #E(F_%d^%d) по формуле Вейля: %d\n", primeP, extDegree, curveOrderExt)

	// Теорема Хассе для проверки
	hasseLower := pToR + 1 - 2*int64(math.Sqrt(float64(pToR)))
	hasseUpper := pToR + 1 + 2*int64(math.Sqrt(float64(pToR)))
	fmt.Printf("Границы Хассе: %d <= #E(F_%d^%d) <= %d\n", hasseLower, primeP, extDegree, hasseUpper)
}
