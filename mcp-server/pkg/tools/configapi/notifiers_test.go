package configapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/notifier"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/models"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
)

const notifierWithSecrets = `{
	"slug": "oncall",
	"name": "On-call",
	"slack": {
		"api_url": "https://hooks.slack.com/services/T0/B0/slack-secret",
		"channel": "#alerts",
		"http_config": {"bearer_token": "slack-bearer"}
	},
	"pagerduty": {
		"service_key": "pd-service-secret",
		"routing_key": "pd-routing-secret",
		"url": "https://pduser:pd-url-secret@relay.example.com/v2/enqueue?token=pd-query-secret",
		"severity": "critical"
	},
	"ops_genie": {
		"api_key": "opsgenie-secret",
		"api_url": "https://api.opsgenie.com/",
		"http_config": {"proxy_url": "proxyuser:proxy-secret@proxy.example.com:3128"}
	},
	"victor_ops": {
		"api_key": "victorops-secret",
		"api_url": "https://alert.victorops.com/integrations/generic/20131114/alert/victorops-path-secret",
		"routing_key": "team-route"
	},
	"webhook": {
		"url": "https://example.com/hook?token=webhook-secret",
		"http_config": {"basic_auth": {"username": "hookuser", "password": "basic-secret"}}
	}
}`

func TestNotifierToolsRedactCredentials(t *testing.T) {
	tests := []struct {
		name     string
		tool     func(*httptest.Server) tools.MCPTool
		path     string
		response string
		args     map[string]any
		notifier func(t *testing.T, content any) *models.Configv1Notifier
	}{
		{
			name: "get_notifier",
			tool: func(s *httptest.Server) tools.MCPTool {
				return GetNotifier(newConfigV1TestClient(s), zap.NewNop())
			},
			path:     "/api/v1/config/notifiers/oncall",
			response: `{"notifier": ` + notifierWithSecrets + `}`,
			args:     map[string]any{"slug": "oncall"},
			notifier: func(t *testing.T, content any) *models.Configv1Notifier {
				resp, ok := content.(*notifier.ReadNotifierOK)
				require.True(t, ok)
				return resp.Payload.Notifier
			},
		},
		{
			name: "list_notifiers",
			tool: func(s *httptest.Server) tools.MCPTool {
				return ListNotifiers(newConfigV1TestClient(s), zap.NewNop())
			},
			path:     "/api/v1/config/notifiers",
			response: `{"notifiers": [` + notifierWithSecrets + `, {"slug": "email", "email": {"to": "a@example.com"}}]}`,
			args:     map[string]any{},
			notifier: func(t *testing.T, content any) *models.Configv1Notifier {
				resp, ok := content.(*notifier.ListNotifiersOK)
				require.True(t, ok)
				require.Len(t, resp.Payload.Notifiers, 2)
				return resp.Payload.Notifiers[0]
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.path, r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				_, err := w.Write([]byte(tt.response))
				require.NoError(t, err)
			}))
			defer server.Close()

			tool := tt.tool(server)
			assert.Contains(t, tool.Metadata.Description, "Credentials are replaced")

			result, err := tool.Handler(t.Context(), mcp.CallToolRequest{
				Params: mcp.CallToolParams{Name: tt.name, Arguments: tt.args},
			})
			require.NoError(t, err)
			n := tt.notifier(t, result.JSONContent)

			for name, got := range map[string]string{
				"slack.api_url":                           n.Slack.APIURL,
				"slack.http_config.bearer_token":          n.Slack.HTTPConfig.BearerToken,
				"pagerduty.service_key":                   n.Pagerduty.ServiceKey,
				"pagerduty.routing_key":                   n.Pagerduty.RoutingKey,
				"ops_genie.api_key":                       n.OpsGenie.APIKey,
				"ops_genie.http_config.proxy_url":         n.OpsGenie.HTTPConfig.ProxyURL,
				"victor_ops.api_key":                      n.VictorOps.APIKey,
				"webhook.url":                             n.Webhook.URL,
				"webhook.http_config.basic_auth.password": n.Webhook.HTTPConfig.BasicAuth.Password,
			} {
				assert.Equal(t, redacted, got, name)
			}
			assert.Equal(t, "https://relay.example.com", n.Pagerduty.URL)
			assert.Equal(t, "https://api.opsgenie.com", n.OpsGenie.APIURL)
			assert.Equal(t, "https://alert.victorops.com", n.VictorOps.APIURL)
			assert.Equal(t, "#alerts", n.Slack.Channel)
			assert.Equal(t, "team-route", n.VictorOps.RoutingKey)
			assert.Equal(t, "hookuser", n.Webhook.HTTPConfig.BasicAuth.Username)
		})
	}
}

func TestRedactNotifierToolFailsClosed(t *testing.T) {
	tool := redactNotifierTool(tools.MCPTool{
		Metadata: tools.NewMetadata("get_notifier"),
		Handler: func(context.Context, mcp.CallToolRequest) (*tools.Result, error) {
			return &tools.Result{JSONContent: map[string]string{"api_key": "secret"}}, nil
		},
	})
	result, err := tool.Handler(t.Context(), mcp.CallToolRequest{})
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestSchemeAndHost(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "", want: ""},
		{in: "https://events.pagerduty.com/v2/enqueue", want: "https://events.pagerduty.com"},
		{in: "https://u:secret@relay.example.com:8443/p?token=secret", want: "https://relay.example.com:8443"},
		{in: "u:secret@relay.example.com:3128", want: redacted},
		{in: "http:u:secret@relay.example.com", want: redacted},
		{in: "relay.example.com/secret", want: redacted},
		{in: "://bad", want: redacted},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			assert.Equal(t, tt.want, schemeAndHost(tt.in))
		})
	}
}
