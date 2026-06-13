package kubeapply_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/emissary-ingress/emissary/v3/pkg/k8s"
	"github.com/emissary-ingress/emissary/v3/pkg/kubeapply"
)

// helper: build a k8s.Resource from a plain map.
func res(m map[string]interface{}) k8s.Resource {
	return k8s.Resource(m)
}

// ---------------------------------------------------------------------------
// Pod readiness
// ---------------------------------------------------------------------------

func TestReady_Pod_NoStatus(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
	})
	assert.False(t, kubeapply.Ready(r), "Pod with no status should not be ready")
}

func TestReady_Pod_NoContainerStatuses(t *testing.T) {
	// 模拟刚创建的 Pending Pod：有 status.phase 但没有 containerStatuses
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"phase": "Pending",
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Pod with no containerStatuses (Pending) should not be ready")
}

func TestReady_Pod_EmptyContainerStatuses(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Pod with empty containerStatuses list should not be ready")
}

func TestReady_Pod_SingleContainerReady(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{
				map[string]interface{}{"name": "app", "ready": true},
			},
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"Pod with single ready container should be ready")
}

func TestReady_Pod_SingleContainerNotReady(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{
				map[string]interface{}{"name": "app", "ready": false},
			},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Pod with single not-ready container should not be ready")
}

func TestReady_Pod_MultiContainerAllReady(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{
				map[string]interface{}{"name": "app", "ready": true},
				map[string]interface{}{"name": "sidecar", "ready": true},
			},
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"Pod with all containers ready should be ready")
}

func TestReady_Pod_MultiContainerOneNotReady(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{
				map[string]interface{}{"name": "app", "ready": true},
				map[string]interface{}{"name": "sidecar", "ready": false},
			},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Pod with any container not ready should not be ready")
}

func TestReady_Pod_ContainerMissingReadyField(t *testing.T) {
	// ready 字段缺失时 GetBool 返回 false，所以整体应该返回 false
	r := res(map[string]interface{}{
		"kind": "Pod",
		"status": map[string]interface{}{
			"containerStatuses": []interface{}{
				map[string]interface{}{"name": "app"},
			},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Pod with container missing 'ready' field should not be ready")
}

// ---------------------------------------------------------------------------
// 其他资源类型的 Ready 检查
// ---------------------------------------------------------------------------

func TestReady_EmptyResource(t *testing.T) {
	r := res(map[string]interface{}{})
	assert.False(t, kubeapply.Ready(r), "empty resource (no kind) should not be ready")
}

func TestReady_UnknownKind(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "ConfigMap",
	})
	assert.True(t, kubeapply.Ready(r),
		"unknown kind (no registered check) should return true")
}

func TestReady_Service(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Service",
	})
	assert.True(t, kubeapply.Ready(r), "Service should always be ready")
}

func TestReady_Deployment_ZeroReplicas(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Deployment",
		"spec": map[string]interface{}{
			"replicas": int64(0),
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"Deployment with replicas=0 should be ready (short-circuit)")
}

func TestReady_Deployment_WithReadyReplicas(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Deployment",
		"spec": map[string]interface{}{
			"replicas": int64(3),
		},
		"status": map[string]interface{}{
			"readyReplicas": int64(2),
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"Deployment with readyReplicas > 0 should be ready")
}

func TestReady_Deployment_NoReadyReplicas(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Deployment",
		"spec": map[string]interface{}{
			"replicas": int64(3),
		},
		"status": map[string]interface{}{},
	})
	assert.False(t, kubeapply.Ready(r),
		"Deployment with no readyReplicas should not be ready")
}

func TestReady_Namespace_Active(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Namespace",
		"status": map[string]interface{}{
			"phase": "Active",
		},
	})
	assert.True(t, kubeapply.Ready(r), "Namespace with phase=Active should be ready")
}

func TestReady_Namespace_Terminating(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "Namespace",
		"status": map[string]interface{}{
			"phase": "Terminating",
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"Namespace with phase=Terminating should not be ready")
}

func TestReady_ServiceAccount_WithSecrets(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "ServiceAccount",
		"secrets": []interface{}{
			map[string]interface{}{"name": "default-token-abc"},
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"ServiceAccount with secrets key should be ready")
}

func TestReady_ServiceAccount_NoSecrets(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "ServiceAccount",
	})
	assert.False(t, kubeapply.Ready(r),
		"ServiceAccount without secrets key should not be ready")
}

func TestReady_CRD_ConditionTrue(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "CustomResourceDefinition",
		"status": map[string]interface{}{
			"conditions": []interface{}{
				map[string]interface{}{"type": "Established", "status": "False"},
				map[string]interface{}{"type": "NamesAccepted", "status": "True"},
			},
		},
	})
	assert.True(t, kubeapply.Ready(r),
		"CRD with last condition status=True should be ready")
}

func TestReady_CRD_ConditionFalse(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "CustomResourceDefinition",
		"status": map[string]interface{}{
			"conditions": []interface{}{
				map[string]interface{}{"type": "NamesAccepted", "status": "True"},
				map[string]interface{}{"type": "Established", "status": "False"},
			},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"CRD with last condition status!=True should not be ready")
}

func TestReady_CRD_NoConditions(t *testing.T) {
	r := res(map[string]interface{}{
		"kind": "CustomResourceDefinition",
		"status": map[string]interface{}{
			"conditions": []interface{}{},
		},
	})
	assert.False(t, kubeapply.Ready(r),
		"CRD with empty conditions should not be ready")
}

func TestReady_ClusterRole(t *testing.T) {
	r := res(map[string]interface{}{"kind": "ClusterRole"})
	assert.True(t, kubeapply.Ready(r), "ClusterRole should always be ready")
}

func TestReady_ClusterRoleBinding(t *testing.T) {
	r := res(map[string]interface{}{"kind": "ClusterRoleBinding"})
	assert.True(t, kubeapply.Ready(r), "ClusterRoleBinding should always be ready")
}

// ---------------------------------------------------------------------------
// ReadyImplemented
// ---------------------------------------------------------------------------

func TestReadyImplemented_EmptyResource(t *testing.T) {
	r := res(map[string]interface{}{})
	assert.False(t, kubeapply.ReadyImplemented(r),
		"empty resource should report ReadyImplemented=false")
}

func TestReadyImplemented_Pod(t *testing.T) {
	r := res(map[string]interface{}{"kind": "Pod"})
	assert.True(t, kubeapply.ReadyImplemented(r),
		"Pod should have a readiness check registered")
}

func TestReadyImplemented_Deployment(t *testing.T) {
	r := res(map[string]interface{}{"kind": "Deployment"})
	assert.True(t, kubeapply.ReadyImplemented(r),
		"Deployment should have a readiness check registered")
}

func TestReadyImplemented_UnknownKind(t *testing.T) {
	r := res(map[string]interface{}{"kind": "ConfigMap"})
	assert.False(t, kubeapply.ReadyImplemented(r),
		"unknown kind should report ReadyImplemented=false")
}
