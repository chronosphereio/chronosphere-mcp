package configapi

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"

	configv1client "github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/notifier"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/models"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/generated/tools/configv1"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
)

const redacted = "REDACTED"

const notifierRedactionNote = ". Credentials are replaced with " + redacted +
	": Slack webhook URLs, webhook notifier URLs, API keys, PagerDuty service and routing keys, bearer tokens, passwords and proxy URLs." +
	" The PagerDuty URL and the Opsgenie and VictorOps API URLs are cut to scheme and host." +
	" Free-form template, link and detail fields are returned as configured."

// GetNotifier wraps the generated tool so credentials never reach the client.
func GetNotifier(client *configv1client.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return redactNotifierTool(configv1.GetNotifier(client, logger))
}

// ListNotifiers is the list counterpart of GetNotifier.
func ListNotifiers(client *configv1client.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return redactNotifierTool(configv1.ListNotifiers(client, logger))
}

func redactNotifierTool(tool tools.MCPTool) tools.MCPTool {
	tool.Metadata.Description += notifierRedactionNote
	next := tool.Handler
	tool.Handler = func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
		result, err := next(ctx, request)
		if err != nil || result == nil {
			return result, err
		}
		switch resp := result.JSONContent.(type) {
		case *notifier.ReadNotifierOK:
			if resp.Payload != nil {
				redactNotifier(resp.Payload.Notifier)
			}
		case *notifier.ListNotifiersOK:
			if resp.Payload != nil {
				for _, n := range resp.Payload.Notifiers {
					redactNotifier(n)
				}
			}
		default:
			// Fail closed rather than return a response shape we have not redacted.
			return nil, fmt.Errorf("%s: unexpected response type %T", tool.Metadata.Name, result.JSONContent)
		}
		return result, nil
	}
	return tool
}

func redactNotifier(n *models.Configv1Notifier) {
	if n == nil {
		return
	}
	if c := n.Slack; c != nil {
		redact(&c.APIURL)
		redactHTTPConfig(c.HTTPConfig)
	}
	if c := n.Pagerduty; c != nil {
		redact(&c.ServiceKey)
		redact(&c.RoutingKey)
		c.URL = schemeAndHost(c.URL)
		redactHTTPConfig(c.HTTPConfig)
	}
	if c := n.OpsGenie; c != nil {
		redact(&c.APIKey)
		c.APIURL = schemeAndHost(c.APIURL)
		redactHTTPConfig(c.HTTPConfig)
	}
	if c := n.VictorOps; c != nil {
		redact(&c.APIKey)
		c.APIURL = schemeAndHost(c.APIURL)
		redactHTTPConfig(c.HTTPConfig)
	}
	if c := n.Webhook; c != nil {
		// Webhook URLs often carry a token in the path or query.
		redact(&c.URL)
		redactHTTPConfig(c.HTTPConfig)
	}
}

func redactHTTPConfig(c *models.Configv1NotifierHTTPConfig) {
	if c == nil {
		return
	}
	redact(&c.BearerToken)
	if c.BasicAuth != nil {
		redact(&c.BasicAuth.Password)
	}
	redact(&c.ProxyURL)
}

func redact(s *string) {
	if *s != "" {
		*s = redacted
	}
}

func schemeAndHost(raw string) string {
	if raw == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Opaque != "" {
		return redacted
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host}).String()
}
