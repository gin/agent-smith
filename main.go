package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter a message: ")
	getUserMessage := func() (string, bool) {
		if !scanner.Scan() {
			return "", false
		}
		return scanner.Text(), true
	}

	userMessage, ok := getUserMessage()
	if !ok {
		fmt.Println("\nNo message entered. Exiting.")
		return
	}

	fmt.Printf("You entered: %s\n", userMessage)
}
