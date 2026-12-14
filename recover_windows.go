package main

import (
	"fmt"
	"time"
)

func ps(command string) error {
	return run("powershell", "-NoProfile", "-Command", command)
}

// adapter is the adapter name, for example Wi-Fi (see Get-NetAdapter).
func restartWifi(adapter string) error {
	return ps(fmt.Sprintf(`Restart-NetAdapter -Name '%s' -Confirm:$false`, adapter))
}

// WlanSvc is the WLAN AutoConfig service; verify the name on your machine.
func restartNetworkService() error {
	return ps(`Restart-Service -Name WlanSvc -Force`)
}

// Disables then enables the adapter; closest equivalent of a driver reload.
func reloadDriver(adapter string) error {
	if err := ps(fmt.Sprintf(`Disable-NetAdapter -Name '%s' -Confirm:$false`, adapter)); err != nil {
		return err
	}
	time.Sleep(3 * time.Second)
	return ps(fmt.Sprintf(`Enable-NetAdapter -Name '%s' -Confirm:$false`, adapter))
}

func reboot() error {
	return run("shutdown", "/r", "/t", "0")
}