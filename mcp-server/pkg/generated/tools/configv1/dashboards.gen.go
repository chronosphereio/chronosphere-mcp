package configv1

import (
	"context"
	"errors"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/dashboard"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools/pkg/params"
	"github.com/chronosphereio/chronosphere-mcp/pkg/ptr"
)

func GetDashboard(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("get_dashboard",
			mcp.WithDescription("Get dashboards resource"),

			mcp.WithString("slug",
				mcp.Description("Slug of the dashboard, as list_dashboards returns it."),
				mcp.Required(),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			slug, err := params.String(request, "slug", true, "")
			if err != nil {
				return nil, err
			}

			queryParams := &dashboard.ReadDashboardParams{
				Context: ctx,

				Slug: slug,
			}

			resp, err := api.Dashboard.ReadDashboard(queryParams)
			if err != nil {
				var notFound *dashboard.ReadDashboardNotFound
				if errors.As(err, &notFound) {
					return nil, fmt.Errorf("failed to call ReadDashboard: %s\nNo dashboard has slug %q. Use list_dashboards to find the slug.", err, slug)
				}
				return nil, fmt.Errorf("failed to call ReadDashboard: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}

func ListDashboards(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("list_dashboards",
			mcp.WithDescription("List dashboards resources"),

			params.WithStringArray("collection_slugs",
				mcp.Description("Filters results by collection_slug, where any Dashboard with a matching collection_slug in the given list (and matches all other filters) will be returned."),
			),

			mcp.WithBoolean("include_dashboard_json",
				mcp.Description("Optional. Flag to populate the `dashboard_json` field of the returned dashboards. By default, `dashboard_json` is empty."),
			),

			params.WithStringArray("names",
				mcp.Description("Filters results by name, where any Dashboard with a matching name in the given list (and matches all other filters) will be returned."),
			),

			mcp.WithNumber("page_max_size",
				mcp.Description("Sets the preferred number of items to return per page. If set to `0`, the server will use its default value. Regardless of the value specified, clients must never assume how many items will be returned."),
			),

			mcp.WithString("page_token",
				mcp.Description("An opaque page token that identifies which page the client should request. An empty value indicates the first page."),
			),

			params.WithStringArray("slugs",
				mcp.Description("Filters results by slug, where any Dashboard with a matching slug in the given list (and matches all other filters) will be returned."),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			collectionSlugs, err := params.StringArray(request, "collection_slugs", false, nil)
			if err != nil {
				return nil, err
			}

			includeDashboardJson, err := params.Bool(request, "include_dashboard_json", false, false)
			if err != nil {
				return nil, err
			}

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

			queryParams := &dashboard.ListDashboardsParams{
				Context: ctx,

				CollectionSlugs: collectionSlugs,

				IncludeDashboardJSON: ptr.To(includeDashboardJson),

				Names: names,

				PageMaxSize: ptr.To(int64(pageMaxSize)),

				PageToken: &pageToken,

				Slugs: slugs,
			}

			resp, err := api.Dashboard.ListDashboards(queryParams)
			if err != nil {
				return nil, fmt.Errorf("failed to call ListDashboards: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}
