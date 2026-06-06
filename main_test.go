package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements_Size(t *testing.T) {

	result := generateRandomElements(-100)
	require.Nil(t, result, "If size is negative, nil should be returned")

	result = generateRandomElements(0)
	require.Nil(t, result, "If size=0, nil should be returned")
}

// TestMaximum_TableDriven — компактный table-driven тест для проверки множества случаев
func TestMaximum_TableDriven(t *testing.T) {
	testCases := []struct {
		name     string
		data     []int
		expected int
	}{
		//не массив
		{"nil slice", nil, 0},
		//пустой массив
		{"empty slice", []int{}, 0},
		//одно положительное
		{"single positive", []int{42}, 42},
		//одное отрицательное
		{"single negative", []int{-42}, -42},
		//ноль
		{"single zero", []int{0}, 0},
		//положительные
		{"positive numbers", []int{1, 5, 3, 9, 2}, 9},
		//отрицательные
		{"negative numbers", []int{-5, -1, -10}, -1},
		//смешанные
		{"mixed numbers", []int{-5, 0, 5}, 5},
		//когда все элементы равны
		{"all equal", []int{7, 7, 7}, 7},
		//когда максимум находится в начале слайса
		{"max at start", []int{100, 1, 2}, 100},
		//когда максимум находится в конце слайса
		{"max at end", []int{1, 2, 100}, 100},
		//когда максимум находится в середине слайса
		{"max in middle", []int{1, 100, 2}, 100},
		//когда максимум повторяется
		{"duplicates of max", []int{1, 5, 5, 3, 5}, 5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := maximum(tc.data)
			require.Equal(t, tc.expected, result)
		})
	}
}
