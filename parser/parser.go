package parser

import (
	"strings"
)

type Files struct {
	Prefix string
	Suffixes map[string]string
}

func ParseFiles(prefix string, suffixes []string) Files {
	files := Files{prefix, map[string]string{}}
	for _, v := range suffixes {
		name := strings.TrimPrefix(v, "/")
		name = strings.TrimSuffix(name, ".html")
		name = strings.ReplaceAll(name, "/", ":")
		name = strings.ReplaceAll(name, "_", " ")
		files.Suffixes[name] = v
	}
	return files
}


