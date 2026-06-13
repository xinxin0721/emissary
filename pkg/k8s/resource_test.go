package k8s_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/emissary-ingress/emissary/v3/pkg/k8s"
)

func TestQKind(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		InputResource k8s.Resource
		ExpectedQKind string
	}{
		// Sane things we need to handle correcly
		{k8s.Resource{"apiVersion": "apps/v1", "kind": "Deployment"}, "Deployment.v1.apps"},
		{k8s.Resource{"apiVersion": "v1", "kind": "Service"}, "Service.v1."},
		// Insane things that shouldn't happen, but at least our function is well-defined
		{k8s.Resource{"kind": "KindOnly"}, "KindOnly.."},
		{k8s.Resource{"apiVersion": "group/version"}, ".version.group"},
		{k8s.Resource{}, ".."},
		{k8s.Resource{"kind": 7, "apiVersion": "v1"}, ".v1."},
		{k8s.Resource{"kind": "Pod", "apiVersion": 1}, "Pod.."},
	}
	for i, testcase := range testcases {
		testcase := testcase
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			actualQKind := testcase.InputResource.QKind()
			assert.Equal(t, testcase.ExpectedQKind, actualQKind)
		})
	}
}

func TestGetInt64(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		Name     string
		Value    interface{}
		Expected int64
	}{
		{"int", int(42), 42},
		{"int32", int32(42), 42},
		{"int64", int64(42), 42},
		{"float64_integer", float64(42), 42},
		{"float64_zero", float64(0), 0},
		{"float64_negative", float64(-7), -7},
		{"float64_fractional", float64(42.5), 0},
		{"float64_large", float64(1e9), 1000000000},
		{"json_number", json.Number("42"), 42},
		{"json_number_negative", json.Number("-10"), -10},
		{"json_number_float", json.Number("42.5"), 0},
		{"string", "42", 0},
		{"bool", true, 0},
		{"nil", nil, 0},
		{"missing_key", nil, 0}, // handled separately below
	}
	for _, tc := range testcases {
		tc := tc
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			m := k8s.Map{"key": tc.Value}
			if tc.Name == "missing_key" {
				m = k8s.Map{}
			}
			assert.Equal(t, tc.Expected, m.GetInt64("key"))
		})
	}
}

func TestParseResourcesReplicas(t *testing.T) {
	t.Parallel()
	yaml := `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: test-deploy
spec:
  replicas: 2
  selector:
    matchLabels:
      app: test
  template:
    metadata:
      labels:
        app: test
    spec:
      containers:
      - name: app
        image: nginx
`
	resources, err := k8s.ParseResources("test", yaml)
	require.NoError(t, err)
	require.Len(t, resources, 1)

	// After JSON round-trip, spec.replicas is float64(2).
	// GetInt64 must still return 2.
	replicas := resources[0].Spec().GetInt64("replicas")
	assert.Equal(t, int64(2), replicas, "spec.replicas should be 2 after YAML→JSON round-trip")
}
