package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func clear() {
	fmt.Print("\033[H\033[2J")
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var address string
	var username string
	var password string
	
	clear()
	fmt.Println("gello world!")
	fmt.Println("Capital CLI starting...")

	fmt.Println("\nCapital address:")
	// locate and verify capital
	fmt.Print("> ")
	address, _ = reader.ReadString('\n')
	address = strings.TrimSpace(address)

	// authenticate into capital
	fmt.Println("\nUsername:")
	fmt.Print("> ")
	username, _ = reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Println("\nPassword:")
	fmt.Print("> ")
	password, _ = reader.ReadString('\n')
	password = strings.TrimSpace(password)

	clear()
	
	// capital overview
	// view all running tasks
	// connect to capital terminal
}
