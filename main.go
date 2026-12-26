package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

// version is the release this binary was built for.
const version = "0.1.2"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println(version)
		return
	}
	checkForUpdate()
	name := "world"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	color.New(color.FgGreen, color.Bold).Printf("Hello, %s!", name)
	fmt.Println(" This is the sign-action end-to-end test (Sonnet review).")
}
