package facts


import "cloud.google.com/go/compute/metadata"


type GcpFacts struct{}


func (GcpFacts) Name() string { return "gcp" }


func (GcpFacts) Collect() (interface{}, error) {
if !metadata.OnGCE() {
return nil, nil
}
proj, _ := metadata.ProjectID()
zone, _ := metadata.Zone()
id, _ := metadata.InstanceID()
return map[string]interface{}{"project": proj, "zone": zone, "instance": id}, nil
}


func init() { Register(GcpFacts{}) }
