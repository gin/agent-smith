package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter your message: ")
	scanner.Scan()
	userInput := scanner.Text()

	fmt.Printf("You entered: %s\n", userInput)
}
