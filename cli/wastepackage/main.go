package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "--fixture" {
		fmt.Fprintln(os.Stderr, "usage: wastepackage --fixture")
		os.Exit(2)
	}
	fmt.Println("synthetic packaging fixture; waste minutes unknown")
}
