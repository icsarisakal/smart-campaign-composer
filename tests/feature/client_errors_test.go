package feature_test

import (
	"testing"

	"app/tests"
)

func TestABrowserErrorIsLogged(t *testing.T) {
	client := tests.SignedIn(t)

	client.PostJSON("/api/client-errors", map[string]string{
		"message": "Cannot read properties of undefined", "stack": "at ResultsPanel", "url": "http://127.0.0.1:8000/campaigns/2", "source": "boundary",
	}).AssertNoContent()
}

func TestAnEmptyBrowserErrorIsRejected(t *testing.T) {
	client := tests.SignedIn(t)

	client.PostJSON("/api/client-errors", map[string]string{"stack": "x"}).AssertUnprocessable()
}

func TestBrowserErrorsAreThrottled(t *testing.T) {
	client := tests.SignedIn(t)
	for range 30 {
		client.PostJSON("/api/client-errors", map[string]string{"message": "loop"}).AssertNoContent()
	}

	client.PostJSON("/api/client-errors", map[string]string{"message": "loop"}).AssertTooManyRequests()
}
