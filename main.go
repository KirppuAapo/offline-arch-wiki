package main

import (
	"flag"
	"log"
	"oaw/config"
	"oaw/io"
	"os"
	"os/exec"
	stdio "io"
	"fmt"
)

func main() {
	err := run()
	if err != nil {
		log.SetOutput(os.Stderr)
		log.Printf("%s\n", err)
		log.Printf("exiting...\n")
		os.Exit(1)
	}
}

func run() error {
	logging := flag.Bool("l", false, "Enables logging.")
	configPath := flag.String("c", "", "Sets the path for the config.")

	flag.Parse()

	if !*logging {
		log.SetOutput(stdio.Discard)
	}

	cb, err := io.FindConfig(*configPath)
	if err != nil {
		log.Printf("%s", err)
		log.Printf("find config: using embedded config\n")
	} else {
		if *configPath != "" {
			log.Printf("find config: using \"%s\"", *configPath)
		} else {
			log.Printf(
				"find config: using \"%s\"",
				"/home/"+os.ExpandEnv("$USER")+"/.config/offline-arch-wiki/config.json",
			)
		}
	}
	c, err := config.GenerateConfig(cb)
	if err != nil {
		return err
	}
	log.Printf("generate config: generated succesfully {%v %v}\n", c.Command, c.AWP)
	o, err := c.RunCommand()
	if err != nil {
		return err
	}
	log.Printf("run command: got output \"%s\"", o)
	
	cmd := exec.Command("xdg-open", o)
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("main: xdg-open: %w", err)
	}
	return nil
}
