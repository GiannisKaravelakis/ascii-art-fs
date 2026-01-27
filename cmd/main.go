package main

import (
	"fmt"
	"os"

	"ascii-art-fs/internal"
)

func main() {
	var bannerFlag string
	var argument string

	if len(os.Args) > 3 || len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd [STRING] [BANNER] \n\nEX: go run ./cmd something standard")
		os.Exit(1)
	} else if len(os.Args) == 3 {
		if os.Args[2] == "standard" {
			bannerFlag = "standard"
			argument = os.Args[1]
		} else if os.Args[2] == "shadow" {
			bannerFlag = "shadow"
			argument = os.Args[1]
		} else if os.Args[2] == "thinkertoy" {
			bannerFlag = "thinkertoy"
			argument = os.Args[1]
		} else {
			fmt.Println("Usage: go run ./cmd [STRING] [BANNER] \n\nEX: go run ./cmd something standard")
			fmt.Println("\nThe acceptable banner options are: standard, shadow or thinkertoy!")
			os.Exit(2)
		}
	} else {
		bannerFlag = "standard"
		argument = os.Args[1]
	}

	for _, char := range argument {
		if char < ' ' || char > '~' {
			fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
			os.Exit(3)
		}
	}

	asciiMap, err := internal.FileRead(bannerFlag)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	output := internal.TransformChar(argument, asciiMap)

	fmt.Print(output)
}
