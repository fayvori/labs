package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestAreas(t *testing.T) {
	cases := []struct {
		name string
		f    func() (float64, error)
		want float64
		bad  bool
	}{
		{"rectangle", func() (float64, error) { return rectangleArea(3, 4) }, 12, false},
		{"circle", func() (float64, error) { return circleArea(2) }, 4 * math.Pi, false},
		{"triangle", func() (float64, error) { return triangleArea(8, 3) }, 12, false},
		{"zero", func() (float64, error) { return circleArea(0) }, 0, true},
		{"negative", func() (float64, error) { return rectangleArea(-3, 4) }, 0, true},
		{"nonfinite", func() (float64, error) { return triangleArea(math.NaN(), 3) }, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, e := c.f()
			if (e != nil) != c.bad || (!c.bad && math.Abs(a-c.want) > 1e-10) {
				t.Fatalf("%v %v", a, e)
			}
		})
	}
}
func TestMenu(t *testing.T) {
	var b bytes.Buffer
	run(strings.NewReader("9\n1\n3 4\n2\n0\n0\n"), &b)
	for _, s := range []string{"Неизвестная команда", "Площадь: 12.000000", "Ошибка:"} {
		if !strings.Contains(b.String(), s) {
			t.Fatal(b.String())
		}
	}
}
