// The config package provides a way to generate a Config
// from bytes of data, and running the Command provided
// in the Config.
package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"oaw/io"
	"os"
	"os/exec"
	"strings"
)

type Config struct {
	Command []string `json:"command"`
	AWP     string   `json:"arch-wiki-path"`
	Files   map[string]string
}

// Generate config creates a Config structure
// and sets the values based on the provided
// values in the config file.
//
// Additionally this will get all the html files
// from the AWP and passing them to the Files field
// of Config.
//
// Config is validated by checking if the provided
// Command is in path and if the AWP is a directory
// that exists.
func GenerateConfig(b []byte) (Config, error) {
	c := Config{}
	err := json.Unmarshal(b, &c)
	if err != nil {
		return c, fmt.Errorf("generate config: json unmarshal: %w", err)
	}
	if len(c.Command) == 0 {
		return c, errors.New("generate config: no command provided")
	}
	_, err = exec.LookPath(c.Command[0])
	if err != nil {
		return c, fmt.Errorf("generate config: %w", err)
	}
	fi, err := os.Stat(c.AWP)
	if err != nil {
		return c, fmt.Errorf("generate config: %w", err)
	}
	if !fi.IsDir() {
		return c, errors.New("generate config: \"" + c.AWP + "\" is not a folder")
	}
	c.Files = io.FindHtmlFiles(c.AWP)
	return c, nil
}

// Run command runs the command defined in the Command field,
// passes the keys from Files to the stdin of that
// command, gets its output and gets a link to the
// file from the Files[output].
//
// If getting the command stdin or executing the
// command returns an error, this will return an
// empty string and the error.
func (c *Config) RunCommand() (string, error) {
	cmd := exec.Command(c.Command[0], c.Command[1:]...)
	cmdStdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("run command: %w", err)
	}
	for k, _ := range c.Files {
		fmt.Fprintln(cmdStdin, k)
	}
	cmdStdin.Close()
	o, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("run command: %w", err)
	}
	return "file://" + c.AWP + c.Files[strings.TrimSuffix(string(o), "\n")], nil
}
