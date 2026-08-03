//go:build !windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// addUserPathEntry tenta persistir o dir no shell do usuario (bashrc/zshrc/profile).
// Em Unix a forma mais segura de "estar no PATH" costuma ser copiar para ~/.local/bin;
// este fallback so roda quando nenhum bin user-friendly esta disponivel.
func addUserPathEntry(dir string) error {
	dir = filepath.Clean(dir)
	if dir == "" {
		return fmt.Errorf("diretorio PATH vazio")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("home do usuario: %w", err)
	}

	line := fmt.Sprintf(`export PATH="%s:$PATH" # added by imag`, dir)
	// Marcador para nao duplicar em re-runs
	marker := "# added by imag"

	candidates := []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".bashrc"),
		filepath.Join(home, ".profile"),
	}

	// Preferir o rc do shell atual quando possivel
	shell := filepath.Base(os.Getenv("SHELL"))
	switch shell {
	case "zsh":
		candidates = []string{filepath.Join(home, ".zshrc"), filepath.Join(home, ".profile")}
	case "bash":
		candidates = []string{filepath.Join(home, ".bashrc"), filepath.Join(home, ".profile")}
	}

	var target string
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			target = c
			break
		}
	}
	if target == "" {
		target = candidates[0]
	}

	existing, _ := os.ReadFile(target)
	content := string(existing)
	if strings.Contains(content, dir) && strings.Contains(content, marker) {
		return nil
	}
	if strings.Contains(content, dir) {
		// ja referencia o dir de outro jeito — nao duplica
		return nil
	}

	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("escrever %s: %w", target, err)
	}
	defer f.Close()

	if !strings.HasSuffix(content, "\n") && len(content) > 0 {
		if _, err := f.WriteString("\n"); err != nil {
			return err
		}
	}
	if _, err := f.WriteString("\n" + line + "\n"); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Linha adicionada em %s\n", target)
	return nil
}
