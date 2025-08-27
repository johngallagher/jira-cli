# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Building and Testing
```bash
# Build the project with dependencies
make deps install

# Build binary only
make build
# Or manually: go build -ldflags='$(LDFLAGS)' ./...

# Run linting
make lint

# Run tests (includes race detection)
make test
# Or manually: CGO_ENABLED=1 go test -race ./...

# Run full CI pipeline (lint + test)  
make ci

# Clean build artifacts
make clean
```

### Local Development
```bash
# Run local Jira server for testing (requires Docker)
make jira.server

# Build and install locally
go install -ldflags='$(LDFLAGS)' ./...

# Build standalone binary
go build -o jira-cli ./cmd/jira/main.go

# Run specific test
go test ./pkg/jira -run TestSpecificFunction
```

## Architecture Overview

### High-Level Structure
This is a CLI tool for Atlassian Jira built with Cobra framework, organized in a modular command-based architecture:

**Entry Point**: `cmd/jira/main.go` → `internal/cmd/root/root.go` 
**Command Structure**: Each major feature (issue, epic, sprint, etc.) has its own command module under `internal/cmd/`
**Core Logic**: Business logic resides in `pkg/` packages, especially `pkg/jira/` for API interactions

### Key Components

#### Command Architecture (`internal/cmd/`)
- **Root Command**: `root/root.go` - handles global flags, config loading, and authentication 
- **Subcommands**: Each resource type (issue, epic, sprint, board, project) has dedicated command modules
- **Sub-subcommands**: Actions like `create`, `list`, `edit` are organized under resource commands
- **Common Logic**: `internal/cmdcommon/create.go` contains shared creation logic across commands

#### API Layer (`pkg/jira/`)
- **Client**: `client.go` - HTTP client with authentication (basic, bearer, mTLS)
- **Types**: `types.go` - Core data structures for Jira entities (Issue, Epic, Sprint, etc.)
- **Operations**: Separate files for different operations (`create.go`, `search.go`, `edit.go`, etc.)

#### User Interface (`pkg/tui/`, `pkg/surveyext/`)
- **Interactive UI**: Uses `rivo/tview` for table/list displays with navigation
- **Editor Integration**: `pkg/surveyext/editor.go` - custom editor wrapper supporting `$EDITOR` environment variable
- **Prompts**: Survey-based prompts for interactive command inputs

#### Configuration & Authentication
- **Config Management**: `internal/config/` - YAML-based configuration with multiple project support
- **Authentication**: Supports API tokens, .netrc files, and system keychain via `zalando/go-keyring`
- **Environment Variables**: Uses viper for config loading with env var overrides (prefixed with `JIRA_`)

### Data Flow Patterns

#### Command Execution Flow
1. **Root Command**: Validates authentication and loads config
2. **Resource Command**: Routes to appropriate subcommand (e.g., `issue create`)  
3. **Parameter Parsing**: Flags parsed into `*Params` structs (e.g., `cmdcommon.CreateParams`)
4. **Interactive Flow**: If missing required params, launches survey prompts
5. **API Interaction**: Constructs API requests using `pkg/jira` client
6. **Output**: Formatted output (table, JSON, plain text, or interactive TUI)

#### Editor-Based Input
- Template loading from local files (`.jira-template.md`) or `--template` flag
- Opens `$EDITOR` with template content
- Parses markdown content to extract summary (first line) and body (remaining content)
- Integrates with existing command flow through `UseEditor` parameter

### Error Handling
- **Graceful Failures**: `cmdutil.ExitIfError()` for consistent error handling and exit codes
- **API Errors**: Custom error types in `pkg/jira` for HTTP response error handling  
- **User-Friendly Messages**: Error messages include help text and documentation links

### Extension Points
- **Custom Fields**: Configurable custom field support via config file
- **Templates**: Markdown template support for issue creation with GitHub/Jira flavored markdown
- **Output Formats**: Multiple output formats (table, JSON, CSV, plain) via format flags
- **Editor Integration**: Extensible editor workflow via environment variables and templates