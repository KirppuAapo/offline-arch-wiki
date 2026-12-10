package main

import (
	"flag"
	"log"
	"offlinearchwiki/config"
	"offlinearchwiki/io"
	"offlinearchwiki/parser"
	"os"
	"syscall"
	"os/exec"
	"fmt"
	"strings"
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

	c := config.GenerateConfig(config.FindConfig(*configPath))
	command := c.Command
	filePath := c.AWP
	_ = command

	f := io.FindHtmlFiles(filePath)
	files := parser.ParseFiles(filePath, f)
	
	cmd := exec.Command(command[0], command[1:]...)
	cmdStdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		return
	}
	for k, _ := range files.Suffixes {
		fmt.Fprintln(cmdStdin, k)
	}
	cmdStdin.Close()
	o, err := cmd.Output()
	if err != nil {
		log.Printf("main: run command: %s\n", err)
		return
	}
	output := strings.TrimSuffix(string(o), "\n")
	
	log.Printf("main: got output \"%s\"\n", output)

	log.Println("main: file://"+filePath+files.Suffixes[output])
	
	cmd = exec.Command("xdg-open", "file://"+filePath+files.Suffixes[output])
	err = cmd.Run()
	if err != nil {
		log.Printf("main: xdg-open: %s\n", err)
		return
	}
}
