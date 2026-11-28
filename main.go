package main

import (
	"os"

	"github.com/actionplatform-playground/library-go-cobra/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
