package main

import "testing"

func TestAnalyze(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       TextStats
	}{
		{"mixed", "Привет, мир! 42", TextStats{2, 9, 2, 2, "Привет"}},
		{"empty", "", TextStats{}},
		{"punctuation", "...?!", TextStats{0, 0, 0, 5, ""}},
		{"equal", "кот дом", TextStats{2, 6, 0, 0, "кот"}},
		{"unicode", "Ёжик — test ١", TextStats{2, 8, 1, 1, "Ёжик"}},
		{"separators", "a-b,  c", TextStats{3, 3, 0, 2, "a"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := analyze(c.text); got != c.want {
				t.Fatalf("got %+v; want %+v", got, c.want)
			}
		})
	}
}
