package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

func positive(values ...float64) bool {
	for _, v := range values {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func checkedArea(area float64) (float64, error) {
	if math.IsInf(area, 0) || area <= 0 {
		return 0, fmt.Errorf("площадь за пределами допустимых значений")
	}
	return area, nil
}

func rectangleArea(w, h float64) (float64, error) {
	if !positive(w, h) {
		return 0, fmt.Errorf("стороны должны быть положительными конечными числами")
	}
	return checkedArea(w * h)
}

func circleArea(r float64) (float64, error) {
	if !positive(r) {
		return 0, fmt.Errorf("радиус должен быть положительным")
	}
	return checkedArea(math.Pi * r * r)
}

func triangleArea(base, height float64) (float64, error) {
	if !positive(base, height) {
		return 0, fmt.Errorf("основание и высота должны быть положительными")
	}
	return checkedArea(base / 2 * height)
}

func run(in io.Reader, out io.Writer) {
	for {
		fmt.Fprint(out, "1 — прямоугольник, 2 — круг, 3 — треугольник, 0 — выход: ")
		var choice string
		if _, err := fmt.Fscan(in, &choice); err != nil || choice == "0" {
			return
		}
		var a, b, area float64
		var err error
		switch choice {
		case "1", "3":
			fmt.Fprint(out, "Введите две величины (стороны или основание и высоту): ")
			if _, err = fmt.Fscan(in, &a, &b); err != nil {
				fmt.Fprintln(out, "Ошибка ввода чисел")
				return
			}
			if choice == "1" {
				area, err = rectangleArea(a, b)
			} else {
				area, err = triangleArea(a, b)
			}
		case "2":
			fmt.Fprint(out, "Радиус: ")
			if _, err = fmt.Fscan(in, &a); err != nil {
				fmt.Fprintln(out, "Ошибка ввода числа")
				return
			}
			area, err = circleArea(a)
		default:
			fmt.Fprintln(out, "Неизвестная команда")
			continue
		}
		if err != nil {
			fmt.Fprintln(out, "Ошибка:", err)
		} else {
			fmt.Fprintf(out, "Площадь: %.6f\n", area)
		}
	}
}

func main() { run(os.Stdin, os.Stdout) }
