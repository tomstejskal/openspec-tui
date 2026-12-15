package openspec

import (
	"fmt"
	"os"
	"path/filepath"
)

// FindRoot returns the nearest directory, start or one of its ancestors, that
// contains a qualifying openspec/ directory: one that holds specs/, changes/
// or a config file (core/root-selection.ts).
func FindRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	if fi, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("no OpenSpec root found from %s: %w", abs, err)
	} else if !fi.IsDir() {
		abs = filepath.Dir(abs)
	}
	for dir := abs; ; {
		if qualifies(filepath.Join(dir, "openspec")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no OpenSpec root found from %s", abs)
		}
		dir = parent
	}
}

func qualifies(dir string) bool {
	for _, d := range []string{"specs", "changes"} {
		if isDir(filepath.Join(dir, d)) {
			return true
		}
	}
	for _, f := range []string{"config.yaml", "config.yml"} {
		if isFile(filepath.Join(dir, f)) {
			return true
		}
	}
	return false
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func isFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}
