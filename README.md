# Snappy

[![Snappy the Swamp Protector vs The Rusty Clanker](./docs/images/scary-snappy-4x1.jpg)](https://snappy.sh)

[![GitHub branch check runs](https://img.shields.io/github/check-runs/cboone/snappy/main?style=for-the-badge&label=tests&labelColor=f3eecd&color=81834a)](https://github.com/cboone/snappy/actions) [![Go Report Card](https://img.shields.io/badge/go%20report%20card-A+-important?style=for-the-badge&labelColor=f3eecd&color=81834a)](https://goreportcard.com/report/github.com/cboone/snappy) [![MIT License](https://img.shields.io/github/license/cboone/snappy?style=for-the-badge&labelColor=f3eecd&color=b18655&)](./LICENSE)

Snappy is for Mac users who want more frequent local snapshots so they can
recover earlier versions of their files. It uses Time Machine's local APFS
snapshots and runs on macOS 12 Monterey or later. A Time Machine backup
destination is optional. Keep a separate backup to recover from disk failure.

## Quick Start

Install Snappy via [Homebrew](https://brew.sh):

```sh
brew install cboone/tap/snappy-tm
```

Choose a command.

- List existing snapshots with `snappy list`.
- Open the terminal interface with `snappy`. On a fresh install, it creates
  and thins snapshots by default.
- Take background snapshots with `snappy service install`. See
  [background service](#background-service) for controls.

Without Homebrew, use the [shell installer](#shell-script) or
download an archive from [GitHub Releases](https://github.com/cboone/snappy/releases).

## Restoring Files and Snapshots

### Using Time Machine to Scrub Through History

Open the item's folder in Finder. Open Time Machine from Spotlight. Browse to
the version you want, select the items, and click `Restore`.
[Apple's Time Machine restore guide](https://support.apple.com/guide/mac-help/mh11422/mac).

### Opening Previous File Revisions Within Apps

In apps that save document versions, choose `File > Revert To > Browse All Versions`.
Click `Restore` to return to the selected version. To open it as a new document,
hold Option and click `Restore a Copy`.
[Apple's guide to document versions](https://support.apple.com/guide/mac-help/mh40710/mac).

## Installation

For a new Homebrew install, follow the [quick start](#quick-start).

### Homebrew Upgrades and Uninstallation

If you use the background service, run `snappy service install` once after
upgrading from cask version 0.11.2 or older. The older cask may remove the
LaunchAgent during the upgrade. Reinstalling the service records Homebrew's
stable `snappy` link for subsequent upgrades.

Before a regular cask uninstall, run `snappy service uninstall` if you use the
background service. A cask uninstall with `--zap` removes the service as well.

### Shell Script

```sh
curl -fsSL https://raw.githubusercontent.com/cboone/snappy/main/install.sh | bash
```

To install a specific version:

```sh
curl -fsSL https://raw.githubusercontent.com/cboone/snappy/main/install.sh | bash -s -- --version v0.11.2
```

The installer defaults to `~/.local/bin`. If it's outside your `PATH`, try
`~/.local/bin/snappy list` or follow the installer's instructions to add the
directory to your `PATH`.

### Shell Completions

Homebrew and `install.sh` install shell completions automatically. If you need to set them up manually, use the `snappy completion` command:

#### Bash

```bash
snappy completion bash > "$(brew --prefix)/etc/bash_completion.d/snappy"
```

#### Zsh

```bash
snappy completion zsh > "$(brew --prefix)/share/zsh/site-functions/_snappy"
```

If you're not using Homebrew, place the file in any directory in your `fpath`:

```bash
snappy completion zsh > ~/.zsh/completions/_snappy
```

Then ensure the directory is in your `fpath` and `compinit` is loaded in `~/.zshrc`:

```bash
fpath=(~/.zsh/completions ${fpath})
autoload -Uz compinit && compinit
```

#### Fish

```bash
snappy completion fish > ~/.config/fish/completions/snappy.fish
```

Open a new shell session after installation to activate completions.

## Commands and Options

Run `snappy help` or `snappy help <command>` for detailed usage. Or read the man page: `man snappy`.

| Command              | Description                                           |
| -------------------- | ----------------------------------------------------- |
| `snappy`             | Launch the interactive TUI                            |
| `snappy completion`  | Generate shell completions (bash/zsh/fish/PowerShell) |
| `snappy config`      | Show active configuration                             |
| `snappy config init` | Create a default config file                          |
| `snappy create`      | Create a new local Time Machine snapshot              |
| `snappy list`        | List snapshots with details                           |
| `snappy run`         | Run the auto-snapshot loop in the foreground          |
| `snappy service ...` | Manage the background service                         |
| `snappy status`      | Show Time Machine and disk status                     |
| `snappy thin`        | Thin old snapshots based on configured cadence        |
| `snappy version`     | Print the version number                              |
| `snappy help`        | Show help for any command                             |

| Flag              | Description                                           |
| ----------------- | ----------------------------------------------------- |
| `--config <path>` | Config file (default: `~/.config/snappy/config.yaml`) |
| `-h`, `--help`    | Show help for the current command                     |
| `-v`, `--version` | Print the version number                              |

### Interactive TUI

Running `snappy` with no command launches the interactive TUI:

![Snappy TUI showing the info panel, snapshot list, and log](./docs/images/tui-b1a8e61.png)

### Inspecting Snapshots in Disk Utility

Choose `View > Show APFS Snapshots` in Disk Utility, then select a volume to
[list its snapshots](https://support.apple.com/guide/disk-utility/dskuf82354dc/mac).

### Background Service

Snappy's macOS LaunchAgent starts at login and restarts if it exits unexpectedly.
By default, it takes snapshots every minute and targets five-minute gaps when
thinning snapshots at least ten minutes old.

#### Install the Background Service

```sh
snappy service install
```

This generates a launchd plist, loads it, and starts the service immediately. You only need to run this once.

#### Manage the Background Service

| Command                    | Description                             |
| -------------------------- | --------------------------------------- |
| `snappy service`           | Show service status (default)           |
| `snappy service status`    | Show service status                     |
| `snappy service install`   | Install the plist and start the service |
| `snappy service uninstall` | Stop the service and remove the plist   |
| `snappy service start`     | Start a stopped service                 |
| `snappy service stop`      | Stop the running service                |
| `snappy service log`       | Tail the service log (`Ctrl-C` to exit) |

#### TUI and Service Coexistence

Installing the background service disables automatic snapshots in the TUI,
even when the service is stopped. The TUI shows the service status and still
lets you take snapshots manually and browse the snapshot list.

## Configuration

Snappy reads configuration from `~/.config/snappy/config.yaml` or environment
variables prefixed with `SNAPPY_`. Pass `--config <path>` to use a custom file.

### Generate a Config File

Create a default config file with all settings and comments:

```sh
snappy config init
```

This writes to `~/.config/snappy/config.yaml` (or the path given by
`--config`). The command will not overwrite an existing file.

### View Configuration

Show the active configuration, including values from the config file,
environment variables, and defaults:

```sh
snappy config
```

### Configuration Settings

| Setting                  | Env var                         | Default   | Description                        |
| ------------------------ | ------------------------------- | --------- | ---------------------------------- |
| `auto_enabled`           | `SNAPPY_AUTO_ENABLED`           | `true`    | Enable auto-snapshots at startup   |
| `auto_snapshot_interval` | `SNAPPY_AUTO_SNAPSHOT_INTERVAL` | `60s`     | Interval between auto-snapshots    |
| `log_dir`                | `SNAPPY_LOG_DIR`                | (auto)    | Log directory path                 |
| `log_max_files`          | `SNAPPY_LOG_MAX_FILES`          | `3`       | Number of rotated backup files     |
| `log_max_size`           | `SNAPPY_LOG_MAX_SIZE`           | `5242880` | Max log file size in bytes (5 MB)  |
| `refresh`                | `SNAPPY_REFRESH`                | `60s`     | How often to refresh snapshot list |
| `thin_age_threshold`     | `SNAPPY_THIN_AGE_THRESHOLD`     | `600s`    | Age before snapshots are thinned   |
| `thin_cadence`           | `SNAPPY_THIN_CADENCE`           | `300s`    | Minimum gap kept when thinning     |

Thinning pauses during Time Machine backups or when Snappy cannot
determine backup status. Snapshot creation continues.

## snappy-ez

A standalone bash script that provides snappy's core functionality (create
snapshots, thin old ones, log state) without the TUI, Go, or a build step.
Download it, edit the constants, and run.

### Download

```sh
curl -fsSL https://raw.githubusercontent.com/cboone/snappy/main/bin/snappy-ez -o snappy-ez
chmod +x snappy-ez
```

### Run in the Foreground

```sh
./snappy-ez
```

Press `Ctrl-C` to stop.

### Run in the Background

```sh
./snappy-ez >> ~/snappy-ez.log 2>&1 &
tail -f ~/snappy-ez.log    # monitor
kill %1                     # stop
```

### Customize

Edit the constants at the top of the script:

| Constant             | Default | Description                                   |
| -------------------- | ------- | --------------------------------------------- |
| `SNAPSHOT_INTERVAL`  | `60`    | Seconds between snapshots                     |
| `THIN_AGE_THRESHOLD` | `600`   | Snapshots younger than this are never thinned |
| `THIN_CADENCE`       | `300`   | Minimum gap between kept old snapshots        |

## License

[MIT License](./LICENSE). TL;DR: Do whatever you want with this software, just keep the copyright notice included. The authors aren't liable if something goes wrong.
