# timecli

A minimal CLI time tracker. Pick a job/task from an interactive menu, stop it when you're done, generate a report.

Designed for use with [Syncthing](https://syncthing.net/) — WAL mode makes the SQLite database safe to sync across machines.

## Install

```sh
go install timecli@latest
# or build from source:
go build -o ~/.local/bin/timecli .
```

## Usage

**Start or stop tracking:**
```
timecli
```
Opens an interactive picker (arrow keys or `j`/`k`). Selecting a running task asks if you want to stop it. Selecting a different task silently stops the current one and starts the new one.

**Check what's running:**
```
timecli status
```

**Generate a report:**
```
timecli report --from 2026-05-01 --to 2026-05-31
```
Omit either flag to be prompted interactively. Output shows hours per task per day, with a daily total row, billable jobs first.

## Configuration

On first run, `timecli` writes an example config and exits. Edit it, then run again.

```yaml
jobs:
  - name: ClientA
    billable: true
    tasks:
      - Development
      - Meetings

  - name: Personal
    billable: false
    tasks:
      - Admin
```

## File locations

Resolved in this order:

1. `$TIMECLI_DIR/config.yaml` and `$TIMECLI_DIR/time.db` — set this for Syncthing
2. `$XDG_CONFIG_HOME/timecli/config.yaml` and `$XDG_DATA_HOME/timecli/time.db`
3. `~/.config/timecli/config.yaml` and `~/.local/share/timecli/time.db`

For Syncthing, point `TIMECLI_DIR` at your synced folder (e.g. in your shell profile):

```sh
export TIMECLI_DIR="$HOME/Sync/timecli"
```
