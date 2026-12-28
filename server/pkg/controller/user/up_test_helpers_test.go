package user

import (
	"net/http"
	"testing"

	"github.com/ente/museum/ente"
	"github.com/stretchr/testify/require"
)

// requireBadRequest is the helper upstream keeps in pq_test.go, which this
// fork does not have yet. Delete this file when pq_test.go is synced.
func requireBadRequest(t *testing.T, err error) {
	t.Helper()
	var apiErr *ente.ApiError
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusBadRequest, apiErr.HttpStatusCode)
}
