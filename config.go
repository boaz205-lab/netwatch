package main

import (
	"flag"
	"os"
	"strings"
	"time"
)

type Config struct {
	Targets        []string
	Interval       time.Duration
	Timeout        time.Duration
	Settle         time.Duration
	StatePath      string
	Adapter        string
	AllowReboot    bool
	RebootCooldown time.Duration
	DryRun         bool
	Host           string
	BeatURL        string
	BeatEvery      time.Duration
	Token          string
}

func defaultHost() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}

func parseWatchFlags(args []string) Config {
	fs := flag.NewFlagSet("watch", flag.ExitOnError)
	targets := fs.String("targets", "1.1.1.1:53,8.8.8.8:53,9.9.9.9:53", "comma-separated host:port list")
	interval := fs.Duration("interval", 30*time.Second, "time between checks")
	timeout := fs.Duration("timeout", 3*time.Second, "per-target dial timeout")
	settle := fs.Duration("settle", 20*time.Second, "wait after a recovery step")
	state := fs.String("state", defaultStatePath(), "state file path")
	adapter := fs.String("adapter", "", "driver module (Linux), adapter name (Windows) or device (macOS)")
	allowReboot := fs.Bool("allow-reboot", false, "enable the final reboot step")
	cooldown := fs.Duration("reboot-cooldown", 3*time.Hour, "minimum time between reboots")
	dryRun := fs.Bool("dry-run", false, "log recovery steps instead of running them")
	host := fs.String("host", defaultHost(), "name this machine reports")
	beatURL := fs.String("beat-url", "", "heartbeat URL (empty disables)")
	beatEvery := fs.Duration("beat-every", time.Minute, "heartbeat interval")
	token := fs.String("token", "", "shared secret sent to the server")
	fs.Parse(args)
	return Config{
		Targets:        strings.Split(*targets, ","),
		Interval:       *interval,
		Timeout:        *timeout,
		Settle:         *settle,
		StatePath:      *state,
		Adapter:        *adapter,
		AllowReboot:    *allowReboot,
		RebootCooldown: *cooldown,
		DryRun:         *dryRun,
		Host:           *host,
		BeatURL:        *beatURL,
		BeatEvery:      *beatEvery,
		Token:          *token,
	}
}