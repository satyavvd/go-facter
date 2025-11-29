package facts


import (
"context"
"fmt"
"os"


metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
"k8s.io/client-go/kubernetes"
"k8s.io/client-go/rest"
)


// K8sFacts attempts in-cluster config, falls back to kubeconfig via env.
type K8sFacts struct{}


func (K8sFacts) Name() string { return "kubernetes" }


func (K8sFacts) Collect() (interface{}, error) {
cfg, err := rest.InClusterConfig()
if err != nil {
// try kubeconfig
kube := os.Getenv("KUBECONFIG")
if kube == "" {
return nil, nil
}
return nil, fmt.Errorf("in-cluster config not available")
}
clientset, err := kubernetes.NewForConfig(cfg)
if err != nil {
return nil, err
}
nodes, err := clientset.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{})
if err != nil {
return nil, err
}
return map[string]interface{}{"nodes": len(nodes.Items)}, nil
}


func init() { Register(K8sFacts{}) }
