package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var (
		number1 float64
		err     error
		result  float64
	)

	for {
		fmt.Print("Введите первое число (или нажми Enter, чтобы взять прошлый результат): ")
		if !scanner.Scan() {
			return
		}
		text1 := scanner.Text()
		switch text1 {
		case "exit":
			return
		case "":
			number1 = result
		default:
			number1, err = strconv.ParseFloat(text1, 64)
			if err != nil {
				fmt.Println("Ошибка с парсингом: ", err)
				continue
			}
		}

		fmt.Print("Введите операцию(+, -, *, /): ")
		if !scanner.Scan() {
			return
		}
		op := scanner.Text()

		if op == "exit" {
			return
		}

		if op != "+" && op != "-" && op != "*" && op != "/" {
			fmt.Println("Ошибка: введите корректную операцию")
			continue
		}

		fmt.Print("Введите второе число: ")
		if !scanner.Scan() {
			return
		}
		text2 := scanner.Text()
		if text2 == "exit" {
			return
		}
		number2, err := strconv.ParseFloat(text2, 64)
		if err != nil {
			fmt.Println("Ошибка с парсингом: ", err)
			continue
		}

		switch op {
		case "+":
			result = add(number1, number2)
			fmt.Println("Результат: ", result)
		case "-":
			result = minus(number1, number2)
			fmt.Println("Результат: ", result)
		case "*":
			result = multiply(number1, number2)
			fmt.Println("Результат: ", result)
		case "/":
			result = divide(number1, number2)
			fmt.Println("Результат: ", result)
		}
	}
}

func add(a, b float64) float64 {
	return a + b
}

func minus(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) float64 {
	if b == 0 {
		fmt.Println("Ошибка: нельзя делить на ноль")
		return 0
	}
	return a / b
}
