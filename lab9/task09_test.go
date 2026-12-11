package main

import (
	"testing"
)

func TestCalculateFileSuccess(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    float64
	}{
		{name: "додавання", content: "1\n2.5 3.5\n", want: 6.0},
		{name: "множення", content: "2\n3 4\n", want: 12.0},
		{name: "ділення", content: "3\n10 2\n", want: 5.0},
		{name: "сума коренів", content: "4\n9 16\n", want: 7.0},
		{name: "сума квадратів", content: "5\n3 4\n", want: 25.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculateFile(tt.content)
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}
			if got != tt.want {
				t.Errorf("отримано %v, очікувалося %v", got, tt.want)
			}
		})
	}
}

func TestCalculateFileErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "порожній файл", content: ""},
		{name: "недостатньо даних", content: "1\n5\n"},
		{name: "нечисловий елемент", content: "1\nabc 2\n"},
		{name: "ділення на нуль", content: "3\n10 0\n"},
		{name: "корінь із відʼємного числа", content: "4\n-9 16\n"},
		{name: "невідома дія", content: "6\n2 3\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calculateFile(tt.content)
			if err == nil {
				t.Fatal("очікувалася помилка, але отримано nil")
			}
		})
	}
}
