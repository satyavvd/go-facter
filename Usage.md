./facter [flags] [fact.lookup]
Flags:
  -y              output YAML
  -j              output JSON
  -t              output TOML
  -pretty         pretty print JSON
  -list           list top-level facts
  -plugins        list providers
  -disable name   disable provider (repeatable)
  -serve          start REST API server
  -port int       server port (default 8080)
  -cache-dir path cache directory

Examples:

# all facts in JSON (default)
./facter

# YAML
./facter -y

# Lookup a single fact
./facter system.hostname

# Disable oci provider
./facter --disable oci

# Start REST server
./facter --serve --port 9090

Config file (~/.facter.yaml)

format: json
disable:
  - oci
plugin_paths:
  - ~/.local/facter/plugins
cache_ttl: 300


Environment variables

FACTER_FMT — json | yaml | toml

FACTER_DISABLE — comma-separated names to disable (oci,docker)

FACTER_PLUGINS — additional plugin dirs

FACTER_CACHE_TTL — global cache TTL in seconds

Plugins

Plugins are Go shared objects (.so) built with -buildmode=plugin.

Each plugin must export a symbol Provider() interface{} that returns a facts.Fact.

Example build:

go build -buildmode=plugin -o cpu_plugin.so cpu_plugin.go
mv cpu_plugin.so ~/.facter/plugins/
./facter

REST API

GET /facts — returns all facts (query ?format=json|yaml|toml)

GET /facts/<name> — single fact (supports dot notation system.hostname)

GET /plugins — list providers

GET /health — basic health check

Cache

Default cache dir: ~/.cache/go-facter/

TTLs configured via config file or global FACTER_CACHE_TTL.

Developing

Add providers to facts/ and call Register(MyFact{}) in init().

Expose a plugin by returning a facts.Fact from Provider().

CI Suggestions

Run go test ./...

golangci-lint run

Build plugin artifacts in a matrix with matching Go version & OS/ARCH.

Security

Plugins run in-process and should be trusted. For untrusted code, use WASM or an external service.

Roadmap & Extras

WASM plugin support (safer)

Prometheus metrics /metrics

Optional auth for REST API

Plugin sandboxing and verification
