package main

import (
	"crypto/subtle"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"sync"
	"time"
)

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "listen address")
	token := fs.String("token", "", "shared secret (strongly recommended)")
	downAfter := fs.Duration("down-after", 3*time.Minute, "mark a host down after this long without a beat")
	fs.Parse(args)

	var mu sync.Mutex
	lastSeen := map[string]time.Time{}

	authorized := func(r *http.Request) bool {
		if *token == "" {
			return true
		}
		got := []byte(r.Header.Get("X-Token"))
		return subtle.ConstantTimeCompare(got, []byte(*token)) == 1
	}

	http.HandleFunc("/beat", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
		var p Payload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p.Host == "" {
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		mu.Lock()
		lastSeen[p.Host] = time.Now()
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})

	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		out := map[string]string{}
		for host, t := range lastSeen {
			if time.Since(t) <= *downAfter {
				out[host] = "active"
			} else {
				out[host] = "down"
			}
		}
		json.NewEncoder(w).Encode(out)
	})

	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}