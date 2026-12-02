package imagelocalityfilter

import (
	"context"
	"testing"

	v1 "k8s.io/api/core/v1"
	"k8s.io/kube-scheduler/framework"
	schedulerframework "k8s.io/kubernetes/pkg/scheduler/framework"
)

func TestFilterUsesNodeImageCache(t *testing.T) {
	plugin := &ImageLocalityFilter{}
	image := "registry.example:5000/notebook"
	pod := &v1.Pod{Spec: v1.PodSpec{Containers: []v1.Container{{Image: image}}}}
	node := schedulerframework.NewNodeInfo()
	status := plugin.Filter(context.Background(), nil, pod, node)
	if status.Code() != framework.Error {
		t.Fatalf("missing node should be an error, got %v", status)
	}

	node.SetNode(&v1.Node{})
	status = plugin.Filter(context.Background(), nil, pod, node)
	if status.Code() != framework.Unschedulable {
		t.Fatalf("uncached image should block scheduling, got %v", status)
	}

	node.ImageStates[image+":latest"] = &framework.ImageStateSummary{}
	status = plugin.Filter(context.Background(), nil, pod, node)
	if !status.IsSuccess() {
		t.Fatalf("cached image should allow scheduling, got %v", status)
	}

	pod.Spec.Containers = append(pod.Spec.Containers, v1.Container{Image: "registry.example/sidecar:v1"})
	status = plugin.Filter(context.Background(), nil, pod, node)
	if status.Code() != framework.Unschedulable {
		t.Fatalf("uncached second container should block scheduling, got %v", status)
	}
}
