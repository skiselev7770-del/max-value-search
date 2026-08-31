package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{1, 10, 100, 1_000, 100_000_000}
	for _, size := range sizes {
		result := generateRandomElements(size)
		assert.Len(t, result, size)
	}

	result := generateRandomElements(0)
	assert.Empty(t, result)

	result = generateRandomElements(-1)
	assert.Empty(t, result)
}

func TestMaximum(t *testing.T) {

	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "стандартные данные",
			data:     []int{-100, -1, 10, 100, 1_000, 10_000, 100_000},
			expected: 100_000,
		},
		{
			name:     "пустые входные данные",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "одно значение в слайсе",
			data:     []int{1},
			expected: 0,
		},
		{
			name:     "отсутсвие уникальных значений",
			data:     []int{10, 10, 10, 10, 10},
			expected: 0,
		},
		{
			name:     "два уникальных значения",
			data:     []int{1, 10, 10, 10, 10},
			expected: 10,
		},
		{
			name:     "только отрицательные значения",
			data:     []int{-100, -80, -60, -40, -20, -10, -1},
			expected: -1,
		},
	}
	for _, tt := range tests {
		maxNum := maximum(tt.data)
		assert.Equal(t, tt.expected, maxNum)
	}

}
