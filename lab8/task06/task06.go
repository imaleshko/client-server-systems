package task06

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type setMap map[string]struct{}

func makeSliceAndSetFromFile(fileName string) (slice []string, set setMap, err error) {
	file, err := os.Open(fileName)
	if err != nil {
		err = fmt.Errorf("помилка при відкритті файлу %s: %w", fileName, err)
		return nil, nil, err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("помилка при закритті файлу %s: %w", fileName, closeErr)
		}
	}()

	set = make(setMap)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			slice = append(slice, line)
			set[line] = struct{}{}
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("помилка при читанні файлу %s: %w", fileName, err)
	}

	return slice, set, nil
}

func compareFiles(file1, file2, result string) (err error) {
	slice1, set1, err1 := makeSliceAndSetFromFile(file1)
	if err1 != nil {
		err1 = fmt.Errorf("помилка при отриманні даних з файлу %s: %w", file1, err1)
		return err1
	}

	slice2, set2, err2 := makeSliceAndSetFromFile(file2)
	if err2 != nil {
		err2 = fmt.Errorf("помилка при отриманні даних з файлу %s: %w", file2, err2)
		return err2
	}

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
	for _, line := range slice1 {
		if _, exist := set2[line]; !exist {
			_, errWrite := writer.WriteString(line + "\n")
			if errWrite != nil {
				err = fmt.Errorf("помилка при записі рядка %s у файл %s: %w", line, result, errWrite)
				return err
			}
			fmt.Println(line)
		}
	}
	for _, line := range slice2 {
		if _, exist := set1[line]; !exist {
			_, errWrite := writer.WriteString(line + "\n")
			if errWrite != nil {
				err = fmt.Errorf("помилка при записі рядка %s у файл %s: %w", line, result, errWrite)
				return err
			}
			fmt.Println(line)
		}
	}
	errFlush := writer.Flush()
	if errFlush != nil {
		err = fmt.Errorf("помилка при записі у файл %s: %w", result, errFlush)
		return err
	}
	return nil
}

func Task06() {
	err := compareFiles(
		filepath.Join("task06", "file1.txt"),
		filepath.Join("task06", "file2.txt"),
		filepath.Join("task06", "result.txt"),
	)
	if err != nil {
		fmt.Println(err)
	}
}
