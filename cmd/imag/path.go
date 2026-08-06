package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// pathStatus descreve se o comando `imag` esta disponivel no PATH do usuario.
type pathStatus struct {
	// OnPATH indica que `imag` resolve via LookPath.
	OnPATH bool
	// Resolved e o caminho absoluto encontrado no PATH (se OnPATH).
	Resolved string
	// ExePath e o binario em execucao (este processo).
	ExePath string
	// ExeDir e o diretorio do binario em execucao.
	ExeDir string
	// SameBinary indica se o imag do PATH e o mesmo arquivo deste processo.
	SameBinary bool
}

func resolveExecutable() (string, string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return "", "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, filepath.Dir(exe), nil
}

func inspectPathStatus() (pathStatus, error) {
	var status pathStatus
	exe, dir, err := resolveExecutable()
	if err != nil {
		return status, err
	}
	status.ExePath = exe
	status.ExeDir = dir

	// Nao usamos exec.LookPath direto: no Windows, se existir ./imag.exe no cwd,
	// o Go 1.19+ devolve ErrDot e "esconde" entradas absolutas validas no PATH.
	// Aqui so consideramos diretorios absolutos do PATH (comando global real).
	resolved, ok := lookPathAbsolute("imag")
	if !ok {
		return status, nil
	}

	status.OnPATH = true
	status.Resolved = resolved
	status.SameBinary = sameFilePath(status.ExePath, resolved)
	return status, nil
}

// lookPathAbsolute procura `name` apenas em entradas absolutas do PATH.
func lookPathAbsolute(name string) (string, bool) {
	names := commandNames(name)
	for _, dir := range splitPATH(os.Getenv("PATH")) {
		dir = strings.TrimSpace(dir)
		if dir == "" || dir == "." {
			continue
		}
		// Ignora entradas relativas — nao contam como "no PATH global".
		if !filepath.IsAbs(dir) {
			continue
		}
		for _, n := range names {
			candidate := filepath.Join(dir, n)
			info, err := os.Stat(candidate)
			if err != nil || info.IsDir() {
				continue
			}
			abs, err := filepath.Abs(candidate)
			if err != nil {
				abs = candidate
			}
			if link, err := filepath.EvalSymlinks(abs); err == nil {
				abs = link
			}
			return abs, true
		}
	}
	return "", false
}

func commandNames(base string) []string {
	base = strings.TrimSpace(base)
	if base == "" {
		return nil
	}
	if runtime.GOOS != "windows" {
		return []string{base}
	}

	// Windows: respeita PATHEXT (default .COM;.EXE;.BAT;.CMD)
	exts := []string{".exe", ".com", ".bat", ".cmd"}
	if raw := os.Getenv("PATHEXT"); raw != "" {
		parts := strings.Split(raw, ";")
		exts = exts[:0]
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if !strings.HasPrefix(p, ".") {
				p = "." + p
			}
			exts = append(exts, strings.ToLower(p))
		}
	}

	// Se o usuario ja passou com extensao, tenta so esse nome.
	if filepath.Ext(base) != "" {
		return []string{base}
	}

	out := make([]string, 0, len(exts)+1)
	out = append(out, base) // raro, mas valido
	lower := strings.ToLower(base)
	for _, ext := range exts {
		out = append(out, lower+ext)
	}
	return out
}

func sameFilePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// pathInstallPlan descreve como tornar `imag` disponivel no PATH.
type pathInstallPlan struct {
	// Mode: "copy" copia o binario para TargetDir; "path" adiciona ExeDir ao PATH do usuario.
	Mode string
	// TargetDir destino da copia (mode copy).
	TargetDir string
	// TargetPath caminho final do binario apos install (mode copy).
	TargetPath string
	// PathEntry entrada a adicionar no PATH do usuario (mode path).
	PathEntry string
	// Description texto legivel para o usuario autorizar.
	Description string
}

func planPathInstall(status pathStatus) (pathInstallPlan, error) {
	if status.OnPATH && status.SameBinary {
		return pathInstallPlan{}, fmt.Errorf("imag ja esta no PATH: %s", status.Resolved)
	}

	// Depois de `go install`, o binario novo costuma estar em GOPATH/bin, mas o
	// PATH ainda resolve um copy antigo (ex. ~/.local/bin) que vem *antes*.
	// Preferencia: sobrescrever exatamente o arquivo que o PATH acha primeiro.
	if status.OnPATH && !status.SameBinary && status.Resolved != "" {
		if ensureWritableDir(filepath.Dir(status.Resolved)) {
			return pathInstallPlan{
				Mode:        "copy",
				TargetDir:   filepath.Dir(status.Resolved),
				TargetPath:  status.Resolved,
				Description: fmt.Sprintf("atualizar o imag do PATH com este binario (%s)", status.Resolved),
			}, nil
		}
	}

	// Preferencia: copiar para um diretorio de usuario ja presente no PATH.
	// Assim nao polui o PATH e o comando `imag` passa a funcionar em novos shells.
	if targetDir, ok := preferUserBinDir(); ok {
		targetName := "imag"
		if runtime.GOOS == "windows" {
			targetName = "imag.exe"
		}
		targetPath := filepath.Join(targetDir, targetName)
		return pathInstallPlan{
			Mode:        "copy",
			TargetDir:   targetDir,
			TargetPath:  targetPath,
			Description: fmt.Sprintf("copiar este binario para %s (diretorio ja no PATH)", targetPath),
		}, nil
	}

	// Fallback: adicionar o diretorio do executavel atual ao PATH do usuario.
	return pathInstallPlan{
		Mode:        "path",
		PathEntry:   status.ExeDir,
		Description: fmt.Sprintf("adicionar %s ao PATH do usuario", status.ExeDir),
	}, nil
}

// preferUserBinDir escolhe um dir gravavel, de preferencia ja no PATH.
func preferUserBinDir() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	candidates := make([]string, 0, 8)
	if home != "" {
		candidates = append(candidates,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, "bin"),
			filepath.Join(home, "go", "bin"),
		)
	}
	if runtime.GOOS == "windows" {
		if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
			candidates = append(candidates, filepath.Join(localApp, "Programs"))
		}
		// D:\bin e comum em setups manuais Windows; so entra se ja existir e estiver no PATH.
		candidates = append(candidates, `D:\bin`)
	}

	pathEntries := splitPATH(os.Getenv("PATH"))
	onPath := func(dir string) bool {
		clean := filepath.Clean(dir)
		for _, entry := range pathEntries {
			if sameFilePath(filepath.Clean(entry), clean) {
				return true
			}
		}
		return false
	}

	// 1) candidato conhecido e ja no PATH e gravavel
	for _, dir := range candidates {
		if !onPath(dir) {
			continue
		}
		if ensureWritableDir(dir) {
			return dir, true
		}
	}

	// 2) qualquer entrada do PATH sob o home do usuario, gravavel
	if home != "" {
		homeClean := filepath.Clean(home)
		for _, entry := range pathEntries {
			clean := filepath.Clean(entry)
			if clean == "" || clean == "." {
				continue
			}
			if !isSubpath(homeClean, clean) && !looksLikeUserBin(clean) {
				continue
			}
			if ensureWritableDir(clean) {
				return clean, true
			}
		}
	}

	// 3) criar ~/.local/bin mesmo se ainda nao estiver no PATH — depois o plan
	//    poderia so copiar, mas sem estar no PATH o usuario ainda precisaria
	//    adicionar. So usamos se ja estiver no PATH (passo 1). Sem match: fallback path mode.
	return "", false
}

func looksLikeUserBin(dir string) bool {
	base := strings.ToLower(filepath.Base(dir))
	return base == "bin" || base == "scripts"
}

func isSubpath(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		root = strings.ToLower(root)
		path = strings.ToLower(path)
	}
	if path == root {
		return true
	}
	sep := string(os.PathSeparator)
	return strings.HasPrefix(path, root+sep)
}

func ensureWritableDir(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	testFile := filepath.Join(dir, ".imag-write-test")
	if err := os.WriteFile(testFile, []byte("ok"), 0o644); err != nil {
		return false
	}
	_ = os.Remove(testFile)
	return true
}

func splitPATH(value string) []string {
	if value == "" {
		return nil
	}
	parts := filepath.SplitList(value)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// applyPathInstall executa o plano (copy ou path). Requer autorizacao previa do caller.
func applyPathInstall(status pathStatus, plan pathInstallPlan) error {
	switch plan.Mode {
	case "copy":
		if err := os.MkdirAll(plan.TargetDir, 0o755); err != nil {
			return fmt.Errorf("criar diretorio destino: %w", err)
		}
		if err := copyFile(status.ExePath, plan.TargetPath); err != nil {
			return fmt.Errorf("copiar binario: %w", err)
		}
		// Unix: garantir bit de execucao
		if runtime.GOOS != "windows" {
			if err := os.Chmod(plan.TargetPath, 0o755); err != nil {
				return fmt.Errorf("chmod +x: %w", err)
			}
		}
		return nil
	case "path":
		return addUserPathEntry(plan.PathEntry)
	default:
		return fmt.Errorf("modo de instalacao desconhecido: %s", plan.Mode)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	// Escreve em arquivo temporario no mesmo dir e renomeia — menos chance de
	// deixar binario pela metade se o processo cair no meio.
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}

	// Windows: se dst existir e estiver em uso, Remove+Rename pode falhar.
	// Tentamos replace direto.
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(dst)
		if err2 := os.Rename(tmp, dst); err2 != nil {
			_ = os.Remove(tmp)
			return err2
		}
	}
	return nil
}

// confirmAuthorization pergunta sim/nao no terminal. Default e N (seguro).
func confirmAuthorization(reader *bufio.Reader, question string) (bool, error) {
	fmt.Fprintf(os.Stderr, "%s [y/N]: ", question)
	line, err := reader.ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes" || answer == "s" || answer == "sim", nil
}

// runInstallPath e o fluxo completo de --install-path.
// interactive=true pede autorizacao; yes=true ( --yes ) pula o prompt.
func runInstallPath(interactive bool, assumeYes bool) error {
	status, err := inspectPathStatus()
	if err != nil {
		return err
	}

	if status.OnPATH && status.SameBinary {
		fmt.Printf("OK: imag ja esta no PATH\n")
		fmt.Printf("  binario: %s\n", status.Resolved)
		return nil
	}

	if status.OnPATH && !status.SameBinary {
		fmt.Fprintf(os.Stderr, "Aviso: PATH resolve outro imag (copia possivelmente antiga):\n  %s\n", status.Resolved)
		fmt.Fprintf(os.Stderr, "Este processo (fonte da atualizacao):\n  %s\n", status.ExePath)
		fmt.Fprintf(os.Stderr, "A instalacao vai atualizar o arquivo do PATH com ESTE binario.\n")
	} else {
		fmt.Fprintf(os.Stderr, "imag nao esta disponivel como comando global no PATH.\n")
		fmt.Fprintf(os.Stderr, "Binario atual: %s\n", status.ExePath)
	}

	plan, err := planPathInstall(status)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Plano: %s\n", plan.Description)

	if !assumeYes {
		if !interactive {
			return fmt.Errorf("instalacao no PATH requer autorizacao; rode em um terminal ou use --yes com --install-path")
		}
		ok, confErr := confirmAuthorization(bufio.NewReader(os.Stdin), "Autoriza esta alteracao")
		if confErr != nil {
			return confErr
		}
		if !ok {
			return fmt.Errorf("instalacao cancelada pelo usuario")
		}
	}

	if err := applyPathInstall(status, plan); err != nil {
		return err
	}

	switch plan.Mode {
	case "copy":
		fmt.Printf("Instalado: %s\n", plan.TargetPath)
	case "path":
		fmt.Printf("PATH do usuario atualizado com: %s\n", plan.PathEntry)
	}
	fmt.Println("Abra um novo terminal (ou recarregue o PATH) e rode: imag -version")
	return nil
}

// maybeOfferPathInstall avisa quando o comando nao esta no PATH ou o PATH aponta
// para outro binario (caso tipico apos go install em GOPATH/bin).
// Nunca bloqueia agentes: so roda em sessao interativa e se o usuario nao pediu quiet.
func maybeOfferPathInstall(quiet bool) {
	if quiet || !isInteractiveSession() {
		return
	}

	status, err := inspectPathStatus()
	if err != nil {
		return
	}

	if !status.OnPATH {
		fmt.Fprintf(os.Stderr, "\nAviso: o comando `imag` nao esta no PATH deste shell.\n")
		fmt.Fprintf(os.Stderr, "Binario atual: %s\n", status.ExePath)
		fmt.Fprintf(os.Stderr, "Para registrar (pede autorizacao): imag -install-path\n")
		fmt.Fprintf(os.Stderr, "Ou com confirmacao automatica: imag -install-path -yes\n\n")
		return
	}

	if status.SameBinary {
		return
	}

	// PATH resolve outro arquivo — comum apos `go install` sem sincronizar o copy global.
	fmt.Fprintf(os.Stderr, "\nAviso: PATH usa outro imag (provavel copia antiga):\n")
	fmt.Fprintf(os.Stderr, "  PATH resolve: %s\n", status.Resolved)
	fmt.Fprintf(os.Stderr, "  este processo: %s\n", status.ExePath)
	fmt.Fprintf(os.Stderr, "Para atualizar o comando global com ESTE binario:\n")
	fmt.Fprintf(os.Stderr, "  \"%s\" -install-path\n", status.ExePath)
	fmt.Fprintf(os.Stderr, "  \"%s\" -install-path -yes\n\n", status.ExePath)
}

// printPathMismatchHint imprime diagnostico curto (version / check-path).
func printPathMismatchHint(status pathStatus) {
	if !status.OnPATH {
		fmt.Fprintf(os.Stderr, "path: not on PATH (exe=%s)\n", status.ExePath)
		fmt.Fprintf(os.Stderr, "hint: imag -install-path\n")
		return
	}
	if status.SameBinary {
		return
	}
	fmt.Fprintf(os.Stderr, "path-mismatch: true\n")
	fmt.Fprintf(os.Stderr, "path-resolved: %s\n", status.Resolved)
	fmt.Fprintf(os.Stderr, "exe: %s\n", status.ExePath)
	fmt.Fprintf(os.Stderr, "hint: \"%s\" -install-path -yes\n", status.ExePath)
}

// goBinImagPath devolve GOPATH/bin/imag[.exe] se existir.
func goBinImagPath() (string, bool) {
	gopath := strings.TrimSpace(os.Getenv("GOPATH"))
	if gopath == "" {
		// go env default: ~/go
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", false
		}
		gopath = filepath.Join(home, "go")
	}
	// GOPATH pode ser lista; usa o primeiro.
	if i := strings.IndexByte(gopath, filepath.ListSeparator); i >= 0 {
		gopath = gopath[:i]
	}
	name := "imag"
	if runtime.GOOS == "windows" {
		name = "imag.exe"
	}
	p := filepath.Join(gopath, "bin", name)
	if info, err := os.Stat(p); err == nil && !info.IsDir() {
		return p, true
	}
	return "", false
}

// upgradeRefreshHint mensagem unica para humanos/agentes apos update disponivel.
func upgradeRefreshHint() string {
	mod := "github.com/" + githubRepo + "/cmd/imag@latest"
	return fmt.Sprintf(
		"upgrade: go install %s\n"+
			"then sync PATH (required if you use -install-path / ~/.local/bin):\n"+
			"  \"$(go env GOPATH)/bin/imag\" -install-path -yes\n"+
			"Windows PowerShell:\n"+
			"  & \"$(go env GOPATH)\\bin\\imag.exe\" -install-path -yes",
		mod,
	)
}
