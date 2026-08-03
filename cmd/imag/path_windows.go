//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// addUserPathEntry adiciona dir ao PATH do usuario (HKCU Environment) via PowerShell.
// Evita setx (limite historico de 1024 chars) e usa a API .NET que tambem
// notifica o Windows da mudanca de ambiente.
func addUserPathEntry(dir string) error {
	dir = filepath.Clean(dir)
	if dir == "" {
		return fmt.Errorf("diretorio PATH vazio")
	}

	// PowerShell: le PATH do usuario, evita duplicata, grava de volta.
	// -NoProfile para ser rapido e previsivel.
	script := `
$dir = $env:IMAG_PATH_ENTRY
if ([string]::IsNullOrWhiteSpace($dir)) { Write-Error 'IMAG_PATH_ENTRY vazio'; exit 1 }
$current = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($null -eq $current) { $current = '' }
$parts = @()
if ($current.Trim() -ne '') {
  $parts = $current.Split(';') | ForEach-Object { $_.Trim() } | Where-Object { $_ -ne '' }
}
foreach ($p in $parts) {
  if ($p.Equals($dir, [System.StringComparison]::OrdinalIgnoreCase)) {
    Write-Output 'ALREADY'
    exit 0
  }
}
$newPath = if ($parts.Count -eq 0) { $dir } else { ($parts -join ';') + ';' + $dir }
[Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
Write-Output 'ADDED'
`
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "IMAG_PATH_ENTRY="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("atualizar PATH do usuario: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	result := strings.TrimSpace(string(out))
	if result != "ADDED" && result != "ALREADY" {
		// Alguns hosts misturam warnings; aceita se nao houve exit error.
		if !strings.Contains(result, "ADDED") && !strings.Contains(result, "ALREADY") {
			return fmt.Errorf("resposta inesperada ao atualizar PATH: %s", result)
		}
	}
	return nil
}
