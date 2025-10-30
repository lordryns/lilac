package main

import (
	"context"
	"os"

	"github.com/charmbracelet/log"
	proc "github.com/mitchellh/go-ps"
	"github.com/urfave/cli/v3"
)

func main() {
	var cmd = &cli.Command{
		Name:     "lilac",
		Usage:    "Monitor device processes",
		Commands: []*cli.Command{commandWatchSpecificProcessByName()},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err.Error())
		return
	}
}

func commandWatchSpecificProcessByName() *cli.Command {
	return &cli.Command{
		Name:  "watch",
		Usage: "Watch a particular process",
	}
}

func handleProcesses() {
	var _, err = proc.Processes()
	if err != nil {
		log.Fatal(err.Error())
		return
	}
}
