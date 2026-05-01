package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gen2brain/avif"
	"github.com/gen2brain/webp"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
)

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

var targetExts = map[string]struct{}{
	".avif": {},
	".webp": {},
}

const autoTargetMode = "auto"

// injetado via ldflags no build: -X main.version=vX.Y.Z
// se ficar "dev" é porque foi compilado direto, sem release — pula o check de update
var version = "dev"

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
// no main faço um select sem bloquear no final — se já chegou exibe, se não chegou ignora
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

// testei bastante esses valores — bom equilíbrio entre peso e qualidade pra assets web
const (
	defaultSEOQualityWebP = 82
	defaultSEOQualityAVIF = 60
)

// resumo acumulado da execução, exibido no final
type stats struct {
	converted   int
	overwritten int
	skipped     int
	failed      int
	simulated   int
}

// perfil pronto pra uso — o usuário passa --preset e não precisa ficar ajustando quality e resize na mão
// cada campo é opcional, só entra quando a flag manual equivalente não foi informada
type presetProfile struct {
	webpQuality int
	avifQuality int
	maxWidth    int
	maxHeight   int
}

var presetProfiles = map[string]presetProfile{
	"seo": {
		webpQuality: defaultSEOQualityWebP,
		avifQuality: defaultSEOQualityAVIF,
		maxWidth:    1920,
	},
	"ecommerce": {
		webpQuality: 80,
		avifQuality: 58,
		maxWidth:    1600,
		maxHeight:   1600,
	},
	"thumbnail": {
		webpQuality: 72,
		avifQuality: 50,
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
	preset      string
	includeExts map[string]struct{}
	excludeExts map[string]struct{}
	ignoreDirs  map[string]struct{}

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
		fmt.Print("Extensão alvo (avif ou webp): ")

		value, err := reader.ReadString('\n')
		if err != nil && len(value) == 0 {
			return "", err
		}

		value = normalizeExt(value)
		if _, ok := targetExts[value]; ok {
			return value, nil
		}

		fmt.Println("Extensão inválida. Use avif ou webp.")
	}
}

func isAutoTargetMode(target string) bool {
	return strings.EqualFold(strings.TrimSpace(target), autoTargetMode)
}

func resolvePresetQuality(presetName, targetExt string) (int, bool) {
	profile, ok := presetProfiles[presetName]
	if !ok {
		return 0, false
	}

	switch targetExt {
	case ".webp":
		return profile.webpQuality, true
	case ".avif":
		return profile.avifQuality, true
	default:
		return 0, false
	}
}

func resolvePresetProfile(presetName string) (presetProfile, bool) {
	profile, ok := presetProfiles[presetName]
	return profile, ok
}

func resolveDefaultQuality(targetExt string) int {
	switch targetExt {
	case ".webp":
		return defaultSEOQualityWebP
	case ".avif":
		return defaultSEOQualityAVIF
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

	flag.StringVar(&cfg.targetExt, "to", "", "Formato alvo legado: avif ou webp")
	flag.StringVar(&formatRaw, "format", "", "Formato de saida: avif, webp ou auto")
	flag.StringVar(&cfg.preset, "preset", "", "Preset opcional: seo, ecommerce ou thumbnail")
	flag.StringVar(&cfg.inputPath, "input", "", "Arquivo ou diretorio de origem")
	flag.StringVar(&cfg.outputPath, "output", "", "Arquivo ou diretorio de destino")
	flag.IntVar(&cfg.quality, "quality", 0, "Qualidade de saida (1-100). Se omitido, usa o padrao recomendado para SEO")
	flag.IntVar(&cfg.maxWidth, "max-width", 0, "Largura maxima opcional. Preserva proporcao e nao amplia imagens menores")
	flag.IntVar(&cfg.maxHeight, "max-height", 0, "Altura maxima opcional. Preserva proporcao e nao amplia imagens menores")
	flag.BoolVar(&cfg.overwrite, "overwrite", false, "Sobrescreve o arquivo de destino quando ele ja existir")
	flag.BoolVar(&cfg.dryRun, "dry-run", false, "Simula a execucao sem gravar arquivos")
	flag.BoolVar(&cfg.verbose, "verbose", false, "Exibe logs detalhados por arquivo durante a execucao")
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
				return config{}, fmt.Errorf("extensao alvo invalida: use avif, webp ou auto")
			}
		}
	} else {
		targetExt, err := askTargetExt()
		if err != nil {
			return config{}, err
		}
		cfg.targetExt = targetExt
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
	if !cfg.verbose {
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
func convertImages(cfg config) (stats, error) {
	var result stats
	inputInfo, err := os.Stat(cfg.inputPath)
	if err != nil {
		return result, err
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
	var converted, failed atomic.Int64

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if err := convertFile(j.sourcePath, j.targetPath, j.targetExt, j.targetQuality, cfg); err != nil {
					fmt.Fprintf(os.Stderr, "Falha ao converter %s: %v\n", j.sourcePath, err)
					logVerbose(cfg, "[FAIL] %s -> %v", j.sourcePath, err)
					failed.Add(1)
					continue
				}
				logVerbose(cfg, "[CONVERT] %s -> %s", j.sourcePath, j.targetPath)
				converted.Add(1)
			}
		}()
	}

	outputRoot := cfg.outputPath

	walkErr := filepath.WalkDir(cfg.inputPath, func(path string, d fs.DirEntry, walkEntryErr error) error {
		if walkEntryErr != nil {
			failed.Add(1)
			fmt.Fprintf(os.Stderr, "Falha ao acessar %s: %v\n", path, walkEntryErr)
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
			result.skipped++
			logVerbose(cfg, "[FILTER] %s -> extensao %s filtrada", path, ext)
			return nil
		}

		if ext == targetExt {
			result.skipped++
			logVerbose(cfg, "[SKIP] %s -> ja esta no formato alvo %s", path, targetExt)
			return nil
		}

		targetPath, err := buildTargetPath(path, cfg.inputPath, outputRoot, targetExt)
		if err != nil {
			failed.Add(1)
			fmt.Fprintf(os.Stderr, "Falha ao preparar destino %s: %v\n", path, err)
			return nil
		}

		targetExists, err := pathExists(targetPath)
		if err != nil {
			failed.Add(1)
			fmt.Fprintf(os.Stderr, "Falha ao verificar %s: %v\n", targetPath, err)
			return nil
		}

		// sem overwrite pula; com overwrite deixa passar e conta separado no resumo
		if targetExists {
			if !cfg.overwrite {
				result.skipped++
				logVerbose(cfg, "[SKIP] %s -> destino ja existe em %s", path, targetPath)
				return nil
			}
			result.overwritten++
			logVerbose(cfg, "[OVERWRITE] %s -> %s", path, targetPath)
		}

		if cfg.dryRun {
			// analisa tudo mas não grava nada — útil pra conferir antes de rodar de verdade
			result.simulated++
			logVerbose(cfg, "[SIMULATE] %s -> %s", path, targetPath)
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

	result.converted = int(converted.Load())
	result.failed += int(failed.Load())

	return result, walkErr
}

// mesma lógica do recursivo mas só pra um arquivo
func convertSingleFile(cfg config) (stats, error) {
	var result stats

	inputPath := cfg.inputPath
	outputPath := cfg.outputPath
	ext := strings.ToLower(filepath.Ext(inputPath))
	if _, ok := supportedInputExts[ext]; !ok {
		return result, fmt.Errorf("arquivo de entrada nao suportado: %s", inputPath)
	}

	targetExt := resolveTargetExtForSource(cfg, ext)
	targetQuality := resolveQualityForTarget(cfg, targetExt)
	if isAutoTargetMode(cfg.targetExt) {
		logVerbose(cfg, "[AUTO] %s -> %s", inputPath, targetExt)
	}

	if !shouldProcessExt(cfg, ext) {
		result.skipped++
		logVerbose(cfg, "[FILTER] %s -> extensao %s filtrada", inputPath, ext)
		return result, nil
	}

	if ext == targetExt {
		result.skipped++
		logVerbose(cfg, "[SKIP] %s -> ja esta no formato alvo %s", inputPath, targetExt)
		return result, nil
	}

	targetPath, err := resolveSingleFileOutput(inputPath, outputPath, targetExt)
	if err != nil {
		return result, err
	}

	targetExists, err := pathExists(targetPath)
	if err != nil {
		return result, err
	}

	if targetExists {
		if !cfg.overwrite {
			result.skipped++
			logVerbose(cfg, "[SKIP] %s -> destino ja existe em %s", inputPath, targetPath)
			return result, nil
		}
		result.overwritten++
		logVerbose(cfg, "[OVERWRITE] %s -> %s", inputPath, targetPath)
	}

	if cfg.dryRun {
		result.simulated++
		logVerbose(cfg, "[SIMULATE] %s -> %s", inputPath, targetPath)
		return result, nil
	}

	if err := convertFile(inputPath, targetPath, targetExt, targetQuality, cfg); err != nil {
		result.failed++
		logVerbose(cfg, "[FAIL] %s -> %v", inputPath, err)
		return result, err
	}

	result.converted++
	logVerbose(cfg, "[CONVERT] %s -> %s", inputPath, targetPath)
	return result, nil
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
func convertFile(sourcePath, targetPath, targetExt string, quality int, cfg config) error {
	img, err := decodeImage(sourcePath)
	if err != nil {
		return err
	}

	// só redimensiona se o usuário passou algum limite, senão vai no tamanho original mesmo
	originalBounds := img.Bounds()
	img, resized := resizeImageIfNeeded(img, cfg)
	if resized {
		logVerbose(
			cfg,
			"[RESIZE] %s -> %dx%d para %dx%d",
			sourcePath,
			originalBounds.Dx(),
			originalBounds.Dy(),
			img.Bounds().Dx(),
			img.Bounds().Dy(),
		)
	}

	if err := encodeImage(targetPath, targetExt, quality, img); err != nil {
		return err
	}

	return nil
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

	switch targetExt {
	case ".webp":
		// method 6 = melhor compressão, mais lento — pra esse uso vale
		err = webp.Encode(file, img, webp.Options{
			Quality: quality,
			Method:  6,
		})
	case ".avif":
		// mesma qualidade pra cor e alpha, mantém simples por enquanto
		err = avif.Encode(file, img, avif.Options{
			Quality:      quality,
			QualityAlpha: quality,
			Speed:        avif.DefaultSpeed,
		})
	default:
		err = fmt.Errorf("extensão alvo não suportada: %s", targetExt)
	}

	return err
}

func main() {
	webp.Init()
	avif.InitDecoder()
	avif.InitEncoder()

	updateCh := startUpdateCheck()

	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao preparar execucao: %v\n", err)
		os.Exit(1)
	}

	inputInfo, err := os.Stat(cfg.inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao acessar entrada: %v\n", err)
		os.Exit(1)
	}

	if inputInfo.IsDir() {
		fmt.Printf("Diretorio de entrada: %s\n", cfg.inputPath)
	} else {
		fmt.Printf("Arquivo de entrada: %s\n", cfg.inputPath)
	}

	if cfg.outputPath != "" {
		fmt.Printf("Destino: %s\n", cfg.outputPath)
	}

	fmt.Printf("Extensao alvo: %s\n", cfg.targetExt)
	if isAutoTargetMode(cfg.targetExt) {
		if cfg.qualitySet && cfg.quality > 0 {
			fmt.Printf("Qualidade: %d\n", cfg.quality)
		} else {
			fmt.Printf("Qualidade: auto por formato\n")
		}
	} else {
		fmt.Printf("Qualidade: %d\n", cfg.quality)
	}
	if cfg.preset != "" {
		fmt.Printf("Preset: %s\n", cfg.preset)
	}
	if cfg.maxWidth > 0 {
		fmt.Printf("Max-width: %d\n", cfg.maxWidth)
	}
	if cfg.maxHeight > 0 {
		fmt.Printf("Max-height: %d\n", cfg.maxHeight)
	}
	fmt.Printf("Overwrite: %t\n", cfg.overwrite)
	fmt.Printf("Dry-run: %t\n", cfg.dryRun)
	fmt.Printf("Verbose: %t\n", cfg.verbose)
	if hasExtFilter(cfg.includeExts) {
		fmt.Printf("Include: %s\n", strings.Join(sortedKeys(cfg.includeExts), ","))
	}
	if hasExtFilter(cfg.excludeExts) {
		fmt.Printf("Exclude: %s\n", strings.Join(sortedKeys(cfg.excludeExts), ","))
	}
	if len(cfg.ignoreDirs) > 0 {
		fmt.Printf("Ignore-dirs: %s\n", strings.Join(sortedKeys(cfg.ignoreDirs), ","))
	}

	result, err := convertImages(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro durante a conversao: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Convertidas: %d\n", result.converted)
	fmt.Printf("Sobrescritas: %d\n", result.overwritten)
	fmt.Printf("Ignoradas: %d\n", result.skipped)
	fmt.Printf("Falhas: %d\n", result.failed)
	if cfg.dryRun {
		fmt.Printf("Simuladas: %d\n", result.simulated)
	}

	select {
	case latest, ok := <-updateCh:
		if ok {
			fmt.Printf("\nNova versao disponivel: %s → %s\n", version, latest)
			fmt.Printf("https://github.com/%s/releases/latest\n", githubRepo)
		}
	default:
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
