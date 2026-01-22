package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Переделываем строку битов  в массив битов
func parseBits(s string) ([]uint8, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("пустая строка битов")
	}
	for _, r := range s {
		if r != '0' && r != '1' {
			return nil, errors.New("строка должна содержать только символы 0 и 1")
		}
	}
	bits := make([]uint8, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '1' {
			bits[i] = 1
		}
	}
	return bits, nil
}

// Считывание отводов, вводимых пользователем (от 1 до n)
func parseTaps(s string, n int) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("пустой список отводов")
	}
	parts := strings.Split(s, ",")
	taps := make([]int, 0)
	used := make(map[int]bool)

	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения отвода %q", p)
		}
		if v < 1 || v > n {
			return nil, fmt.Errorf("отвод %d вне диапазона 1..%d", v, n)
		}
		if !used[v] {
			used[v] = true
			taps = append(taps, v)
		}
	}
	if len(taps) == 0 {
		return nil, errors.New("не указано ни одного отвода")
	}
	return taps, nil
}

// Преобразование массива битов в числовое состояние регистра
func bitsToState(bits []uint8) uint64 {
	var state uint64
	n := len(bits)
	for i := 0; i < n; i++ {
		if bits[i] == 1 {
			state |= 1 << uint(n-1-i)
		}
	}
	return state
}

// Преобразование состояния регистра в строку битов длины n
func stateToBits(state uint64, n int) string {
	var b strings.Builder
	for i := n - 1; i >= 0; i-- {
		if (state>>uint(i))&1 == 1 {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}

// Формирование битовой маски отводов
// 1 - самый левый (старший разряд), n - самый правый (младший разряд)
func tapsMaskFromTaps(taps []int, n int) uint64 {
	var mask uint64
	for _, t := range taps {
		pos := uint(n - t) // переводим позицию "слева" в индекс "от младшего бита"
		mask |= 1 << pos
	}
	return mask
}

// XOR всех единичных битов
func parity(x uint64) uint8 {
	var p uint8
	for x != 0 {
		p ^= uint8(x & 1)
		x >>= 1
	}
	return p
}

// Один шаг LFSR (сдвиг вправо)
func stepLFSR(state uint64, n int, tapsMask uint64) (newState uint64, out uint8) {
	out = uint8(state & 1)               // выходной бит
	feedback := parity(state & tapsMask) // XOR от отводов
	newState = (state >> 1) | (uint64(feedback) << uint(n-1))
	return newState, out
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Генератор LFSR (регистр сдвига с линейной обратной связью)")
	fmt.Println()

	fmt.Print("Введите длину регистра n: ")
	nLine, _ := reader.ReadString('\n')
	n, err := strconv.Atoi(strings.TrimSpace(nLine))
	if err != nil || n <= 0 || n > 63 {
		fmt.Println("Ошибка: n должно быть целым числом от 1 до 63")
		return
	}

	fmt.Print("Введите начальное состояние (строка из 0 и 1 длины n): ")
	seedLine, _ := reader.ReadString('\n')
	seedBits, err := parseBits(seedLine)
	if err != nil || len(seedBits) != n {
		fmt.Println("Ошибка: неверное начальное состояние")
		return
	}

	state := bitsToState(seedBits)
	if state == 0 {
		fmt.Println("Ошибка: начальное состояние не должно быть нулевым")
		return
	}

	fmt.Print("Введите отводы (позиции 1..n через запятую): ")
	tapsLine, _ := reader.ReadString('\n')
	taps, err := parseTaps(tapsLine, n)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	tapsMask := tapsMaskFromTaps(taps, n)

	fmt.Print("Сколько шагов (бит) выполнить: ")
	kLine, _ := reader.ReadString('\n')
	k, err := strconv.Atoi(strings.TrimSpace(kLine))
	if err != nil || k <= 0 {
		fmt.Println("Ошибка: неверное количество шагов")
		return
	}

	fmt.Println()
	fmt.Println("Параметры генератора:")
	fmt.Println("n =", n)
	fmt.Println("Начальное состояние =", stateToBits(state, n))
	fmt.Println("Отводы =", taps)
	fmt.Println("Маска отводов =", stateToBits(tapsMask, n))
	fmt.Println()

	fmt.Printf("%-6s %-20s %-6s %-20s\n", "Шаг", "Состояние ДО", "Выход", "Состояние ПОСЛЕ")
	fmt.Println(strings.Repeat("-", 60))

	for i := 1; i <= k; i++ {
		before := state
		var out uint8
		state, out = stepLFSR(state, n, tapsMask)
		fmt.Printf("%-6d %-20s %-6d %-20s\n",
			i,
			stateToBits(before, n),
			out,
			stateToBits(state, n),
		)
	}

	fmt.Println()
	fmt.Printf("Максимально возможный период (если полином примитивный): 2^%d − 1\n", n)
}
