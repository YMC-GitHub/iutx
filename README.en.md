# iutx

Alpine timezone and NTP configuration tool.

`iutx` sets the Alpine timezone, syncs the system clock to the hardware clock,
inspects current time, installs and enables `chrony`, and configures `chrony`
to use the Aliyun NTP server.

- Language: Go (single `main` package)
- Platform: Alpine / Linux
- Binary fallback name: `iutx`

---

## Features

- **Set timezone** — install `tzdata`, create `/usr/share/zoneinfo/<area>`,
  and link `/etc/localtime` to `/usr/share/zoneinfo/<tz>`
- **Sync hardware clock** — `hwclock --systohc`
- **Show time** — print system time and hardware time
- **Enable chrony** — install `openrc` + `chrony`, start `chronyd`, and
  register it at boot
- **Use Aliyun NTP** — rewrite `chrony.conf` to use `ntp.aliyun.com` and
  restart `chronyd`
- **One-shot `all`** — run the full pipeline in order
- **Dry-run everywhere** — preview commands, no execution, no file writes

---

## Installation

```bash
# Build from source
go build -o iutx .

# Or install into $GOBIN / $GOPATH/bin
go install .
```

The tool must run on Alpine (or a compatible environment) and requires `apk`,
`rc-service`, `rc-update`, and `hwclock`.

> **Note:** Installing packages, writing `/etc/localtime`, editing
> `/etc/chrony/chrony.conf`, and managing `chronyd` typically require root.
> Run with `sudo` (or as root) as needed.

---

## Usage

```
iutx --cmd <command> [options]
iutx help <command>
```

### Commands

| Command | Description |
|---|---|
| `tz/set` | Set the timezone (install `tzdata`, create symlink) |
| `clock/sync` | Sync system time to hardware clock (`hwclock --systohc`) |
| `clock/show` | Show system time and hardware time |
| `ntp/chrony/enable` | Install and enable `chrony` (openrc + `rc-update`) |
| `ntp/aliyun/use` | Configure `chrony` to use Aliyun NTP and restart |
| `all` | Run all of the above in order (default) |

### Shared options

| Option | Description | Default |
|---|---|---|
| `-c, --cmd <cmd>` | Command to run | `all` |
| `--timezone <tz>` | Timezone (used by `tz/set` and `all`) | `Asia/Shanghai` |
| `--dry-run` | Preview only, do not execute or write | `false` |
| `-h, --help` | Show help | — |
| `-v, --version` | Show version | — |
| `--author` | Show author | — |

---

## Examples

### Set the timezone

```bash
# Set to Asia/Shanghai
iutx --cmd tz/set --timezone Asia/Shanghai

# Preview only
iutx --cmd tz/set --timezone Asia/Shanghai --dry-run
```

### Show current time

```bash
iutx --cmd clock/show
```

### Sync system time to hardware clock

```bash
iutx --cmd clock/sync
```

### Enable chrony

```bash
# Install openrc + chrony, start and register chronyd
iutx --cmd ntp/chrony/enable

# Preview only
iutx --cmd ntp/chrony/enable --dry-run
```

### Use Aliyun NTP

```bash
# Rewrite chrony.conf to use ntp.aliyun.com and restart chronyd
iutx --cmd ntp/aliyun/use

# Preview only
iutx --cmd ntp/aliyun/use --dry-run
```

### Full pipeline

```bash
# tz/set -> clock/sync -> clock/show -> ntp/chrony/enable -> ntp/aliyun/use
iutx --cmd all

# With a custom timezone
iutx --cmd all --timezone Asia/Shanghai

# Preview only
iutx --cmd all --dry-run
```

### Help and version

```bash
# General help
iutx help

# Command-specific help
iutx help tz/set

# Version
iutx --version

# Author
iutx --author
```

---

## Behavior details

### `tz/set`

1. `apk add --no-cache tzdata`
2. `mkdir -p /usr/share/zoneinfo/<area>` — `<area>` is the first segment of
   the timezone (e.g. `Asia` for `Asia/Shanghai`)
3. `ln -sf /usr/share/zoneinfo/<tz> /etc/localtime`

The timezone must be in `Area/City` format; otherwise the tool exits with an
error. If `/etc/localtime` already exists, it is removed before creating the
new symlink.

### `clock/sync`

Runs:

```bash
hwclock --systohc
```

### `clock/show`

Runs:

```bash
date
hwclock -r
```

### `ntp/chrony/enable`

Runs, in order:

```bash
apk add --no-cache openrc
apk add --no-cache chrony
rc-service chronyd start
rc-update add chronyd
```

### `ntp/aliyun/use`

The tool reads `/etc/chrony/chrony.conf`, replaces any line starting with
`pool` with:

```
server ntp.aliyun.com iburst
```

If no `pool` line exists, the line is appended. Then it restarts the service:

```bash
rc-service chronyd restart
```

This is equivalent to:

```sh
sed -i 's/^pool.*/server ntp.aliyun.com iburst/' /etc/chrony/chrony.conf
rc-service chronyd restart
```

### `all`

Runs the full pipeline in order:

```
tz/set -> clock/sync -> clock/show -> ntp/chrony/enable -> ntp/aliyun/use
```

### `--dry-run`

In `--dry-run` mode:

- No packages are installed.
- No directories are created.
- No symlinks are created or removed.
- No files are written (including `chrony.conf`).
- No services are started, registered, or restarted.
- Only the commands are printed for preview.

---

## Exit codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Invalid arguments (e.g. empty timezone, or timezone not in `Area/City` format) |

Individual command failures (e.g. `apk add` failing due to permissions) are
printed inline but do not necessarily abort the run.

---

## Version

`v2026.12.13`

## Author

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## Notes

- Intended for Alpine / Linux. Installing packages, writing `/etc/localtime`,
  editing `/etc/chrony/chrony.conf`, and managing `chronyd` usually require
  root privileges.
- `--dry-run` prints commands and target paths, but does **not** install
  packages, create directories or symlinks, write files, or manage services.
- UTF-16 output decoding is included for compatibility with Windows-style
  tools; Alpine commands normally emit UTF-8.