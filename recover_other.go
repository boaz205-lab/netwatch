//go: build !linux

package main

func restartWifi(adapter string) error {
	return errUnsupported
}
func restartNetworkService(adapter string) error {
	return errUnsupported
}
func reloadDriver(adapter string) error {
	return errUnsupported
}
func reboot() error {
	return errUnsupported
}
