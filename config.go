package main

import (
	"flag"
	"strings"
	"time"
)

type Config struct {
	Targets []string
	Interval time.Duration
	Timeout time.Duration
	StatePath []string
}

func parseWatchFlags(args []string) Config {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	targets := fs.String("targets", "1.1.1.1:53, 8.8.8.8:53, 9.9.9.9:53", "host:port")
	interval := fs.Duration("interval", 30*time.Second, "time between checks")
	timeout := fs.Duration("timeout", 3*time.Second, "per-target dial timeout")
	state := fs.String("state", defaultStatePath(), "state file path")
	fs.Parse(args)
	return Config{
		Targets: strings.Split(*targets, ","),
		Interval: *interval,
		Timeout: *timeout,
		statePath: *state,
	}
}