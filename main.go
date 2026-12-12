package main

import (
	"flag"
	"log"
	"oaw/config"
	"oaw/io"
	"os"
	"syscall"
	"os/exec"
)

func main() {
	logging := flag.Bool("l", false, "Enables logging.")
	configPath := flag.String("c", "", "Sets the path for the config.")

	flag.Parse()

	if !*logging {
		f, err := syscall.Open("/dev/null", os.O_RDWR, 0)
		if err != nil {
			log.Printf("%s\n", err)
			os.Exit(1)
		}
		defer syscall.Close(f)
		log.SetOutput(os.NewFile(uintptr(f), "/dev/null"))
	}

	c, err := config.GenerateConfig(io.FindConfig(*configPath))
	if err != nil {
		log.Printf("%s\n", err)
		log.Printf("exiting...\n")
		return
	}
	log.Printf("generate config: generated succesfully {%v %v}\n", c.Command, c.AWP)
	o, err := c.RunCommand()
	if err != nil {
		log.Printf("%s\n", err)
		log.Printf("exiting...\n")
		return
	}
	log.Printf("run command: got output \"%s\"", o)
	
	cmd := exec.Command("xdg-open", o)
	err = cmd.Run()
	if err != nil {
		log.Printf("main: xdg-open: %s\n", err)
		log.Printf("exiting...\n")
		return
	}
}
