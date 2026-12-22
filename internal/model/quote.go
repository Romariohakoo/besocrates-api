package model

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MaxText   = 1000 // символов
	MaxAuthor = 100
)

type ID int64

type Quote struct {
	ID ID
	Content
}

// Content то, что вводит редактор. Создаётся только через NewContent
type Content struct {
	Text    string
	Author  string
	Blurred bool // на сайте текст размыт, пока на него не нажмут
}

var ErrNotFound = errors.New("quote not found")

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func NewContent(text, author string, blurred bool) (Content, error) {
	c := Content{
		Text:    strings.TrimSpace(text),
		Author:  strings.Join(strings.Fields(author), " "),
		Blurred: blurred,
	}
	switch {
	case c.Text == "":
		return Content{}, &ValidationError{"text", "Нужен текст цитаты"}
	case c.Author == "":
		return Content{}, &ValidationError{"author", "Нужен автор"}
	case utf8.RuneCountInString(c.Text) > MaxText:
		return Content{}, &ValidationError{"text", fmt.Sprintf("Цитата длиннее %d символов", MaxText)}
	case utf8.RuneCountInString(c.Author) > MaxAuthor:
		return Content{}, &ValidationError{"author", fmt.Sprintf("Имя автора длиннее %d символов", MaxAuthor)}
	}
	return c, nil
}
