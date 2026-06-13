package kubeapply_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/emissary-ingress/emissary/v3/pkg/k8s"
	"github.com/emissary-ingress/emissary/v3/pkg/kubeapply"
)

func TestReadyPod(t *testing.T) {
	tests := []struct {
		name     string
		resource k8s.Resource
		want     bool
	}{
		{
			name: "pending pod without containerStatuses",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase": "Pending",
				},
			},
			want: false,
		},
		{
			name: "pod with empty containerStatuses",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase":             "Pending",
					"containerStatuses": []interface{}{},
				},
			},
			want: false,
		},
		{
			name: "pod with one container not ready",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase": "Running",
					"containerStatuses": []interface{}{
						map[string]interface{}{
							"name":  "main",
							"ready": false,
						},
					},
				},
			},
			want: false,
		},
		{
			name: "pod with one container ready",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase": "Running",
					"containerStatuses": []interface{}{
						map[string]interface{}{
							"name":  "main",
							"ready": true,
						},
					},
				},
			},
			want: true,
		},
		{
			name: "pod with multiple containers all ready",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase": "Running",
					"containerStatuses": []interface{}{
						map[string]interface{}{"name": "main", "ready": true},
						map[string]interface{}{"name": "sidecar", "ready": true},
					},
				},
			},
			want: true,
		},
		{
			name: "pod with multiple containers one not ready",
			resource: k8s.Resource{
				"kind": "Pod",
				"status": map[string]interface{}{
					"phase": "Running",
					"containerStatuses": []interface{}{
						map[string]interface{}{"name": "main", "ready": true},
						map[string]interface{}{"name": "sidecar", "ready": false},
					},
				},
			},
			want: false,
		},
		{
			name: "pod with no status at all",
			resource: k8s.Resource{
				"kind": "Pod",
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, kubeapply.Ready(tt.resource))
		})
	}
}

func TestReadyOtherKinds(t *testing.T) {
	tests := []struct {
		name     string
		resource k8s.Resource
		want     bool
	}{
		{
			name:     "empty resource",
			resource: k8s.Resource{},
			want:     false,
		},
		{
			name: "deployment with ready replicas",
			resource: k8s.Resource{
				"kind":   "Deployment",
				"spec":   map[string]interface{}{"replicas": int64(1)},
				"status": map[string]interface{}{"readyReplicas": int64(1)},
			},
			want: true,
		},
		{
			name: "deployment with zero replicas",
			resource: k8s.Resource{
				"kind":   "Deployment",
				"spec":   map[string]interface{}{"replicas": int64(0)},
				"status": map[string]interface{}{},
			},
			want: true,
		},
		{
			name: "deployment not ready",
			resource: k8s.Resource{
				"kind":   "Deployment",
				"spec":   map[string]interface{}{"replicas": int64(1)},
				"status": map[string]interface{}{"readyReplicas": int64(0)},
			},
			want: false,
		},
		{
			name: "service is always ready",
			resource: k8s.Resource{
				"kind": "Service",
			},
			want: true,
		},
		{
			name: "active namespace",
			resource: k8s.Resource{
				"kind":   "Namespace",
				"status": map[string]interface{}{"phase": "Active"},
			},
			want: true,
		},
		{
			name: "terminating namespace",
			resource: k8s.Resource{
				"kind":   "Namespace",
				"status": map[string]interface{}{"phase": "Terminating"},
			},
			want: false,
		},
		{
			name: "unknown kind defaults to ready",
			resource: k8s.Resource{
				"kind": "ConfigMap",
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, kubeapply.Ready(tt.resource))
		})
	}
}

func TestReadyImplemented(t *testing.T) {
	assert.False(t, kubeapply.ReadyImplemented(k8s.Resource{}))
	assert.True(t, kubeapply.ReadyImplemented(k8s.Resource{"kind": "Pod"}))
	assert.True(t, kubeapply.ReadyImplemented(k8s.Resource{"kind": "Deployment"}))
	assert.False(t, kubeapply.ReadyImplemented(k8s.Resource{"kind": "ConfigMap"}))
}
