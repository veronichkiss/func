package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func chooseSize(scanner *bufio.Scanner) int {
	for {
		fmt.Print("Выберите размер матриц: 2 или 3 → ")
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		switch input {
		case "2":
			return 2
		case "3":
			return 3
		}
		fmt.Println("Неверный ввод. Введите 2 или 3.")
	}
}

func showMenu(scanner *bufio.Scanner) int {
	for {
		fmt.Println("\n=== Калькулятор матриц ===")
		fmt.Println("1. Сложение матриц")
		fmt.Println("2. Умножение матрицы на число")
		fmt.Println("3. Умножение двух матриц")
		fmt.Println("4. Выход")
		fmt.Print("Выберите операцию (1–4): ")
		scanner.Scan()
		choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || choice < 1 || choice > 4 {
			fmt.Println("Ошибка: введите число от 1 до 4.")
			continue
		}
		return choice
	}
}

func handleAddition(scanner *bufio.Scanner, size int) {
	fmt.Println("\n→ Сложение двух матриц")
	fmt.Println("Первая матрица:")
	a := ReadMatrix(scanner, size)
	fmt.Println("Вторая матрица:")
	b := ReadMatrix(scanner, size)
	result := a.Add(b)
	fmt.Println("Результат сложения:")
	result.Print()
}

func handleScalarMultiplication(scanner *bufio.Scanner, size int) {
	fmt.Println("\n→ Умножение матрицы на число")
	fmt.Println("Матрица:")
	m := ReadMatrix(scanner, size)
	fmt.Print("Введите число: ")
	scanner.Scan()
	scalarStr := strings.TrimSpace(scanner.Text())
	scalar, err := strconv.ParseFloat(scalarStr, 64)
	if err != nil {
		fmt.Println("Ошибка: введено не число. Операция отменена.")
		return
	}
	result := m.MultiplyByScalar(scalar)
	fmt.Printf("Результат умножения на %.2f:\n", scalar)
	result.Print()
}

func handleMatrixMultiplication(scanner *bufio.Scanner, size int) {
	fmt.Println("\n→ Умножение двух матриц (A × B)")
	fmt.Println("Матрица A:")
	a := ReadMatrix(scanner, size)
	fmt.Println("Матрица B:")
	b := ReadMatrix(scanner, size)
	result := a.Multiply(b)
	fmt.Println("Результат умножения A × B:")
	result.Print()
}
