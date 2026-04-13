package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	count := 0
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("Текущее состояние: ", count)

		printMenu()

		fmt.Print("Введите команду: ")
		if !scanner.Scan() {
			return
		}

		text := scanner.Text()
		number, err := strconv.Atoi(text)
		if err != nil {
			fmt.Println("Ошибка с парсингом: ", err)
			continue
		}

		switch number {
		case 1:
			count = increase(count)
		case 2:
			count = decrease(count)
		case 3:
			count = multiply(count)
		case 4:
			count = divide(count)
		case 5:
			displaySquare(count)
		case 6:
			count = resetCount()
		case 7:
			return
		default:
			fmt.Println("Введите цифру от 1 до 7")
		}
	}
}

func increase(count int) int {
	return count + 1
}

func decrease(count int) int {
	return count - 1
}

func multiply(count int) int {
	return count * 2
}

func divide(count int) int {
	return count / 2
}

func displaySquare(count int) {
	fmt.Println("квадрат: ", count*count)
}

func resetCount() int {
	return 0
}

func printMenu() {
	fmt.Println("1 - увеличить")
	fmt.Println("2 - уменьшить")
	fmt.Println("3 - умножить на 2")
	fmt.Println("4 - разделить на 2")
	fmt.Println("5 - показать квадрат")
	fmt.Println("6 - обнулить счет")
	fmt.Println("7 - выход")
}
