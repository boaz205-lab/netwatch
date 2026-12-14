//go:build !linux && !windows && !darwin

package main

func restartWifi(adapter string) error  { return errUnsupported }
func restartNetworkService() error      { return errUnsupported }
func reloadDriver(adapter string) error { return errUnsupported }
func reboot() error                     { return errUnsupported }