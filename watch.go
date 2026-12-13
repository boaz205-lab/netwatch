package main

import (
	"log"
	"time"
)

func watch(cfg Config)  {
	failures := 0
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		if err := checkAny(cfg.Targets, cfg.Timeout); err == nil{
			if failues > 0 {
				log.Printf("back online after %d faied checks", failures)
			}
			failures = 0
		} 
		else{
			failures++
			log.Printf("check failed (%d): %v", failures, err)
		}
		<-ticker.c
	}
}