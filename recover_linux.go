package main

import "time"

func restartWifi(adapter string) error {
	if err := run("nmcli", "radio", "wifi", "off"); err != nil {
		return err
	}
	time.Sleep(3* time.Second)
	return run ("nmcli", "radio", "wifi", "on")
}

func restartNetworkService() error {
	return run("systemctl", "restart", "NetworkManager")
}
