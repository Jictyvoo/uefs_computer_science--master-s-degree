package fulltext

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
)

type Extractor struct {
	command string
}

func NewExtractor(command string) Extractor {
	return Extractor{command: command}
}

func (extractor Extractor) Text(ctx context.Context, pdfPath, cachePath string) (string, error) {
	cached, err := os.ReadFile(cachePath)
	if err == nil {
		return string(cached), nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read cached text: %w", err)
	}
	// #nosec G204: the command is fixed by the caller and the paths are passed as arguments.
	err = exec.CommandContext(ctx, extractor.command, "-enc", "UTF-8", pdfPath, cachePath).Run()
	if err != nil {
		return "", fmt.Errorf("extract pdf text: %w", err)
	}
	extracted, err := os.ReadFile(cachePath)
	if err != nil {
		return "", fmt.Errorf("read extracted text: %w", err)
	}
	return string(extracted), nil
}

func Excerpt(text string, limit int) string {
	collapsed := strings.Join(strings.Fields(text), " ")
	runes := []rune(collapsed)
	if len(runes) <= limit {
		return collapsed
	}
	return string(runes[:limit])
}

func WithoutReferences(text string) string {
	cut := max(
		strings.LastIndex(text, "\nReferences"),
		strings.LastIndex(text, "\nREFERENCES"),
		strings.LastIndex(text, "\nBibliography"),
	)
	if cut < len(text)/2 {
		return text
	}
	return text[:cut]
}
