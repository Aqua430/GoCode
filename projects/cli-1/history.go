package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var history []string
	for {
		fmt.Print("Введите команду: ")
		if !scanner.Scan() {
			return
		}
		text := scanner.Text()
		textSlice := strings.Fields(text)
		if len(textSlice) == 0 {
			continue
		}

		switch textSlice[0] {
		case "add":
			ok := checkArgs(textSlice, 2)
			if !ok {
				continue
			}

			combinedArgs := strings.Join(textSlice[1:], " ")
			history = append(history, combinedArgs)
			fmt.Println("Добавлено:", combinedArgs)
		case "history":
			if len(history) == 0 {
				fmt.Println("Пусто")
			} else {
				for i, line := range history {
					fmt.Printf("%d. %s\n", i, line)
				}
			}
		case "clear":
			history = nil
			fmt.Println("Очищено")
		case "delete":
			ok := checkArgs(textSlice, 2)
			if !ok {
				continue
			}

			i, ok := parseIndexAndCheckRange(textSlice, history)
			if !ok {
				continue
			}
			history = append(history[:i], history[i+1:]...)
			fmt.Println("Удалён элемент:", i)
		case "set":
			ok := checkArgs(textSlice, 3)
			if !ok {
				continue
			}

			i, ok := parseIndexAndCheckRange(textSlice, history)
			if !ok {
				continue
			}
			textSet := strings.Join(textSlice[2:], " ")
			history[i] = textSet
		case "help":
			printHelp()
		case "exit":
			return
		}
	}
}

func printHelp() {
	fmt.Println("add <arg>")
	fmt.Println("delete <index>")
	fmt.Println("set <index> <arg>")
	fmt.Println("history")
	fmt.Println("clear")
	fmt.Println("exit")
}

func parseIndexAndCheckRange(args []string, history []string) (int, bool) {
	i, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Println("Ошибка парсинга: ", err)
		return 0, false
	}
	if i < 0 || i >= len(history) {
		fmt.Println("Вне диапазона")
		return 0, false
	}
	return i, true
}

func checkArgs(input []string, args int) bool {
	if len(input) < args {
		fmt.Println("Ошибка: нет аргумента")
		return false
	}
	return true
}
