package io

import (
	"path/filepath"
	"io/fs"
	"log"
	_ "embed"
	"strings"
	"os"
)

//go:embed config.json
var Config []byte

// This function tries to find a config file
// and returns its bytes. If not found it
// will return the embedded config.
func FindConfig(p string) []byte {
	if p != "" {
		f, err := os.ReadFile(p)
		if err == nil {
			log.Printf("find config: using %s", p)
			return f
		}
		log.Printf("find config: %s\n", err)
	}
	cPath := "/home/"+os.ExpandEnv("$USER")+"/.config/offline-arch-wiki/config.json"
	f, err := os.ReadFile(cPath)
	if err != nil {
		log.Printf("find config: %s\n", err)
		log.Println("find config: returning embedded config")
		return Config
	}
	log.Printf("find config: returning %s", cPath)
	return f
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
