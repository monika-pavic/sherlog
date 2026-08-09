package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"

	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/core"
	"gitlab.mi.hdm-stuttgart.de/jf142/sherlog/internal/config"
)

func main() {

	cmd := &cli.Command{
		Name:  "sherlog",
		Usage: "Sherlog",

		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "log-level",
				Aliases: []string{"l"},
				Value:   "",
				Usage:   "Log level: debug, info, warn, error",
			},
		},

		Action: func(ctx context.Context, cmd *cli.Command) error {

			config.Init()

			// Override log level if provided via CLI flag
			config.SetLogLevel(cmd.String("log-level"))

			return core.RunSherlog(ctx)
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
