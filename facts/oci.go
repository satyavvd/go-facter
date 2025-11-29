package facts


import (
"context"
"github.com/oracle/oci-go-sdk/v65/common"
"github.com/oracle/oci-go-sdk/v65/metadata"
)


// OciFacts collects instance metadata from the OCI instance metadata service.
// This uses the oci-go-sdk's metadata package (which talks to IMDS).
type OciFacts struct{}


func (OciFacts) Name() string { return "oci" }


func (OciFacts) Collect() (interface{}, error) {
info, err := metadata.GetInstanceMetadata(context.Background())
if err != nil {
return nil, err
}
return map[string]interface{}{
"region": info.Region,
"availability": info.AvailabilityDomain,
"instanceId": info.Id,
"compartment": info.CompartmentId,
}, nil
}


func init() { Register(OciFacts{}) }
