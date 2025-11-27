package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func ReadMatrix(scanner *bufio.Scanner, size int) Matrix {
	fmt.Printf("Введите %d строки по %d элемента, разделённых пробелом:\n", size, size)
	matrix := make(Matrix, size)

outer:
	for i := 0; i < size; i++ {
		fmt.Printf("Строка %d: ", i+1)
		scanner.Scan()
		line := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(line)

		if len(parts) != size {
			fmt.Printf("Ошибка: ожидается %d чисел в строке. Повторите ввод строки %d.\n", size, i+1)
			i--
			continue outer
		}

		row := make([]float64, size)
		for j, part := range parts {
			num, err := strconv.ParseFloat(part, 64)
			if err != nil {
				fmt.Printf("Ошибка: '%s' — не число. Повторите ввод строки %d.\n", part, i+1)
				i--
				continue outer
			}
			row[j] = num
		}
		matrix[i] = row
	}

	return matrix
}
