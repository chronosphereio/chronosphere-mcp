package configv1

import (
	"context"
	"errors"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"go.uber.org/zap"

	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1"
	"github.com/chronosphereio/chronosphere-mcp/generated/configv1/configv1/recording_rule"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools"
	"github.com/chronosphereio/chronosphere-mcp/mcp-server/pkg/tools/pkg/params"
	"github.com/chronosphereio/chronosphere-mcp/pkg/ptr"
)

func GetRecordingRule(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("get_recording_rule",
			mcp.WithDescription("Get recording-rules resource"),

			mcp.WithString("slug",
				mcp.Description("Slug of the recording rule, as list_recording_rules returns it."),
				mcp.Required(),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			slug, err := params.String(request, "slug", true, "")
			if err != nil {
				return nil, err
			}

			queryParams := &recording_rule.ReadRecordingRuleParams{
				Context: ctx,

				Slug: slug,
			}

			resp, err := api.RecordingRule.ReadRecordingRule(queryParams)
			if err != nil {
				var notFound *recording_rule.ReadRecordingRuleNotFound
				if errors.As(err, &notFound) {
					return nil, fmt.Errorf("failed to call ReadRecordingRule: %s\nNo recording rule has slug %q. Use list_recording_rules to find the slug.", err, slug)
				}
				return nil, fmt.Errorf("failed to call ReadRecordingRule: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}

func ListRecordingRules(api *configv1.ConfigV1API, logger *zap.Logger) tools.MCPTool {
	return tools.MCPTool{
		Metadata: tools.NewMetadata("list_recording_rules",
			mcp.WithDescription("List recording-rules resources"),

			params.WithStringArray("bucket_slugs",
				mcp.Description("The execution_groups filter cannot be used when a bucket_slug filter is provided."),
			),

			params.WithStringArray("execution_groups",
				mcp.Description("The bucket_slugs filter cannot be used when an execution_group filter is provided."),
			),

			params.WithStringArray("names",
				mcp.Description("Filters results by name, where any RecordingRule with a matching name in the given list (and matches all other filters) will be returned."),
			),

			mcp.WithNumber("page_max_size",
				mcp.Description("Sets the preferred number of items to return per page. If set to `0`, the server will use its default value. Regardless of the value specified, clients must never assume how many items will be returned."),
			),

			mcp.WithString("page_token",
				mcp.Description("An opaque page token that identifies which page the client should request. An empty value indicates the first page."),
			),

			params.WithStringArray("slugs",
				mcp.Description("Filters results by slug, where any RecordingRule with a matching slug in the given list (and matches all other filters) will be returned."),
			),
		),
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*tools.Result, error) {
			bucketSlugs, err := params.StringArray(request, "bucket_slugs", false, nil)
			if err != nil {
				return nil, err
			}

			executionGroups, err := params.StringArray(request, "execution_groups", false, nil)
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

			queryParams := &recording_rule.ListRecordingRulesParams{
				Context: ctx,

				BucketSlugs: bucketSlugs,

				ExecutionGroups: executionGroups,

				Names: names,

				PageMaxSize: ptr.To(int64(pageMaxSize)),

				PageToken: &pageToken,

				Slugs: slugs,
			}

			resp, err := api.RecordingRule.ListRecordingRules(queryParams)
			if err != nil {
				return nil, fmt.Errorf("failed to call ListRecordingRules: %s", err)
			}
			return &tools.Result{
				JSONContent: resp,
			}, nil
		},
	}
}
