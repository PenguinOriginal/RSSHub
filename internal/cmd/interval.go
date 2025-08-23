package cmd

import (
	"flag"
	"fmt"
	"time"

	"rsshub/app"
	"rsshub/cli/control"
	"rsshub/internal/config"
)

func SetInterval(args []string) error {
	fs := flag.NewFlagSet("set-interval", flag.ContinueOnError)
	duration := fs.String("duration", "", "fetch interval duration (e.g., 2m)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if *duration == "" {
		return fmt.Errorf("usage: rsshub set-interval --duration 2m")
	}

	d, err := time.ParseDuration(*duration)
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	if d < app.MinInterval || d > app.MaxInterval {
		return fmt.Errorf("interval must be between %s and %s", app.MinInterval, app.MaxInterval)
	}

	c := control.NewClient(config.Load().ControlAddr)
	old, err := c.SetInterval(d)
	if err != nil {
		return fmt.Errorf("could not set interval: %w", err)
	}

	if old == d {
		fmt.Printf("Interval is already set to %s (no change)\n", d.String())
		return nil
	}

	fmt.Printf("Interval of fetching feeds changed from %s to %s\n", old.String(), d.String())
	return nil
}
