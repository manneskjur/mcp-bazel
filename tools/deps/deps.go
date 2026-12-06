package deps

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/manneskjur/mcp-bazel/bazel"
	"github.com/mark3labs/mcp-go/mcp"
)

// Tool defines the MCP tool for finding dependencies of a Bazel target.
var Tool = mcp.NewTool("deps",
	mcp.WithDescription("Finds the dependencies of a given Bazel target."),
	mcp.WithString("target",
		mcp.Required(),
		mcp.Description("The Bazel target to find dependencies for (e.g., //foo:bar)."),
	),
	mcp.WithString("project_path",
		mcp.Required(),
		mcp.Description("Where MODULE.bazel or WORKSPACE is located."),
	),
	mcp.WithNumber("depth",
		mcp.Description("The maximum depth for dependency search (default: 1 for direct deps). Must be non-negative."),
		mcp.DefaultNumber(1),
	),
)

// Handler implements the logic for the deps tool.
func Handler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if err := bazel.CheckArguments(request.GetArguments(), Tool.InputSchema.Properties); err != nil {
		return nil, err
	}

	// Extract Arguments
	target, err := request.RequireString("target")
	if err != nil {
		return nil, err
	}
	if target == "" {
		return nil, errors.New("target cannot be empty")
	}

	projectPath, err := request.RequireString("project_path")
	if err != nil {
		return nil, err
	}
	if projectPath == "" {
		return nil, errors.New("project_path cannot be empty")
	}
	if err := bazel.ValidateProjectPath(projectPath); err != nil {
		return nil, err
	}

	// Extract depth, defaulting to 1
	depth := request.GetInt("depth", 1)

	// Validate depth
	if depth < 0 {
		return nil, fmt.Errorf("depth argument cannot be negative, got %d", depth)
	}

	// Execute Logic
	queryExpr := fmt.Sprintf("deps('%s', %d)", target, depth)
	queryArgs := []string{"query", queryExpr, "--output", "label"}

	log.Printf("Executing bazel command with args: %v in directory: [%s]", queryArgs, projectPath)

	output, err := bazel.ExecuteCommand(ctx, projectPath, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute bazel query for dependencies of target %q with depth %d: %w", target, depth, err)
	}

	// Return the list of dependency targets (one per line).
	return mcp.NewToolResultText(output), nil
}
