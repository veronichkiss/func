package main

import (
	"bufio"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	printWelcome()
	size := chooseSize(scanner)

	for {
		choice := showMenu(scanner)

		switch choice {
		case 1:
			handleAddition(scanner, size)
		case 2:
			handleScalarMultiplication(scanner, size)
		case 3:
			handleMatrixMultiplication(scanner, size)
		case 4:
			printGoodbye()
			os.Exit(0)
		}
	}
}
