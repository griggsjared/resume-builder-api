package feature_test

import (
	"testing"

	"app/tests"
)

func TestHealthzReportsOK(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/healthz").AssertOK().AssertJSON(map[string]string{"status": "ok"})
}

func TestUnknownRoutesReturnJSON404(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/no-such-route").AssertNotFound().AssertJSON(map[string]string{"message": "Not Found"})
}
