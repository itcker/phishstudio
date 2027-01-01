package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed VERSION
var versionData string

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

//go:embed db
var dbFS embed.FS

// GetVersion returns the embedded VERSION string.
func GetVersion() string {
	return versionData
}

// extractEmbeddedDir extracts an embedded directory to a temp location.
func extractEmbeddedDir(efs embed.FS, srcDir, tmpPrefix string) (string, error) {
	tmpDir, err := os.MkdirTemp("", tmpPrefix)
	if err != nil {
		return "", err
	}
	err = fs.WalkDir(efs, srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(tmpDir, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := efs.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
	if err != nil {
		os.RemoveAll(tmpDir)
		return "", err
	}
	return tmpDir, nil
}
