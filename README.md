<div align="center">

# 🫰 DevSnap

### Snapshot. Restore. Rebuild.

*One command to capture your entire dev machine. One command to bring it back from the dust.*

![Thanos Snap](https://media3.giphy.com/media/v1.Y2lkPTc5MGI3NjExM2JlMTJ4am5kenVqb21yMXM2cDlkeTloemJuNXRtNGZxM3c2b2NoayZlcD12MV9pbnRlcm5hbF9naWZfYnlfaWQmY3Q9Zw/LOoaJ2lbqmduxOaZpS/giphy.gif)

*"Perfectly balanced, as all workstations should be."*

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Cobra](https://img.shields.io/badge/CLI-Cobra-6E4A7E?style=for-the-badge&logo=terminal&logoColor=white)](https://github.com/spf13/cobra)
[![SQLite](https://img.shields.io/badge/SQLite-Metadata-07405E?style=for-the-badge&logo=sqlite&logoColor=white)](https://sqlite.org)
[![YAML](https://img.shields.io/badge/YAML-Snapshots-CB171E?style=for-the-badge&logo=yaml&logoColor=white)](https://yaml.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](LICENSE)
[![Build](https://img.shields.io/badge/build-passing-brightgreen?style=for-the-badge)](#)

</div>

---

## ⚡ Why DevSnap?

Setting up a new machine is death by a thousand cuts — dotfiles here, a Homebrew Bundle there, an Ansible playbook nobody remembers writing. Every existing tool solves *one slice* of the problem.

| Tool | Solves | Misses |
|---|---|---|
| Dotfiles repos | Shell / editor config | Packages, languages, system state |
| Homebrew Bundle | macOS packages | Linux, configs, languages |
| Ansible | Automation | Heavy, imperative, server-oriented |
| Nix / Devbox | Reproducible envs | Steep learning curve, niche adoption |
| chezmoi | Dotfile management | Not a full workstation snapshot |

**DevSnap captures everything** — packages, git config, shell setup, editor extensions, env vars, system info — into one portable, human-readable snapshot, and restores it on any compatible machine.

```bash
devsnap capture      # 🫰 snap your machine into a portable snapshot
devsnap restore      # ⏪ bring it back, anywhere
```

Two commands. That's the whole pitch.

---

## 🧩 Architecture at a Glance

```mermaid
graph TB
    subgraph CLI["CLI Layer (Cobra)"]
        CMD_CAPTURE[devsnap capture]
        CMD_RESTORE[devsnap restore]
        CMD_DOCTOR[devsnap doctor]
        CMD_DIFF[devsnap diff]
        CMD_ROLLBACK[devsnap rollback]
        CMD_PLUGINS[devsnap plugins]
    end

    subgraph CORE["Core Engine"]
        CE[Capture Engine]
        RE[Restore Engine]
        DE[Doctor Engine]
        DIFF_E[Diff Engine]
    end

    subgraph PLUGIN["Plugin System"]
        PM[Plugin Manager / Registry]
        P1[apt Plugin]
        P2[brew Plugin]
        P3[git Plugin]
        P4[shell Plugin]
        P5[vscode Plugin]
        P6[env Plugin]
        P7[sysinfo Plugin]
        P_N["... N plugins"]
    end

    subgraph INFRA["Infrastructure"]
        SM[Snapshot Manager]
        STORE[Storage Layer]
        CRYPTO[Crypto Module]
        COMPRESS[Compression Module]
        DB[(SQLite - Metadata)]
        FS[Filesystem Abstraction]
        LOG[Structured Logger]
        CFG[Configuration]
    end

    CLI --> CORE
    CORE --> PLUGIN
    CORE --> INFRA
    PM --> P1 & P2 & P3 & P4 & P5 & P6 & P7 & P_N
    SM --> STORE
    SM --> CRYPTO
    SM --> COMPRESS
    STORE --> FS
    STORE --> DB
```

### Design decisions that matter

- 🔌 **Compile-time plugin registration** — no fragile runtime `plugin` package, no cross-platform pain. Adding a plugin means recompiling, and that's a fine trade for a single static binary.
- 📁 **Directory-based snapshots, not one big archive** — every plugin writes its own YAML file so you can `cat`, `grep`, and `diff` a snapshot like a normal human. The `.tar.gz` / encrypted `.snap` is just packaging on top.
- 🗄️ **SQLite for metadata only** — snapshot history, rollback records, and diffs live in SQLite. The actual snapshot *content* stays in plain YAML on disk, so a snapshot never depends on a database to be read.
- 🕸️ **Concurrent plugin execution via DAG** — plugins declare dependencies (e.g. `node` needs `shell` captured first for PATH). The engine builds a dependency graph and fires off independent plugins concurrently with goroutines + `errgroup`.

---

## 🔄 How a Capture Happens

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant CaptureEngine
    participant PluginManager
    participant Plugin
    participant SnapshotManager
    participant Storage

    User->>CLI: devsnap capture
    CLI->>CaptureEngine: Execute(config, options)
    CaptureEngine->>PluginManager: GetEnabledPlugins()
    PluginManager-->>CaptureEngine: []Plugin
    CaptureEngine->>CaptureEngine: BuildDependencyDAG()
    CaptureEngine->>CaptureEngine: ValidateDAG() (cycle detection)

    loop For each plugin (concurrent where independent)
        CaptureEngine->>Plugin: Detect()
        alt Detected
            CaptureEngine->>Plugin: Capture(ctx)
            Plugin-->>CaptureEngine: CaptureResult
        else Not Detected
            CaptureEngine->>CaptureEngine: Skip (log reason)
        end
    end

    CaptureEngine->>SnapshotManager: Create(results, metadata)
    SnapshotManager->>Storage: WriteManifest()
    SnapshotManager->>Storage: WritePluginData()
    SnapshotManager-->>CLI: Snapshot summary
    CLI-->>User: Pretty output with stats
```

## ⏪ How a Restore Happens

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant RestoreEngine
    participant PluginManager
    participant Plugin
    participant SnapshotManager

    User->>CLI: devsnap restore [snapshot-id]
    CLI->>SnapshotManager: Load(snapshotID)
    SnapshotManager-->>CLI: Snapshot
    CLI->>RestoreEngine: Execute(snapshot, options)
    RestoreEngine->>RestoreEngine: BuildRestoreDAG()

    alt Dry Run Mode
        RestoreEngine->>RestoreEngine: SimulateRestore()
        RestoreEngine-->>CLI: Dry run report
    else Execute
        loop For each plugin (respecting dependency order)
            RestoreEngine->>Plugin: Validate(snapshot_data)
            RestoreEngine->>Plugin: Restore(ctx, snapshot_data)
            Plugin-->>RestoreEngine: RestoreResult
        end
    end

    RestoreEngine-->>CLI: Restore summary
    CLI-->>User: Results with success/failure per plugin
```

## 🩺 `devsnap doctor`

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant DoctorEngine
    participant Plugin

    User->>CLI: devsnap doctor
    CLI->>DoctorEngine: Run()

    loop For each registered plugin
        DoctorEngine->>Plugin: Health()
        Plugin-->>DoctorEngine: HealthResult
    end

    DoctorEngine->>DoctorEngine: CheckPATH()
    DoctorEngine->>DoctorEngine: CheckDependencies()
    DoctorEngine->>DoctorEngine: CheckVersionConflicts()
    DoctorEngine-->>CLI: DiagnosticReport
    CLI-->>User: Formatted health report
```

---

## 🛠️ Tech Stack

<div align="center">

| | | |
|:---:|:---:|:---:|
| ![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white) **Go 1.22+** | ![Cobra](https://img.shields.io/badge/Cobra-6E4A7E?style=flat-square&logo=terminal&logoColor=white) **Cobra CLI** | ![SQLite](https://img.shields.io/badge/SQLite-07405E?style=flat-square&logo=sqlite&logoColor=white) **SQLite** |
| ![YAML](https://img.shields.io/badge/YAML-CB171E?style=flat-square&logo=yaml&logoColor=white) **YAML** | ![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white) **GitHub Actions** | ![Linux](https://img.shields.io/badge/Linux-FCC624?style=flat-square&logo=linux&logoColor=black) **Linux** |
| ![macOS](https://img.shields.io/badge/macOS-000000?style=flat-square&logo=apple&logoColor=white) **macOS** | ![GNU Bash](https://img.shields.io/badge/GNU_Bash-4EAA25?style=flat-square&logo=gnubash&logoColor=white) **Shell scripts** | ![Git](https://img.shields.io/badge/Git-F05032?style=flat-square&logo=git&logoColor=white) **Git** |

</div>

| Component | Technology | Purpose |
|---|---|---|
| CLI framework | **Cobra** | Command routing, flags, help text |
| Language | **Go 1.22+** | Static binary, goroutines for concurrent plugin execution |
| Metadata store | **SQLite** | Snapshot history, rollback records |
| Snapshot format | **YAML** | Human-readable, diffable, greppable |
| Encryption | **AES-256-GCM** | Encrypted `.snap` archives (Phase 2) |
| Compression | **gzip** | Portable archive packaging (Phase 2) |
| CI/CD | **GitHub Actions** | Build, test, lint, release |
| Release automation | **GoReleaser** | Cross-platform binary releases |

---

## 📦 Snapshot Anatomy

A snapshot is just a folder. No magic, no lock-in.

```
~/.devsnap/snapshots/20260706-173000-a1b2c3d4/
├── snapshot.yaml          # Root manifest
├── plugins/
│   ├── apt.yaml           # APT packages
│   ├── git.yaml           # Git configuration
│   ├── shell.yaml         # Shell config
│   ├── vscode.yaml        # VS Code extensions & settings
│   ├── env.yaml           # Environment variables (filtered)
│   └── sysinfo.yaml       # System information
└── files/
    ├── home/
    │   ├── .gitconfig
    │   ├── .zshrc
    │   └── .config/
    │       └── Code/User/settings.json
    └── checksums.yaml
```

<details>
<summary>📄 Example <code>snapshot.yaml</code></summary>

```yaml
version: "1"
id: "20260706-173000-a1b2c3d4"
created_at: "2026-07-06T17:30:00Z"
created_by: "singh"
hostname: "dev-workstation"
platform:
  os: "linux"
  arch: "amd64"
  distro: "Ubuntu 24.04 LTS"
  kernel: "6.8.0-generic"
plugins:
  - name: "apt"
    status: "captured"
    file: "plugins/apt.yaml"
    duration: "1.2s"
  - name: "git"
    status: "captured"
    file: "plugins/git.yaml"
    duration: "0.1s"
metadata:
  total_plugins: 5
  successful: 5
  failed: 0
  skipped: 2
  total_duration: "2.45s"
  tags: ["work", "ubuntu"]
  notes: "Pre-upgrade snapshot"
```

</details>

---

## 🔌 The Plugin Contract

Every integration — `apt`, `git`, `vscode`, whatever comes next — implements one interface. The core engine never knows (or cares) about plugin internals.

```go
type Plugin interface {
    Name() string
    Metadata() PluginMetadata
    Detect(ctx context.Context) (bool, error)
    Capture(ctx context.Context) (*CaptureResult, error)
    Restore(ctx context.Context, data *CaptureResult) (*RestoreResult, error)
    Validate(ctx context.Context, data *CaptureResult) (*ValidationResult, error)
    Health(ctx context.Context) (*HealthResult, error)
    Dependencies() []string
}
```

Want to write your own plugin? See [`docs/plugin-guide.md`](docs/plugin-guide.md).

---

## 📁 Project Structure

```
devsnap/
├── cmd/devsnap/           # Entry point + root Cobra command
├── internal/
│   ├── cli/               # One file per CLI command
│   ├── engine/             # Capture / Restore / Doctor / Diff engines + DAG
│   ├── plugin/             # Plugin registry + concurrent executor
│   ├── snapshot/           # Snapshot CRUD + manifest ser/de
│   ├── storage/            # Filesystem + SQLite abstractions
│   ├── crypto/             # AES-256-GCM
│   ├── compress/           # gzip
│   ├── config/             # Config loading
│   ├── platform/           # OS/distro detection
│   └── ui/                 # Spinners, tables, colors, logging
├── pkg/types/              # Public domain types & the Plugin interface
├── plugins/                # apt, brew, git, shell, vscode, env, sysinfo...
├── docs/
├── scripts/
└── .github/workflows/
```

---

## 🚀 Getting Started

```bash
# Clone
git clone https://github.com/<your-org>/devsnap.git
cd devsnap

# Build
make build

# Capture your current machine
./devsnap capture

# Inspect what got captured
cat ~/.devsnap/snapshots/latest/snapshot.yaml

# Restore on a new machine (dry-run first, always)
devsnap restore <snapshot-id> --dry-run
devsnap restore <snapshot-id> --confirm
```

> [!IMPORTANT]
> `restore` never runs destructively by default. It's **dry-run first**, existing files are backed up before overwrite, and actual changes require an explicit `--confirm`.

---

## 🗺️ Roadmap

| Feature | Status |
|---|:---:|
| `capture` / `restore` core engine | ✅ Phase 1 |
| Plugin DAG + concurrent execution | ✅ Phase 1 |
| `sysinfo`, `git`, `shell`, `apt`, `vscode`, `env` plugins | ✅ Phase 1 |
| `--dry-run` safety net | ✅ Phase 1 |
| `devsnap diff` | 🔜 Phase 2 |
| `devsnap rollback` | 🔜 Phase 2 |
| Snapshot encryption (AES-256-GCM) | 🔜 Phase 2 |
| Snapshot compression | 🔜 Phase 2 |
| SQLite history DB | 🔜 Phase 2 |
| `brew` plugin (macOS) | 🔜 Phase 2 |
| Config file `~/.devsnap/config.yaml` | 🔜 Phase 2 |

---

## ⚠️ Risks & How We're Handling Them

| Risk | Mitigation |
|---|---|
| Plugin interface too rigid | `Data map[string]interface{}` gives flexibility without breaking the interface |
| Concurrency bugs | `errgroup` + context cancellation, always tested with `-race` |
| Snapshot format drift | Versioned manifest, migration path before any format change |
| Leaking secrets via env vars | Sensitive vars (`AWS*`, `TOKEN*`, `SECRET*`, `KEY*`) filtered by default |
| Destructive restores | Dry-run by default, `--confirm` required, auto-backup before overwrite |

---

## 🤝 Contributing

Found a bug, want to add a plugin, or just want to argue about the DAG implementation? PRs welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md).

## 📜 License

MIT — do whatever you want, just don't blame us if `restore` reinstalls Comic Sans.

---

<div align="center">

**DevSnap** — because your dev environment deserves better than a 40-tab Stack Overflow setup guide.

*Snap it. Keep it. Bring it back.*

</div>
