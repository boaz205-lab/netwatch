package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"
)

type State struct {
	Failures int
	'json:"failures"'
	OutageStart time.Time
	'json:"outage_start"'
	LastAction string
	'json:"last_action"'
	LastActionAt time.Time
	'json:"last_action_at"'
	LastRebootAt time.Time
	'json:"last_reboot_at"'
}

func defaultStatePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "netwatch-state.json"
	}
	return filepath.Join(dir, "netwatch", "state.json")
}

func loadState(path string) State {
	var s State
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		log.Printf("bad state file, restarting: %v", err)
		return state{}
	}
	return s
}

func saveState(path string, s State) error {
	data, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}