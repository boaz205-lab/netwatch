package main

import (
	"fmt"
	"time"
	"net"
)

func checkTCP(addr string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}//returns nil if TCP connection to addr succeeds

func checkAny(targets []string, timeout time.Duration) error {
	var lastErr error
	for _, t := range targets {
		err := checkTCP(t, timeout)
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return fmt.Errorf("all %d targets failed, last error: %w", len(targets), lastErr)
}//returns nil if at least one connection succeeds