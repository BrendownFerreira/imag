package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedVersionPresent(t *testing.T) {
	t.Parallel()

	if strings.TrimSpace(embeddedVersion) == "" {
		t.Fatal("embedded VERSION must not be empty (go install relies on it)")
	}
	if !strings.HasPrefix(strings.TrimSpace(embeddedVersion), "v") {
		t.Fatalf("embedded VERSION should look like a tag, got %q", embeddedVersion)
	}
}

func TestNormalizeExt(t *testing.T) {
	t.Parallel()

	// cobre os casos que mais aparecem na prática: vazio, espaço sobrando e maiúscula
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "trim and dot", input: "  webp  ", want: ".webp"},
		{name: "already dotted", input: ".AVIF", want: ".avif"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeExt(tc.input)
			if got != tc.want {
				t.Fatalf("normalizeExt(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseExtFilter(t *testing.T) {
	t.Parallel()

	// entrada com espaços e maiúsculas misturadas — usuário digita de qualquer jeito
	filter, err := parseExtFilter("include", "png, JPG ,webp")
	if err != nil {
		t.Fatalf("parseExtFilter returned unexpected error: %v", err)
	}

	expected := []string{".png", ".jpg", ".webp"}
	for _, ext := range expected {
		if _, ok := filter[ext]; !ok {
			t.Fatalf("expected %s in filter", ext)
		}
	}

	if len(filter) != len(expected) {
		t.Fatalf("expected %d items, got %d", len(expected), len(filter))
	}
}

func TestParseExtFilterRejectsUnsupportedExt(t *testing.T) {
	t.Parallel()

	_, err := parseExtFilter("include", "svg")
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

func TestParseDirFilter(t *testing.T) {
	t.Parallel()

	// espaços, vírgula dupla e entrada vazia no meio — normalizacao tem que aguentar
	filter := parseDirFilter(" node_modules, .git , dist ,, build ")
	expected := []string{"node_modules", ".git", "dist", "build"}

	for _, dir := range expected {
		if _, ok := filter[dir]; !ok {
			t.Fatalf("expected %q in filter", dir)
		}
	}

	if len(filter) != len(expected) {
		t.Fatalf("expected %d items, got %d", len(expected), len(filter))
	}
}

func TestResolveTargetExtForSource(t *testing.T) {
	t.Parallel()

	cfg := config{targetExt: autoTargetMode}

	cases := []struct {
		sourceExt string
		want      string
	}{
		{sourceExt: ".png", want: ".webp"},
		{sourceExt: ".gif", want: ".webp"},
		{sourceExt: ".jpg", want: ".avif"},
		{sourceExt: ".tiff", want: ".avif"},
		// já está no formato certo, não deve mudar
		{sourceExt: ".webp", want: ".webp"},
		{sourceExt: ".avif", want: ".avif"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.sourceExt, func(t *testing.T) {
			t.Parallel()

			got := resolveTargetExtForSource(cfg, tc.sourceExt)
			if got != tc.want {
				t.Fatalf("resolveTargetExtForSource(%q) = %q, want %q", tc.sourceExt, got, tc.want)
			}
		})
	}
}

func TestResolveQualityForTarget(t *testing.T) {
	t.Parallel()

	// valida a cadeia de prioridade: manual > preset > default
	t.Run("manual quality wins", func(t *testing.T) {
		t.Parallel()

		cfg := config{quality: 77, qualitySet: true, preset: "ecommerce"}
		got := resolveQualityForTarget(cfg, ".avif")
		if got != 77 {
			t.Fatalf("resolveQualityForTarget returned %d, want 77", got)
		}
	})

	t.Run("preset quality applies", func(t *testing.T) {
		t.Parallel()

		cfg := config{preset: "thumbnail"}
		got := resolveQualityForTarget(cfg, ".webp")
		if got != 72 {
			t.Fatalf("resolveQualityForTarget returned %d, want 72", got)
		}
	})

	t.Run("default quality applies", func(t *testing.T) {
		t.Parallel()

		cfg := config{}
		got := resolveQualityForTarget(cfg, ".avif")
		if got != defaultSEOQualityAVIF {
			t.Fatalf("resolveQualityForTarget returned %d, want %d", got, defaultSEOQualityAVIF)
		}
	})

	t.Run("jpeg default and preset", func(t *testing.T) {
		t.Parallel()

		if got := resolveQualityForTarget(config{}, ".jpeg"); got != defaultSEOQualityJPEG {
			t.Fatalf("jpeg default = %d, want %d", got, defaultSEOQualityJPEG)
		}
		if got := resolveQualityForTarget(config{}, ".jpg"); got != defaultSEOQualityJPEG {
			t.Fatalf("jpg default = %d, want %d", got, defaultSEOQualityJPEG)
		}
		if got := resolveQualityForTarget(config{preset: "thumbnail"}, ".jpeg"); got != 75 {
			t.Fatalf("thumbnail jpeg = %d, want 75", got)
		}
	})

	t.Run("png marker quality", func(t *testing.T) {
		t.Parallel()

		if got := resolveQualityForTarget(config{}, ".png"); got != defaultPNGQualityMarker {
			t.Fatalf("png default = %d, want %d", got, defaultPNGQualityMarker)
		}
	})
}

func TestTargetExtsIncludeClassicFormats(t *testing.T) {
	t.Parallel()

	for _, ext := range []string{".png", ".jpeg", ".jpg", ".webp", ".avif"} {
		if _, ok := targetExts[ext]; !ok {
			t.Fatalf("expected %s in targetExts", ext)
		}
	}
}

func TestClampJPEGQuality(t *testing.T) {
	t.Parallel()

	if got := clampJPEGQuality(0); got != defaultSEOQualityJPEG {
		t.Fatalf("clamp 0 = %d, want %d", got, defaultSEOQualityJPEG)
	}
	if got := clampJPEGQuality(101); got != 100 {
		t.Fatalf("clamp 101 = %d, want 100", got)
	}
	if got := clampJPEGQuality(90); got != 90 {
		t.Fatalf("clamp 90 = %d, want 90", got)
	}
}

func TestFlattenOpaqueForJPEG(t *testing.T) {
	t.Parallel()

	// RGBA com pixel semi-transparente vermelho sobre branco deve clarear
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 128})

	flat := flattenOpaqueForJPEG(src)
	r, g, b, a := flat.At(0, 0).RGBA()
	if a>>8 != 255 {
		t.Fatalf("expected opaque alpha, got %d", a>>8)
	}
	// blend approx: 0.5*255 + 0.5*255 ≈ 255 for R channel against white… actually Over on white:
	// result should not be pure transparent black
	if r == 0 && g == 0 && b == 0 {
		t.Fatal("expected non-black pixel after flatten")
	}
}

func TestShouldProcessExt(t *testing.T) {
	t.Parallel()

	// include limita o universo, exclude remove dentro dele — .jpg aparece nos dois então sai
	cfg := config{
		includeExts: map[string]struct{}{".png": {}, ".jpg": {}},
		excludeExts: map[string]struct{}{".jpg": {}},
	}

	if !shouldProcessExt(cfg, ".png") {
		t.Fatal("expected .png to be processed")
	}
	if shouldProcessExt(cfg, ".jpg") {
		t.Fatal("expected .jpg to be excluded")
	}
	if shouldProcessExt(cfg, ".gif") {
		t.Fatal("expected .gif to be blocked by include filter")
	}
}

func TestResolveResizeDimensions(t *testing.T) {
	t.Parallel()

	t.Run("no resize when already within bounds", func(t *testing.T) {
		t.Parallel()

		w, h, resized := resolveResizeDimensions(800, 600, 1200, 1200)
		if resized {
			t.Fatal("did not expect resize")
		}
		if w != 800 || h != 600 {
			t.Fatalf("got %dx%d, want 800x600", w, h)
		}
	})

	t.Run("max width resizes proportionally", func(t *testing.T) {
		t.Parallel()

		w, h, resized := resolveResizeDimensions(4000, 2000, 1600, 0)
		if !resized {
			t.Fatal("expected resize")
		}
		if w != 1600 || h != 800 {
			t.Fatalf("got %dx%d, want 1600x800", w, h)
		}
	})

	t.Run("most restrictive bound wins", func(t *testing.T) {
		t.Parallel()

		w, h, resized := resolveResizeDimensions(2400, 1600, 1600, 900)
		if !resized {
			t.Fatal("expected resize")
		}
		if w != 1350 || h != 900 {
			t.Fatalf("got %dx%d, want 1350x900", w, h)
		}
	})
}

func TestBuildTargetPath(t *testing.T) {
	t.Parallel()

	root := filepath.Join("workspace", "images")
	source := filepath.Join(root, "products", "shoe.png")
	output := filepath.Join("workspace", "optimized")

	got, err := buildTargetPath(source, root, output, ".webp")
	if err != nil {
		t.Fatalf("buildTargetPath returned unexpected error: %v", err)
	}

	want := filepath.Join(output, "products", "shoe.webp")
	if got != want {
		t.Fatalf("buildTargetPath returned %q, want %q", got, want)
	}
}

func TestResolveSingleFileOutput(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	input := filepath.Join(tmpDir, "banner.png")
	if err := os.WriteFile(input, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create input fixture: %v", err)
	}

	t.Run("defaults beside input", func(t *testing.T) {
		t.Parallel()

		got, err := resolveSingleFileOutput(input, "", ".webp")
		if err != nil {
			t.Fatalf("resolveSingleFileOutput returned unexpected error: %v", err)
		}

		want := filepath.Join(tmpDir, "banner.webp")
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("directory output keeps basename", func(t *testing.T) {
		t.Parallel()

		outDir := filepath.Join(tmpDir, "dist")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("failed to create output dir: %v", err)
		}

		got, err := resolveSingleFileOutput(input, outDir, ".avif")
		if err != nil {
			t.Fatalf("resolveSingleFileOutput returned unexpected error: %v", err)
		}

		want := filepath.Join(outDir, "banner.avif")
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestShouldSkipDirectory(t *testing.T) {
	t.Parallel()

	inputRoot := filepath.Join("project", "images")
	outputRoot := filepath.Join(inputRoot, "optimized")

	// o próprio diretório raiz nunca pode ser pulado
	if shouldSkipDirectory(inputRoot, inputRoot, outputRoot, nil) {
		t.Fatal("did not expect root input directory to be skipped")
	}
	if !shouldSkipDirectory(outputRoot, inputRoot, outputRoot, nil) {
		t.Fatal("expected output directory to be skipped")
	}
	if !shouldSkipDirectory(filepath.Join(outputRoot, "nested"), inputRoot, outputRoot, nil) {
		t.Fatal("expected nested output directory to be skipped")
	}
}

func TestShouldSkipDirectoryWithIgnoredNames(t *testing.T) {
	t.Parallel()

	ignoredDirs := map[string]struct{}{
		"node_modules": {},
		"dist":         {},
	}

	inputRoot := filepath.Join("project", "images")
	if shouldSkipDirectory(filepath.Join("project", "dist"), filepath.Join("project", "dist"), "", ignoredDirs) {
		t.Fatal("did not expect the input root itself to be skipped")
	}
	if !shouldSkipDirectory(filepath.Join(inputRoot, "node_modules"), inputRoot, "", ignoredDirs) {
		t.Fatal("expected ignored directory to be skipped")
	}
	if !shouldSkipDirectory(filepath.Join(inputRoot, "nested", "dist"), inputRoot, "", ignoredDirs) {
		t.Fatal("expected nested ignored directory to be skipped")
	}
	if shouldSkipDirectory(filepath.Join(inputRoot, "assets"), inputRoot, "", ignoredDirs) {
		t.Fatal("did not expect unrelated directory to be skipped")
	}
}

// caminho sem extensão tem que ser tratado como pasta destino, não como arquivo
func TestResolveSingleFileOutputTreatsExtensionlessPathAsDirLike(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	input := filepath.Join(tmpDir, "card.png")
	if err := os.WriteFile(input, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create input fixture: %v", err)
	}

	outputPath := filepath.Join(tmpDir, "exports")
	got, err := resolveSingleFileOutput(input, outputPath, ".webp")
	if err != nil {
		t.Fatalf("resolveSingleFileOutput returned unexpected error: %v", err)
	}

	want := filepath.Join(outputPath, "card.webp")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBuildTargetPathWithoutOutputRoot(t *testing.T) {
	t.Parallel()

	source := filepath.Join("tmp", "photo.jpg")
	got, err := buildTargetPath(source, "", "", ".avif")
	if err != nil {
		t.Fatalf("buildTargetPath returned unexpected error: %v", err)
	}

	want := filepath.Join("tmp", "photo.avif")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
