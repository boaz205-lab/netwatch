package main

import (
	"log"
	"time"
)

func watch(cfg Config)  {
	st := loadState(cfg.StatePath)
	log.Printf("starting with %d failures on record", st.Failures)
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		if err := checkAny(cfg.Targets, cfg.Timeout); err == nil{
			if st.Failures > 0 {
				log.Printf("back online after %d faied checks", st.Failures)
			}
			st.Failures = 0
			st.OutageStart = time.Time{}
		} else{
			if st.Failures == 0 {
				st.OutageStart = time.Now()
			}
			st.Failures++
			log.Printf("check failed (%d): %v", st.Failures, err)
		}
		if err := saveState(cfg.StatePath, st); err != nil{
			log.Printf("could not save state: %v", err)
		}
		<-ticker.C
	}
}