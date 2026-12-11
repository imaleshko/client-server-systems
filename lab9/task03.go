package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func task03() {
	generalTime := 1 * time.Second
	timeToEat := 100 * time.Millisecond
	timeToThink := 200 * time.Millisecond

	err := eat(generalTime, timeToEat, timeToThink)
	if err != nil {
		fmt.Println("Помилка:", err)
	}
}

func eat(generalTime, timeToEat, timeToThink time.Duration) error {
	if generalTime < time.Second {
		return errors.New("загальна тривалість не може бути меншою за секунду")
	}

	if timeToEat < time.Millisecond || timeToThink < time.Millisecond {
		return errors.New("тривалість дії не може бути меншою за мілісекунду")
	}

	ctx, cancel := context.WithTimeout(context.Background(), generalTime)
	defer cancel()

	forks := make([]sync.Mutex, 5)
	var wg sync.WaitGroup

	for i := range 5 {
		first := i
		second := (i + 1) % 5

		if first > second {
			first, second = second, first
		}

		firstFork := &forks[first]
		secondFork := &forks[second]

		wg.Add(1)
		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				default:
					fmt.Printf("Філософ №%d розмірковує\n", i+1)
					time.Sleep(timeToThink)

					firstFork.Lock()
					secondFork.Lock()

					fmt.Printf("Філософ №%d їсть\n", i+1)
					time.Sleep(timeToEat)

					secondFork.Unlock()
					firstFork.Unlock()
				}
			}
		}()
	}

	wg.Wait()
	return nil
}
