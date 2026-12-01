package gonfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Finder holds a list of file paths.
type Finder struct {
	BasePaths  []string
	Extensions []string
}

// Find returns the first regular file among configFile
// and the paths already registered with Finder.
func (f Finder) Find(configFile string) (string, error) {
	return findFile(f.getPaths(configFile), false)
}

func findFile(paths []string, required bool) (string, error) {
	for _, filePath := range paths {
		path := os.ExpandEnv(filePath)
		info, err := os.Stat(path)
		if !required && os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			if required {
				return "", &os.PathError{Op: "find", Path: path, Err: errors.New("not a regular file")}
			}
			continue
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
