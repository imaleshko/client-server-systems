package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Result struct {
	data float64
	err  error
}

func generateFiles(dirPath string) error {
	err := os.Mkdir(dirPath, 0700)
	if err != nil {
		return errors.New("не вдалося створити директорію")
	}

	for i := 1; i <= 20; i++ {
		filename := fmt.Sprintf("file_%d.txt", i)
		path := filepath.Join(dirPath, filename)

		operation := rand.IntN(5) + 1
		num1 := rand.Float64() * 100.0
		num2 := rand.Float64() * 100.0

		fileContent := fmt.Sprintf("%d\n%g %g\n", operation, num1, num2)

		err = os.WriteFile(path, []byte(fileContent), 0600)
		if err != nil {
			return fmt.Errorf("не вдалося створити або записати: %s", filename)
		}
	}

	return nil
}

func calculateFile(fileContent string) (float64, error) {
	values := strings.Fields(fileContent)

	if len(values) != 3 {
		return 0, errors.New("файл не містить необхідні дані")
	}

	num1, err := strconv.ParseFloat(values[1], 64)
	if err != nil {
		return 0, errors.New("файл містить нечисловий елемент")
	}
	num2, err := strconv.ParseFloat(values[2], 64)
	if err != nil {
		return 0, errors.New("файл містить нечисловий елемент")
	}

	var result float64
	switch values[0] {
	case "1":
		result = num1 + num2
	case "2":
		result = num1 * num2
	case "3":
		if num2 == 0 {
			return 0, errors.New("ділення на нуль")
		}
		result = num1 / num2
	case "4":
		if num1 < 0 || num2 < 0 {
			return 0, errors.New("корінь із відʼємного числа")
		}
		result = math.Sqrt(num1) + math.Sqrt(num2)
	case "5":
		result = num1*num1 + num2*num2
	default:
		return 0, errors.New("файл містить неправильне значення дії")
	}

	return result, nil
}

func calculateSum(dirPath string) (float64, error) {
	ch := make(chan Result, 20)

	for i := 1; i <= 20; i++ {
		go func() {
			filename := fmt.Sprintf("file_%d.txt", i)
			path := filepath.Join(dirPath, filename)

			content, errRead := os.ReadFile(path)
			if errRead != nil {
				ch <- Result{0, errors.New("не вдалося прочитати файл")}
				return
			}

			sum, errCalculate := calculateFile(string(content))
			if errCalculate != nil {
				ch <- Result{0, fmt.Errorf("файл %s: %w", filename, errCalculate)}
				return
			}

			ch <- Result{sum, nil}
		}()
	}

	sum := 0.0
	for i := 1; i <= 20; i++ {
		result := <-ch
		if result.err != nil {
			return 0, result.err
		}
		sum += result.data
	}

	return sum, nil
}

func task09() {
	dirPath := "task09_files"

	_, err := os.Stat(dirPath)
	if errors.Is(err, fs.ErrNotExist) {
		errGenerate := generateFiles(dirPath)
		if errGenerate != nil {
			fmt.Println("Помилка: ", errGenerate)
			return
		}
	} else if err != nil {
		fmt.Println("Помилка: ", err)
		return
	}

	sum, err := calculateSum(dirPath)
	if err != nil {
		fmt.Println("Помилка: ", err)
		return
	}

	filePath := filepath.Join(dirPath, "out.dat")
	data := fmt.Sprintf("%g\n", sum)
	err = os.WriteFile(filePath, []byte(data), 0600)
	if err != nil {
		fmt.Println("Помилка: ", err)
		return
	}
}
