package scheduler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func container(cpu string) v1.Container {
	return v1.Container{Resources: v1.ResourceRequirements{
		Requests: v1.ResourceList{v1.ResourceCPU: resource.MustParse(cpu)},
	}}
}

func sidecar(cpu string) v1.Container {
	c := container(cpu)
	always := v1.ContainerRestartPolicyAlways
	c.RestartPolicy = &always
	return c
}

func TestComputePodResourceRequestSidecars(t *testing.T) {
	tests := []struct {
		name     string
		init     []v1.Container
		expected int64
	}{
		{"sidecar runs alongside the containers", []v1.Container{sidecar("200m")}, 300},
		{"sidecars add up", []v1.Container{sidecar("200m"), sidecar("300m")}, 600},
		{"init container runs alongside earlier sidecars", []v1.Container{sidecar("200m"), container("500m")}, 700},
		{"init container runs before later sidecars", []v1.Container{container("500m"), sidecar("200m")}, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := &v1.Pod{Spec: v1.PodSpec{
				Containers:     []v1.Container{container("100m")},
				InitContainers: tt.init,
			}}
			assert.Equal(t, tt.expected, ComputePodResourceRequest(pod).MilliCPU)
		})
	}
}
