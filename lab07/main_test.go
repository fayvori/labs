package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestSortSearch(t *testing.T) {
	for _, c := range []struct {
		name                                       string
		input, want                                []int
		target, index, comparisons, linear, binary int
	}{
		{"normal", []int{5, 1, 3, 2}, []int{1, 2, 3, 5}, 3, 2, 6, 3, 2},
		{"single", []int{7}, []int{7}, 7, 0, 0, 1, 1},
		{"sorted", []int{1, 2, 3}, []int{1, 2, 3}, 1, 0, 2, 1, 2},
		{"reverse", []int{3, 2, 1}, []int{1, 2, 3}, 3, 2, 3, 3, 2},
		{"duplicates", []int{2, 1, 2}, []int{1, 2, 2}, 2, 1, 2, 2, 2},
		{"missing", []int{1, 2, 3}, []int{1, 2, 3}, 4, -1, 2, 3, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, n, _ := insertionSort(c.input)
			l, lc := linearSearch(got, c.target)
			b, bc := binarySearch(got, c.target)
			if !slices.Equal(got, c.want) || n != c.comparisons || l != c.index || b != c.index || lc != c.linear || bc != c.binary {
				t.Fatalf("got %v %d %d/%d %d/%d", got, n, l, lc, b, bc)
			}
		})
	}
}
func TestBadSize(t *testing.T) {
	var b bytes.Buffer
	run(strings.NewReader("0"), &b)
	if !strings.Contains(b.String(), "Ошибка размера") {
		t.Fatal(b.String())
	}
}
