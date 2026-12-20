package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Student struct {
	Name  string
	Grade int
}
type Summary struct {
	Mean   float64
	Above  []Student
	Failed int
}

func readStudents(in io.Reader) ([]Student, []int, error) {
	var students []Student
	var bad []int
	scanner := bufio.NewScanner(in)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if text == "" {
			continue
		}
		parts := strings.Split(text, ";")
		if len(parts) != 2 || !utf8.ValidString(text) {
			bad = append(bad, line)
			continue
		}
		name := strings.TrimSpace(parts[0])
		grade, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if name == "" || err != nil || grade < 2 || grade > 5 {
			bad = append(bad, line)
			continue
		}
		students = append(students, Student{name, grade})
	}
	return students, bad, scanner.Err()
}

func summarize(students []Student) (Summary, error) {
	if len(students) == 0 {
		return Summary{}, fmt.Errorf("нет корректных записей")
	}
	var s Summary
	sum := 0
	for _, st := range students {
		sum += st.Grade
		if st.Grade == 2 {
			s.Failed++
		}
	}
	s.Mean = float64(sum) / float64(len(students))
	for _, st := range students {
		if float64(st.Grade) > s.Mean {
			s.Above = append(s.Above, st)
		}
	}
	return s, nil
}

func report(path string, out io.Writer) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(out, "Ошибка файла:", err)
		return
	}
	defer f.Close()
	students, bad, err := readStudents(f)
	if err != nil {
		fmt.Fprintln(out, "Ошибка чтения:", err)
		return
	}
	for _, i := range bad {
		fmt.Fprintf(out, "Пропущена строка %d\n", i)
	}
	s, err := summarize(students)
	if err != nil {
		fmt.Fprintln(out, err)
		return
	}
	fmt.Fprintf(out, "Средняя оценка: %.2f\nНеудовлетворительных: %d\nВыше среднего:\n", s.Mean, s.Failed)
	for _, st := range s.Above {
		fmt.Fprintf(out, "%s — %d\n", st.Name, st.Grade)
	}
	if len(s.Above) == 0 {
		fmt.Fprintln(out, "Нет")
	}
}

func main() {
	path := "students.csv"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	report(path, os.Stdout)
}
