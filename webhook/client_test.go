package webhook

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stripe/stripe-go/v87"
)

var testPayloadFormat = `{
  "id": "evt_test_webhook",
  "object": "event",
  "api_version": "%s"
}`

var testPayload = []byte(fmt.Sprintf(testPayloadFormat, trimApiVersion(stripe.APIVersion)))

var testPayloadWithNewVersionInReleaseTrain = []byte(fmt.Sprintf(`{
	"id": "evt_test_webhook",
	"object": "event",
	"api_version": "%s"
  }`, "2099-10-10."+strings.Split(stripe.APIVersion, ".")[1]))

var testPayloadWithAPIVersionMismatch = []byte(`{
	"id": "evt_test_webhook",
	"object": "event",
	"api_version": "2020-01-01"
  }`)

var testPayloadWithReleaseTrainVersionMismatch = []byte(`{
	"id": "evt_test_webhook",
	"object": "event",
	"api_version": "2099-10-10.the_larch"
  }`)

var testPayloadWithISO8601Timestamp = []byte(`{
	"id": "evt_test_webhook",
	"object": "v2.core.event",
	"created": "2025-10-04T15:13:32.232083866Z"
  }`)

var testSecret = "whsec_test_secret"

func newSignedPayload(options ...func(*SignedPayload)) *SignedPayload {
	signedPayload := &SignedPayload{}
	signedPayload.Timestamp = time.Now()
	signedPayload.Payload = testPayload
	signedPayload.Secret = testSecret
	signedPayload.Scheme = "v1"

	for _, opt := range options {
		opt(signedPayload)
	}

	if signedPayload.Signature == nil {
		signedPayload.Signature = ComputeSignature(signedPayload.Timestamp, signedPayload.Payload, signedPayload.Secret)
	}
	signedPayload.Header = generateHeader(*signedPayload)
	return signedPayload
}

func (p *SignedPayload) hexSignature() string {
	return hex.EncodeToString(p.Signature)
}

func TestTokenNew(t *testing.T) {
	p := newSignedPayload()

	evt, err := ConstructEvent(p.Payload, p.Header, p.Secret)
	if err != nil {
		t.Errorf("Error validating signature: %v", err)
	} else if evt.ID != "evt_test_webhook" {
		t.Errorf("Expected a parsed event matching the test Payload, got %v", evt)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Payload = append(p.Payload, byte('['))
	})
	evt, err = ConstructEvent(p.Payload, p.Header, p.Secret)
	if err == nil {
		t.Errorf("Invalid JSON did not cause a parse error")
	}

	p = newSignedPayload()
	err = ValidatePayload(p.Payload, "", p.Secret)
	if err != ErrNotSigned {
		t.Errorf("Expected ErrNotSigned from missing signature, got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, "", p.Secret)
	if err != ErrNotSigned {
		t.Errorf("Expected ErrNotSigned from missing signature, got %v", err)
	}

	evt, err = ConstructEvent(p.Payload, "v1,t=1", p.Secret)
	if err != ErrInvalidHeader {
		t.Errorf("Expected ErrInvalidHeader from bad header format, got %v", err)
	}

	err = ValidatePayload(p.Payload, "t=", p.Secret)
	if err != ErrInvalidHeader {
		t.Errorf("Expected ErrInvalidHeader from bad header format, got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, "t=", p.Secret)
	if err != ErrInvalidHeader {
		t.Errorf("Expected ErrInvalidHeader from bad header format, got %v", err)
	}

	err = ValidatePayload(p.Payload, p.Header+",v1=bad_signature", p.Secret)
	if err != nil {
		t.Errorf("Received unexpected %v error with an unreadable signature in the header (should be ignored)", err)
	}
	evt, err = ConstructEvent(p.Payload, p.Header+",v1=bad_signature", p.Secret)
	if err != nil {
		t.Errorf("Received unexpected %v error with an unreadable signature in the header (should be ignored)", err)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Scheme = "v0"
	})
	err = ValidatePayload(p.Payload, p.Header, p.Secret)
	if err != ErrNoValidSignature {
		t.Errorf("Expected error from mismatched schema, got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, p.Header, p.Secret)
	if err != ErrNoValidSignature {
		t.Errorf("Expected error from mismatched schema, got %v", err)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Signature = []byte("deadbeef")
	})
	err = ValidatePayload(p.Payload, p.Header, p.Secret)
	if err != ErrNoValidSignature {
		t.Errorf("Expected error from fake signature, got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, p.Header, p.Secret)
	if err != ErrNoValidSignature {
		t.Errorf("Expected error from fake signature, got %v", err)
	}

	p = newSignedPayload()
	p2 := newSignedPayload(func(p *SignedPayload) {
		p.Secret = testSecret + "_rolled_key"
	})
	headerWithRolledKey := p.Header + ",v1=" + p2.hexSignature()
	if p.hexSignature() == p2.hexSignature() {
		t.Errorf("Got the same signature with two different secret keys")
	}

	err = ValidatePayload(p.Payload, headerWithRolledKey, p.Secret)
	if err != nil {
		t.Errorf("Expected to be able to decode webhook with old key after rolling key, but got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, headerWithRolledKey, p.Secret)
	if err != nil {
		t.Errorf("Expected to be able to decode webhook with old key after rolling key, but got %v", err)
	}
	err = ValidatePayload(p.Payload, headerWithRolledKey, p2.Secret)
	if err != nil {
		t.Errorf("Expected to be able to decode webhook with new key after rolling key, but got %v", err)
	}
	evt, err = ConstructEvent(p.Payload, headerWithRolledKey, p2.Secret)
	if err != nil {
		t.Errorf("Expected to be able to decode webhook with new key after rolling key, but got %v", err)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Timestamp = time.Now().Add(-15 * time.Second)
	})
	err = ValidatePayloadWithTolerance(p.Payload, p.Header, p.Secret, 10*time.Second)
	if err != ErrTooOld {
		t.Errorf("Received %v error when validating timestamp outside of allowed timing window", err)
	}
	evt, err = ConstructEventWithTolerance(p.Payload, p.Header, p.Secret, 10*time.Second)
	if err != ErrTooOld {
		t.Errorf("Received %v error when validating timestamp outside of allowed timing window", err)
	}

	err = ValidatePayloadWithTolerance(p.Payload, p.Header, p.Secret, 20*time.Second)
	if err != nil {
		t.Errorf("Received %v error when validating timestamp inside allowed timing window", err)
	}
	evt, err = ConstructEventWithTolerance(p.Payload, p.Header, p.Secret, 20*time.Second)
	if err != nil {
		t.Errorf("Received %v error when validating timestamp inside allowed timing window", err)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Timestamp = time.Unix(12345, 0)
	})
	err = ValidatePayloadIgnoringTolerance(p.Payload, p.Header, p.Secret)
	if err != nil {
		t.Errorf("Received %v error when timestamp outside window but no tolerance specified", err)
	}
	evt, err = ConstructEventIgnoringTolerance(p.Payload, p.Header, p.Secret)
	if err != nil {
		t.Errorf("Received %v error when timestamp outside window but no tolerance specified", err)
	}
}

func TestConstructEvent_SuccessOnExpectedAPIVersion(t *testing.T) {
	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayload
	})

	evt, err := ConstructEvent(p.Payload, p.Header, p.Secret)

	if err != nil {
		t.Errorf("Unexpected error in ConstructEvent: %v", err)
	}

	if evt.APIVersion != stripe.APIVersion {
		t.Errorf("Expected API versions to match")
	}
}

func TestConstructEvent_SuccessOnNewAPIVersionInExpectedReleaseTrain(t *testing.T) {
	// this test only makes sense on GA versions- the exact version for preview versions doesn't
	// work this way and we can't mock private methods from this test class.
	if strings.HasSuffix(stripe.APIVersion, ".preview") {
		t.Skip("Skipping test for new API version in expected release train")
	}

	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayloadWithNewVersionInReleaseTrain
	})

	evt, err := ConstructEvent(p.Payload, p.Header, p.Secret)

	if err != nil {
		t.Errorf("Unexpected error in ConstructEvent: %v", err)
	}

	expectedSuffix := "." + strings.Split(stripe.APIVersion, ".")[1]
	if !strings.HasSuffix(evt.APIVersion, expectedSuffix) {
		t.Errorf("Expected API release trains to match")
	}
}
func TestConstructEvent_ErrorOnLegacyAPIVersionMismatch(t *testing.T) {
	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayloadWithAPIVersionMismatch
	})

	_, err := ConstructEvent(p.Payload, p.Header, p.Secret)

	if err == nil {
		t.Errorf("Expected error due to API version mismatch.")
	}

	if !strings.Contains(err.Error(), "received event with API version") {
		t.Errorf("Expected API version mismatch error but received %v", err)
	}
}

func TestConstructEvent_ErrorOnReleaseTrainMismatch(t *testing.T) {
	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayloadWithReleaseTrainVersionMismatch
	})

	_, err := ConstructEvent(p.Payload, p.Header, p.Secret)

	if err == nil {
		t.Errorf("Expected error due to API version mismatch.")
	}

	if !strings.Contains(err.Error(), "received event with API version") {
		t.Errorf("Expected API version mismatch error but received %v", err)
	}
}
func TestConstructEventWithOptions_IgnoreAPIVersionMismatch(t *testing.T) {

	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayloadWithAPIVersionMismatch
	})

	evt, err := ConstructEventWithOptions(p.Payload, p.Header, p.Secret, ConstructEventOptions{IgnoreAPIVersionMismatch: true})

	if err != nil {
		t.Errorf("Expected no error due ignoreAPIVersionMismatch.")
	}

	if evt.ID != "evt_test_webhook" {
		t.Errorf("Expected a parsed event matching the test Payload, got %v", evt)
	}
}

func TestConstructEventWithOptions_UsesDefaultToleranceWhenNoneProvided(t *testing.T) {

	p := newSignedPayload(func(p *SignedPayload) {
		// Get close to the default tolerance, but give wiggle room to avoid
		// a flaky test.
		p.Timestamp = time.Now().Add(-DefaultTolerance).Add(1 * time.Second)
	})

	_, err := ConstructEventWithOptions(p.Payload, p.Header, p.Secret, ConstructEventOptions{})

	if err != nil {
		t.Errorf("Expected no error due tolerance, but got %v.", err)
	}

	p = newSignedPayload(func(p *SignedPayload) {
		p.Timestamp = time.Now().Add(-DefaultTolerance).Add(-1 * time.Millisecond)
	})

	_, err = ConstructEventWithOptions(p.Payload, p.Header, p.Secret, ConstructEventOptions{})

	if err != ErrTooOld {
		t.Errorf("Expected error due to being too old, but got %v.", err)
	}
}

func TestApiVersionCompatibility(t *testing.T) {
	tests := []struct {
		sdkAPIVersion   string
		eventAPIVersion string
		expected        bool
	}{
		{"2024-02-31.acacia", "1999-03-31", false},
		{"2024-02-31.acacia", "2025-03-31.basil", false},
		{"2024-04-31.basil", "2025-03-31.basil", true},
		{"2024-01-01.preview", "2025-03-31.basil", false},
		{"2024-01-01.preview", "2025-03-31.preview", false},
		{"2024-01-01.preview", "2024-01-01.preview", true},
	}

	for _, test := range tests {
		result := isCompatibleAPIVersion(test.sdkAPIVersion, test.eventAPIVersion)
		if result != test.expected {
			t.Errorf("Expected %v for API version %s <> %s, got %v", test.expected, test.sdkAPIVersion, test.eventAPIVersion, result)
		}
	}
}

func TestConstructEvent_ErrorOnEventNotification(t *testing.T) {
	p := newSignedPayload(func(p *SignedPayload) {
		p.Payload = testPayloadWithISO8601Timestamp
	})

	_, err := ConstructEvent(p.Payload, p.Header, p.Secret)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "EventNotification")
}

// An empty secret must be rejected outright. HMAC accepts a zero-length key, so
// without this an attacker could forge a payload signed with an empty secret and
// have it verify successfully. Verification is delegated to the root stripe
// package, so this also covers that the delegation is wired up.
func TestValidatePayload_EmptySecret(t *testing.T) {
	for name, secret := range map[string]string{
		"empty":           "",
		"space":           " ",
		"tab":             "\t",
		"carriage return": "\r",
		"line feed":       "\n",
		"form feed":       "\f",
		"vertical tab":    "\v",
		"mixed":           " \t\r\n\f\v",
	} {
		t.Run(name, func(t *testing.T) {
			p := newSignedPayload(func(p *SignedPayload) {
				p.Secret = secret
			})
			err := ValidatePayloadIgnoringTolerance(p.Payload, p.Header, p.Secret)
			if err != ErrEmptySecret {
				t.Errorf("expected ErrEmptySecret for blank secret, got: %v", err)
			}
		})
	}
}

func TestConstructEvent_EmptySecret(t *testing.T) {
	for name, secret := range map[string]string{
		"empty":           "",
		"space":           " ",
		"tab":             "\t",
		"carriage return": "\r",
		"line feed":       "\n",
		"form feed":       "\f",
		"vertical tab":    "\v",
		"mixed":           " \t\r\n\f\v",
	} {
		t.Run(name, func(t *testing.T) {
			p := newSignedPayload(func(p *SignedPayload) {
				p.Secret = secret
			})
			_, err := ConstructEventIgnoringTolerance(p.Payload, p.Header, p.Secret)
			if err != ErrEmptySecret {
				t.Errorf("expected ErrEmptySecret for blank secret, got: %v", err)
			}
		})
	}
}

func TestValidatePayload_NonBlankSecret(t *testing.T) {
	for name, secret := range map[string]string{
		"surrounded by ASCII whitespace": " \tsecret\r\n",
		"non-breaking space only":        "\u00a0",
	} {
		t.Run(name, func(t *testing.T) {
			p := newSignedPayload(func(p *SignedPayload) {
				p.Secret = secret
			})
			if err := ValidatePayloadIgnoringTolerance(p.Payload, p.Header, p.Secret); err != nil {
				t.Errorf("expected exact non-blank secret to verify, got: %v", err)
			}
		})
	}
}

// overwritePayloadAfterVerification makes constructEvent's verification
// overwrite buf with replacement once the real check passes, as if another
// goroutine changed the caller's slice between verification and parsing.
//
// It swaps the package-level validatePayload for the rest of the test, so tests
// that use it must not call t.Parallel().
func overwritePayloadAfterVerification(t *testing.T, buf []byte, replacement []byte) {
	t.Helper()
	assert.Len(t, replacement, len(buf))
	orig := validatePayload
	validatePayload = func(payload []byte, sigHeader string, secret string, tolerance time.Duration, enforceTolerance bool) error {
		err := orig(payload, sigHeader, secret, tolerance, enforceTolerance)
		copy(buf, replacement)
		return err
	}
	t.Cleanup(func() { validatePayload = orig })
}

func TestConstructEvent_ReturnsVerifiedEventWhenPayloadChangesAfterVerification(t *testing.T) {
	for name, construct := range map[string]func(payload []byte, header string, secret string) (stripe.Event, error){
		"ConstructEvent":                  ConstructEvent,
		"ConstructEventIgnoringTolerance": ConstructEventIgnoringTolerance,
		"ConstructEventWithTolerance": func(payload []byte, header string, secret string) (stripe.Event, error) {
			return ConstructEventWithTolerance(payload, header, secret, DefaultTolerance)
		},
		"ConstructEventWithOptions": func(payload []byte, header string, secret string) (stripe.Event, error) {
			return ConstructEventWithOptions(payload, header, secret, ConstructEventOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newSignedPayload()
			replacement := bytes.Replace(p.Payload, []byte("evt_test_webhook"), []byte("evt_fake_webhook"), 1)
			// newSignedPayload shares testPayload's backing array, so overwrite a copy.
			payload := bytes.Clone(p.Payload)
			overwritePayloadAfterVerification(t, payload, replacement)

			event, err := construct(payload, p.Header, p.Secret)

			assert.NoError(t, err)
			assert.Equal(t, replacement, payload)
			assert.Equal(t, "evt_test_webhook", event.ID)
		})
	}
}

func TestConstructEvent_RejectsReplacementPayload(t *testing.T) {
	p := newSignedPayload()
	replacement := bytes.Replace(p.Payload, []byte("evt_test_webhook"), []byte("evt_fake_webhook"), 1)

	_, err := ConstructEvent(replacement, p.Header, p.Secret)

	assert.ErrorIs(t, err, ErrNoValidSignature)
}
