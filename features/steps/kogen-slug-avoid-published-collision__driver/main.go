package main

import (
	"fmt"
	"os"
)

func main() {
	var resolve func(string, string) (string, error)
	switch os.Args[1] {
	case "settleSlug":
		resolve = settleSlug
	case "lookupSlug":
		resolve = lookupSlug
	default:
		fmt.Fprintln(os.Stderr, "unknown slug operation", os.Args[1])
		os.Exit(2)
	}
	slug, err := resolve(os.Args[2], os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(slug)
}
