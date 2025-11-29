# go-facter

A Facter-like host facts collector in Go.

**Module:** `github.com/sdesina/go-facter`

## Features

- System & hardware facts (gopsutil, ghw)
- Cloud metadata (OCI/AWS/GCP) providers
- Docker & Kubernetes optional providers
- Plugin discovery: dynamic `.so` plugins
- CLI + REST server modes
- Output formats: JSON, YAML, TOML
- Caching with TTL (file-based)
- Config precedence: CLI > ENV > `~/.facter.yaml` > defaults
- Per-provider disable (`--disable` / `FACTER_DISABLE` / config)

## Install

```bash
git clone git@github.com:sdesina/go-facter.git
cd go-facter
go mod tidy
go build -o facter ./cmd/facter

