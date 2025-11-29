package facts


import (
"golang.org/x/sys/windows/registry"
)


type WindowsFacts struct{}


func (WindowsFacts) Name() string { return "windows" }


func (WindowsFacts) Collect() (interface{}, error) {
k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
if err != nil {
return nil, err
}
defer k.Close()
product, _, _ := k.GetStringValue("ProductName")
cs, _, _ := k.GetStringValue("CurrentBuild")
return map[string]interface{}{"product": product, "build": cs}, nil
}


func init() { Register(WindowsFacts{}) }
