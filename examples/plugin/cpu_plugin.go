package main

import (
    "github.com/shirou/gopsutil/v4/cpu"
    "github.com/sdesina/go-facter/facts"
)

type CpuPlugin struct{}
func (CpuPlugin) Name() string { return "cpu_plugin" }
func (CpuPlugin) Collect() (interface{}, error) {
    ci, _ := cpu.Info()
    return ci, nil
}

// exported symbol for plugin loader
func Provider() interface{} {
    return CpuPlugin{}
}

// To build plugin: go build -buildmode=plugin -o cpu_plugin.so cpu_plugin.go

