# DevSnap

> Snapshot. Restore. Rebuild.

DevSnap is a cross-platform CLI tool that captures your entire developer workstation state (packages, configuration, git settings, environments) into a portable, human-readable snapshot. 

## Features
- **Capture Everything**: Git, Shell, VS Code, APT, Env, and more.
- **Human Readable**: Snapshots are plain YAML files + actual config files.
- **Idempotent Restore**: Safe to restore multiple times. Defaults to a dry run.
- **Extensible**: Simple plugin system for any package manager or tool.

## Installation
```bash
go install github.com/devsnap-io/devsnap/cmd/devsnap@latest
```

## Usage

Capture a snapshot:
```bash
devsnap capture --notes "Before macOS upgrade"
```

Restore a snapshot:
```bash
# Preview what would change
devsnap restore 20260706-173000-a1b2c3d4 --dry-run

# Actually restore
devsnap restore 20260706-173000-a1b2c3d4
```

Diagnose your system:
```bash
devsnap doctor
```
# DevSnap
