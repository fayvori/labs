package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestProduct(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		p, e := newProduct("Книга", 12.5, 4)
		if e != nil || p.StockValue() != 50 {
			t.Fatal(p, e)
		}
	})
	t.Run("restock", func(t *testing.T) {
		p, _ := newProduct("Товар", 10, 2)
		if e := p.Restock(3); e != nil || p.quantity != 5 {
			t.Fatal(p, e)
		}
	})
	t.Run("sell_all", func(t *testing.T) {
		p, _ := newProduct("Товар", 10, 2)
		if e := p.Sell(2); e != nil || p.quantity != 0 {
			t.Fatal(p, e)
		}
	})
	t.Run("oversell", func(t *testing.T) {
		p, _ := newProduct("Товар", 10, 2)
		if e := p.Sell(3); e == nil || p.quantity != 2 {
			t.Fatal(p, e)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		if _, e := newProduct("Товар", -1, 3); e == nil {
			t.Fatal("expected rejection")
		}
		p, _ := newProduct("Товар", 1, 2)
		if e := p.Restock(0); e == nil {
			t.Fatal("expected rejection")
		}
	})
	t.Run("overflow", func(t *testing.T) {
		p, _ := newProduct("Товар", 0, math.MaxInt)
		if e := p.Restock(1); e == nil {
			t.Fatal("expected rejection")
		}
	})
}
func TestCollection(t *testing.T) {
	var b bytes.Buffer
	run(strings.NewReader("А;10;3\nБ;2;5\nВ;4;1\n3\n0\n"), &b)
	if !strings.Contains(b.String(), "Общая стоимость запаса: 44.00") {
		t.Fatal(b.String())
	}
}
