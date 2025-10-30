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
		return
	}
}

func commandWatchSpecificProcessByName() *cli.Command {
	var watchWait int
	return &cli.Command{
		Name:  "watch",
		Usage: "Watch a particular process",
		Flags: []cli.Flag{&cli.IntFlag{Name: "wait", Value: 2,
			Usage: "Usage to set wait time before every process check", Destination: &watchWait}},
		Action: func(ctx context.Context, c *cli.Command) error {
			handleProcesses(c.Args().First(), time.Duration(watchWait))
			return nil
		},
	}
}

func handleProcesses(process string, wait time.Duration) {
	for {
		var pcs, err = proc.Processes()
		if err != nil {
			log.Error(err)
			return
		}

		for _, p := range pcs {
			if process == p.Executable() {
				log.Infof("Found process: %v at %v", p.Executable(), p.Pid())
				time.Sleep(time.Second * wait)
			}
		}
	}
}
