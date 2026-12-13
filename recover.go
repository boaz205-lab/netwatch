package main

import(
	"errors"
	"log"
	"os/exec"
)

var errUnsupported = errors.New("not supported on this OS")

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if len(out) > 0 {
		log.Printf("%s: %s", name, out)
	}
	return err
}//execute command and log combined output

func manualRecover(args []string) {
	if len(args) < 1 {
		usage()
	}
	var err error
	switch args[0]{
	case "wifi":
		err = restartWifi("")
	case "service":
		err = restartNetworkService()
	case "driver":
		if len(args) < 2 {
			usage()
		}
		err = reloadDriver(args[1])
	default:
		usage()
	}
	if err != nil {
		log.Fatalf("recover %s has failed: %v", args[0], err)
	}
	log.Println("done")
}// test recovery manually