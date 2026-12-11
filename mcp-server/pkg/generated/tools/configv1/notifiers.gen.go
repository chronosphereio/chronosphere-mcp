package configv1

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/notifier"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools/pkg/params"
	"github.com/chronosphereio/chronosphere-mcp/pkg/ptr"
)

func GetNotifier(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("get_notifier",
			mcp.WithDescription("Get notifiers resource"),

			mcp.WithString("slug",
				mcp.Description(""),
				mcp.Required(),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			slug, err := params.String(request, "slug", true, "")
			if err != nil {
				return nil, err
			}

			queryParams := &notifier.ReadNotifierParams{
				Context: ctx,

				Slug: slug,
			}

			resp, err := api.Notifier.ReadNotifier(queryParams)
			if err != nil {
				return nil, fmt.Errorf("failed to call ReadNotifier: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}

func ListNotifiers(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("list_notifiers",
			mcp.WithDescription("List notifiers resources"),

			params.WithStringArray("names",
				mcp.Description("Filters results by name, where any Notifier with a matching name in the given list (and matches all other filters) will be returned."),
			),

			mcp.WithNumber("page_max_size",
				mcp.Description("Sets the preferred number of items to return per page. If set to `0`, the server will use its default value. Regardless of the value specified, clients must never assume how many items will be returned."),
			),

			mcp.WithString("page_token",
				mcp.Description("An opaque page token that identifies which page the client should request. An empty value indicates the first page."),
			),

			params.WithStringArray("slugs",
				mcp.Description("Filters results by slug, where any Notifier with a matching slug in the given list (and matches all other filters) will be returned."),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			names, err := params.StringArray(request, "names", false, nil)
			if err != nil {
				return nil, err
			}

			pageMaxSize, err := params.Int(request, "page_max_size", false, 0)
			if err != nil {
				return nil, err
			}

			pageToken, err := params.String(request, "page_token", false, "")
			if err != nil {
				return nil, err
			}

			slugs, err := params.StringArray(request, "slugs", false, nil)
			if err != nil {
				return nil, err
			}

			queryParams := &notifier.ListNotifiersParams{
				Context: ctx,

				Names: names,

				PageMaxSize: ptr.To(int64(pageMaxSize)),

				PageToken: &pageToken,

				Slugs: slugs,
			}

			resp, err := api.Notifier.ListNotifiers(queryParams)
			if err != nil {
				return nil, fmt.Errorf("failed to call ListNotifiers: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}
