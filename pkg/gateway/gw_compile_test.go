package gateway_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gw "sigs.k8s.io/gateway-api/apis/v1alpha1"

	"github.com/emissary-ingress/emissary/v3/pkg/gateway"
)

func hostnamePtr(h string) *gw.Hostname {
	hostname := gw.Hostname(h)
	return &hostname
}

func TestCompileListenerWithHostname(t *testing.T) {
	t.Parallel()

	parent := gateway.Sourcef("test-gateway")
	lst := gw.Listener{
		Hostname: hostnamePtr("api.example.com"),
		Port:     8080,
		Protocol: gw.HTTPProtocolType,
	}

	compiled, err := gateway.Compile_Listener(parent, lst, "test-listener")
	require.NoError(t, err)
	require.NotNil(t, compiled)

	assert.Equal(t, []string{"api.example.com"}, compiled.Domains)
}

func TestCompileListenerWithoutHostname(t *testing.T) {
	t.Parallel()

	parent := gateway.Sourcef("test-gateway")
	lst := gw.Listener{
		Hostname: nil,
		Port:     8080,
		Protocol: gw.HTTPProtocolType,
	}

	compiled, err := gateway.Compile_Listener(parent, lst, "test-listener")
	require.NoError(t, err)
	require.NotNil(t, compiled)

	assert.Equal(t, []string{"*"}, compiled.Domains)
}

func TestCompileListenerWithEmptyHostname(t *testing.T) {
	t.Parallel()

	parent := gateway.Sourcef("test-gateway")
	lst := gw.Listener{
		Hostname: hostnamePtr(""),
		Port:     8080,
		Protocol: gw.HTTPProtocolType,
	}

	compiled, err := gateway.Compile_Listener(parent, lst, "test-listener")
	require.NoError(t, err)
	require.NotNil(t, compiled)

	assert.Equal(t, []string{"*"}, compiled.Domains)
}

// TestCompileGatewayListenersDomainsIsolation verifies that two listeners
// within the same Gateway produce separate compiled listeners with
// non-overlapping domains: one scoped to its hostname and the other
// falling back to the wildcard "*".
func TestCompileGatewayListenersDomainsIsolation(t *testing.T) {
	t.Parallel()

	hostname := gw.Hostname("api.example.com")
	gwObj := &gw.Gateway{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Gateway",
			APIVersion: "networking.x-k8s.io/v1alpha1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-gateway",
			Namespace: "default",
		},
		Spec: gw.GatewaySpec{
			Listeners: []gw.Listener{
				{
					Hostname: &hostname,
					Port:     8080,
					Protocol: gw.HTTPProtocolType,
				},
				{
					Hostname: nil,
					Port:     8081,
					Protocol: gw.HTTPProtocolType,
				},
			},
		},
	}

	compiled, err := gateway.Compile_Gateway(gwObj)
	require.NoError(t, err)
	require.Len(t, compiled.Listeners, 2)

	// First listener has hostname "api.example.com" → domain scoped to that hostname.
	assert.Equal(t, []string{"api.example.com"}, compiled.Listeners[0].Domains)

	// Second listener has no hostname → wildcard domain.
	assert.Equal(t, []string{"*"}, compiled.Listeners[1].Domains)

	// Domains must not be the same across the two listeners.
	assert.NotEqual(t, compiled.Listeners[0].Domains, compiled.Listeners[1].Domains)
}
