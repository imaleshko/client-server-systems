package main

import (
	"testing"
	"time"
)

func TestEatSuccess(t *testing.T) {
	err := eat(1*time.Second, 100*time.Millisecond, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}
}

func TestEatValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		generalTime time.Duration
		timeToEat   time.Duration
		timeToThink time.Duration
	}{
		{
			name:        "загальна тривалість менша за секунду",
			generalTime: 500 * time.Millisecond,
			timeToEat:   100 * time.Millisecond,
			timeToThink: 100 * time.Millisecond,
		},
		{
			name:        "нульова загальна тривалість",
			generalTime: 0,
			timeToEat:   100 * time.Millisecond,
			timeToThink: 100 * time.Millisecond,
		},
		{
			name:        "час їжі менший за мілісекунду",
			generalTime: 1 * time.Second,
			timeToEat:   500 * time.Microsecond,
			timeToThink: 100 * time.Millisecond,
		},
		{
			name:        "час розмірковування менший за мілісекунду",
			generalTime: 1 * time.Second,
			timeToEat:   100 * time.Millisecond,
			timeToThink: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := eat(tt.generalTime, tt.timeToEat, tt.timeToThink)
			if err == nil {
				t.Fatal("очікувалася помилка валідації, але отримано nil")
			}
		})
	}
}
