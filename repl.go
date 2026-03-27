package main

import ( 
	"strings"
	"fmt"
)

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	cleanInput := strings.Fields(text)
	fmt.Println(cleanInput)
	return cleanInput
}