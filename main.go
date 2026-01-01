package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("Go Calculator!")
	cmd := readLine("Enter Command: [a]dd, [s]ubtract, [m]ultipy, [d]ivide: ")

	fmt.Println(cmd)

	switch cmd {
	case "a":
		num1, num2 := getUserNumbers()
		fmt.Println(add(num1, num2))
	case "s":
		num1, num2 := getUserNumbers()
		fmt.Println(subtract(num1, num2))
	case "m":
		num1, num2 := getUserNumbers()
		fmt.Println(multiply(num1, num2))
	case "d":
		num1, num2 := getUserNumbers()
		result, err := divide(float64(num1), float64(num2))
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("%.2f\n", result)
	default:
		fmt.Println("Invalid input!")
	}
}

func readLine(message string) string {
	fmt.Print(message)
	var input string
	fmt.Scanln(&input)
	return input
}

func getUserNumbers() (int, int) {
	num1String := readLine("First Number: ")
	num1, err := strconv.Atoi(num1String)
	if err != nil {
		fmt.Println("Error in getting first number: ", err)
	}

	num2String := readLine("Second Number: ")
	num2, err := strconv.Atoi(num2String)
	if err != nil {
		fmt.Println("Error in getting second number: ", err)
	}

	return num1, num2
}

func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}