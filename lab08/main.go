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

type Product struct {
	name     string
	price    float64
	quantity int
}

func newProduct(name string, price float64, quantity int) (*Product, error) {
	name = strings.TrimSpace(name)
	if name == "" || price < 0 || math.IsNaN(price) || math.IsInf(price, 0) || quantity < 0 || math.IsInf(price*float64(quantity), 0) {
		return nil, fmt.Errorf("некорректные данные товара")
	}
	return &Product{name, price, quantity}, nil
}

func (p *Product) Restock(count int) error {
	if count <= 0 || count > math.MaxInt-p.quantity || math.IsInf(p.price*float64(p.quantity+count), 0) {
		return fmt.Errorf("недопустимое пополнение")
	}
	p.quantity += count
	return nil
}
func (p *Product) Sell(count int) error {
	if count <= 0 || count > p.quantity {
		return fmt.Errorf("недопустимая продажа или недостаточный остаток")
	}
	p.quantity -= count
	return nil
}
func (p *Product) StockValue() float64 { return p.price * float64(p.quantity) }

func run(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	read := func(prompt string) (string, bool) {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return "", false
		}
		return strings.TrimSpace(scanner.Text()), true
	}
	products := []*Product{}
	for len(products) < 3 {
		text, ok := read("Товар (название;цена;количество): ")
		if !ok {
			return
		}
		parts := strings.Split(text, ";")
		if len(parts) != 3 {
			fmt.Fprintln(out, "Ошибка формата")
			continue
		}
		price, e1 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		qty, e2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		if e1 != nil || e2 != nil {
			fmt.Fprintln(out, "Ошибка чисел")
			continue
		}
		p, err := newProduct(parts[0], price, qty)
		if err != nil {
			fmt.Fprintln(out, "Ошибка:", err)
			continue
		}
		products = append(products, p)
	}
	for {
		cmd, ok := read("1 — пополнить, 2 — продать, 3 — отчёт, 0 — выход: ")
		if !ok || cmd == "0" {
			return
		}
		if cmd == "3" {
			total := 0.0
			for i, p := range products {
				v := p.StockValue()
				total += v
				fmt.Fprintf(out, "%d. %s — %d шт., запас %.2f\n", i+1, p.name, p.quantity, v)
			}
			fmt.Fprintf(out, "Общая стоимость запаса: %.2f\n", total)
			continue
		}
		if cmd != "1" && cmd != "2" {
			fmt.Fprintln(out, "Неизвестная команда")
			continue
		}
		text, ok := read("Номер товара;количество: ")
		if !ok {
			return
		}
		parts := strings.Split(text, ";")
		if len(parts) != 2 {
			fmt.Fprintln(out, "Ошибка формата")
			continue
		}
		number, e1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		count, e2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if e1 != nil || e2 != nil || number < 1 || number > len(products) {
			fmt.Fprintln(out, "Ошибка номера или количества")
			continue
		}
		p := products[number-1]
		var err error
		if cmd == "1" {
			err = p.Restock(count)
		} else {
			err = p.Sell(count)
		}
		if err != nil {
			fmt.Fprintln(out, "Ошибка:", err)
		} else {
			fmt.Fprintln(out, "Остаток:", p.quantity)
		}
	}
}
func main() { run(os.Stdin, os.Stdout) }
