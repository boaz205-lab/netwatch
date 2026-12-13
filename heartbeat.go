package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Payload struct {
	Host         string    `json:"host"`
	Failures     int       `json:"failures"`
	LastAction   string    `json:"last_action"`
	LastActionAt time.Time `json:"last_action_at"`
	OutageStart  time.Time `json:"outage_start"`
	SentAt       time.Time `json:"sent_at"`
}

func sendBeat(cfg Config) error {
	st := loadState(cfg.StatePath)
	body, err := json.Marshal(Payload{
		Host:         cfg.Host,
		Failures:     st.Failures,
		LastAction:   st.LastAction,
		LastActionAt: st.LastActionAt,
		OutageStart:  st.OutageStart,
		SentAt:       time.Now(),
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, cfg.BeatURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Token != "" {
		req.Header.Set("X-Token", cfg.Token)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("server replied %s", resp.Status)
	}
	return nil
}

func heartbeat(cfg Config) {
	ticker := time.NewTicker(cfg.BeatEvery)
	defer ticker.Stop()
	for {
		if err := sendBeat(cfg); err != nil {
			log.Printf("heartbeat failed: %v", err)
		}
		<-ticker.C
	}
}