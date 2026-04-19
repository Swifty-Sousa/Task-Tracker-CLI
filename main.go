package main

import (
	"bufio"
	"fmt"
	"os"
)

type Task struct {
	id          int
	description string
	status      string
	createdAt   string
	updatedAt   string
}

func main() {
	fmt.Println("Welcome to Task Tracker!")
	fmt.Println("enter your task command, or type 'help' for a list of commands")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		scanner.Scan()
		break
	}

}
