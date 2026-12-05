package client

import (
	"testing"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v87"
)

type keyCapturingBackend struct {
	stripe.Backend
	key string
}

func (b *keyCapturingBackend) Call(_, _, key string, _ stripe.ParamsContainer, _ stripe.LastResponseSetter) error {
	b.key = key
	return nil
}

func TestAPIUsesConfiguredKey(t *testing.T) {
	const key = "sk_test_123"
	for name, factory := range map[string]func(string, *stripe.Backends) *API{
		"Init": func(key string, backends *stripe.Backends) *API {
			api := &API{}
			api.Init(key, backends)
			return api
		},
		"New": New,
	} {
		t.Run(name, func(t *testing.T) {
			backend := &keyCapturingBackend{}
			api := factory(key, &stripe.Backends{API: backend})

			_, err := api.Charges.Get("ch_test", nil) //nolint:staticcheck // Verify authentication through the deprecated API.
			assert.NoError(t, err)
			assert.Equal(t, key, backend.key)
		})
	}
}
