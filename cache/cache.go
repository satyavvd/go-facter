package cache

import (
    "encoding/json"
    "os"
    "path/filepath"
    "sync"
    "time"
)

type entry struct {
    T    time.Time     `json:"t"`
    TTL  int           `json:"ttl"`
    Data json.RawMessage `json:"data"`
}

type FileCache struct {
    dir string
    mu  sync.Mutex
}

func NewFileCache(dir string) (*FileCache, error) {
    if dir == "" {
        dir = filepath.Join(os.UserHomeDir(), ".cache", "go-facter")
    }
    if err := os.MkdirAll(dir, 0755); err != nil {
        return nil, err
    }
    return &FileCache{dir: dir}, nil
}

func (c *FileCache) keyPath(key string) string {
    return filepath.Join(c.dir, key+".json")
}

func (c *FileCache) Get(key string, ttl int) ([]byte, bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    p := c.keyPath(key)
    b, err := os.ReadFile(p)
    if err != nil {
        return nil, false
    }
    var e entry
    if err := json.Unmarshal(b, &e); err != nil {
        return nil, false
    }
    if ttl <= 0 {
        ttl = e.TTL
    }
    if time.Since(e.T) > time.Duration(ttl)*time.Second {
        os.Remove(p)
        return nil, false
    }
    return e.Data, true
}

func (c *FileCache) Set(key string, data []byte, ttl int) error {
    c.mu.Lock()
    defer c.mu.Unlock()
    p := c.keyPath(key)
    e := entry{T: time.Now(), TTL: ttl, Data: data}
    b, err := json.Marshal(e)
    if err != nil {
        return err
    }
    return os.WriteFile(p, b, 0644)
}

