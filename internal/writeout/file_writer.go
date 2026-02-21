package writeout

import (
	"errors"
	"os"
	"path/filepath"
)

var (
	ErrInvalidTarget = errors.New("invalid output directory")
)

type FileWriter struct{}

func NewFileWriter() *FileWriter {
	return &FileWriter{}
}

func ResolveOutputPath(dirArg string, canonicalID string) (string, error) {
	target := dirArg
	if target == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		target = wd
	}

	info, err := os.Stat(target)
	if err != nil {
		return "", ErrInvalidTarget
	}
	if !info.IsDir() {
		return "", ErrInvalidTarget
	}

	filename := canonicalID + ".txt"
	return filepath.Join(target, filename), nil
}

func (f *FileWriter) WriteLicenseText(dirArg string, canonicalID string, text string) (string, error) {
	outputPath, err := ResolveOutputPath(dirArg, canonicalID)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(outputPath, []byte(text), 0o644); err != nil {
		return "", err
	}
	return outputPath, nil
}
