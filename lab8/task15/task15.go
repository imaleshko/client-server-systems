package task15

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func sumOfEvenInFile(fileName, result string) (err error) {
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

	sum := 0
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		num, errParse := strconv.Atoi(scanner.Text())
		if errParse != nil {
			err = fmt.Errorf("помилка при конвертації %s у число при читанні файлу %s: %w", scanner.Text(), fileName, errParse)
			return err
		}
		if num%2 == 0 {
			sum += num
		}
	}
	if err = scanner.Err(); err != nil {
		return fmt.Errorf("помилка при читанні файлу %s: %w", fileName, err)
	}

	resultLine := fmt.Sprintf("Сума парних чисел: %d", sum)
	fmt.Println(resultLine)

	err = os.WriteFile(result, []byte(resultLine+"\n"), 0o600)
	if err != nil {
		err = fmt.Errorf("помилка при записі у файл %s: %w", result, err)
		return err
	}

	return nil
}

func Task15() {
	err := sumOfEvenInFile(filepath.Join("task15", "file.txt"), filepath.Join("task15", "result.txt"))
	if err != nil {
		fmt.Println(err)
	}
}
