package logger

import (
	"fmt"
)

func Print(message string) {
	fmt.Println(message)
}

func PrintErr(message string, err error) {
	fmt.Printf("[ERROR] %s: %v\n", message, err)
}
