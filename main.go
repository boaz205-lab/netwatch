package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Println("usage: netwatch watch|status|recover|serve [flags]")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "watch":
		watch(parseWatchFlags(os.Args[2:]))
	case "status":
		cfg := parseWatchFlags(os.Args[2:])
		if err := checkAny(cfg.Targets, cfg.Timeout); err != nil {
			fmt.Println("DOWN:", err)
			os.Exit(1)
		}
		fmt.Println("UP")
	case "recover":
		manualRecover(os.Args[2:])
	case "serve":
		runServe(os.Args[2:])
	default:
		usage()
	}
}