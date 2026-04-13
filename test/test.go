package main

import "fmt"

func main() {
	var slice []int
	slice = append(slice, 1, 2, 3, 4, 5)
	fmt.Println([]any{1, 2, 3}...)
}
