package config

import (
	_ "embed"
	"encoding/json"
	"os"
	"log"
)

type Config struct {
	Command []string `json:"command"`
	AWP string `json:"arch-wiki-path"`
}

//go:embed config.json
var config []byte

// This function tries to find a config file
// and returns its bytes. If not found it
// will use the generated config.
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
		log.Println("find config: using embedded config")
		return config
	}
	log.Printf("find config: using %s", cPath)
	return f
}

func GenerateConfig(b []byte) Config {
	c := Config{}
	json.Unmarshal(b, &c)
	if len(c.Command) == 0 {
		return c
	}
	log.Printf("generate config: generated %v\n", c)
	return c
}
