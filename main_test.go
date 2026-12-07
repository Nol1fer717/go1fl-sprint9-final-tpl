package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("нулевой размер", func(t *testing.T) {
		data := generateRandomElements(0)
		if len(data) != 0 {
			t.Fatalf("ожидали пустой слайс, получили %d элементов", len(data))
		}
	})

	t.Run("отрицательный размер", func(t *testing.T) {
		data := generateRandomElements(-5)
		if len(data) != 0 {
			t.Fatalf("ожидали пустой слайс, получили %d элементов", len(data))
		}
	})

	t.Run("обычный размер", func(t *testing.T) {
		const size = 1000
		data := generateRandomElements(size)

		if len(data) != size {
			t.Fatalf("ожидали %d элементов, получили %d", size, len(data))
		}

		for i, value := range data {
			if value <= 0 {
				t.Errorf("элемент %d не положительный: %d", i, value)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пустой слайс", data: nil, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в середине", data: []int{4, 15, 8, 3}, want: 15},
		{name: "максимум в конце", data: []int{4, 15, 8, 100}, want: 100},
		{name: "все отрицательные", data: []int{-7, -2, -15}, want: -2},
		{name: "одинаковые элементы", data: []int{5, 5, 5}, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидали %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пустой слайс", data: nil, want: 0},
		{name: "меньше CHUNKS", data: []int{9, 3, 6}, want: 9},
		{name: "ровно CHUNKS", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "есть остаток", data: []int{11, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12}, want: 12},
		{name: "все отрицательные", data: []int{-1, -2, -3, -4, -5, -6, -7, -8, -9}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидали %d", tt.data, got, tt.want)
			}
		})
	}
}
