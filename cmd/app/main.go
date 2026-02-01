package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}
	fmt.Println("task CLI started")
	fmt.Println("test")
	printHelp()

	command := os.Args[1]

	if command == "help" {
		printHelp()
		return
	}
	fmt.Println("Unknown command:", command)
}
func printHelp() {
	fmt.Println("Task CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("taskcli <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  help     Show this help")

}
