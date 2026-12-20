package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type BudgetError struct{ Message string }

func (e *BudgetError) Error() string { return e.Message }

type Operation struct {
	Kind, Category string
	Cents          int64
}
type Budget struct{ operations []Operation }
type Totals struct{ Income, Expense int64 }

func parseMoney(text string) (int64, error) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	parts := strings.Split(text, ".")
	if len(parts) > 2 || len(parts[0]) == 0 {
		return 0, &BudgetError{"некорректная сумма"}
	}
	for _, p := range parts {
		if p == "" {
			return 0, &BudgetError{"некорректная сумма"}
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return 0, &BudgetError{"сумма должна быть положительным числом"}
			}
		}
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole > math.MaxInt64/100 {
		return 0, &BudgetError{"слишком большая сумма"}
	}
	fraction := int64(0)
	if len(parts) == 2 {
		if len(parts[1]) > 2 {
			return 0, &BudgetError{"допустимо до двух десятичных знаков"}
		}
		fraction, _ = strconv.ParseInt(parts[1], 10, 64)
		if len(parts[1]) == 1 {
			fraction *= 10
		}
	}
	if whole*100 > math.MaxInt64-fraction {
		return 0, &BudgetError{"слишком большая сумма"}
	}
	amount := whole*100 + fraction
	if amount <= 0 {
		return 0, &BudgetError{"сумма должна быть больше нуля"}
	}
	return amount, nil
}
func money(v int64) string {
	if v < 0 {
		return "-" + money(-v)
	}
	return fmt.Sprintf("%d.%02d", v/100, v%100)
}
func (b *Budget) Totals() Totals {
	var t Totals
	for _, op := range b.operations {
		if op.Kind == "income" {
			t.Income += op.Cents
		} else {
			t.Expense += op.Cents
		}
	}
	return t
}
func (b *Budget) Add(kind, category string, cents int64) error {
	category = strings.TrimSpace(category)
	if (kind != "income" && kind != "expense") || category == "" || strings.ContainsAny(category, "\r\n") || cents <= 0 {
		return &BudgetError{"неверный тип операции, категория или сумма"}
	}
	t := b.Totals()
	current := t.Income
	if kind == "expense" {
		current = t.Expense
	}
	if cents > math.MaxInt64-current {
		return &BudgetError{"переполнение итоговой суммы"}
	}
	b.operations = append(b.operations, Operation{kind, category, cents})
	return nil
}
func (b *Budget) ByCategory() map[string]Totals {
	result := map[string]Totals{}
	for _, op := range b.operations {
		t := result[op.Category]
		if op.Kind == "income" {
			t.Income += op.Cents
		} else {
			t.Expense += op.Cents
		}
		result[op.Category] = t
	}
	return result
}
func load(path string) (*Budget, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Budget{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = ';'
	r.FieldsPerRecord = 3
	b := &Budget{}
	for number := 1; ; number++ {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("запись %d: %w", number, err)
		}
		cents, err := strconv.ParseInt(record[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("запись %d: неверная сумма", number)
		}
		if err = b.Add(record[0], record[1], cents); err != nil {
			return nil, fmt.Errorf("запись %d: %w", number, err)
		}
	}
	return b, nil
}
func save(path string, b *Budget) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".budget-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	w := csv.NewWriter(f)
	w.Comma = ';'
	for _, op := range b.operations {
		if err = w.Write([]string{op.Kind, op.Category, strconv.FormatInt(op.Cents, 10)}); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err = w.Error(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func report(b *Budget, out io.Writer) {
	categories := b.ByCategory()
	keys := make([]string, 0, len(categories))
	for k := range categories {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t := categories[k]
		fmt.Fprintf(out, "%s: доход %s, расход %s\n", k, money(t.Income), money(t.Expense))
	}
	t := b.Totals()
	fmt.Fprintf(out, "Доход: %s\nРасход: %s\nБаланс: %s\n", money(t.Income), money(t.Expense), money(t.Income-t.Expense))
}
func run(in io.Reader, out io.Writer, path string) {
	b, err := load(path)
	if err != nil {
		var fileError *os.PathError
		if errors.As(err, &fileError) {
			fmt.Fprintln(out, "Ошибка файла:", err)
		} else {
			fmt.Fprintln(out, "Ошибка формата файла:", err)
		}
		return
	}
	scanner := bufio.NewScanner(in)
	read := func(prompt string) (string, bool) {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return "", false
		}
		return strings.TrimSpace(scanner.Text()), true
	}
	for {
		cmd, ok := read("1 — доход, 2 — расход, 3 — отчёт, 4 — история, 0 — выход: ")
		if !ok || cmd == "0" {
			if err = save(path, b); err != nil {
				fmt.Fprintln(out, "Ошибка сохранения:", err)
				if !ok {
					return
				}
				continue
			}
			fmt.Fprintln(out, "Данные сохранены")
			return
		}
		switch cmd {
		case "1", "2":
			category, ok := read("Категория: ")
			if !ok {
				return
			}
			text, ok := read("Сумма: ")
			if !ok {
				return
			}
			cents, e := parseMoney(text)
			if e == nil {
				kind := "income"
				if cmd == "2" {
					kind = "expense"
				}
				e = b.Add(kind, category, cents)
			}
			if e != nil {
				fmt.Fprintln(out, "Ошибка операции:", e)
			} else {
				fmt.Fprintln(out, "Операция добавлена")
			}
		case "3":
			report(b, out)
		case "4":
			for i, op := range b.operations {
				fmt.Fprintf(out, "%d. %s; %s; %s\n", i+1, op.Kind, op.Category, money(op.Cents))
			}
			if len(b.operations) == 0 {
				fmt.Fprintln(out, "История пуста")
			}
		default:
			fmt.Fprintln(out, "Неизвестная команда")
		}
	}
}
func main() {
	path := "budget.csv"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	run(os.Stdin, os.Stdout, path)
}
