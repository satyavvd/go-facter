package facts

import (
    "sync"
)

var (
    registryMu sync.RWMutex
    registry   = make([]Fact, 0)
)

// Register registers a fact provider. It's safe to call during init().
func Register(f Fact) {
    registryMu.Lock()
    defer registryMu.Unlock()
    registry = append(registry, f)
}

// ListProviderNames returns registered provider names.
func ListProviderNames() []string {
    registryMu.RLock()
    defer registryMu.RUnlock()
    names := make([]string, 0, len(registry))
    for _, f := range registry {
        names = append(names, f.Name())
    }
    return names
}

// CollectAll collects concurrently from all registered providers.
// It accepts a disable map to skip plugins by name and a collectTimeout in seconds (0 means none).
func CollectAll(disable map[string]bool) map[string]interface{} {
    registryMu.RLock()
    providers := append([]Fact(nil), registry...)
    registryMu.RUnlock()

    results := make(map[string]interface{})
    var wg sync.WaitGroup
    mu := sync.Mutex{}

    for _, p := range providers {
        if disable != nil && disable[p.Name()] {
            continue
        }
        wg.Add(1)
        go func(f Fact) {
            defer wg.Done()
            v, err := f.Collect()
            mu.Lock()
            defer mu.Unlock()
            if err != nil {
                results[f.Name()] = map[string]string{"error": err.Error()}
                return
            }
            results[f.Name()] = v
        }(p)
    }
    wg.Wait()
    return results
}

