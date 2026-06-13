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
		{"int64", int64(42), 42},
		{"int", int(7), 7},
		{"int32", int32(15), 15},
		{"float64_whole", float64(2.0), 2},
		{"float64_fraction", float64(2.5), 0},
		{"float64_negative_whole", float64(-3.0), -3},
		{"float64_negative_fraction", float64(-1.1), 0},
		{"float64_zero", float64(0), 0},
		{"json_number_int", json.Number("99"), 99},
		{"json_number_fraction", json.Number("3.14"), 0},
		{"json_number_invalid", json.Number("abc"), 0},
		{"json_number_negative", json.Number("-5"), -5},
		{"string", "42", 0},
		{"bool", true, 0},
		{"nil", nil, 0},
		{"negative_int64", int64(-10), -10},
	}
	for _, tc := range testcases {
		tc := tc
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			m := k8s.Map{"key": tc.Value}
			assert.Equal(t, tc.Expected, m.GetInt64("key"))
		})
	}
	t.Run("missing_key", func(t *testing.T) {
		t.Parallel()
		m := k8s.Map{}
		assert.Equal(t, int64(0), m.GetInt64("nope"))
	})
}

func TestParseResourcesReplicas(t *testing.T) {
	t.Parallel()
	const deployYAML = `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: test-deploy
spec:
  replicas: 2
`
	resources, err := k8s.ParseResources("test", deployYAML)
	require.NoError(t, err)
	require.Len(t, resources, 1)

	replicas := resources[0].Spec().GetInt64("replicas")
	assert.Equal(t, int64(2), replicas)
}
