package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rootly/edge-connector/internal/api"
)

// registerActionsFromFixture serves a raw backend payload. Encoding
// api.RegisterActionsResponse in the mock instead would hide a mismatch
// between the struct and the backend.
func registerActionsFromFixture(t *testing.T, status int, filename string) (*api.RegisterActionsResponse, error) {
	t.Helper()

	body, err := os.ReadFile("testdata/fixtures/" + filename)
	require.NoError(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "", "test-key", "test")

	return client.RegisterActions(context.Background(), api.RegisterActionsRequest{})
}

func TestClient_RegisterActions_BackendPayload(t *testing.T) {
	resp, err := registerActionsFromFixture(t, http.StatusCreated, "register_actions_created.json")
	require.NoError(t, err)

	assert.Equal(t, 2, resp.Registered)
	assert.Equal(t, 1, resp.AutomaticCount)
	assert.Equal(t, 1, resp.CallableCount)
	assert.Equal(t, 1, resp.Deleted)
	assert.Equal(t, []string{"incident.created"}, resp.RegisteredActions.Automatic)
	assert.Equal(t, []string{"hello"}, resp.RegisteredActions.Callable)
	assert.Equal(t, 0, resp.Failed)
	assert.Empty(t, resp.Failures)
}

func TestClient_RegisterActions_BackendPartialFailurePayload(t *testing.T) {
	resp, err := registerActionsFromFixture(t, http.StatusMultiStatus, "register_actions_partial_failure.json")
	require.NoError(t, err)

	assert.Equal(t, 1, resp.Registered)
	assert.Equal(t, 1, resp.Failed)
	require.Len(t, resp.Failures, 1)
	assert.Equal(t, "broken_action", resp.Failures[0].Slug)
	assert.Equal(t, []string{"Trigger is not included in the list", "Name can't be blank"}, resp.Failures[0].Errors)
}
