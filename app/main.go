package main

import (
	"fmt"
)

func main() {
	fmt.Print("$ ")
	var input string
	fmt.Scanln(&input)

	fmt.Printf("%s: command not found\n", input)

}
