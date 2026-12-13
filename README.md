# netwatch

`netwatch` is a lightweight command-line network availability monitor written in Go. It checks whether it can open a TCP connection to at least one configured `host:port` target, reports the result on demand, and can continuously track consecutive failures and outage start time in a local state file.

The watcher does not automatically restart network components or reboot the machine. Recovery actions are separate, manual commands.

## Requirements

- Go (use the version specified in `go.mod` to build from source)
- Linux for the recovery commands

## Build

From the project directory:

```sh
go build -o netwatch .
```

## Usage

```text
netwatch watch [flags]
netwatch status [flags]
netwatch recover wifi
netwatch recover service
netwatch recover driver <module>
```

### Monitor continuously

```sh
./netwatch watch
```

The watcher checks the targets immediately, then repeats at the configured interval. If any target accepts a TCP connection, that check is considered successful and the consecutive failure count is cleared. When all targets fail, the watcher records the failure and the start time of the current outage.

### Check once

```sh
./netwatch status
./netwatch status -targets "example.com:443,1.1.1.1:53" -timeout 2s
```

`status` prints `UP` and exits successfully if any target is reachable. If all targets fail, it prints `DOWN` with the last connection error and exits with a non-zero status.

### Flags

The `watch` and `status` commands accept:

| Flag | Default | Description |
| --- | --- | --- |
| `-targets` | `1.1.1.1:53, 8.8.8.8:53, 9.9.9.9:53` | Comma-separated TCP `host:port` targets; any successful target means the check is up. |
| `-timeout` | `3s` | Maximum time allowed for each target connection attempt. |
| `-interval` | `30s` | Time between checks while watching. |
| `-state` | User config directory + `netwatch/state.json` | Path to the JSON file used to persist watch state. |

For example:

```sh
./netwatch watch -targets "example.com:443,1.1.1.1:53" -interval 10s -timeout 2s -state "./netwatch-state.json"
```

On Linux, the default state file is typically under `~/.config/netwatch/state.json`. The precise user config directory is determined by Go's `os.UserConfigDir`.

### Manual recovery (Linux)

```sh
./netwatch recover wifi
./netwatch recover service
./netwatch recover driver <module>
```

These commands use `nmcli` to toggle Wi-Fi, `systemctl` to restart NetworkManager, or `modprobe` to reload a kernel module, respectively. They require the corresponding system utilities and sufficient permissions. The driver command requires a module name.
