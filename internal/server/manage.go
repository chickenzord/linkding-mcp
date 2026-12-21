package server

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/chickenzord/linkding-mcp/pkg/linkding"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	isFalse = false

	// Annotations let clients decide which tools need a confirmation by the user.
	readOnly    = &mcpsdk.ToolAnnotations{ReadOnlyHint: true}
	additive    = &mcpsdk.ToolAnnotations{DestructiveHint: &isFalse, IdempotentHint: true}
	destructive = &mcpsdk.ToolAnnotations{IdempotentHint: true} // destructive is the default

	errInvalidID = errors.New("id must be a positive number")
)

func (s *MCPServer) addManagementTools(mcpServer *mcpsdk.Server) {
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_bookmark",
		Annotations: readOnly,
		Description: "Get a single bookmark from Linkding by its ID",
	}, s.handleGetBookmark)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "check_url",
		Annotations: readOnly,
		Description: "Check whether a URL is already bookmarked in Linkding. Also returns website metadata and tags that would be added automatically.",
	}, s.handleCheckURL)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "update_bookmark",
		Annotations: destructive,
		Description: "Update a bookmark in Linkding. Fields that are not provided are left unchanged.",
	}, s.handleUpdateBookmark)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "archive_bookmark",
		Annotations: additive,
		Description: "Move a bookmark to the archive in Linkding. Can be undone with unarchive_bookmark.",
	}, s.handleArchiveBookmark)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "unarchive_bookmark",
		Annotations: additive,
		Description: "Move a bookmark from the archive back to the active bookmarks in Linkding",
	}, s.handleUnarchiveBookmark)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "delete_bookmark",
		Annotations: destructive,
		Description: "Permanently delete a bookmark from Linkding. Cannot be undone, prefer archive_bookmark unless the user explicitly asks to delete.",
	}, s.handleDeleteBookmark)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "create_tag",
		Annotations: additive,
		Description: "Create a tag in Linkding. Not needed before tagging a bookmark, missing tags are created automatically.",
	}, s.handleCreateTag)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "delete_tag",
		Annotations: destructive,
		Description: "Permanently delete a tag from Linkding and remove it from all bookmarks. Cannot be undone.",
	}, s.handleDeleteTag)

	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_bundles",
		Annotations: readOnly,
		Description: "Get bundles (saved searches) from Linkding, to be used as bundle_id in search_bookmarks",
	}, s.handleGetBundles)
}

func (s *MCPServer) handleGetBookmark(ctx context.Context, _ *mcpsdk.CallToolRequest, args IDArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.ID <= 0 {
		return nil, nil, errInvalidID
	}

	bookmark, err := s.linkdingClient.GetBookmark(ctx, args.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get bookmark: %w", err)
	}

	return textResult(formatBookmark(bookmark)), nil, nil
}

func (s *MCPServer) handleCheckURL(ctx context.Context, _ *mcpsdk.CallToolRequest, args CheckURLArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.URL == "" {
		return nil, nil, errors.New("url is required")
	}

	check, err := s.linkdingClient.CheckURL(ctx, args.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to check URL: %w", err)
	}

	if check.Bookmark != nil {
		return textResult("Already bookmarked:\n\n" + formatBookmark(check.Bookmark)), nil, nil
	}

	result := "Not bookmarked yet\n"
	if check.Metadata.Title != "" {
		result += fmt.Sprintf("  Website title: %s\n", check.Metadata.Title)
	}

	if check.Metadata.Description != "" {
		result += fmt.Sprintf("  Website description: %s\n", check.Metadata.Description)
	}

	if len(check.AutoTags) > 0 {
		result += fmt.Sprintf("  Automatic tags: %v\n", check.AutoTags)
	}

	return textResult(result), nil, nil
}

func (s *MCPServer) handleUpdateBookmark(ctx context.Context, _ *mcpsdk.CallToolRequest, args UpdateBookmarkArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.ID <= 0 {
		return nil, nil, errInvalidID
	}

	req := linkding.PatchBookmarkRequest{
		URL:         args.URL,
		Title:       args.Title,
		Description: args.Description,
		Notes:       args.Notes,
		Unread:      args.Unread,
		Shared:      args.Shared,
	}

	if args.Tags != nil {
		req.TagNames = &args.Tags
	}

	if req == (linkding.PatchBookmarkRequest{}) {
		return nil, nil, errors.New("no fields to update")
	}

	bookmark, err := s.linkdingClient.PatchBookmark(ctx, args.ID, req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to update bookmark: %w", err)
	}

	return textResult("Bookmark updated:\n\n" + formatBookmark(bookmark)), nil, nil
}

func (s *MCPServer) handleArchiveBookmark(ctx context.Context, _ *mcpsdk.CallToolRequest, args IDArgs) (*mcpsdk.CallToolResult, any, error) {
	return actOnID(ctx, args.ID, "archive bookmark", "Bookmark %d archived", s.linkdingClient.ArchiveBookmark)
}

func (s *MCPServer) handleUnarchiveBookmark(ctx context.Context, _ *mcpsdk.CallToolRequest, args IDArgs) (*mcpsdk.CallToolResult, any, error) {
	return actOnID(ctx, args.ID, "unarchive bookmark", "Bookmark %d unarchived", s.linkdingClient.UnarchiveBookmark)
}

func (s *MCPServer) handleDeleteBookmark(ctx context.Context, _ *mcpsdk.CallToolRequest, args IDArgs) (*mcpsdk.CallToolResult, any, error) {
	return actOnID(ctx, args.ID, "delete bookmark", "Bookmark %d deleted", s.linkdingClient.DeleteBookmark)
}

func (s *MCPServer) handleDeleteTag(ctx context.Context, _ *mcpsdk.CallToolRequest, args IDArgs) (*mcpsdk.CallToolResult, any, error) {
	return actOnID(ctx, args.ID, "delete tag", "Tag %d deleted", s.linkdingClient.DeleteTag)
}

func (s *MCPServer) handleCreateTag(ctx context.Context, _ *mcpsdk.CallToolRequest, args CreateTagArgs) (*mcpsdk.CallToolResult, any, error) {
	if args.Name == "" {
		return nil, nil, errors.New("name is required")
	}

	tag, err := s.linkdingClient.CreateTag(ctx, args.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create tag: %w", err)
	}

	return textResult(fmt.Sprintf("Tag available: %s (ID: %d)", tag.Name, tag.ID)), nil, nil
}

func (s *MCPServer) handleGetBundles(ctx context.Context, _ *mcpsdk.CallToolRequest, args GetBundlesArgs) (*mcpsdk.CallToolResult, any, error) {
	limit := args.Limit
	if limit <= 0 {
		limit = 50
	}

	offset := max(args.Offset, 0)

	bundles, err := s.linkdingClient.GetBundles(ctx, limit, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get bundles: %w", err)
	}

	result := pageSummary("bundles", offset, len(bundles.Results), bundles.Count, bundles.Next != nil)

	for _, bundle := range bundles.Results {
		result += fmt.Sprintf("• %s (ID: %d)\n", bundle.Name, bundle.ID)

		for _, filter := range []struct{ label, value string }{
			{"Search", bundle.Search},
			{"Any tags", bundle.AnyTags},
			{"All tags", bundle.AllTags},
			{"Excluded tags", bundle.ExcludedTags},
		} {
			if filter.value != "" {
				result += fmt.Sprintf("  %s: %s\n", filter.label, filter.value)
			}
		}
	}

	return textResult(result), nil, nil
}

// actOnID runs an action that takes an ID and returns nothing but an error.
func actOnID(ctx context.Context, id int, action, success string, do func(context.Context, int) error) (*mcpsdk.CallToolResult, any, error) {
	if id <= 0 {
		return nil, nil, errInvalidID
	}

	if err := do(ctx, id); err != nil {
		return nil, nil, fmt.Errorf("failed to %s: %w", action, err)
	}

	return textResult(fmt.Sprintf(success, id)), nil, nil
}

func textResult(text string) *mcpsdk.CallToolResult {
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: text}}}
}

// formatBookmark renders a bookmark as text. It includes the ID because the
// tools that change a bookmark need it.
func formatBookmark(bookmark *linkding.Bookmark) string {
	result := fmt.Sprintf("• **%s**\n  ID: %d\n  URL: %s\n", bookmark.Title, bookmark.ID, bookmark.URL)

	if bookmark.Description != "" {
		result += fmt.Sprintf("  Description: %s\n", bookmark.Description)
	}

	if bookmark.Notes != "" {
		result += fmt.Sprintf("  Notes: %s\n", bookmark.Notes)
	}

	if len(bookmark.TagNames) > 0 {
		result += fmt.Sprintf("  Tags: %v\n", bookmark.TagNames)
	}

	var states []string

	if bookmark.IsArchived {
		states = append(states, "archived")
	}

	if bookmark.Unread {
		states = append(states, "unread")
	}

	if bookmark.Shared {
		states = append(states, "shared")
	}

	if len(states) > 0 {
		result += fmt.Sprintf("  State: %s\n", strings.Join(states, ", "))
	}

	return result
}
