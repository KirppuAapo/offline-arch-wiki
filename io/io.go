package io

import (
	"path/filepath"
	"io/fs"
	//"log"
	"strings"
)

func FindHtmlFiles(p string) []string {
	files := []string{}
	filepath.WalkDir(p, func(fp string, i fs.DirEntry, e error) error {
		fp = strings.TrimPrefix(fp, p)
		if !i.IsDir() && strings.HasSuffix(i.Name(), ".html") {
			files = append(files, strings.TrimPrefix(fp, p))
		}
		return nil
	})
	return files
}
