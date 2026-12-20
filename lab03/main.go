package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

type Stats struct {
	Min, Max, Mean float64
	Above          int
}

func statistics(nums []float64) (Stats, error) {
	if len(nums) == 0 {
		return Stats{}, fmt.Errorf("пустой массив")
	}
	s := Stats{Min: nums[0], Max: nums[0]}
	// Деление перед суммированием снижает риск переполнения.
	for _, x := range nums {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return Stats{}, fmt.Errorf("числа должны быть конечными")
		}
		if x < s.Min {
			s.Min = x
		}
		if x > s.Max {
			s.Max = x
		}
		s.Mean += x / float64(len(nums))
	}
	if s.Min == s.Max {
		s.Mean = s.Min
	}
	if math.IsInf(s.Mean, 0) {
		return Stats{}, fmt.Errorf("переполнение среднего")
	}
	for _, x := range nums {
		if x > s.Mean {
			s.Above++
		}
	}
	return s, nil
}

func run(in io.Reader, out io.Writer) {
	var n int
	fmt.Fprint(out, "Количество элементов (1–100000): ")
	if _, err := fmt.Fscan(in, &n); err != nil || n < 1 || n > 100000 {
		fmt.Fprintln(out, "Ошибка: неверный размер")
		return
	}
	a := make([]float64, n)
	fmt.Fprintln(out, "Введите числа через пробел:")
	for i := range a {
		if _, err := fmt.Fscan(in, &a[i]); err != nil {
			fmt.Fprintln(out, "Ошибка: неверное число")
			return
		}
	}
	s, err := statistics(a)
	if err != nil {
		fmt.Fprintln(out, "Ошибка:", err)
		return
	}
	fmt.Fprintf(out, "Минимум: %g\nМаксимум: %g\nСреднее: %g\nВыше среднего: %d\n", s.Min, s.Max, s.Mean, s.Above)
}

func main() { run(os.Stdin, os.Stdout) }
