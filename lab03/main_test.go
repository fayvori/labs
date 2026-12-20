package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestStatistics(t *testing.T) {
	for _, c := range []struct {
		name  string
		input []float64
		want  Stats
		bad   bool
	}{
		{"mixed", []float64{-2, 0, 4, 6}, Stats{-2, 6, 2, 2}, false},
		{"one", []float64{7}, Stats{7, 7, 7, 0}, false},
		{"equal", []float64{5, 5, 5, 5}, Stats{5, 5, 5, 0}, false},
		{"equal_decimal", []float64{0.1, 0.1, 0.1, 0.1, 0.1, 0.1}, Stats{0.1, 0.1, 0.1, 0}, false},
		{"negative", []float64{-4, -2}, Stats{-4, -2, -3, 1}, false},
		{"empty", nil, Stats{}, true},
		{"nonfinite", []float64{math.Inf(1)}, Stats{}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := statistics(c.input)
			if (err != nil) != c.bad || (!c.bad && got != c.want) {
				t.Fatalf("got %+v, err %v; want %+v", got, err, c.want)
			}
		})
	}
}
func TestInvalidInput(t *testing.T) {
	var b bytes.Buffer
	run(strings.NewReader("2\nq 1"), &b)
	if !strings.Contains(b.String(), "Ошибка") {
		t.Fatal(b.String())
	}
}
