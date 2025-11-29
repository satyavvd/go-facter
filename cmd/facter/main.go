package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "os"
    "strings"

    "github.com/sdesina/go-facter/cache"
    "github.com/sdesina/go-facter/config"
    "github.com/sdesina/go-facter/facts"
    "github.com/sdesina/go-facter/render"
    "gopkg.in/yaml.v3"
)

func main() {
    // Flags
    y := flag.Bool("y", false, "output YAML")
    j := flag.Bool("j", false, "output JSON")
    t := flag.Bool("t", false, "output TOML")
    pretty := flag.Bool("pretty", false, "pretty print JSON")
    list := flag.Bool("list", false, "list top-level facts")
    plugins := flag.Bool("plugins", false, "list available providers")
    disableFlags := multiFlag{} // custom type to accept multiple --disable
    flag.Var(&disableFlags, "disable", "disable provider (repeatable)")
    serve := flag.Bool("serve", false, "start REST server")
    port := flag.Int("port", 8080, "port for REST server")
    cacheDir := flag.String("cache-dir", "", "cache directory")
    cacheTTL := flag.Int("cache-ttl", 0, "global cache TTL (sec)")
    flag.Parse()

    cfg, _ := config.Load("")
    // env overrides
    if v := os.Getenv("FACTER_FMT"); v != "" {
        cfg.Format = v
    }
    if v := os.Getenv("FACTER_DISABLE"); v != "" {
        cfg.Disable = config.EnvToList(v)
    }
    // CLI disables override config
    for _, d := range disableFlags {
        cfg.Disable = append(cfg.Disable, d)
    }
    disabled := cfg.DisabledSet()
    // Choose format
    format := cfg.Format
    if *y {
        format = "yaml"
    } else if *t {
        format = "toml"
    } else if *j {
        format = "json"
    } else if format == "" {
        format = "json"
    }

    // plugin listing
    if *plugins {
        for _, n := range facts.ListProviderNames() {
            fmt.Println(n)
        }
        return
    }

    // list top-level facts
    if *list {
        all := facts.CollectAll(disabled)
        for k := range all {
            fmt.Println(k)
        }
        return
    }

    // cache
    cdir := *cacheDir
    if cdir == "" {
        home, _ := os.UserHomeDir()
        cdir = fmt.Sprintf("%s/.cache/go-facter", home)
    }
    fc, _ := cache.NewFileCache(cdir)
    _ = fc

    // Fact lookup (optional)
    if flag.NArg() > 0 && !*serve {
        lookup := flag.Arg(0)
        all := facts.CollectAll(disabled)
        out := lookupValue(all, lookup)
        if out == nil {
            fmt.Printf("fact not found: %s\n", lookup)
            os.Exit(2)
        }
        // render single
        switch format {
        case "yaml":
            b, _ := yaml.Marshal(out)
            fmt.Println(string(b))
        case "toml":
            render.PrintFormat(out, "toml", *pretty)
        default:
            render.PrintFormat(out, "json", *pretty)
        }
        return
    }

    // If serve requested, start REST server (simplified)
    if *serve {
        startServer(*port, disabled)
        return
    }

    // otherwise print full facts
    all := facts.CollectAll(disabled)
    render.PrintFormat(all, format, *pretty)
}

// helper for lookup
func lookupValue(all map[string]interface{}, dot string) interface{} {
    parts := strings.Split(dot, ".")
    var cur interface{} = all
    for _, p := range parts {
        m, ok := cur.(map[string]interface{})
        if !ok {
            return nil
        }
        cur = m[p]
        if cur == nil {
            return nil
        }
    }
    return cur
}

// multiFlag collects repeatable flags
type multiFlag []string
func (m *multiFlag) String() string { return fmt.Sprintf("%v", *m) }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

