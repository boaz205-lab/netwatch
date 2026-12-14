package main

import "time"

// adapter is the wifi device, for example en0.
func restartWifi(adapter string) error {
	if err := run("networksetup", "-setairportpower", adapter, "off"); err != nil {
		return err
	}
	time.Sleep(3 * time.Second)
	return run("networksetup", "-setairportpower", adapter, "on")
}

func restartNetworkService() error { return errUnsupported }

// macOS has no simple driver reload; bring the interface down and up instead.
func reloadDriver(adapter string) error {
	if err := run("ifconfig", adapter, "down"); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	return run("ifconfig", adapter, "up")
}

func reboot() error {
	return run("shutdown", "-r", "now")
}