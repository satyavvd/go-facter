package facts


import (
"context"
"github.com/aws/aws-sdk-go-v2/config"
"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
)


type AwsFacts struct{}


func (AwsFacts) Name() string { return "aws" }


func (AwsFacts) Collect() (interface{}, error) {
cfg, err := config.LoadDefaultConfig(context.Background())
if err != nil {
return nil, err
}
client := imds.NewFromConfig(cfg)
doc, err := client.GetInstanceIdentityDocument(context.Background(), &imds.GetInstanceIdentityDocumentInput{})
if err != nil {
return nil, err
}
return map[string]interface{}{
"instance_id": doc.InstanceID,
"region": doc.Region,
"account_id": doc.AccountID,
}, nil
}


func init() { Register(AwsFacts{}) }
