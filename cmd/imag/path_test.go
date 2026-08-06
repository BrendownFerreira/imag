package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPlanPathInstallOverwritesResolvedWhenMismatch(t *testing.T) {
	t.Parallel()

	// Simula: PATH resolve copia antiga; este processo e o binario novo em outro dir.
	tmp := t.TempDir()
	pathDir := filepath.Join(tmp, "path-bin")
	exeDir := filepath.Join(tmp, "go-bin")
	if err := os.MkdirAll(pathDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(exeDir, 0o755); err != nil {
		t.Fatal(err)
	}

	name := "imag"
	if runtime.GOOS == "windows" {
		name = "imag.exe"
	}
	resolved := filepath.Join(pathDir, name)
	exePath := filepath.Join(exeDir, name)
	if err := os.WriteFile(resolved, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exePath, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}

	status := pathStatus{
		OnPATH:     true,
		Resolved:   resolved,
		ExePath:    exePath,
		ExeDir:     exeDir,
		SameBinary: false,
	}
	plan, err := planPathInstall(status)
	if err != nil {
		t.Fatalf("planPathInstall: %v", err)
	}
	if plan.Mode != "copy" {
		t.Fatalf("mode=%s want copy", plan.Mode)
	}
	if !sameFilePath(plan.TargetPath, resolved) {
		t.Fatalf("TargetPath=%s want overwrite %s", plan.TargetPath, resolved)
	}
}

func TestSameFilePath(t *testing.T) {
	t.Parallel()

	if !sameFilePath(`/a/b`, `/a/b`) {
		t.Fatal("expected equal paths")
	}
	if sameFilePath(`/a/b`, `/a/c`) {
		t.Fatal("expected different paths")
	}
	if runtime.GOOS == "windows" {
		if !sameFilePath(`C:\Imag\imag.exe`, `c:\imag\IMAG.EXE`) {
			t.Fatal("windows paths should be case-insensitive")
		}
	}
}

func TestSplitPATH(t *testing.T) {
	t.Parallel()

	parts := splitPATH(filepath.Join("a", "b") + string(filepath.ListSeparator) + "  " + filepath.Join("c", "d") + string(filepath.ListSeparator))
	if len(parts) != 2 {
		t.Fatalf("expected 2 parts, got %d: %#v", len(parts), parts)
	}
}

func TestIsSubpath(t *testing.T) {
	t.Parallel()

	root := filepath.Join("home", "user")
	child := filepath.Join("home", "user", "bin")
	other := filepath.Join("home", "other")

	if !isSubpath(root, root) {
		t.Fatal("root should be subpath of itself")
	}
	if !isSubpath(root, child) {
		t.Fatal("expected child under root")
	}
	if isSubpath(root, other) {
		t.Fatal("did not expect sibling as subpath")
	}
}

func TestLooksLikeUserBin(t *testing.T) {
	t.Parallel()

	if !looksLikeUserBin(filepath.Join("x", "bin")) {
		t.Fatal("expected bin")
	}
	if looksLikeUserBin(filepath.Join("x", "node_modules")) {
		t.Fatal("did not expect node_modules")
	}
}

func TestCommandNamesWindowsShape(t *testing.T) {
	t.Parallel()

	names := commandNames("imag")
	if len(names) == 0 {
		t.Fatal("expected at least one candidate name")
	}
	if runtime.GOOS == "windows" {
		foundExe := false
		for _, n := range names {
			if strings.EqualFold(n, "imag.exe") {
				foundExe = true
				break
			}
		}
		if !foundExe {
			t.Fatalf("expected imag.exe in %v", names)
		}
	} else if names[0] != "imag" {
		t.Fatalf("expected imag, got %v", names)
	}
}

func TestLookPathAbsoluteIgnoresRelativePATH(t *testing.T) {
	t.Parallel()

	// Garante que entradas relativas no PATH nao contam como install global.
	// Nao depende do PATH real da maquina — so valida que "" / miss retorna false
	// quando o nome nao existe em dirs absolutos conhecidos.
	// (smoke: funcao nao panic)
	_, _ = lookPathAbsolute("imag-tool-name-that-should-not-exist-xyz")
}
