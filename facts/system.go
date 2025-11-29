package facts


import (
"github.com/shirou/gopsutil/v4/cpu"
"github.com/shirou/gopsutil/v4/host"
"github.com/shirou/gopsutil/v4/mem"
)


// SystemFacts collects basic OS and CPU/memory facts.
type SystemFacts struct{}


func (SystemFacts) Name() string { return "system" }


func (SystemFacts) Collect() (interface{}, error) {
h, _ := host.Info()
ci, _ := cpu.Info()
vm, _ := mem.VirtualMemory()


return map[string]interface{}{
"hostname": h.Hostname,
"os": h.Platform + " " + h.PlatformVersion,
"boot": h.BootTime,
"uptime": h.Uptime,
"cpu": ci,
"memory": map[string]interface{}{
"total": vm.Total,
"used": vm.Used,
},
}, nil
}


func init() {
Register(SystemFacts{})
}
