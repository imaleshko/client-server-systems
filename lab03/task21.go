package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func task21() {
	scanner := bufio.NewScanner(os.Stdin)
	product := 1

	fmt.Print("Введіть числа: ")
	scanner.Scan()

	fieldStr := strings.FieldsSeq(scanner.Text())

	for element := range fieldStr {
		num, err := strconv.Atoi(element)
		if err != nil {
			fmt.Print("У введеному рядку є нечисловий елемент\n")
			continue
		}
		product *= num
	}

	fmt.Printf("Добуток чисел: %d\n", product)
}
