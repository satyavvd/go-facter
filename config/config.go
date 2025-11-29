package config

import (
    "os"
    "path/filepath"
    "strings"

    "gopkg.in/yaml.v3"
)

type Config struct {
    Format      string   `yaml:"format"`      // json|yaml|toml
    Disable     []string `yaml:"disable"`
    PluginPaths []string `yaml:"plugin_paths"`
    CacheTTL    int      `yaml:"cache_ttl"` // default global TTL
}

func Load(path string) (*Config, error) {
    if path == "" {
        home, _ := os.UserHomeDir()
        path = filepath.Join(home, ".facter.yaml")
    }
    b, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            return &Config{}, nil
        }
        return nil, err
    }
    var c Config
    if err := yaml.Unmarshal(b, &c); err != nil {
        return nil, err
    }
    return &c, nil
}

func (c *Config) DisabledSet() map[string]bool {
    s := make(map[string]bool)
    for _, d := range c.Disable {
        s[d] = true
    }
    return s
}

// Env parsing helpers
func EnvToList(env string) []string {
    if env == "" {
        return nil
    }
    parts := strings.Split(env, ",")
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        p = strings.TrimSpace(p)
        if p != "" {
            out = append(out, p)
        }
    }
    return out
}

