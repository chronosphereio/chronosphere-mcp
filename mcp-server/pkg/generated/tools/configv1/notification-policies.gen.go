package configv1

import (
	"context"
	"errors"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/notification_policy"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools/pkg/params"
	"github.com/chronosphereio/chronosphere-mcp/pkg/ptr"
)

func GetNotificationPolicy(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("get_notification_policy",
			mcp.WithDescription("Get notification-policies resource"),

			mcp.WithString("slug",
				mcp.Description("Slug of the notification policy, as list_notification_policies returns it."),
				mcp.Required(),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			slug, err := params.String(request, "slug", true, "")
			if err != nil {
				return nil, err
			}

			queryParams := &notification_policy.ReadNotificationPolicyParams{
				Context: ctx,

				Slug: slug,
			}

			resp, err := api.NotificationPolicy.ReadNotificationPolicy(queryParams)
			if err != nil {
				var notFound *notification_policy.ReadNotificationPolicyNotFound
				if errors.As(err, &notFound) {
					return nil, fmt.Errorf("failed to call ReadNotificationPolicy: %s\nNo notification policy has slug %q. Use list_notification_policies to find the slug.", err, slug)
				}
				return nil, fmt.Errorf("failed to call ReadNotificationPolicy: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}

func ListNotificationPolicies(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("list_notification_policies",
			mcp.WithDescription("List notification-policies resources"),

			params.WithStringArray("bucket_slugs",
				mcp.Description("Filters results by bucket_slug, where any NotificationPolicy with a matching bucket_slug in the given list (and matches all other filters) will be returned."),
			),

			params.WithStringArray("names",
				mcp.Description("Filters results by name, where any NotificationPolicy with a matching name in the given list (and matches all other filters) will be returned."),
			),

			mcp.WithNumber("page_max_size",
				mcp.Description("Sets the preferred number of items to return per page. If set to `0`, the server will use its default value. Regardless of the value specified, clients must never assume how many items will be returned."),
			),

			mcp.WithString("page_token",
				mcp.Description("An opaque page token that identifies which page the client should request. An empty value indicates the first page."),
			),

			params.WithStringArray("slugs",
				mcp.Description("Filters results by slug, where any NotificationPolicy with a matching slug in the given list (and matches all other filters) will be returned."),
			),

			params.WithStringArray("team_slugs",
				mcp.Description("Filters results by team_slug, where any NotificationPolicy with a matching team_slug in the given list (and matches all other filters) will be returned."),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			bucketSlugs, err := params.StringArray(request, "bucket_slugs", false, nil)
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

			teamSlugs, err := params.StringArray(request, "team_slugs", false, nil)
			if err != nil {
				return nil, err
			}

			queryParams := &notification_policy.ListNotificationPoliciesParams{
				Context: ctx,

				BucketSlugs: bucketSlugs,

				Names: names,

				PageMaxSize: ptr.To(int64(pageMaxSize)),

				PageToken: &pageToken,

				Slugs: slugs,

				TeamSlugs: teamSlugs,
			}

			resp, err := api.NotificationPolicy.ListNotificationPolicies(queryParams)
			if err != nil {
				return nil, fmt.Errorf("failed to call ListNotificationPolicies: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}
