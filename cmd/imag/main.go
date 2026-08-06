package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gen2brain/avif"
	"github.com/gen2brain/webp"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
)

// Fonte de verdade embutida para go install / go build sem ldflags.
// Em release, -X main.version=... ainda pode sobrescrever.
//
//go:embed VERSION
var embeddedVersion string

var supportedInputExts = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
	".bmp":  {},
	".tiff": {},
	".tif":  {},
	".gif":  {},
	".heic": {},
	".heif": {},
	".jfif": {},
	".webp": {},
	".avif": {},
}

// Formatos de saída aceitos por -format / -to.
// auto não entra aqui (é modo, não extensão de arquivo).
var targetExts = map[string]struct{}{
	".avif": {},
	".webp": {},
	".png":  {},
	".jpeg": {},
	".jpg":  {},
}

const autoTargetMode = "auto"

// version: ldflags "-X main.version=..." tem prioridade; senao usa VERSION embutido.
// "dev" so aparece se o embed estiver vazio (nao deveria no repo).
var version = "dev"

func init() {
	if version != "dev" && strings.TrimSpace(version) != "" {
		return
	}
	if v := strings.TrimSpace(embeddedVersion); v != "" {
		version = v
	}
}

const githubRepo = "BrendownFerreira/imag"

// bate na API do GitHub e devolve a tag mais recente.
// qualquer erro de rede vira string vazia — não quero que isso quebre a execução principal
func fetchLatestVersion() string {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("https://api.github.com/repos/" + githubRepo + "/releases/latest")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return ""
	}

	return release.TagName
}

// dispara o check em background e devolve um canal.
// o HTTP tem timeout curto; no fim do run esperamos o canal (no máximo ~3s).
func startUpdateCheck() <-chan string {
	ch := make(chan string, 1)
	if version == "dev" {
		close(ch)
		return ch
	}
	go func() {
		defer close(ch)
		latest := fetchLatestVersion()
		if latest != "" && latest != version {
			ch <- latest
		}
	}()
	return ch
}

// espera o check de update; string vazia = sem update, offline, ou build dev.
func waitUpdateCheck(ch <-chan string) string {
	latest, ok := <-ch
	if !ok {
		return ""
	}
	return latest
}

// preenche report + stderr para agentes. nunca instala nada; nao muda exit code.
func applyUpdateHint(cfg config, report *runReport, latest string) {
	if latest == "" {
		return
	}
	report.UpdateAvailable = true
	report.LatestVersion = latest

	// agentes (-json): campos no manifesto + linha no stderr (stdout fica so JSON)
	if cfg.jsonOutput {
		fmt.Fprintf(os.Stderr, "update available: %s → %s (https://github.com/%s/releases/latest)\n", version, latest, githubRepo)
		fmt.Fprintln(os.Stderr, upgradeRefreshHint())
	}
}

func printHumanUpdateHint(cfg config, latest string) {
	if latest == "" || cfg.quiet || cfg.jsonOutput {
		return
	}
	fmt.Printf("\nNova versao disponivel: %s → %s\n", version, latest)
	fmt.Printf("https://github.com/%s/releases/latest\n", githubRepo)
	fmt.Println(upgradeRefreshHint())
}

// testei bastante esses valores — bom equilíbrio entre peso e qualidade pra assets web
const (
	defaultSEOQualityWebP = 82
	defaultSEOQualityAVIF = 60
	defaultSEOQualityJPEG = 85
	// PNG é lossless; quality no report/preset é só marcador (encode ignora perda).
	defaultPNGQualityMarker = 100
)

// perfil pronto pra uso — o usuário passa --preset e não precisa ficar ajustando quality e resize na mão
// cada campo é opcional, só entra quando a flag manual equivalente não foi informada
type presetProfile struct {
	webpQuality int
	avifQuality int
	jpegQuality int
	pngQuality  int
	maxWidth    int
	maxHeight   int
}

var presetProfiles = map[string]presetProfile{
	"seo": {
		webpQuality: defaultSEOQualityWebP,
		avifQuality: defaultSEOQualityAVIF,
		jpegQuality: defaultSEOQualityJPEG,
		pngQuality:  defaultPNGQualityMarker,
		maxWidth:    1920,
	},
	"ecommerce": {
		webpQuality: 80,
		avifQuality: 58,
		jpegQuality: 85,
		pngQuality:  defaultPNGQualityMarker,
		maxWidth:    1600,
		maxHeight:   1600,
	},
	"thumbnail": {
		webpQuality: 72,
		avifQuality: 50,
		jpegQuality: 75,
		pngQuality:  defaultPNGQualityMarker,
		maxWidth:    600,
		maxHeight:   600,
	},
}

// tudo que a CLI resolve antes de começar a converter — flags, fallbacks e caminhos absolutos
type config struct {
	targetExt   string
	inputPath   string
	outputPath  string
	quality     int
	maxWidth    int
	maxHeight   int
	overwrite   bool
	dryRun      bool
	verbose     bool
	quiet       bool
	jsonOutput  bool
	preset      string
	includeExts map[string]struct{}
	excludeExts map[string]struct{}
	ignoreDirs  map[string]struct{}

	// meta-comandos (nao disparam conversao)
	showVersion bool
	installPath bool
	assumeYes   bool
	checkPath   bool

	// marco se a flag foi passada de verdade pra o preset não sobrescrever
	// o que o usuário escolheu — inclusive quando o valor é 0 pra desativar
	qualitySet   bool
	maxWidthSet  bool
	maxHeightSet bool
}

// garante que sempre vira .webp e não "webp" ou ".WEBP"
func normalizeExt(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	if !strings.HasPrefix(value, ".") {
		value = "." + value
	}
	return value
}

// transforma "png,jpg,webp" num map de extensões normalizadas.
// retorna nil se o usuário não passou nada, que é o caso mais comum
func parseExtFilter(name, value string) (map[string]struct{}, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	filter := make(map[string]struct{})
	for item := range strings.SplitSeq(value, ",") {
		ext := normalizeExt(item)
		if ext == "" {
			continue
		}

		if _, ok := supportedInputExts[ext]; !ok {
			return nil, fmt.Errorf("%s invalido: extensao nao suportada %s", name, ext)
		}

		filter[ext] = struct{}{}
	}

	if len(filter) == 0 {
		return nil, nil
	}

	return filter, nil
}

// mesmo esquema mas pra diretórios — limpa barra do final pra não ter surpresa no match
func parseDirFilter(value string) map[string]struct{} {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	filter := make(map[string]struct{})
	for item := range strings.SplitSeq(value, ",") {
		dirName := strings.TrimSpace(strings.ToLower(item))
		if dirName == "" {
			continue
		}

		dirName = strings.Trim(dirName, "/\\")
		if dirName == "" {
			continue
		}

		filter[dirName] = struct{}{}
	}

	if len(filter) == 0 {
		return nil
	}

	return filter
}

// modo interativo pra quando o usuário esquece de passar --to ou --format
func askTargetExt() (string, error) {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("Extensão alvo (avif, webp, png, jpeg ou jpg): ")

		value, err := reader.ReadString('\n')
		if err != nil && len(value) == 0 {
			return "", err
		}

		value = normalizeExt(value)
		if _, ok := targetExts[value]; ok {
			return value, nil
		}

		fmt.Println("Extensão inválida. Use avif, webp, png, jpeg, jpg ou auto via flag.")
	}
}

func isJPEGTargetExt(targetExt string) bool {
	return targetExt == ".jpg" || targetExt == ".jpeg"
}

func isAutoTargetMode(target string) bool {
	return strings.EqualFold(strings.TrimSpace(target), autoTargetMode)
}

func resolvePresetQuality(presetName, targetExt string) (int, bool) {
	profile, ok := presetProfiles[presetName]
	if !ok {
		return 0, false
	}

	switch {
	case targetExt == ".webp":
		return profile.webpQuality, true
	case targetExt == ".avif":
		return profile.avifQuality, true
	case isJPEGTargetExt(targetExt):
		return profile.jpegQuality, true
	case targetExt == ".png":
		return profile.pngQuality, true
	default:
		return 0, false
	}
}

func resolvePresetProfile(presetName string) (presetProfile, bool) {
	profile, ok := presetProfiles[presetName]
	return profile, ok
}

func resolveDefaultQuality(targetExt string) int {
	switch {
	case targetExt == ".webp":
		return defaultSEOQualityWebP
	case targetExt == ".avif":
		return defaultSEOQualityAVIF
	case isJPEGTargetExt(targetExt):
		return defaultSEOQualityJPEG
	case targetExt == ".png":
		return defaultPNGQualityMarker
	default:
		return defaultSEOQualityWebP
	}
}

// decide a qualidade final — manual bate tudo, depois o preset, depois o default por formato
func resolveQualityForTarget(cfg config, targetExt string) int {
	if cfg.qualitySet && cfg.quality > 0 {
		return cfg.quality
	}

	if presetQuality, ok := resolvePresetQuality(cfg.preset, targetExt); ok {
		return presetQuality
	}

	return resolveDefaultQuality(targetExt)
}

// no modo auto: png/gif/bmp vão pra webp porque são assets de interface.
// foto vai pra avif. já está no formato alvo? fica como está, sem recodificar à toa
func resolveTargetExtForSource(cfg config, sourceExt string) string {
	if !isAutoTargetMode(cfg.targetExt) {
		return cfg.targetExt
	}

	switch sourceExt {
	case ".png", ".gif", ".bmp":
		return ".webp"
	case ".webp", ".avif":
		return sourceExt
	default:
		return ".avif"
	}
}

// resolve tudo que vem da CLI e valida antes de qualquer coisa
func parseConfig() (config, error) {
	var cfg config
	var formatRaw string
	var includeRaw string
	var excludeRaw string
	var ignoreDirsRaw string

	flag.StringVar(&cfg.targetExt, "to", "", "Formato alvo legado: avif, webp, png, jpeg ou jpg")
	flag.StringVar(&formatRaw, "format", "", "Formato de saida: avif, webp, png, jpeg, jpg ou auto")
	flag.StringVar(&cfg.preset, "preset", "", "Preset opcional: seo, ecommerce ou thumbnail")
	flag.StringVar(&cfg.inputPath, "input", "", "Arquivo ou diretorio de origem")
	flag.StringVar(&cfg.outputPath, "output", "", "Arquivo ou diretorio de destino")
	flag.IntVar(&cfg.quality, "quality", 0, "Qualidade de saida (1-100). Se omitido, usa o padrao recomendado para SEO")
	flag.IntVar(&cfg.maxWidth, "max-width", 0, "Largura maxima opcional. Preserva proporcao e nao amplia imagens menores")
	flag.IntVar(&cfg.maxHeight, "max-height", 0, "Altura maxima opcional. Preserva proporcao e nao amplia imagens menores")
	flag.BoolVar(&cfg.overwrite, "overwrite", false, "Sobrescreve o arquivo de destino quando ele ja existir")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "Simula a execucao sem gravar arquivos")
	flag.BoolVar(&cfg.verbose, "verbose", false, "Exibe logs detalhados por arquivo durante a execucao")
	flag.BoolVar(&cfg.quiet, "quiet", false, "Reduz saida (so erros e resumo final minimo)")
	flag.BoolVar(&cfg.jsonOutput, "json", false, "Emite manifesto JSON no stdout (contrato para agentes/CI)")
	flag.BoolVar(&cfg.showVersion, "version", false, "Exibe a versao e sai")
	flag.BoolVar(&cfg.installPath, "install-path", false, "Detecta PATH e, com autorizacao, registra imag como comando global")
	flag.BoolVar(&cfg.assumeYes, "yes", false, "Confirma automaticamente prompts de autorizacao (use com -install-path)")
	flag.BoolVar(&cfg.checkPath, "check-path", false, "Verifica se imag esta no PATH e sai (exit 0=sim, 1=nao)")
	flag.StringVar(&includeRaw, "include", "", "Filtra por extensoes de entrada, separadas por virgula. Ex.: png,jpg")
	flag.StringVar(&excludeRaw, "exclude", "", "Exclui extensoes de entrada, separadas por virgula. Ex.: gif,bmp")
	flag.StringVar(&ignoreDirsRaw, "ignore-dirs", "", "Ignora diretorios por nome, separados por virgula. Ex.: node_modules,.git,dist")
	flag.Parse()

	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "quality":
			cfg.qualitySet = true
		case "max-width":
			cfg.maxWidthSet = true
		case "max-height":
			cfg.maxHeightSet = true
		}
	})

	// meta-comandos nao precisam de formato/input
	if cfg.showVersion || cfg.installPath || cfg.checkPath {
		return cfg, nil
	}

	if strings.TrimSpace(formatRaw) != "" {
		formatRaw = strings.TrimSpace(strings.ToLower(formatRaw))
	}
	if strings.TrimSpace(cfg.targetExt) != "" {
		cfg.targetExt = strings.TrimSpace(strings.ToLower(cfg.targetExt))
	}

	if formatRaw != "" && cfg.targetExt != "" && normalizeExt(cfg.targetExt) != normalizeExt(formatRaw) && !isAutoTargetMode(formatRaw) {
		return config{}, fmt.Errorf("use apenas uma entre format e to quando os valores forem diferentes")
	}

	if formatRaw != "" {
		if isAutoTargetMode(formatRaw) {
			cfg.targetExt = autoTargetMode
		} else {
			cfg.targetExt = normalizeExt(formatRaw)
		}
	} else if cfg.targetExt != "" {
		cfg.targetExt = normalizeExt(cfg.targetExt)
	}

	if cfg.targetExt != "" {
		if !isAutoTargetMode(cfg.targetExt) {
			if _, ok := targetExts[cfg.targetExt]; !ok {
				return config{}, fmt.Errorf("extensao alvo invalida: use avif, webp, png, jpeg, jpg ou auto")
			}
		}
	} else {
		// Agentes/CI/pipes: nunca bloquear em prompt. Default seguro = auto.
		if !isInteractiveSession() {
			cfg.targetExt = autoTargetMode
			if !cfg.quiet {
				fmt.Fprintf(os.Stderr, "Aviso: formato omitido em sessao nao interativa; usando --format auto\n")
			}
		} else {
			targetExt, err := askTargetExt()
			if err != nil {
				return config{}, err
			}
			cfg.targetExt = targetExt
		}
	}

	if cfg.inputPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return config{}, err
		}
		cfg.inputPath = cwd
	}

	inputPath, err := filepath.Abs(cfg.inputPath)
	if err != nil {
		return config{}, err
	}
	cfg.inputPath = inputPath

	if cfg.outputPath != "" {
		var outputPath string
		outputPath, err = filepath.Abs(cfg.outputPath)
		if err != nil {
			return config{}, err
		}
		cfg.outputPath = outputPath
	}

	if cfg.quality < 0 || cfg.quality > 100 {
		return config{}, fmt.Errorf("quality invalida: use um valor entre 1 e 100")
	}
	if cfg.maxWidth < 0 {
		return config{}, fmt.Errorf("max-width invalida: use 0 ou um valor positivo")
	}
	if cfg.maxHeight < 0 {
		return config{}, fmt.Errorf("max-height invalida: use 0 ou um valor positivo")
	}

	cfg.preset = strings.TrimSpace(strings.ToLower(cfg.preset))
	if cfg.preset != "" {
		if _, ok := presetProfiles[cfg.preset]; !ok {
			return config{}, fmt.Errorf("preset invalido: use seo, ecommerce ou thumbnail")
		}
	}

	if profile, ok := resolvePresetProfile(cfg.preset); ok {
		// preset só completa o que o usuário não definiu manualmente
		if !cfg.qualitySet && !isAutoTargetMode(cfg.targetExt) {
			if presetQuality, ok := resolvePresetQuality(cfg.preset, cfg.targetExt); ok {
				cfg.quality = presetQuality
			}
		}
		if !cfg.maxWidthSet {
			cfg.maxWidth = profile.maxWidth
		}
		if !cfg.maxHeightSet {
			cfg.maxHeight = profile.maxHeight
		}
	}

	if cfg.quality == 0 && !isAutoTargetMode(cfg.targetExt) {
		cfg.quality = resolveDefaultQuality(cfg.targetExt)
	}

	includeExts, err := parseExtFilter("include", includeRaw)
	if err != nil {
		return config{}, err
	}
	cfg.includeExts = includeExts

	excludeExts, err := parseExtFilter("exclude", excludeRaw)
	if err != nil {
		return config{}, err
	}
	cfg.excludeExts = excludeExts
	cfg.ignoreDirs = parseDirFilter(ignoreDirsRaw)

	return cfg, nil
}

func logVerbose(cfg config, format string, args ...any) {
	// verbose em JSON vai para stderr para nao corromper o manifesto no stdout
	if !cfg.verbose || cfg.quiet {
		return
	}
	if cfg.jsonOutput {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
		return
	}
	fmt.Printf(format+"\n", args...)
}

func logInfo(cfg config, format string, args ...any) {
	if cfg.quiet || cfg.jsonOutput {
		return
	}
	fmt.Printf(format+"\n", args...)
}

func hasExtFilter(filter map[string]struct{}) bool {
	return len(filter) > 0
}

// include e exclude nessa ordem: include limita o universo, exclude tira casos específicos
func shouldProcessExt(cfg config, ext string) bool {
	if hasExtFilter(cfg.includeExts) {
		if _, ok := cfg.includeExts[ext]; !ok {
			return false
		}
	}

	if hasExtFilter(cfg.excludeExts) {
		if _, ok := cfg.excludeExts[ext]; ok {
			return false
		}
	}

	return true
}

// entrada pode ser arquivo ou pasta — trato os dois casos aqui pra não duplicar flag parsing
func convertImages(cfg config) (runReport, error) {
	report := newRunReport(cfg)
	inputInfo, err := os.Stat(cfg.inputPath)
	if err != nil {
		return report, err
	}

	if !inputInfo.IsDir() {
		return convertSingleFile(cfg)
	}

	type job struct {
		sourcePath    string
		targetPath    string
		targetExt     string
		targetQuality int
	}

	numWorkers := runtime.NumCPU()
	jobs := make(chan job, numWorkers*2)

	var wg sync.WaitGroup
	var mu sync.Mutex

	addItem := func(item fileResult) {
		mu.Lock()
		defer mu.Unlock()
		report.add(item)
	}
	markOverwrite := func() {
		mu.Lock()
		defer mu.Unlock()
		report.markOverwritten()
	}

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				out, convErr := convertFile(j.sourcePath, j.targetPath, j.targetExt, j.targetQuality, cfg)
				if convErr != nil {
					fmt.Fprintf(os.Stderr, "Falha ao converter %s: %v\n", j.sourcePath, convErr)
					logVerbose(cfg, "[FAIL] %s -> %v", j.sourcePath, convErr)
					addItem(fileResultFailed(j.sourcePath, j.targetPath, j.targetExt, j.targetQuality, out, convErr))
					continue
				}
				logVerbose(cfg, "[CONVERT] %s -> %s (%d -> %d bytes)", j.sourcePath, j.targetPath, out.bytesIn, out.bytesOut)
				addItem(fileResultFromConvert(j.sourcePath, j.targetPath, j.targetExt, j.targetQuality, out, statusConverted, ""))
			}
		}()
	}

	outputRoot := cfg.outputPath

	walkErr := filepath.WalkDir(cfg.inputPath, func(path string, d fs.DirEntry, walkEntryErr error) error {
		if walkEntryErr != nil {
			fmt.Fprintf(os.Stderr, "Falha ao acessar %s: %v\n", path, walkEntryErr)
			addItem(fileResult{
				Source: path,
				Status: statusFailed,
				Error:  walkEntryErr.Error(),
			})
			return nil
		}

		if d.IsDir() {
			if shouldSkipDirectory(path, cfg.inputPath, outputRoot, cfg.ignoreDirs) {
				logVerbose(cfg, "[SKIP-DIR] %s", path)
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if _, ok := supportedInputExts[ext]; !ok {
			return nil
		}

		targetExt := resolveTargetExtForSource(cfg, ext)
		targetQuality := resolveQualityForTarget(cfg, targetExt)
		if isAutoTargetMode(cfg.targetExt) {
			logVerbose(cfg, "[AUTO] %s -> %s", path, targetExt)
		}

		if !shouldProcessExt(cfg, ext) {
			logVerbose(cfg, "[FILTER] %s -> extensao %s filtrada", path, ext)
			addItem(fileResultSkipped(path, "", "extension filtered", fileSize(path)))
			return nil
		}

		if ext == targetExt {
			logVerbose(cfg, "[SKIP] %s -> ja esta no formato alvo %s", path, targetExt)
			addItem(fileResultSkipped(path, "", "already target format "+targetExt, fileSize(path)))
			return nil
		}

		targetPath, err := buildTargetPath(path, cfg.inputPath, outputRoot, targetExt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Falha ao preparar destino %s: %v\n", path, err)
			addItem(fileResultFailed(path, "", targetExt, targetQuality, convertOutcome{bytesIn: fileSize(path)}, err))
			return nil
		}

		targetExists, err := pathExists(targetPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Falha ao verificar %s: %v\n", targetPath, err)
			addItem(fileResultFailed(path, targetPath, targetExt, targetQuality, convertOutcome{bytesIn: fileSize(path)}, err))
			return nil
		}

		// sem overwrite pula; com overwrite deixa passar e conta separado no resumo
		if targetExists {
			if !cfg.overwrite {
				logVerbose(cfg, "[SKIP] %s -> destino ja existe em %s", path, targetPath)
				addItem(fileResultSkipped(path, targetPath, "destination exists", fileSize(path)))
				return nil
			}
			markOverwrite()
			logVerbose(cfg, "[OVERWRITE] %s -> %s", path, targetPath)
		}

		if cfg.dryRun {
			bytesIn, w, h, _ := probeImage(path)
			logVerbose(cfg, "[SIMULATE] %s -> %s", path, targetPath)
			addItem(fileResultSimulated(path, targetPath, targetExt, targetQuality, bytesIn, w, h))
			return nil
		}

		jobs <- job{
			sourcePath:    path,
			targetPath:    targetPath,
			targetExt:     targetExt,
			targetQuality: targetQuality,
		}
		return nil
	})

	close(jobs)
	wg.Wait()

	report.finalize()
	return report, walkErr
}

// mesma lógica do recursivo mas só pra um arquivo
func convertSingleFile(cfg config) (runReport, error) {
	report := newRunReport(cfg)

	inputPath := cfg.inputPath
	outputPath := cfg.outputPath
	ext := strings.ToLower(filepath.Ext(inputPath))
	if _, ok := supportedInputExts[ext]; !ok {
		return report, fmt.Errorf("arquivo de entrada nao suportado: %s", inputPath)
	}

	targetExt := resolveTargetExtForSource(cfg, ext)
	targetQuality := resolveQualityForTarget(cfg, targetExt)
	if isAutoTargetMode(cfg.targetExt) {
		logVerbose(cfg, "[AUTO] %s -> %s", inputPath, targetExt)
	}

	if !shouldProcessExt(cfg, ext) {
		logVerbose(cfg, "[FILTER] %s -> extensao %s filtrada", inputPath, ext)
		report.add(fileResultSkipped(inputPath, "", "extension filtered", fileSize(inputPath)))
		return report, nil
	}

	if ext == targetExt {
		logVerbose(cfg, "[SKIP] %s -> ja esta no formato alvo %s", inputPath, targetExt)
		report.add(fileResultSkipped(inputPath, "", "already target format "+targetExt, fileSize(inputPath)))
		return report, nil
	}

	targetPath, err := resolveSingleFileOutput(inputPath, outputPath, targetExt)
	if err != nil {
		return report, err
	}

	targetExists, err := pathExists(targetPath)
	if err != nil {
		return report, err
	}

	if targetExists {
		if !cfg.overwrite {
			logVerbose(cfg, "[SKIP] %s -> destino ja existe em %s", inputPath, targetPath)
			report.add(fileResultSkipped(inputPath, targetPath, "destination exists", fileSize(inputPath)))
			return report, nil
		}
		report.markOverwritten()
		logVerbose(cfg, "[OVERWRITE] %s -> %s", inputPath, targetPath)
	}

	if cfg.dryRun {
		bytesIn, w, h, _ := probeImage(inputPath)
		logVerbose(cfg, "[SIMULATE] %s -> %s", inputPath, targetPath)
		report.add(fileResultSimulated(inputPath, targetPath, targetExt, targetQuality, bytesIn, w, h))
		return report, nil
	}

	out, convErr := convertFile(inputPath, targetPath, targetExt, targetQuality, cfg)
	if convErr != nil {
		logVerbose(cfg, "[FAIL] %s -> %v", inputPath, convErr)
		report.add(fileResultFailed(inputPath, targetPath, targetExt, targetQuality, out, convErr))
		// mantem compat: arquivo unico com falha de convert retorna error para exit 1
		// (batch usa exit 2 via report.Failed)
		return report, convErr
	}

	logVerbose(cfg, "[CONVERT] %s -> %s (%d -> %d bytes)", inputPath, targetPath, out.bytesIn, out.bytesOut)
	report.add(fileResultFromConvert(inputPath, targetPath, targetExt, targetQuality, out, statusConverted, ""))
	report.finalize()
	return report, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// evita entrar no diretório de saída se ele estiver dentro da entrada, e respeita o --ignore-dirs
func shouldSkipDirectory(path, inputRoot, outputRoot string, ignoredDirs map[string]struct{}) bool {
	if path == inputRoot {
		return false
	}

	cleanPath := filepath.Clean(path)
	dirName := strings.ToLower(filepath.Base(cleanPath))
	if len(ignoredDirs) > 0 {
		if _, ok := ignoredDirs[dirName]; ok {
			return true
		}
	}

	if outputRoot == "" {
		return false
	}

	cleanOutput := filepath.Clean(outputRoot)
	return cleanPath == cleanOutput || strings.HasPrefix(cleanPath, cleanOutput+string(os.PathSeparator))
}

// sem --output o convertido fica do lado do original.
// com --output preserva a estrutura de pastas dentro do destino
func buildTargetPath(sourcePath, inputRoot, outputRoot, targetExt string) (string, error) {
	if outputRoot == "" {
		return strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + targetExt, nil
	}

	relPath, err := filepath.Rel(inputRoot, sourcePath)
	if err != nil {
		return "", err
	}

	targetPath := filepath.Join(outputRoot, relPath)
	return strings.TrimSuffix(targetPath, filepath.Ext(targetPath)) + targetExt, nil
}

// se output for pasta usa o nome base, se for arquivo usa direto, se não existir trata como pasta
func resolveSingleFileOutput(inputPath, outputPath, targetExt string) (string, error) {
	if outputPath == "" {
		return strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + targetExt, nil
	}

	info, err := os.Stat(outputPath)
	if err == nil && info.IsDir() {
		baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath)) + targetExt
		return filepath.Join(outputPath, baseName), nil
	}

	if err == nil {
		return outputPath, nil
	}

	if !os.IsNotExist(err) {
		return "", err
	}

	if filepath.Ext(outputPath) == "" {
		baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath)) + targetExt
		return filepath.Join(outputPath, baseName), nil
	}

	return outputPath, nil
}

// lê, redimensiona se precisar, codifica — pipeline completo de um arquivo
func convertFile(sourcePath, targetPath, targetExt string, quality int, cfg config) (convertOutcome, error) {
	var out convertOutcome
	out.bytesIn = fileSize(sourcePath)

	img, err := decodeImage(sourcePath)
	if err != nil {
		return out, err
	}

	// só redimensiona se o usuário passou algum limite, senão vai no tamanho original mesmo
	originalBounds := img.Bounds()
	out.widthIn = originalBounds.Dx()
	out.heightIn = originalBounds.Dy()

	img, resized := resizeImageIfNeeded(img, cfg)
	out.widthOut = img.Bounds().Dx()
	out.heightOut = img.Bounds().Dy()
	if resized {
		logVerbose(
			cfg,
			"[RESIZE] %s -> %dx%d para %dx%d",
			sourcePath,
			out.widthIn,
			out.heightIn,
			out.widthOut,
			out.heightOut,
		)
	}

	if err := encodeImage(targetPath, targetExt, quality, img); err != nil {
		return out, err
	}

	out.bytesOut = fileSize(targetPath)
	return out, nil
}

func decodeImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// só redimensiona se precisar — sem max-width/height, passa direto pro encoder
func resizeImageIfNeeded(img image.Image, cfg config) (image.Image, bool) {
	targetWidth, targetHeight, resized := resolveResizeDimensions(img.Bounds().Dx(), img.Bounds().Dy(), cfg.maxWidth, cfg.maxHeight)
	if !resized {
		return img, false
	}

	// RGBA pra lidar com transparência sem dor de cabeça independente do formato de entrada
	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), xdraw.Over, nil)

	return dst, true
}

// preserva proporção e nunca amplia.
// se os dois limites forem informados, usa o mais restritivo pra não estourar nenhum dos dois
func resolveResizeDimensions(width, height, maxWidth, maxHeight int) (int, int, bool) {
	if width <= 0 || height <= 0 {
		return width, height, false
	}

	targetWidth := width
	targetHeight := height

	if maxWidth > 0 && targetWidth > maxWidth {
		targetHeight = (targetHeight * maxWidth) / targetWidth
		targetWidth = maxWidth
	}

	if maxHeight > 0 && targetHeight > maxHeight {
		targetWidth = (targetWidth * maxHeight) / targetHeight
		targetHeight = maxHeight
	}

	if targetWidth < 1 {
		targetWidth = 1
	}
	if targetHeight < 1 {
		targetHeight = 1
	}

	resized := targetWidth != width || targetHeight != height
	return targetWidth, targetHeight, resized
}

// JPEG não tem alpha: compõe sobre fundo branco antes de codificar.
func flattenOpaqueForJPEG(img image.Image) image.Image {
	bounds := img.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, bounds, img, bounds.Min, draw.Over)
	return dst
}

func clampJPEGQuality(quality int) int {
	if quality < 1 {
		return defaultSEOQualityJPEG
	}
	if quality > 100 {
		return 100
	}
	return quality
}

// cria o diretório de destino se não existir e codifica no formato certo
func encodeImage(path, targetExt string, quality int, img image.Image) (err error) {
	if mkdirErr := os.MkdirAll(filepath.Dir(path), 0o755); mkdirErr != nil {
		return mkdirErr
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer func() {
		closeErr := file.Close()
		if err == nil && closeErr != nil {
			err = closeErr
		}
		if err != nil {
			_ = os.Remove(path)
		}
	}()

	switch {
	case targetExt == ".webp":
		// method 6 = melhor compressão, mais lento — pra esse uso vale
		err = webp.Encode(file, img, webp.Options{
			Quality: quality,
			Method:  6,
		})
	case targetExt == ".avif":
		// mesma qualidade pra cor e alpha, mantém simples por enquanto
		err = avif.Encode(file, img, avif.Options{
			Quality:      quality,
			QualityAlpha: quality,
			Speed:        avif.DefaultSpeed,
		})
	case targetExt == ".png":
		// lossless; -quality não altera fidelidade visual
		encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
		err = encoder.Encode(file, img)
	case isJPEGTargetExt(targetExt):
		err = jpeg.Encode(file, flattenOpaqueForJPEG(img), &jpeg.Options{
			Quality: clampJPEGQuality(quality),
		})
	default:
		err = fmt.Errorf("extensão alvo não suportada: %s", targetExt)
	}

	return err
}

func main() {
	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao preparar execucao: %v\n", err)
		os.Exit(1)
	}

	if cfg.showVersion {
		fmt.Println(version)
		// Diagnostico barato: ajuda apos go install quando PATH ainda aponta para copia antiga.
		if status, err := inspectPathStatus(); err == nil {
			printPathMismatchHint(status)
		}
		return
	}

	if cfg.checkPath {
		status, pathErr := inspectPathStatus()
		if pathErr != nil {
			fmt.Fprintf(os.Stderr, "Erro ao verificar PATH: %v\n", pathErr)
			os.Exit(1)
		}
		if status.OnPATH {
			fmt.Printf("on-path: true\n")
			fmt.Printf("resolved: %s\n", status.Resolved)
			fmt.Printf("current: %s\n", status.ExePath)
			fmt.Printf("same-binary: %t\n", status.SameBinary)
			if !status.SameBinary {
				printPathMismatchHint(status)
				// mismatch ainda e "on path", mas sinaliza que o comando global pode estar velho
				os.Exit(0)
			}
			os.Exit(0)
		}
		fmt.Printf("on-path: false\n")
		fmt.Printf("current: %s\n", status.ExePath)
		printPathMismatchHint(status)
		os.Exit(1)
	}

	if cfg.installPath {
		if err := runInstallPath(isInteractiveSession(), cfg.assumeYes); err != nil {
			fmt.Fprintf(os.Stderr, "Erro no install-path: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Conversao precisa dos encoders; meta-comandos acima saem antes.
	webp.Init()
	avif.InitDecoder()
	avif.InitEncoder()

	updateCh := startUpdateCheck()

	// Aviso nao bloqueante se o binario atual nao esta no PATH (so TTY humano).
	// Em -json o aviso vai para stderr via maybeOffer (Fprintf stderr).
	maybeOfferPathInstall(cfg.quiet || cfg.jsonOutput)

	inputInfo, err := os.Stat(cfg.inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao acessar entrada: %v\n", err)
		os.Exit(1)
	}

	if inputInfo.IsDir() {
		logInfo(cfg, "Diretorio de entrada: %s", cfg.inputPath)
	} else {
		logInfo(cfg, "Arquivo de entrada: %s", cfg.inputPath)
	}

	if cfg.outputPath != "" {
		logInfo(cfg, "Destino: %s", cfg.outputPath)
	}

	logInfo(cfg, "Extensao alvo: %s", cfg.targetExt)
	if isAutoTargetMode(cfg.targetExt) {
		if cfg.qualitySet && cfg.quality > 0 {
			logInfo(cfg, "Qualidade: %d", cfg.quality)
		} else {
			logInfo(cfg, "Qualidade: auto por formato")
		}
	} else {
		logInfo(cfg, "Qualidade: %d", cfg.quality)
	}
	if cfg.preset != "" {
		logInfo(cfg, "Preset: %s", cfg.preset)
	}
	if cfg.maxWidth > 0 {
		logInfo(cfg, "Max-width: %d", cfg.maxWidth)
	}
	if cfg.maxHeight > 0 {
		logInfo(cfg, "Max-height: %d", cfg.maxHeight)
	}
	logInfo(cfg, "Overwrite: %t", cfg.overwrite)
	logInfo(cfg, "Dry-run: %t", cfg.dryRun)
	logInfo(cfg, "Verbose: %t", cfg.verbose)
	if hasExtFilter(cfg.includeExts) {
		logInfo(cfg, "Include: %s", strings.Join(sortedKeys(cfg.includeExts), ","))
	}
	if hasExtFilter(cfg.excludeExts) {
		logInfo(cfg, "Exclude: %s", strings.Join(sortedKeys(cfg.excludeExts), ","))
	}
	if len(cfg.ignoreDirs) > 0 {
		logInfo(cfg, "Ignore-dirs: %s", strings.Join(sortedKeys(cfg.ignoreDirs), ","))
	}

	report, err := convertImages(cfg)
	// Update check em paralelo: espera no max o timeout HTTP (~3s) se a conversao foi rapida.
	latest := waitUpdateCheck(updateCh)
	if err != nil {
		// Em -json ainda emitimos o manifesto parcial se houver items; senao erro so.
		if cfg.jsonOutput && len(report.Items) > 0 {
			report.OK = false
			applyUpdateHint(cfg, &report, latest)
			_ = writeJSONReport(os.Stdout, report)
		}
		fmt.Fprintf(os.Stderr, "Erro durante a conversao: %v\n", err)
		os.Exit(1)
	}

	applyUpdateHint(cfg, &report, latest)

	if cfg.jsonOutput {
		if err := writeJSONReport(os.Stdout, report); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao emitir JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		printHumanReport(cfg, report)
		printHumanUpdateHint(cfg, latest)
	}

	// Exit codes estaveis para CI e agentes:
	// 0 = ok, 1 = erro fatal (ja tratado acima), 2 = falhas parciais em arquivos
	// Update disponivel NUNCA muda o exit code.
	if report.Failed > 0 {
		os.Exit(2)
	}
}

// só pra deixar a saída dos filtros sempre na mesma ordem
func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
