package task07

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func reverseWordsInFile(fileName, result string) (err error) {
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

	resultFile, err := os.Create(result)
	if err != nil {
		err = fmt.Errorf("помилка при створенні файлу %s: %w", result, err)
		return err
	}
	defer func() {
		if closeErr := resultFile.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("помилка при закритті файлу %s: %w", result, closeErr)
		}
	}()

	writer := bufio.NewWriter(resultFile)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		words := strings.Fields(scanner.Text())
		for i, word := range words {
			runes := []rune(word)
			slices.Reverse(runes)
			words[i] = string(runes)
		}
		reversedLine := strings.Join(words, " ")
		_, errWrite := writer.WriteString(reversedLine + "\n")
		if errWrite != nil {
			err = fmt.Errorf("помилка при записі рядка %s у файл %s: %w", reversedLine, result, errWrite)
			return err
		}
	}
	if err = scanner.Err(); err != nil {
		return fmt.Errorf("помилка при читанні файлу %s: %w", fileName, err)
	}
	errFlush := writer.Flush()
	if errFlush != nil {
		err = fmt.Errorf("помилка при записі у файл %s: %w", result, errFlush)
		return err
	}
	return nil
}

func Task07() {
	err := reverseWordsInFile(filepath.Join("task07", "file.txt"), filepath.Join("task07", "result.txt"))
	if err != nil {
		fmt.Println(err)
	}
}
