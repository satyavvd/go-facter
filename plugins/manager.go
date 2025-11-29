package plugins

import (
    "errors"
    "fmt"
    "path/filepath"
    "plugin"
)

// Plugin provides a way to retrieve a Fact from dynamic plugin.
// Each plugin must export symbol "Provider" which is a function that returns facts.Fact
type PluginProvider func() interface{}

func LoadPlugin(path string) (func() interface{}, error) {
    p, err := plugin.Open(path)
    if err != nil {
        return nil, err
    }
    sym, err := p.Lookup("Provider")
    if err != nil {
        return nil, err
    }
    provider, ok := sym.(func() interface{})
    if !ok {
        return nil, errors.New("invalid provider signature")
    }
    return provider, nil
}

func DiscoverFromDir(dir string) ([]string, error) {
    matches, err := filepath.Glob(filepath.Join(dir, "*.so"))
    if err != nil {
        return nil, err
    }
    return matches, nil
}

// Example usage:
// providerFunc, _ := plugins.LoadPlugin("/path/to/my.so")
// fact := providerFunc().(facts.Fact)

