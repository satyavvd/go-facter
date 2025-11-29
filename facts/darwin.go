// +build darwin


package facts


import (
"os/exec"
"strings"
)


type DarwinFacts struct{}


func (DarwinFacts) Name() string { return "darwin" }


func (DarwinFacts) Collect() (interface{}, error) {
out, err := exec.Command("sw_vers", "-productVersion").Output()
if err != nil {
return nil, err
}
ver := strings.TrimSpace(string(out))
return map[string]interface{}{"version": ver}, nil
}


func init() { Register(DarwinFacts{}) }
