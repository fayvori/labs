package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReadStudents(t *testing.T) {
	for _, c := range []struct {
		name, text string
		n          int
		bad        []int
	}{
		{"valid", "А;5\nБ;2\n", 2, nil},
		{"mixed", "А;4\nплохо\nБ;6\nВ;3\n", 2, []int{2, 3}},
		{"blank", "\n", 0, nil},
		{"one", "А;2", 1, nil},
		{"invalid_name", ";3\n", 0, []int{1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, b, e := readStudents(strings.NewReader(c.text))
			if e != nil || len(s) != c.n || !reflect.DeepEqual(b, c.bad) {
				t.Fatalf("got %v %v %v", s, b, e)
			}
		})
	}
}
func TestExample(t *testing.T) {
	f, e := os.Open("students.csv")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s, b, e := readStudents(f)
	if e != nil || len(s) != 8 || !reflect.DeepEqual(b, []int{9, 10}) {
		t.Fatalf("%v %v %v", s, b, e)
	}
	summary, e := summarize(s)
	if e != nil || summary.Mean != 3.5 || summary.Failed != 2 || len(summary.Above) != 4 {
		t.Fatalf("%+v %v", summary, e)
	}
}
func TestEmptySummary(t *testing.T) {
	if _, e := summarize(nil); e == nil {
		t.Fatal("expected error")
	}
}
func TestMissingFile(t *testing.T) {
	var b bytes.Buffer
	report(filepath.Join(t.TempDir(), "absent"), &b)
	if !strings.Contains(b.String(), "Ошибка файла") {
		t.Fatal(b.String())
	}
}
