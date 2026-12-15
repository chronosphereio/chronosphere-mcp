// Copyright 2025 Chronosphere Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package configv1

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
)

func TestGetDashboardError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		wantHint bool
	}{
		{name: "not found", status: http.StatusNotFound, wantHint: true},
		{name: "server error", status: http.StatusInternalServerError, wantHint: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, err := w.Write([]byte(`{"message":"ReadDashboard failed"}`))
				require.NoError(t, err)
			}))
			defer server.Close()

			api := configv1.NewHTTPClientWithConfig(nil, configv1.DefaultTransportConfig().
				WithHost(server.URL[len("http://"):]).
				WithSchemes([]string{"http"}))
			_, err := GetDashboard(api, zap.NewNop()).Handler(t.Context(), mcp.CallToolRequest{
				Params: mcp.CallToolParams{Arguments: map[string]any{"slug": "75fQDc1Gk"}},
			})

			require.ErrorContains(t, err, "failed to call ReadDashboard: [GET /api/v1/config/dashboards/{slug}]")
			hint := `No dashboard has slug "75fQDc1Gk". Use list_dashboards to find the slug.`
			if tc.wantHint {
				assert.ErrorContains(t, err, hint)
			} else {
				assert.NotContains(t, err.Error(), hint)
			}
		})
	}
}
