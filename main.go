package main

import (
	"fmt"
	"os"

	"github.com/dungnguyen18-ntq/spec2md/cmd/spec2md"
)

func main() {
	if err := spec2md.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
