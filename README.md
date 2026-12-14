# netwatch

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=for-the-badge&logo=linux&logoColor=black)
![Windows](https://img.shields.io/badge/Windows-0078D6?style=for-the-badge&logo=windows&logoColor=white)
![macOS](https://img.shields.io/badge/macOS-000000?style=for-the-badge&logo=apple&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-stdlib%20only-brightgreen?style=for-the-badge)
![Status](https://img.shields.io/badge/status-work%20in%20progress-orange?style=for-the-badge)

A network watchdog and heartbeat for machines you can't walk up to.

`netwatch` runs **on the remote host**. It keeps checking connectivity, and when the network drops it escalates through recovery steps on its own: toggle wifi, restart the network service and reload the driver, then (optionally) reboot. At the same time it sends a regular heartbeat to a small server, which reports each host as `active` or `down`.

## Why

When a remote machine loses its network, you can't reach it to fix it, and a machine with no network can't tell you it is down. netwatch handles both halves:

- **Self-healing:** the host repairs its own connection.
- **Dead man's switch:** the *server* declares a host `down` when its heartbeats stop, because a host that is offline cannot report that fact itself.

## How it works

```
 Host (runs `netwatch watch`)                     Server (runs `netwatch serve`)
┌──────────────────────────────┐                 ┌───────────────────────────┐
│ check loop ──► failures: 3 ──► toggle wifi     │                           │
│                failures: 6 ──► restart service │   POST /beat   (heartbeat)│
│                                + reload driver ├──────────────►            │
│                failures: 12 ─► reboot (opt-in) │                           │
│ state file (survives restarts) │                │ GET /status ─► active/down│
└──────────────────────────────┘                 └───────────────────────────┘
```

## Features

- Connectivity checks over TCP dial, with no root needed and the same behaviour on every OS
- Several check targets, so one unreachable server doesn't look like an outage
- Escalation ladder with sensible defaults (3 / 6 / 12 consecutive failures)
- Persistent state file, so failure counts and the reboot cooldown survive restarts
- Reboot step is **off by default** and rate-limited by a cooldown
- `-dry-run` mode that logs recovery steps instead of running them
- Heartbeat sender and a tiny receiver with an optional shared-secret token
- One static binary per OS, standard library only

## Platform support

| OS      | Wifi toggle                    | Service restart            | Driver / adapter reload      | Reboot             |
|---------|--------------------------------|----------------------------|------------------------------|--------------------|
| Linux   | `nmcli radio wifi`             | `systemctl` (NetworkManager) | `modprobe -r` / `modprobe` | `systemctl reboot` |
| Windows | `Restart-NetAdapter`           | `Restart-Service` (WlanSvc)  | `Disable/Enable-NetAdapter` | `shutdown /r`      |
| macOS   | `networksetup -setairportpower` | not supported               | `ifconfig down/up`           | `shutdown -r`      |

> Linux assumes NetworkManager. The Windows and macOS commands are implemented but should be verified on your own machines (use `-dry-run` first).
> If you run netwatch inside WSL, the Linux recovery commands do not control the Windows wifi adapter. Build the Windows binary and run that instead.

## Install

Requires Go (see `go.mod` for the minimum version).

```bash
git clone  https://github.com/boaz205-lab/netwatch.git
cd netwatch
go build
```

Cross-compile for every supported target:

```bash
./build.sh        # binaries land in ./dist
```

## Usage

```bash
netwatch status                      # one-off check, prints UP or DOWN
netwatch watch [flags]               # run the watchdog (and heartbeat, if configured)
netwatch recover wifi|service|driver <name>   # test one recovery action by hand
netwatch serve [flags]               # run the heartbeat receiver
```

Safe first run (no real recovery actions):

```bash
netwatch watch -dry-run -allow-reboot -interval 3s -timeout 1s -settle 1s -targets 10.255.255.1:53
```

You should see steps fire at failures 3, 6 and 12, each followed by `dry-run: not executing`.

Typical production run on the host:

```bash
sudo netwatch watch \
  -adapter <driver-or-adapter-name> \
  -state /var/lib/netwatch/state.json \
  -beat-url https://your-server.example/beat \
  -token <shared-secret> \
  -allow-reboot
```

### `watch` flags

| Flag               | Default                              | Description                                                    |
|--------------------|--------------------------------------|----------------------------------------------------------------|
| `-targets`         | `1.1.1.1:53,8.8.8.8:53,9.9.9.9:53`   | Comma-separated `host:port` list; one reachable target = online |
| `-interval`        | `30s`                                | Time between checks                                            |
| `-timeout`         | `3s`                                 | Per-target dial timeout                                        |
| `-settle`          | `20s`                                | Wait after a recovery step before checking again               |
| `-state`           | user config dir                      | Path of the state file                                         |
| `-adapter`         | *(empty)*                            | Linux: driver module. Windows: adapter name. macOS: device     |
| `-allow-reboot`    | `false`                              | Enable the final reboot step                                   |
| `-reboot-cooldown` | `3h`                                 | Minimum time between reboots                                   |
| `-dry-run`         | `false`                              | Log recovery steps instead of running them                     |
| `-host`            | system hostname                      | Name this machine reports in heartbeats                        |
| `-beat-url`        | *(empty, disabled)*                  | Where to send heartbeats                                       |
| `-beat-every`      | `1m`                                 | Heartbeat interval                                             |
| `-token`           | *(empty)*                            | Shared secret sent as `X-Token`                                |

### `serve` flags

| Flag          | Default | Description                                           |
|---------------|---------|-------------------------------------------------------|
| `-addr`       | `:8080` | Listen address                                        |
| `-token`      | *(empty)* | Shared secret (strongly recommended)                |
| `-down-after` | `3m`    | Mark a host `down` after this long without a heartbeat |

Endpoints:

- `POST /beat` accepts the heartbeat JSON from a host.
- `GET /status` returns `{"<host>": "active" | "down"}` for every host that has reported at least once.

```bash
curl -H "X-Token: <shared-secret>" https://your-server.example/status
```

## Escalation ladder

| Consecutive failures | Action                                                  |
|----------------------|---------------------------------------------------------|
| 3                    | Toggle wifi off and on                                  |
| 6                    | Restart the network service, then reload the driver     |
| 12                   | Reboot (only with `-allow-reboot`, and not within the cooldown) |

Each step fires once per outage. The counter resets as soon as any target is reachable.

## Run as a service

Linux (systemd), saved as `/etc/systemd/system/netwatch.service`:

```ini
[Unit]
Description=netwatch
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/netwatch watch -adapter YOUR_DRIVER -state /var/lib/netwatch/state.json -beat-url https://your-server.example/beat -token YOUR_SECRET -allow-reboot
StateDirectory=netwatch
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now netwatch
```

Windows: a Task Scheduler task that runs at startup as SYSTEM. macOS: a launchd daemon.

## Security notes

- Driver reloads and reboots need root or administrator rights. Run the service as such, and keep the binary and its config writable only by admins.
- Always set `-token` on both sides. Over plain HTTP the token travels in clear text, so put the server behind HTTPS (a reverse proxy) or reach it over a private network such as Tailscale.
- Keep the token out of version control.
- Leave `-allow-reboot` off until you have tested the rest of the ladder.

## Project layout

```
netwatch/
├── main.go             # CLI entry point: watch | status | recover | serve
├── config.go           # flags and Config struct
├── check.go            # TCP connectivity checks
├── watch.go            # check loop and escalation ladder
├── state.go            # persisted failure counter and timestamps
├── heartbeat.go        # heartbeat sender and payload type
├── server.go           # heartbeat receiver (/beat, /status)
├── recover.go          # shared helpers and manual `recover` command
├── recover_linux.go
├── recover_windows.go
├── recover_darwin.go
├── recover_other.go    # stubs for unsupported OSes
└── build.sh            # cross-compile script
```

## Roadmap

- [ ] Check the default gateway before escalating, so ISP outages don't trigger pointless wifi resets
- [ ] Report outage duration to the server after recovery
- [ ] Alerts (ntfy or Telegram) when a host goes `down`
- [ ] Table-driven tests for the ladder logic
- [ ] Config file support and structured logging

## License

See [LICENSE](LICENSE).
