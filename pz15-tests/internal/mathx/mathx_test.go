package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSum_Table - табличный тест для Sum
func TestSum_Table(t *testing.T) {
	cases := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{"Положительные", 2, 3, 5},
		{"С нулём", 0, 5, 5},
		{"Отрицательные", -10, -5, -15},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Sum(c.a, c.b)
			assert.Equal(t, c.want, got)
		})
	}
}

// TestDivide_Success - успешное деление
func TestDivide_Success(t *testing.T) {
	got, err := Divide(10, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, got)
}

// TestDivide_Error - ошибка деления на ноль
func TestDivide_Error(t *testing.T) {
	got, err := Divide(10, 0)
	assert.Error(t, err)
	assert.Equal(t, 0, got)
}
