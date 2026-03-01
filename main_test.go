package main

import "testing"

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"размер 0", 0, 0},
		{"размер 1", 1, 1},
		{"размер 5", 5, 5},
		{"размер 10", 10, 10},
		{"отрицательный размер", -1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if len(got) != tt.wantLen {
				t.Errorf("len = %v, want %v", len(got), tt.wantLen)
			}

			if tt.size > 0 {
				allZeros := true
				for _, v := range got {
					if v != 0 {
						allZeros = false
						break
					}
				}
				if allZeros {
					t.Error("все элементы нули - вероятно, проблема с генерацией")
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "один элемент",
			data: []int{5},
			want: 5,
		},
		{
			name: "несколько элементов",
			data: []int{1, 3, 5, 2, 4},
			want: 5,
		},
		{
			name: "отрицательные числа",
			data: []int{-5, -2, -10, -1},
			want: -1,
		},
		{
			name: "максимум в начале",
			data: []int{10, 1, 2, 3},
			want: 10,
		},
		{
			name: "максимум в середине",
			data: []int{1, 2, 10, 3, 4},
			want: 10,
		},
		{
			name: "максимум в конце",
			data: []int{1, 2, 3, 4, 10},
			want: 10,
		},
		{
			name: "все элементы равны",
			data: []int{7, 7, 7, 7},
			want: 7,
		},
		{
			name: "nil слайс",
			data: nil,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}
