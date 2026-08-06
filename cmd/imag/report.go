package main

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"sort"
	"strings"
)

// status de um item no manifesto (estavel para agentes — nao traduzir)
const (
	statusConverted = "converted"
	statusSkipped   = "skipped"
	statusFailed    = "failed"
	statusSimulated = "simulated"
)

// fileResult e o registro por arquivo no manifesto JSON.
type fileResult struct {
	Source    string `json:"source"`
	Target    string `json:"target,omitempty"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
	Error     string `json:"error,omitempty"`
	BytesIn   int64  `json:"bytes_in,omitempty"`
	BytesOut  int64  `json:"bytes_out,omitempty"`
	WidthIn   int    `json:"width_in,omitempty"`
	HeightIn  int    `json:"height_in,omitempty"`
	WidthOut  int    `json:"width_out,omitempty"`
	HeightOut int    `json:"height_out,omitempty"`
	FormatOut string `json:"format_out,omitempty"`
	Quality   int    `json:"quality,omitempty"`
	// Saved = bytes_in - bytes_out quando ambos existem e status e converted.
	// Pode ser negativo se a saida ficou maior.
	Saved *int64 `json:"bytes_saved,omitempty"`
}

// runReport e o documento unico impresso com -json.
type runReport struct {
	OK          bool   `json:"ok"`
	Version     string `json:"version"`
	DryRun      bool   `json:"dry_run"`
	TargetMode  string `json:"target_mode"`
	Input       string `json:"input"`
	Output      string `json:"output,omitempty"`
	Converted   int    `json:"converted"`
	Overwritten int    `json:"overwritten"`
	Skipped     int    `json:"skipped"`
	Failed      int    `json:"failed"`
	Simulated   int    `json:"simulated"`
	BytesIn     int64  `json:"bytes_in_total"`
	BytesOut    int64  `json:"bytes_out_total"`
	BytesSaved  int64  `json:"bytes_saved_total"`
	// Aviso opcional de update (GitHub releases/latest). Nunca força upgrade.
	UpdateAvailable bool         `json:"update_available,omitempty"`
	LatestVersion   string       `json:"latest_version,omitempty"`
	Items           []fileResult `json:"items"`
}

// convertOutcome dados medidos de uma conversao real.
type convertOutcome struct {
	bytesIn   int64
	bytesOut  int64
	widthIn   int
	heightIn  int
	widthOut  int
	heightOut int
}

func newRunReport(cfg config) runReport {
	return runReport{
		Version:    version,
		DryRun:     cfg.dryRun,
		TargetMode: cfg.targetExt,
		Input:      cfg.inputPath,
		Output:     cfg.outputPath,
		Items:      make([]fileResult, 0),
	}
}

func (r *runReport) add(item fileResult) {
	switch item.Status {
	case statusConverted:
		r.Converted++
		if item.BytesIn > 0 {
			r.BytesIn += item.BytesIn
		}
		if item.BytesOut > 0 {
			r.BytesOut += item.BytesOut
		}
		if item.Saved != nil {
			r.BytesSaved += *item.Saved
		}
	case statusSkipped:
		r.Skipped++
	case statusFailed:
		r.Failed++
	case statusSimulated:
		r.Simulated++
		if item.BytesIn > 0 {
			r.BytesIn += item.BytesIn
		}
	}
	r.Items = append(r.Items, item)
	r.OK = r.Failed == 0
}

func (r *runReport) markOverwritten() {
	r.Overwritten++
}

func fileResultFromConvert(source, target, targetExt string, quality int, out convertOutcome, status, reason string) fileResult {
	item := fileResult{
		Source:    source,
		Target:    target,
		Status:    status,
		Reason:    reason,
		BytesIn:   out.bytesIn,
		BytesOut:  out.bytesOut,
		WidthIn:   out.widthIn,
		HeightIn:  out.heightIn,
		WidthOut:  out.widthOut,
		HeightOut: out.heightOut,
		FormatOut: strings.TrimPrefix(targetExt, "."),
		Quality:   quality,
	}
	if status == statusConverted && out.bytesIn > 0 && out.bytesOut > 0 {
		saved := out.bytesIn - out.bytesOut
		item.Saved = &saved
	}
	return item
}

func fileResultFailed(source, target, targetExt string, quality int, partial convertOutcome, err error) fileResult {
	item := fileResult{
		Source:    source,
		Target:    target,
		Status:    statusFailed,
		Error:     err.Error(),
		BytesIn:   partial.bytesIn,
		WidthIn:   partial.widthIn,
		HeightIn:  partial.heightIn,
		FormatOut: strings.TrimPrefix(targetExt, "."),
		Quality:   quality,
	}
	return item
}

func fileResultSkipped(source, target, reason string, bytesIn int64) fileResult {
	return fileResult{
		Source:  source,
		Target:  target,
		Status:  statusSkipped,
		Reason:  reason,
		BytesIn: bytesIn,
	}
}

func fileResultSimulated(source, target, targetExt string, quality int, bytesIn int64, w, h int) fileResult {
	return fileResult{
		Source:    source,
		Target:    target,
		Status:    statusSimulated,
		Reason:    "dry-run",
		BytesIn:   bytesIn,
		WidthIn:   w,
		HeightIn:  h,
		FormatOut: strings.TrimPrefix(targetExt, "."),
		Quality:   quality,
	}
}

func (r *runReport) finalize() {
	// Ordem estavel ajuda agentes/diff de manifesto entre runs (workers sao concorrentes).
	sort.SliceStable(r.Items, func(i, j int) bool {
		if r.Items[i].Source == r.Items[j].Source {
			return r.Items[i].Target < r.Items[j].Target
		}
		return r.Items[i].Source < r.Items[j].Source
	})
	r.OK = r.Failed == 0
}

func writeJSONReport(w io.Writer, report runReport) error {
	report.finalize()
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func printHumanReport(cfg config, report runReport) {
	fmt.Printf("Convertidas: %d\n", report.Converted)
	fmt.Printf("Sobrescritas: %d\n", report.Overwritten)
	fmt.Printf("Ignoradas: %d\n", report.Skipped)
	fmt.Printf("Falhas: %d\n", report.Failed)
	if cfg.dryRun {
		fmt.Printf("Simuladas: %d\n", report.Simulated)
	}
	// Totais de tamanho: so fazem sentido quando medimos entrada/saida.
	if report.BytesIn > 0 || report.BytesOut > 0 {
		fmt.Printf("Bytes entrada: %d\n", report.BytesIn)
		if report.BytesOut > 0 {
			fmt.Printf("Bytes saida: %d\n", report.BytesOut)
			fmt.Printf("Bytes economizados: %d\n", report.BytesSaved)
			if report.BytesIn > 0 {
				pct := (float64(report.BytesSaved) / float64(report.BytesIn)) * 100
				fmt.Printf("Reducao: %.1f%%\n", pct)
			}
		}
	}
}

// probeImage le tamanho em disco e dimensoes via header (sem decode completo).
func probeImage(path string) (bytesIn int64, width, height int, err error) {
	info, statErr := os.Stat(path)
	if statErr != nil {
		return 0, 0, 0, statErr
	}
	bytesIn = info.Size()

	file, openErr := os.Open(path)
	if openErr != nil {
		return bytesIn, 0, 0, nil // bytes ok; dimensoes indisponiveis
	}
	defer file.Close()

	cfg, _, decErr := image.DecodeConfig(file)
	if decErr != nil {
		return bytesIn, 0, 0, nil
	}
	return bytesIn, cfg.Width, cfg.Height, nil
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}
