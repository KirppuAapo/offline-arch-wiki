package io

import (
	"path/filepath"
	"io/fs"
	_ "embed"
	"strings"
	"os"
	"fmt"
)

//go:embed config.json
var Config []byte

// This function tries to find a config file
// and returns its bytes. If not found it
// will return the embedded config.
func FindConfig(p string) ([]byte, error) {
	cPath := "/home/"+os.ExpandEnv("$USER")+"/.config/offline-arch-wiki/config.json"
	if p != "" {
		cPath = p
	}	
	f, err := os.ReadFile(cPath)
	if err != nil {
		return Config, fmt.Errorf("find config: %w", err)
	}
	return f, nil
}

func FindHtmlFiles(p string) map[string]string {
	files := map[string]string{}
	filepath.WalkDir(p, func(fp string, i fs.DirEntry, e error) error {
		fp = strings.TrimPrefix(fp, p)
		if !i.IsDir() && strings.HasSuffix(i.Name(), ".html") {
			name := strings.TrimPrefix(strings.TrimPrefix(fp, p), "/")
			name = strings.TrimSuffix(name, ".html")
			name = strings.ReplaceAll(name, "/", ":")
			name = strings.ReplaceAll(name, "_", " ")
			files[name] = strings.TrimPrefix(fp, p)
		}
		return nil
	})
	return files
}
