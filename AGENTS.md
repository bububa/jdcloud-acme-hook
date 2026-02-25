# AGENTS.MD - JDCloud ACME Hook Development Guidelines

## Project Overview
This is a Go-based tool that acts as a deployment hook for acme.sh to automatically deploy SSL certificates to JDCloud services (currently CDN only). The project uses Go modules and follows standard Go project structure.

## Build Commands

### Full Build
```bash
make app
```
Builds the binary to `./dist/jdcloud-acme-hook`

### Direct Go Build
```bash
go build -o dist/jdcloud-acme-hook ./cmd/app
```

### Clean Build
```bash
make clean
```

## Test Commands

### Run All Tests
```bash
go test ./...
```

### Run Specific Test Package
```bash
go test ./internal/app
go test ./config
go test ./internal/cdn
```

### Run Single Test (if tests existed)
```bash
# Since no test files exist in this project, tests would be added in *_test.go files
# Example if they existed:
go test -run ^TestFunctionName$ ./path/to/package
```

### Verbose Testing
```bash
go test -v ./...
```

## Lint Commands

### Standard Go Linting
```bash
# Using standard go tools
go fmt ./...
go vet ./...
```

### More Comprehensive Linting
```bash
# Install golangci-lint if not present
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run
```

## Code Style Guidelines

### Imports
- Group imports with blank lines between groups
- Standard library imports first
- Third-party libraries next
- Local project imports last
```go
import (
    "context"
    "log"
    
    "github.com/urfave/cli/v2"
    
    "github.com/bububa/jdcloud-acme-hook/config"
    "github.com/bububa/jdcloud-acme-hook/internal/app"
)
```

### Formatting
- Use `go fmt` for consistent formatting
- Line length should not exceed 120 characters when reasonable
- Use explicit variable declarations for clarity
- Follow Go naming conventions (camelCase for exported, PascalCase for public)

### Types
- Define all types in appropriate packages
- Use struct tags when necessary for serialization
- Prefer named return types for complex functions
- Use interfaces to define contracts between packages

### Naming Conventions
- Public functions and types: PascalCase
- Private functions and types: camelCase
- Constants: ALL_CAPS with underscores
- Variables: descriptive names, prefer longer names for broader scope
- Acronyms should be fully capitalized (e.g., CDN, AK, SK)

### Error Handling
- Always check and handle errors appropriately
- Use slog for logging with context
- Provide meaningful error messages
- Return errors instead of panicking
- Use error wrapping with fmt.Errorf when appropriate: `fmt.Errorf("failed to process: %w", err)`

### Logging
- Use the standard `log` package or `slog` for structured logging
- Log important events like deployments and errors
- Include context information in logs
- Use context-aware logging when possible

### Configuration
- Configuration should be loaded from TOML files using github.com/jinzhu/configor
- Support environment variables where appropriate
- Validate configuration values before use
- Document configuration options clearly

### Project Structure
```
├── cmd/
│   └── app/
│       └── main.go
├── internal/
│   ├── app/          # Application logic
│   ├── service/      # Service layer
│   ├── cdn/          # JDCloud CDN specific implementations
│   └── model/        # Data models
├── config/           # Configuration handling
├── dist/             # Build artifacts
└── Makefile
```

## Environment Variables
- `CERT_KEY_PATH` - Path to the private key file
- `FULLCHAIN_PATH` - Path to the full certificate chain
- `CERT_DOMAIN` - Domain name for the certificate

## Dependencies
- github.com/jdcloud-api/jdcloud-sdk-go - JDCloud API SDK
- github.com/jinzhu/configor - Configuration loading
- github.com/urfave/cli/v2 - Command-line interface

## Security Considerations
- Never commit credentials to version control
- Configuration files should have restrictive permissions (chmod 600)
- Handle sensitive data securely in memory
- Validate all inputs from environment variables

## Documentation Standards
- Use standard Go documentation format for exported functions/types
- Include examples where helpful
- Document configuration options in README.md
- Comment complex business logic thoroughly

## Git Workflow
- Use feature branches for new functionality
- Follow semantic versioning
- Update version in internal/app/init.go:10 when releasing
- Include tests for new functionality (though none currently exist)

## Deployment Notes
- Binary installs to /usr/local/bin by default
- Requires configuration file at /etc/jdcloud-acme-hook.toml
- Designed to work with acme.sh as a deployment hook
- Currently supports only CDN service for multiple JDCloud accounts