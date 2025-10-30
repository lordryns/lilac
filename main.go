package main

import (
	"context"
	"os"
	"time"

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
		Action: func(ctx context.Context, c *cli.Command) error {
			handleProcesses(c.Args().First())
			return nil
		},
	}
}

func handleProcesses(process string) {
	for {
		var pcs, err = proc.Processes()
		if err != nil {
			log.Error(err)
			return
		}

		for _, p := range pcs {
			if process == p.Executable() {
				log.Infof("Found process: %v at %v", p.Executable(), p.Pid())
				time.Sleep(time.Second * 2)
			}
		}
	}
}
