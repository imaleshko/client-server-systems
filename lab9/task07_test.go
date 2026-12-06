package main

import (
	"testing"
)

func TestSumOfMean(t *testing.T) {
	slices := [][]float64{
		{2, 4},
		{1, 3},
		{3, 5},
	}

	got, err := sumOfMean(slices)
	if err != nil {
		t.Fatalf("помилка: %v", err)
	}

	want := 9.0
	if got != want {
		t.Errorf("отримано %v, очікувалося %v", got, want)
	}
}

func TestSumOfMeanEmptyInput(t *testing.T) {
	_, err := sumOfMean([][]float64{})
	if err == nil {
		t.Fatal("очікувалася помилка для порожнього набору зрізів, отримано nil")
	}
}
