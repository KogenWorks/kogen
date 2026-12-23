package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The steps compile this file into a private copy of cli only. COMMAND_TESTS_FAULT selects the one
// fault of a run; without it the copy behaves as the checkout does.
func fault() string { return os.Getenv("COMMAND_TESTS_FAULT") }

// faultLocalRead runs at the start of localRead.
func faultLocalRead(args []string) {
	if fault() == "slow completion" && len(args) > 0 && args[0] == "__complete" {
		time.Sleep(6 * time.Second)
	}
}

// faultLoadsPackages makes completion of the operations after "packages:" load the package rows.
func faultLoadsPackages(kind string, pos []string) bool {
	ops, ok := strings.CutPrefix(fault(), "packages:")
	if !ok || kind != "complete" {
		return false
	}
	for _, o := range strings.Split(ops, ",") {
		if o == pos[0] {
			return true
		}
	}
	return false
}

// faultStaysAfterPackages keeps a child that loaded the package rows running, so that a test which
// does not stop it is seen to leave it behind.
func faultStaysAfterPackages() {
	if strings.HasPrefix(fault(), "packages:") {
		time.Sleep(30 * time.Second)
	}
}

// faultDescription changes the description of every completion candidate.
func faultDescription(description any) any {
	if fault() == "different line" {
		return fmt.Sprint(description, " changed")
	}
	return description
}

// faultLogin runs in the kogen binary before its normal work.
func faultLogin(args []string) {
	if len(args) < 2 || args[0] != "provider" || args[1] != "login" {
		return
	}
	switch fault() {
	case "slow login":
		marker := filepath.Join(os.Getenv("HOME"), "login-paused")
		if _, err := os.Stat(marker); err == nil {
			return
		}
		if err := os.WriteFile(marker, nil, 0o600); err != nil {
			panic(err)
		}
		time.Sleep(16 * time.Second)
	case "login exits":
		fmt.Fprintln(os.Stderr, "marker: this login stopped at once")
		os.Exit(7)
	}
}
