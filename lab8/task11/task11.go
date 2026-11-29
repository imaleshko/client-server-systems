package task11

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func extremesInFile(fileName, result string) (err error) {
	file, err := os.Open(fileName)
	if err != nil {
		err = fmt.Errorf("помилка при відкритті файлу %s: %w", fileName, err)
		return err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("помилка при закритті файлу %s: %w", fileName, closeErr)
		}
	}()

	var maxv, minv int
	isInitiated := false
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		num, errParse := strconv.Atoi(scanner.Text())
		if errParse != nil {
			err = fmt.Errorf("помилка при конвертації %s у число при читанні файлу %s: %w", scanner.Text(), fileName, errParse)
			return err
		}
		if !isInitiated {
			maxv = num
			minv = num
			isInitiated = true
		}
		if num > maxv {
			maxv = num
		}
		if num < minv {
			minv = num
		}
	}
	if err = scanner.Err(); err != nil {
		return fmt.Errorf("помилка при читанні файлу %s: %w", fileName, err)
	}
	if !isInitiated {
		return fmt.Errorf("файл %s не містить цілих чисел", fileName)
	}

	resultLine := fmt.Sprintf("Найбільше число: %d\nНайменше число: %d", maxv, minv)
	fmt.Println(resultLine)

	err = os.WriteFile(result, []byte(resultLine+"\n"), 0o600)
	if err != nil {
		err = fmt.Errorf("помилка при записі у файл %s: %w", result, err)
		return err
	}

	return nil
}

func Task11() {
	err := extremesInFile(filepath.Join("task11", "file.txt"), filepath.Join("task11", "result.txt"))
	if err != nil {
		fmt.Println(err)
	}
}
