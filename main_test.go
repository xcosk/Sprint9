package main

import (
	"math/rand"
	"testing"
	"time"
)

// TestGenerateRandomElements тестирует функцию generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{
			name:     "normal size",
			size:     100,
			expected: 100,
		},
		{
			name:     "size zero",
			size:     0,
			expected: 0,
		},
		{
			name:     "size one",
			size:     1,
			expected: 1,
		},
		{
			name:     "large size",
			size:     10000,
			expected: 10000,
		},
		{
			name:     "negative size",
			size:     -10,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) = len %d, expected len %d", tt.size, len(result), tt.expected)
			}

			// Проверяем, что все элементы положительные
			if tt.size > 0 {
				for i, val := range result {
					if val <= 0 {
						t.Errorf("generateRandomElements(%d) produced non-positive value at index %d: %d", tt.size, i, val)
					}
				}
			}
		})
	}
}

// TestMaximum тестирует функцию maximum с различными крайними случаями
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "two elements, first is max",
			data:     []int{10, 5},
			expected: 10,
		},
		{
			name:     "two elements, second is max",
			data:     []int{5, 10},
			expected: 10,
		},
		{
			name:     "multiple elements, max at beginning",
			data:     []int{100, 50, 75, 25, 10},
			expected: 100,
		},
		{
			name:     "multiple elements, max at end",
			data:     []int{10, 25, 50, 75, 100},
			expected: 100,
		},
		{
			name:     "multiple elements, max in middle",
			data:     []int{10, 25, 100, 50, 75},
			expected: 100,
		},
		{
			name:     "all same elements",
			data:     []int{5, 5, 5, 5, 5},
			expected: 5,
		},
		{
			name:     "large numbers",
			data:     []int{1, 999999999, 2, 3},
			expected: 999999999,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

// TestMaxChunks тестирует функцию maxChunks с различными крайними случаями
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "single element",
			data:     []int{42},
			expected: 42,
		},
		{
			name:     "small slice (less than 8 elements)",
			data:     []int{1, 5, 3, 7},
			expected: 7,
		},
		{
			name:     "exactly 8 elements",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8},
			expected: 8,
		},
		{
			name:     "16 elements",
			data:     []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
			expected: 16,
		},
		{
			name:     "max at beginning",
			data:     makeTestSlice(100, 0),
			expected: 100,
		},
		{
			name:     "max at end",
			data:     makeTestSlice(100, 99),
			expected: 100,
		},
		{
			name:     "max in middle",
			data:     makeTestSlice(100, 50),
			expected: 100,
		},
		{
			name:     "large slice",
			data:     makeLargeTestSlice(10000),
			expected: 99999,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

// TestMaxChunksVsMaximum проверяет, что maxChunks и maximum возвращают одинаковый результат
func TestMaxChunksVsMaximum(t *testing.T) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < 10; i++ {
		size := rng.Intn(10000) + 100
		data := generateRandomElements(size)

		max1 := maximum(data)
		max2 := maxChunks(data)

		if max1 != max2 {
			t.Errorf("maxChunks and maximum returned different results: maximum=%d, maxChunks=%d", max1, max2)
		}
	}
}

// makeTestSlice - вспомогательная функция для создания тестового слайса
// с максимальным значением на определённом индексе
func makeTestSlice(size int, maxIndex int) []int {
	data := make([]int, size)
	for i := range data {
		data[i] = i + 1
	}
	data[maxIndex] = 100
	return data
}

// makeLargeTestSlice - вспомогательная функция для создания большого тестового слайса
func makeLargeTestSlice(size int) []int {
	data := make([]int, size)
	for i := range data {
		data[i] = i + 1
	}
	data[size-1] = 99999
	return data
}
