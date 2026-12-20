package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

type TextStats struct {
	Words, Letters, Digits, Punctuation int
	Longest                             string
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
}

func analyze(text string) TextStats {
	words := wordsOf(text)
	s := TextStats{Words: len(words)}
	for _, r := range text {
		switch {
		case unicode.IsLetter(r):
			s.Letters++
		case unicode.IsDigit(r):
			s.Digits++
		case unicode.IsPunct(r):
			s.Punctuation++
		}
	}
	for _, word := range words {
		if utf8.RuneCountInString(word) > utf8.RuneCountInString(s.Longest) {
			s.Longest = word
		}
	}
	return s
}

func run(in io.Reader, out io.Writer) {
	fmt.Fprintln(out, "Введите предложение:")
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		fmt.Fprintln(out, "Ошибка чтения:", err)
		return
	}
	line = strings.TrimRight(line, "\r\n")
	if !utf8.ValidString(line) {
		fmt.Fprintln(out, "Ошибка: неверная кодировка UTF-8")
		return
	}
	s := analyze(line)
	fmt.Fprintf(out, "Слов: %d\nБукв: %d\nЦифр: %d\nЗнаков пунктуации: %d\n", s.Words, s.Letters, s.Digits, s.Punctuation)
	if s.Longest == "" {
		fmt.Fprintln(out, "Самое длинное слово: нет")
	} else {
		fmt.Fprintln(out, "Самое длинное слово:", s.Longest)
	}
}
func main() { run(os.Stdin, os.Stdout) }
