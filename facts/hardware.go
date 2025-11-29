package facts


import "github.com/jaypipes/ghw"


// HardwareFacts collects detailed hardware information using ghw.
type HardwareFacts struct{}


func (HardwareFacts) Name() string { return "hardware" }


func (HardwareFacts) Collect() (interface{}, error) {
cpu, _ := ghw.CPU()
mem, _ := ghw.Memory()
disks, _ := ghw.Block()
net, _ := ghw.Network()


return map[string]interface{}{
"cpu": cpu,
"memory": mem,
"disks": disks,
"net": net,
}, nil
}


func init() {
Register(HardwareFacts{})
}
