package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// В Go роль базового полиморфного типа выполняет интерфейс,
// а общее состояние хранится во встроенной структуре EmployeeData.
type Employee interface {
	Name() string
	MonthlyPay() float64
}
type EmployeeData struct{ name string }

func (e EmployeeData) Name() string { return e.name }

type HourlyEmployee struct {
	EmployeeData
	rate, hours float64
}

func (e HourlyEmployee) MonthlyPay() float64 { return e.rate * e.hours }

type SalariedEmployee struct {
	EmployeeData
	salary float64
}

func (e SalariedEmployee) MonthlyPay() float64 { return e.salary }

func valid(v float64) bool { return v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0) }
func newHourly(name string, rate, hours float64) (Employee, error) {
	name = strings.TrimSpace(name)
	if name == "" || !valid(rate) || !valid(hours) || !valid(rate*hours) {
		return nil, fmt.Errorf("некорректные данные почасового сотрудника")
	}
	return HourlyEmployee{EmployeeData{name}, rate, hours}, nil
}
func newSalaried(name string, salary float64) (Employee, error) {
	name = strings.TrimSpace(name)
	if name == "" || !valid(salary) {
		return nil, fmt.Errorf("некорректные данные штатного сотрудника")
	}
	return SalariedEmployee{EmployeeData{name}, salary}, nil
}
func totalPay(employees []Employee) float64 {
	total := 0.0
	for _, e := range employees {
		total += e.MonthlyPay()
	}
	return total
}

func run(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	read := func(prompt string) (string, bool) {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return "", false
		}
		return strings.TrimSpace(scanner.Text()), true
	}
	var employees []Employee
	for {
		cmd, ok := read("1 — почасовой, 2 — оклад, 3 — отчёт, 0 — выход: ")
		if !ok || cmd == "0" {
			return
		}
		if cmd == "3" {
			for _, e := range employees {
				fmt.Fprintf(out, "%s: %.2f\n", e.Name(), e.MonthlyPay())
			}
			fmt.Fprintf(out, "Всего сотрудников: %d\nСуммарная оплата: %.2f\n", len(employees), totalPay(employees))
			continue
		}
		if cmd != "1" && cmd != "2" {
			fmt.Fprintln(out, "Неизвестная команда")
			continue
		}
		text, ok := read("Имя;ставка;часы (или имя;оклад): ")
		if !ok {
			return
		}
		parts := strings.Split(text, ";")
		var e Employee
		var err error
		if cmd == "1" && len(parts) == 3 {
			rate, e1 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			hours, e2 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
			if e1 != nil || e2 != nil {
				fmt.Fprintln(out, "Ошибка чисел")
				continue
			}
			e, err = newHourly(parts[0], rate, hours)
		} else if cmd == "2" && len(parts) == 2 {
			salary, e1 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			if e1 != nil {
				fmt.Fprintln(out, "Ошибка числа")
				continue
			}
			e, err = newSalaried(parts[0], salary)
		} else {
			fmt.Fprintln(out, "Ошибка формата")
			continue
		}
		if err != nil {
			fmt.Fprintln(out, "Ошибка:", err)
			continue
		}
		employees = append(employees, e)
	}
}
func main() { run(os.Stdin, os.Stdout) }
