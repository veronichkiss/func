package main

import "fmt"

func (m Matrix) Print() {
	for _, row := range m {
		for j, val := range row {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.2f", val)
		}
		fmt.Println()
	}
}

func printWelcome() {
	fmt.Println("Калькулятор матриц (2×2 и 3×3)")
}

func printGoodbye() {
	fmt.Println("До свидания!")
}
