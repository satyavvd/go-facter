package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strings"

    "github.com/sdesina/go-facter/facts"
)

func startServer(port int, disabled map[string]bool) {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("ok"))
    })
    http.HandleFunc("/plugins", func(w http.ResponseWriter, r *http.Request) {
        js, _ := json.Marshal(facts.ListProviderNames())
        w.Header().Set("Content-Type", "application/json")
        w.Write(js)
    })
    http.HandleFunc("/facts", func(w http.ResponseWriter, r *http.Request) {
        q := r.URL.Query()
        format := q.Get("format")
        if format == "" {
            format = "json"
        }
        all := facts.CollectAll(disabled)
        switch format {
        case "yaml":
            b, _ := yaml.Marshal(all) // import gopkg.in/yaml.v3
            w.Header().Set("Content-Type", "application/x-yaml")
            w.Write(b)
        case "toml":
            b, _ := render.ToTOML(all)
            w.Header().Set("Content-Type", "application/toml")
            w.Write(b)
        default:
            b, _ := json.Marshal(all)
            w.Header().Set("Content-Type", "application/json")
            w.Write(b)
        }
    })
    http.HandleFunc("/facts/", func(w http.ResponseWriter, r *http.Request) {
        // /facts/system.cpu
        path := strings.TrimPrefix(r.URL.Path, "/facts/")
        all := facts.CollectAll(disabled)
        v := lookupValue(all, path)
        if v == nil {
            w.WriteHeader(404)
            w.Write([]byte("not found"))
            return
        }
        b, _ := json.Marshal(v)
        w.Header().Set("Content-Type", "application/json")
        w.Write(b)
    })

    addr := fmt.Sprintf(":%d", port)
    log.Printf("starting server on %s", addr)
    log.Fatal(http.ListenAndServe(addr, nil))
}

