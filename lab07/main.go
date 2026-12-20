package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

func insertionSort(a []int) ([]int, int, int) {
	result := slices.Clone(a)
	comparisons, moves := 0, 0
	for i := 1; i < len(result); i++ {
		v := result[i]
		j := i - 1
		for j >= 0 {
			comparisons++
			if result[j] <= v {
				break
			}
			result[j+1] = result[j]
			moves++
			j--
		}
		result[j+1] = v
	}
	return result, comparisons, moves
}

func linearSearch(a []int, target int) (int, int) {
	for i, v := range a {
		if v == target {
			return i, i + 1
		}
	}
	return -1, len(a)
}

// Один шаг — одно трёхстороннее сравнение с элементом.
func binarySearch(a []int, target int) (int, int) {
	low, high, found, count := 0, len(a)-1, -1, 0
	for low <= high {
		mid := low + (high-low)/2
		count++
		if a[mid] < target {
			low = mid + 1
		} else {
			if a[mid] == target {
				found = mid
			}
			high = mid - 1
		}
	}
	return found, count
}

func run(in io.Reader, out io.Writer) {
	var n int
	fmt.Fprint(out, "Размер массива (1–10000): ")
	if _, err := fmt.Fscan(in, &n); err != nil || n < 1 || n > 10000 {
		fmt.Fprintln(out, "Ошибка размера")
		return
	}
	a := make([]int, n)
	fmt.Fprintln(out, "Введите целые числа:")
	for i := range a {
		if _, err := fmt.Fscan(in, &a[i]); err != nil {
			fmt.Fprintln(out, "Ошибка числа")
			return
		}
	}
	var target int
	fmt.Fprint(out, "Искомое число: ")
	if _, err := fmt.Fscan(in, &target); err != nil {
		fmt.Fprintln(out, "Ошибка числа")
		return
	}
	sorted, c, m := insertionSort(a)
	expected := slices.Clone(a)
	slices.Sort(expected)
	l, lc := linearSearch(sorted, target)
	b, bc := binarySearch(sorted, target)
	fmt.Fprintf(out, "Сортировка: %v\nСравнений сортировки: %d; сдвигов: %d\nКонтроль: %t\nЛинейный поиск: индекс %d, сравнений %d\nБинарный поиск: индекс %d, сравнений %d\n", sorted, c, m, slices.Equal(sorted, expected), l, lc, b, bc)
}
func main() { run(os.Stdin, os.Stdout) }
