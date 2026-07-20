package main

import (
	"fmt"
	"os"
)

func main() {
	done := make(chan error, 1)
	go func() {
		done <- os.Stdin.Close()
	}()
	if err := <-done; err != nil {
		fmt.Fprintln(os.Stderr, "close stdin:", err)
		os.Exit(1)
	}
	fmt.Println("PASS close stdin")
}
