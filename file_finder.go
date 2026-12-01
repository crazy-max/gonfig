package gonfig

import (
	"os"
	"path/filepath"
	"strings"
)

// Finder holds a list of file paths.
type Finder struct {
	BasePaths  []string
	Extensions []string
}

// Find returns the first valid existing file among configFile
// and the paths already registered with Finder.
func (f Finder) Find(configFile string) (string, error) {
	return findFile(f.getPaths(configFile), false)
}

func findFile(paths []string, required bool) (string, error) {
	for _, filePath := range paths {
		path := os.ExpandEnv(filePath)
		_, err := os.Stat(path)
		if !required && os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		return filepath.Abs(path)
	}
	return "", nil
}

func (f Finder) getPaths(configFile string) []string {
	var paths []string
	if strings.TrimSpace(configFile) != "" {
		paths = append(paths, configFile)
	}
	for _, basePath := range f.BasePaths {
		for _, ext := range f.Extensions {
			paths = append(paths, basePath+"."+ext)
		}
	}
	return paths
}
