package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestEmployees(t *testing.T) {
	t.Run("hourly", func(t *testing.T) {
		e, err := newHourly("Анна", 500, 160)
		if err != nil || e.MonthlyPay() != 80000 || e.Name() != "Анна" {
			t.Fatal(e, err)
		}
	})
	t.Run("salary", func(t *testing.T) {
		e, err := newSalaried("Борис", 70000)
		if err != nil || e.MonthlyPay() != 70000 {
			t.Fatal(e, err)
		}
	})
	t.Run("polymorphic", func(t *testing.T) {
		a, _ := newHourly("А", 100, 10)
		b, _ := newSalaried("Б", 2000)
		if totalPay([]Employee{a, b}) != 3000 {
			t.Fatal("wrong total")
		}
	})
	t.Run("zero", func(t *testing.T) {
		e, err := newHourly("А", 100, 0)
		if err != nil || e.MonthlyPay() != 0 || totalPay(nil) != 0 {
			t.Fatal(e, err)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		if _, e := newHourly("А", 100, -1); e == nil {
			t.Fatal("expected rejection")
		}
		if _, e := newSalaried("", 100); e == nil {
			t.Fatal("expected rejection")
		}
		if _, e := newSalaried("А", math.Inf(1)); e == nil {
			t.Fatal("expected rejection")
		}
	})
}
func TestMenu(t *testing.T) {
	var b bytes.Buffer
	run(strings.NewReader("1\nАнна;500;160\n2\nБорис;70000\n3\n0\n"), &b)
	if !strings.Contains(b.String(), "Суммарная оплата: 150000.00") {
		t.Fatal(b.String())
	}
}
