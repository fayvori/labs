package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMoney(t *testing.T) {
	for _, c := range []struct {
		name, input string
		want        int64
		bad         bool
	}{
		{"integer", "10", 1000, false}, {"decimal", "10,05", 1005, false}, {"cent", "0.01", 1, false}, {"zero", "0", 0, true}, {"negative", "-2", 0, true}, {"precision", "0.001", 0, true}, {"letters", "abc", 0, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			v, e := parseMoney(c.input)
			if v != c.want || (e != nil) != c.bad {
				t.Fatalf("%v %v", v, e)
			}
		})
	}
}
func TestSummary(t *testing.T) {
	b := &Budget{}
	for _, op := range []Operation{{"income", "Зарплата", 10000}, {"expense", "Еда", 2500}, {"expense", "Еда", 500}} {
		if err := b.Add(op.Kind, op.Category, op.Cents); err != nil {
			t.Fatal(err)
		}
	}
	if b.Totals() != (Totals{10000, 3000}) || b.ByCategory()["Еда"].Expense != 3000 {
		t.Fatal(b.Totals(), b.ByCategory())
	}
}
func TestDomainError(t *testing.T) {
	b := &Budget{}
	var domain *BudgetError
	if e := b.Add("expense", "", 100); !errors.As(e, &domain) || len(b.operations) != 0 {
		t.Fatal(e)
	}
}
func TestFirstRun(t *testing.T) {
	b, e := load(filepath.Join(t.TempDir(), "budget.csv"))
	if e != nil || len(b.operations) != 0 {
		t.Fatal(b, e)
	}
}
func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budget.csv")
	b := &Budget{}
	if e := b.Add("income", "Категория; тест", 1005); e != nil {
		t.Fatal(e)
	}
	if e := save(path, b); e != nil {
		t.Fatal(e)
	}
	got, e := load(path)
	if e != nil || len(got.operations) != 1 || got.operations[0] != b.operations[0] {
		t.Fatal(got, e)
	}
}
func TestCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budget.csv")
	if e := os.WriteFile(path, []byte("income;A;bad\n"), 0600); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	run(strings.NewReader("0"), &out, path)
	if !strings.Contains(out.String(), "Ошибка формата файла") {
		t.Fatal(out.String())
	}
	data, e := os.ReadFile(path)
	if e != nil || string(data) != "income;A;bad\n" {
		t.Fatal(string(data), e)
	}
}
func TestMenuRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budget.csv")
	var out bytes.Buffer
	run(strings.NewReader("1\nЗарплата\n100.50\n2\nЕда\n25\n3\n4\n0\n"), &out, path)
	if !strings.Contains(out.String(), "Баланс: 75.50") {
		t.Fatal(out.String())
	}
	out.Reset()
	run(strings.NewReader("3\n0\n"), &out, path)
	if !strings.Contains(out.String(), "Баланс: 75.50") {
		t.Fatal(out.String())
	}
}
