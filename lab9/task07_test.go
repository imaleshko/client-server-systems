package main

import (
	"testing"
)

func TestSumOfMean(t *testing.T) {
	s1 := []float64{2, 4}
	s2 := []float64{1, 3}
	s3 := []float64{3, 5}

	got, err := sumOfMean(s1, s2, s3)
	if err != nil {
		t.Fatalf("помилка: %v", err)
	}

	want := 9.0
	if got != want {
		t.Errorf("отримано %v, очікувалося %v", got, want)
	}
}

func TestSumOfMeanEmptyInput(t *testing.T) {
	_, err := sumOfMean()
	if err == nil {
		t.Fatal("очікувалася помилка для порожнього набору зрізів, отримано nil")
	}
}
