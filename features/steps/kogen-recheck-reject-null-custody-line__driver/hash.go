package main

import (
	"fmt"
	"os"

	"github.com/KogenAI/kogen-shaping/shape"
)

func main() {
	hash, err := shape.RecheckDraftHash(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(hash)
}
