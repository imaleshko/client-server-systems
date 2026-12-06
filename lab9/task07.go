package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func sumOfMean(slices [][]float64) (float64, error) {
	if len(slices) == 0 {
		return 0, errors.New("не передано жодного зрізу")
	}

	ch := make(chan float64, len(slices))
	for _, slice := range slices {
		go func(slice []float64) {
			var sum float64

			if len(slice) == 0 {
				ch <- 0
				return
			}

			for _, d := range slice {
				sum += d
			}

			ch <- sum / float64(len(slice))
		}(slice)
	}

	meanSum := 0.0
	for range slices {
		v := <-ch
		meanSum += v
	}

	return meanSum, nil
}

func readSlice(scanner *bufio.Scanner, prompt string) (s []float64) {
	fmt.Println(prompt)
	scanner.Scan()
	for value := range strings.FieldsSeq(scanner.Text()) {
		num, err := strconv.ParseFloat(value, 64)
		if err != nil {
			fmt.Printf("Нечислове значення %s пропущено\n", value)
			continue
		}
		s = append(s, num)
	}
	return s
}

func task07() {
	scanner := bufio.NewScanner(os.Stdin)

	s1 := readSlice(scanner, "Введіть перший масив:")
	s2 := readSlice(scanner, "Введіть другий масив:")
	s3 := readSlice(scanner, "Введіть третій масив:")

	meanSum, err := sumOfMean([][]float64{s1, s2, s3})
	if err != nil {
		fmt.Printf("Помилка: %s\n", err)
		return
	}

	fmt.Printf("Сума середніх арифметичних: %.2f\n", meanSum)
}
