package facts


import (
"context"
"github.com/docker/docker/api/types"
"github.com/docker/docker/client"
)


// DockerFacts queries the local Docker daemon (if available).
type DockerFacts struct{}


func (DockerFacts) Name() string { return "docker" }


func (DockerFacts) Collect() (interface{}, error) {
cli, err := client.NewClientWithOpts(client.FromEnv)
if err != nil {
return nil, err
}
cli.NegotiateAPIVersion(context.Background())
info, err := cli.Info(context.Background())
if err != nil {
return nil, err
}
containers, _ := cli.ContainerList(context.Background(), types.ContainerListOptions{All: true})
return map[string]interface{}{"info": info, "containers_count": len(containers)}, nil
}


func init() { Register(DockerFacts{}) }
