package model_test

import (
	"errors"
	"strings"
	"testing"

	"besocrates-api/internal/model"
)

func TestNewContent_TrimsAndCollapses(t *testing.T) {
	c, err := model.NewContent("  Делай. Потом красиво.\n", "  Ника   Иванова ", false)
	if err != nil {
		t.Fatal(err)
	}
	if c.Text != "Делай. Потом красиво." || c.Author != "Ника Иванова" {
		t.Fatalf("got %+v", c)
	}
}

func TestNewContent_Rejects(t *testing.T) {
	cases := []struct {
		name, text, author, field string
	}{
		{"пустой текст", "   ", "Ника", "text"},
		{"пустой автор", "Текст", " ", "author"},
		{"длинный текст", strings.Repeat("я", model.MaxText+1), "Ника", "text"},
		{"длинный автор", "Текст", strings.Repeat("я", model.MaxAuthor+1), "author"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := model.NewContent(c.text, c.author, false)
			var ve *model.ValidationError
			if !errors.As(err, &ve) || ve.Field != c.field {
				t.Fatalf("want ValidationError on %s, got %v", c.field, err)
			}
		})
	}
}

func TestNewContent_LimitsCountRunesNotBytes(t *testing.T) {
	if _, err := model.NewContent(strings.Repeat("я", model.MaxText), "Ника", false); err != nil {
		t.Fatalf("ровно %d кириллических символов должно проходить: %v", model.MaxText, err)
	}
}
