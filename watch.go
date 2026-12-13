package main

import (
	"log"
	"time"
)

type Step struct {
	At   int
	Name string
	Do   func() error
}

func buildLadder(cfg Config, st *State) []Step {
	return []Step{
		{3, "toggle wifi", func() error {
			return restartWifi(cfg.Adapter)
		}},
		{6, "restart network service and reload driver", func() error {
			if err := restartNetworkService(); err != nil {
				log.Printf("network service restart failed: %v", err)
			}
			return reloadDriver(cfg.Adapter)
		}},
		{12, "reboot", func() error {
			if !cfg.AllowReboot {
				log.Println("reboot step skipped: -allow-reboot not set")
				return nil
			}
			if time.Since(st.LastRebootAt) < cfg.RebootCooldown {
				log.Println("reboot step skipped: cooldown active")
				return nil
			}
			st.LastRebootAt = time.Now()
			if err := saveState(cfg.StatePath, *st); err != nil {
				log.Printf("could not save state before reboot: %v", err)
			}
			return reboot()
		}},
	}
}

func runStep(cfg Config, s Step, st *State) {
	log.Printf("failures=%d: running step %q", st.Failures, s.Name)
	if cfg.DryRun {
		log.Println("dry-run: not executing")
	} else if err := s.Do(); err != nil {
		log.Printf("step %q failed: %v", s.Name, err)
	}
	st.LastAction = s.Name
	st.LastActionAt = time.Now()
}

func watch(cfg Config) {
	st := loadState(cfg.StatePath)
	ladder := buildLadder(cfg, &st)
	if cfg.BeatURL != "" {
		go heartbeat(cfg)
	}
	log.Printf("watching %v every %s", cfg.Targets, cfg.Interval)
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		if err := checkAny(cfg.Targets, cfg.Timeout); err == nil {
			if st.Failures > 0 {
				log.Printf("back online after %d failed checks (outage %s)",
					st.Failures, time.Since(st.OutageStart).Round(time.Second))
			}
			st.Failures = 0
			st.OutageStart = time.Time{}
		} else {
			if st.Failures == 0 {
				st.OutageStart = time.Now()
			}
			st.Failures++
			log.Printf("check failed (%d): %v", st.Failures, err)
			for _, s := range ladder {
				if st.Failures == s.At {
					runStep(cfg, s, &st)
					time.Sleep(cfg.Settle)
				}
			}
		}
		if err := saveState(cfg.StatePath, st); err != nil {
			log.Printf("could not save state: %v", err)
		}
		<-ticker.C
	}
}