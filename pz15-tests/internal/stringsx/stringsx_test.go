package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestClip - табличный тест для Clip с t.Run
func TestClip(t *testing.T) {
	cases := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{"Обычное обрезание", "hello world", 5, "hello"},
		{"max < 0", "hello", -1, ""},
		{"max > len(s)", "hello", 100, "hello"},
		{"Пустая строка", "", 5, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Clip(c.s, c.max)
			assert.Equal(t, c.want, got)
		})
	}
}
