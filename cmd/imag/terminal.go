package main

import (
	"os"
)

// isTerminal reporta se o file descriptor e um TTY interativo.
// Agentes, pipes e CI nao sao TTY — nesses casos nunca pedimos confirmacao.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func isInteractiveSession() bool {
	if os.Getenv("CI") != "" {
		return false
	}
	// NO_COLOR nao indica non-interactive, mas varios runners setam isso junto
	// com ausencia de TTY. A regra principal e stdin+stderr como terminal.
	return isTerminal(os.Stdin) && isTerminal(os.Stderr)
}
