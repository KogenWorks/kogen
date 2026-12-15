package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func gateLocalRead(project, victim string) {
	dir := filepath.Join(project, ".kogen", "local", "slug-identities")
	gate := filepath.Join(dir, "a-read-gate")
	check(syscall.Mkfifo(gate, 0600))
	go func() {
		writer, err := os.OpenFile(gate, os.O_WRONLY, 0)
		check(err)
		check(os.Remove(filepath.Join(dir, victim)))
		_, err = writer.WriteString("another-owner")
		check(err)
		check(writer.Close())
	}()
}

func main() {
	operation, project, raw := os.Args[1], os.Args[2], os.Args[3]
	if len(os.Args) == 5 {
		gateLocalRead(project, os.Args[4])
	}
	var slug string
	var err error
	switch operation {
	case "lookupSlug":
		slug, err = lookupSlug(project, raw)
	case "settleSlug":
		slug, err = settleSlug(project, raw)
	case "ownedSlug":
		var found bool
		slug, found, err = ownedSlug(project, raw)
		if err == nil && !found {
			check(fmt.Errorf("ownedSlug found no matching identity"))
		}
	default:
		check(fmt.Errorf("unknown slug operation %q", operation))
	}
	check(err)
	fmt.Println(slug)
}
