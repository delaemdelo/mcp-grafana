// Package dd contains DelaemDelo-specific tools added by the fork.
// They are registered directly on the MCP server, outside the upstream
// tool catalog, so merging upstream changes stays conflict-free.
package dd

import (
	"context"
	_ "embed"

	mcpgrafana "github.com/grafana/mcp-grafana/v2"
)

//go:embed USAGE.md
var usageMD string

func getUsageGuide(ctx context.Context, _ struct{}) (string, error) {
	return usageMD, nil
}

// GetUsageGuide returns fork-specific usage guidance for agents.
var GetUsageGuide = mcpgrafana.MustTool(
	"get_usage_guide",
	"Returns the DelaemDelo fork usage guide: when to use Grafana tools vs GitBox, write discipline, and fork-specific behaviour. Call it when unsure about fork-specific rules.",
	getUsageGuide,
	mcpgrafana.WithTitleAnnotation("Get DelaemDelo usage guide"),
	mcpgrafana.WithIdempotentHintAnnotation(true),
	mcpgrafana.WithReadOnlyHintAnnotation(true),
	mcpgrafana.WithDestructiveHintAnnotation(false),
	mcpgrafana.WithOpenWorldHintAnnotation(false),
).NotOrgScoped()
