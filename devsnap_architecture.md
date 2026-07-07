# DevSnap — Architecture & Implementation Plan

> **Snapshot. Restore. Rebuild.**

---

## 1. Why DevSnap Exists

Every developer has experienced the friction of setting up a new machine. The current landscape offers fragmented tools:

| Tool | What it solves | What it misses |
|------|---------------|----------------|
| Dotfiles repos | Shell/editor config | Packages, languages, system state |
| Homebrew Bundle | macOS packages | Linux, configs, languages |
| Ansible | Automation | Heavy, imperative, server-oriented |
| Nix/Devbox | Reproducible envs | Steep learning curve, niche adoption |
| chezmoi | Dotfile management | Not a full workstation snapshot |

**DevSnap fills the gap**: a single tool that captures *everything* about a developer's workstation into a portable, human-readable snapshot — and restores it on any compatible machine.

The value proposition is clarity: **two commands** (`capture` and `restore`) replace hours of manual setup.

---

## 2. Architecture Overview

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

### Design Decisions

**Decision 1: Compile-time plugin registration, not runtime dynamic loading**

- **Why**: Go's plugin system (`plugin` package) is Linux-only, fragile across Go versions, and adds deployment complexity. Compile-time registration with a clean interface gives us type safety, cross-platform support, and zero deployment friction.
- **Trade-off**: Adding a new plugin requires recompilation. This is acceptable for an MVP and aligns with how tools like Terraform providers originally worked.
- **Alternative considered**: HashiCorp's go-plugin (gRPC over stdio). Deferred to post-MVP — adds significant complexity for a tool that ships as a single binary.

**Decision 2: Directory-based snapshots, not a single archive**

- **Why**: Human readability is a core principle. A directory with individual YAML files per plugin is inspectable with `cat`, `grep`, `diff`. The archive (`.tar.gz` or encrypted `.snap`) is created *from* this directory for portability.
- **Trade-off**: Slightly larger uncompressed size. Acceptable.

**Decision 3: SQLite for metadata only**

- **Why**: SQLite stores snapshot history, plugin execution records, and rollback metadata. Snapshot *content* lives in YAML files on disk. This keeps snapshots portable (no DB dependency to read them) while giving us query capabilities for history/diff/rollback.

**Decision 4: Concurrent plugin execution with dependency ordering**

- **Why**: Plugins declare dependencies (e.g., `node` plugin depends on `shell` being captured first for PATH). The capture/restore engine builds a DAG and executes independent plugins concurrently using goroutines and `errgroup`.
- **Trade-off**: Adds complexity to the execution engine. Worth it — this is where Go shines.

---

## 3. High-Level Design

### 3.1 Capture Flow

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

### 3.2 Restore Flow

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

### 3.3 Doctor Flow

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

## 4. Low-Level Design

### 4.1 Plugin Interface

This is the most critical interface in the system. Every design decision in the plugin system cascades to every future contributor.

```go
// Plugin is the contract that every software integration must implement.
// The core engine is completely decoupled from plugin internals.
type Plugin interface {
    // Name returns a unique, lowercase identifier (e.g., "apt", "git", "vscode").
    Name() string

    // Metadata returns structured information about the plugin.
    Metadata() PluginMetadata

    // Detect checks if the software managed by this plugin is present
    // on the current system. Returns false if not applicable.
    Detect(ctx context.Context) (bool, error)

    // Capture scans the system and returns structured data representing
    // the current state of the software this plugin manages.
    Capture(ctx context.Context) (*CaptureResult, error)

    // Restore applies the captured state to the current system.
    // Must be idempotent — safe to run multiple times.
    Restore(ctx context.Context, data *CaptureResult) (*RestoreResult, error)

    // Validate checks if snapshot data is consistent and restorable
    // on the current system before attempting restore.
    Validate(ctx context.Context, data *CaptureResult) (*ValidationResult, error)

    // Health performs a diagnostic check on the plugin's dependencies
    // and reports any issues.
    Health(ctx context.Context) (*HealthResult, error)

    // Dependencies returns the names of other plugins that must be
    // captured/restored before this one.
    Dependencies() []string
}
```

### 4.2 Core Domain Types

```go
// PluginMetadata describes a plugin for display and documentation.
type PluginMetadata struct {
    DisplayName string   // Human-readable name (e.g., "APT Package Manager")
    Description string   // What this plugin captures/restores
    Version     string   // Plugin version (semver)
    Author      string   // Plugin author
    Platforms   []string // Supported platforms: "linux", "darwin", "windows"
    Category    string   // "package_manager", "language", "editor", "config", "system"
}

// CaptureResult holds the output of a plugin's Capture operation.
type CaptureResult struct {
    PluginName  string                 `yaml:"plugin"`
    CapturedAt  time.Time              `yaml:"captured_at"`
    Platform    string                 `yaml:"platform"`
    Data        map[string]interface{} `yaml:"data"`
    Files       []CapturedFile         `yaml:"files,omitempty"`
    Warnings    []string               `yaml:"warnings,omitempty"`
}

// CapturedFile represents a file that was captured (e.g., .gitconfig, .zshrc).
type CapturedFile struct {
    SourcePath  string `yaml:"source_path"`
    RelativeTo  string `yaml:"relative_to"` // "home", "config", "system"
    Content     []byte `yaml:"-"`           // Not serialized to YAML directly
    Hash        string `yaml:"sha256"`
    Permissions string `yaml:"permissions"`
}

// RestoreResult reports the outcome of a plugin's Restore operation.
type RestoreResult struct {
    PluginName string        `yaml:"plugin"`
    Status     RestoreStatus `yaml:"status"`
    Installed  []string      `yaml:"installed,omitempty"`
    Skipped    []string      `yaml:"skipped,omitempty"`
    Failed     []string      `yaml:"failed,omitempty"`
    Errors     []string      `yaml:"errors,omitempty"`
    Duration   time.Duration `yaml:"duration"`
}

// HealthResult reports the diagnostic status of a plugin.
type HealthResult struct {
    PluginName string       `yaml:"plugin"`
    Status     HealthStatus `yaml:"status"`
    Checks     []HealthCheck `yaml:"checks"`
}

// HealthCheck is a single diagnostic assertion.
type HealthCheck struct {
    Name    string       `yaml:"name"`
    Status  HealthStatus `yaml:"status"`
    Message string       `yaml:"message"`
    Fix     string       `yaml:"fix,omitempty"` // Suggested remediation
}

// ValidationResult reports whether snapshot data is valid for restore.
type ValidationResult struct {
    Valid    bool     `yaml:"valid"`
    Issues   []string `yaml:"issues,omitempty"`
    Warnings []string `yaml:"warnings,omitempty"`
}
```

### 4.3 Snapshot Manifest

```yaml
# snapshot.yaml — the root manifest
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
  - name: "shell"
    status: "captured"
    file: "plugins/shell.yaml"
    duration: "0.3s"
  - name: "vscode"
    status: "captured"
    file: "plugins/vscode.yaml"
    duration: "0.8s"
  - name: "sysinfo"
    status: "captured"
    file: "plugins/sysinfo.yaml"
    duration: "0.05s"
metadata:
  total_plugins: 5
  successful: 5
  failed: 0
  skipped: 2
  total_duration: "2.45s"
  tags: ["work", "ubuntu"]
  notes: "Pre-upgrade snapshot"
```

### 4.4 Snapshot Directory Structure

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

---

## 5. Folder Structure

```
devsnap/
├── cmd/                          # CLI command definitions
│   └── devsnap/
│       ├── main.go               # Entry point
│       └── root.go               # Root command, global flags
│
├── internal/                     # Private application code
│   ├── cli/                      # CLI command implementations
│   │   ├── capture.go
│   │   ├── restore.go
│   │   ├── doctor.go
│   │   ├── diff.go
│   │   ├── rollback.go
│   │   ├── plugins.go
│   │   └── version.go
│   │
│   ├── engine/                   # Core engines
│   │   ├── capture.go            # Capture orchestration
│   │   ├── capture_test.go
│   │   ├── restore.go            # Restore orchestration
│   │   ├── restore_test.go
│   │   ├── doctor.go             # Doctor diagnostics
│   │   ├── doctor_test.go
│   │   ├── diff.go               # Snapshot comparison
│   │   ├── diff_test.go
│   │   ├── dag.go                # Dependency DAG builder
│   │   └── dag_test.go
│   │
│   ├── plugin/                   # Plugin infrastructure
│   │   ├── registry.go           # Plugin registration & lookup
│   │   ├── registry_test.go
│   │   ├── executor.go           # Concurrent plugin executor
│   │   └── executor_test.go
│   │
│   ├── snapshot/                 # Snapshot management
│   │   ├── manager.go            # Create, load, list, delete snapshots
│   │   ├── manager_test.go
│   │   ├── manifest.go           # Manifest serialization
│   │   └── manifest_test.go
│   │
│   ├── storage/                  # Storage abstractions
│   │   ├── filesystem.go         # Filesystem operations
│   │   ├── filesystem_test.go
│   │   ├── database.go           # SQLite operations
│   │   └── database_test.go
│   │
│   ├── crypto/                   # Encryption
│   │   ├── aes.go                # AES-256-GCM implementation
│   │   └── aes_test.go
│   │
│   ├── compress/                 # Compression
│   │   ├── gzip.go               # gzip implementation
│   │   └── gzip_test.go
│   │
│   ├── config/                   # Application configuration
│   │   ├── config.go             # Config loading and defaults
│   │   └── config_test.go
│   │
│   ├── platform/                 # Platform detection & abstraction
│   │   ├── detect.go             # OS/distro detection
│   │   ├── detect_test.go
│   │   └── types.go              # Platform types
│   │
│   ├── ui/                       # Terminal UI components
│   │   ├── spinner.go            # Progress spinners
│   │   ├── table.go              # Table rendering
│   │   ├── colors.go             # Color scheme
│   │   └── logger.go             # Pretty logging
│   │
│   └── testutil/                 # Shared test utilities
│       ├── fixtures.go
│       └── mock_plugin.go
│
├── pkg/                          # Public API (for potential library use)
│   └── types/                    # Shared domain types
│       ├── plugin.go             # Plugin interface
│       ├── snapshot.go           # Snapshot types
│       ├── health.go             # Health types
│       └── result.go             # Result types
│
├── plugins/                      # Plugin implementations
│   ├── apt/
│   │   ├── apt.go
│   │   └── apt_test.go
│   ├── brew/
│   │   ├── brew.go
│   │   └── brew_test.go
│   ├── git/
│   │   ├── git.go
│   │   └── git_test.go
│   ├── shell/
│   │   ├── shell.go
│   │   └── shell_test.go
│   ├── vscode/
│   │   ├── vscode.go
│   │   └── vscode_test.go
│   ├── env/
│   │   ├── env.go
│   │   └── env_test.go
│   ├── sysinfo/
│   │   ├── sysinfo.go
│   │   └── sysinfo_test.go
│   └── registry.go              # Registers all built-in plugins
│
├── docs/                         # Documentation
│   ├── architecture.md
│   ├── plugin-guide.md           # How to write a plugin
│   ├── snapshot-format.md
│   └── design-decisions.md
│
├── scripts/                      # Build & development scripts
│   ├── build.sh
│   └── lint.sh
│
├── .github/                      # CI/CD
│   └── workflows/
│       ├── ci.yml
│       └── release.yml
│
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── CONTRIBUTING.md
├── CHANGELOG.md
├── LICENSE
└── .goreleaser.yaml
```

### Rationale for Structure

| Decision | Why |
|----------|-----|
| `internal/` for private code | Go convention. Prevents external imports of unstable internals |
| `pkg/types/` for interfaces | Public contract. Third-party plugins (future) import this |
| `plugins/` at root level | Emphasizes plugins as first-class citizens, not buried in internal |
| `cmd/devsnap/` | Standard Go binary layout. Supports future sub-commands (e.g., `devsnap-server`) |
| Flat `internal/cli/` | One file per command. Easy to find. No over-nesting |
| Separate `engine/` from `cli/` | CLI is presentation. Engine is logic. Clean separation |

---

## 6. Implementation Plan — Phase 1 (Foundation)

Phase 1 establishes the skeleton: the binary compiles, the plugin system works, and one plugin captures + restores end-to-end.

### Files to Create (Ordered)

| # | File | Purpose |
|---|------|---------|
| 1 | `go.mod` | Module definition |
| 2 | `Makefile` | Build, test, lint targets |
| 3 | `pkg/types/plugin.go` | Plugin interface + domain types |
| 4 | `pkg/types/snapshot.go` | Snapshot domain types |
| 5 | `pkg/types/result.go` | Result + health types |
| 6 | `internal/platform/types.go` | Platform info types |
| 7 | `internal/platform/detect.go` | OS/distro detection |
| 8 | `internal/config/config.go` | Config loading |
| 9 | `internal/ui/colors.go` | Color scheme constants |
| 10 | `internal/ui/logger.go` | Structured pretty logger |
| 11 | `internal/ui/spinner.go` | Progress indicators |
| 12 | `internal/ui/table.go` | Table rendering |
| 13 | `internal/plugin/registry.go` | Plugin registration |
| 14 | `internal/plugin/executor.go` | Concurrent plugin execution |
| 15 | `internal/engine/dag.go` | Dependency DAG |
| 16 | `internal/engine/capture.go` | Capture engine |
| 17 | `internal/engine/restore.go` | Restore engine |
| 18 | `internal/engine/doctor.go` | Doctor engine |
| 19 | `internal/snapshot/manifest.go` | Manifest ser/de |
| 20 | `internal/snapshot/manager.go` | Snapshot CRUD |
| 21 | `internal/storage/filesystem.go` | FS abstraction |
| 22 | `internal/storage/database.go` | SQLite layer |
| 23 | `internal/crypto/aes.go` | AES-256-GCM |
| 24 | `internal/compress/gzip.go` | gzip compression |
| 25 | `plugins/sysinfo/sysinfo.go` | First plugin — system info |
| 26 | `plugins/git/git.go` | Git config plugin |
| 27 | `plugins/shell/shell.go` | Shell config plugin |
| 28 | `plugins/apt/apt.go` | APT package plugin |
| 29 | `plugins/vscode/vscode.go` | VS Code plugin |
| 30 | `plugins/env/env.go` | Environment variables plugin |
| 31 | `plugins/registry.go` | Built-in plugin registration |
| 32 | `internal/cli/capture.go` | Capture CLI command |
| 33 | `internal/cli/restore.go` | Restore CLI command |
| 34 | `internal/cli/doctor.go` | Doctor CLI command |
| 35 | `internal/cli/version.go` | Version CLI command |
| 36 | `internal/cli/plugins.go` | Plugins list command |
| 37 | `cmd/devsnap/root.go` | Root Cobra command |
| 38 | `cmd/devsnap/main.go` | Entry point |
| 39 | `README.md` | Project README |

### Dependency Graph (Build Order)

```mermaid
graph LR
    TYPES[pkg/types] --> PLATFORM[internal/platform]
    TYPES --> PLUGIN_REG[internal/plugin]
    TYPES --> ENGINE[internal/engine]
    TYPES --> SNAPSHOT[internal/snapshot]
    PLATFORM --> ENGINE
    PLUGIN_REG --> ENGINE
    ENGINE --> CLI[internal/cli]
    SNAPSHOT --> ENGINE
    SNAPSHOT --> CLI
    CLI --> CMD[cmd/devsnap]
    TYPES --> PLUGINS[plugins/*]
    PLUGINS --> PLUGIN_REGISTRY[plugins/registry.go]
    PLUGIN_REGISTRY --> CMD
```

---

## 7. Key Trade-offs & Risks

| Risk | Mitigation |
|------|-----------|
| **Plugin interface too rigid** | Keep it minimal. `Data map[string]interface{}` gives plugins flexibility without interface changes |
| **Concurrent execution correctness** | Use `errgroup` with proper context cancellation. Test with race detector (`-race`) |
| **Snapshot format evolution** | Version field in manifest. Write a migration path before changing format |
| **Security of env vars** | Filter sensitive vars by default (AWS*, TOKEN*, SECRET*, KEY*). Allow user override |
| **Cross-platform file paths** | Use `filepath.Join`, never hardcode separators. Abstract `$HOME` resolution |
| **Large snapshots** | Warn on snapshots > 100MB. Stream compression. Don't load entire snapshot into memory |
| **Restore destructiveness** | Always dry-run first by default. Require `--confirm` flag for actual restore. Backup existing files before overwrite |

---

## 8. What's NOT in Phase 1

| Feature | Phase |
|---------|-------|
| `devsnap diff` | Phase 2 |
| `devsnap rollback` | Phase 2 |
| Snapshot encryption | Phase 2 |
| Snapshot compression | Phase 2 |
| SQLite history DB | Phase 2 |
| `brew` plugin | Phase 2 (requires macOS) |
| Config file (`~/.devsnap/config.yaml`) | Phase 2 |
| `--dry-run` for restore | Phase 1 (critical safety feature) |

---

## 9. Next Steps

> [!IMPORTANT]
> **I will now implement Phase 1 in the following order:**
> 1. Project skeleton (`go.mod`, `Makefile`)
> 2. Domain types (`pkg/types/`)
> 3. Platform detection (`internal/platform/`)
> 4. UI components (`internal/ui/`)
> 5. Plugin infrastructure (`internal/plugin/`)
> 6. Core engines (`internal/engine/`)
> 7. Snapshot management (`internal/snapshot/`)
> 8. Storage layer (`internal/storage/`)
> 9. First plugins (`plugins/sysinfo`, `plugins/git`, `plugins/shell`)
> 10. CLI layer (`internal/cli/`, `cmd/devsnap/`)
> 11. Tests
> 12. README + docs

> [!NOTE]
> Each file will include comprehensive error handling, structured logging, context propagation, and documentation. No shortcuts.
