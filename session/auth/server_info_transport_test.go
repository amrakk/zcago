package auth

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/amrakk/zcago/session"
)

type canceledTransport struct{}

func (canceledTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.Canceled
}

func TestServerInfoTransportFailure(t *testing.T) {
	sc := session.NewContext(
		session.WithLogging(false),
		session.WithHTTPClient(&http.Client{Transport: canceledTransport{}}),
	)

	_, err := makeServerInfoRequest(context.Background(), sc, map[string]any{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected wrapped context.Canceled, got: %v", err)
	}
}
