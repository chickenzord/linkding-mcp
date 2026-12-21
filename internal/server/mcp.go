package server

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/chickenzord/linkding-mcp/internal/version"
	"github.com/chickenzord/linkding-mcp/pkg/linkding"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCPServer wraps the MCP SDK server
type MCPServer struct {
	linkdingClient *linkding.Client
	mcpServer      *mcpsdk.Server
}

// RunHTTP serves MCP over streamable HTTP. If authToken is not empty, clients
// must send it as a bearer token.
func (s *MCPServer) RunHTTP(ctx context.Context, bindAddress, authToken string) error {
	return http.ListenAndServe(bindAddress, s.httpHandler(authToken))
}

func (s *MCPServer) httpHandler(authToken string) http.Handler {
	mcpHandler := mcpsdk.NewStreamableHTTPHandler(func(r *http.Request) *mcpsdk.Server {
		return s.mcpServer
	}, nil)

	return requireBearerToken(authToken, mcpHandler)
}

func (s *MCPServer) RunStdio(ctx context.Context) error {
	return s.mcpServer.Run(ctx, &mcpsdk.StdioTransport{})
}

func (s *MCPServer) handleSearchBookmarks(ctx context.Context, req *mcpsdk.CallToolRequest, args SearchBookmarksArgs) (*mcpsdk.CallToolResult, any, error) {
	limit := args.Limit
	if limit <= 0 {
		limit = 20
	}

	offset := max(args.Offset, 0)

	bookmarks, err := s.linkdingClient.ListBookmarks(ctx, linkding.ListBookmarksOptions{
		Query:         args.Query,
		Limit:         limit,
		Offset:        offset,
		Archived:      args.Archived,
		BundleID:      args.BundleID,
		AddedSince:    args.AddedSince,
		ModifiedSince: args.ModifiedSince,
	})
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{
					Text: fmt.Sprintf("Failed to search bookmarks: %v", err),
				},
			},
			IsError: true,
		}, nil, nil
	}

	result := pageSummary("bookmarks", offset, len(bookmarks.Results), bookmarks.Count, bookmarks.Next != nil)
	for _, bookmark := range bookmarks.Results {
		result += formatBookmark(&bookmark) + "\n"
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{
				Text: result,
			},
		},
	}, nil, nil
}

func (s *MCPServer) handleCreateBookmark(ctx context.Context, req *mcpsdk.CallToolRequest, args CreateBookmarkArgs) (*mcpsdk.CallToolResult, BookmarkResult, error) {
	if args.URL == "" {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{
					Text: "URL is required",
				},
			},
			IsError: true,
		}, BookmarkResult{}, nil
	}

	createReq := linkding.CreateBookmarkRequest{
		URL:         args.URL,
		Title:       args.Title,
		Description: args.Description,
		TagNames:    args.Tags,
		Notes:       args.Notes,
		Unread:      args.Unread,
		Shared:      args.Shared,
		IsArchived:  args.Archived,
	}

	bookmark, err := s.linkdingClient.CreateBookmark(ctx, createReq)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{
					Text: fmt.Sprintf("Failed to create bookmark: %v", err),
				},
			},
			IsError: true,
		}, BookmarkResult{}, nil
	}

	result := fmt.Sprintf("✅ Bookmark created successfully!\n\n• **%s**\n  URL: %s\n  ID: %d",
		bookmark.Title, bookmark.URL, bookmark.ID)

	if bookmark.Description != "" {
		result += fmt.Sprintf("\n  Description: %s", bookmark.Description)
	}

	if len(bookmark.TagNames) > 0 {
		result += fmt.Sprintf("\n  Tags: %v", bookmark.TagNames)
	}

	bookmarkResult := BookmarkResult{
		ID:          bookmark.ID,
		URL:         bookmark.URL,
		Title:       bookmark.Title,
		Description: bookmark.Description,
		Tags:        bookmark.TagNames,
		Success:     true,
		Message:     "Bookmark created successfully",
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{
				Text: result,
			},
		},
	}, bookmarkResult, nil
}

func (s *MCPServer) handleGetTags(ctx context.Context, req *mcpsdk.CallToolRequest, args GetTagsArgs) (*mcpsdk.CallToolResult, any, error) {
	limit := args.Limit
	if limit <= 0 {
		limit = 50
	}

	offset := max(args.Offset, 0)

	tags, err := s.linkdingClient.GetTags(ctx, limit, offset)
	if err != nil {
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{
				&mcpsdk.TextContent{
					Text: fmt.Sprintf("Failed to get tags: %v", err),
				},
			},
			IsError: true,
		}, nil, nil
	}

	result := pageSummary("tags", offset, len(tags.Results), tags.Count, tags.Next != nil)
	for _, tag := range tags.Results {
		result += fmt.Sprintf("• %s (ID: %s)\n", tag.Name, strconv.Itoa(tag.ID))
	}

	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{
			&mcpsdk.TextContent{
				Text: result,
			},
		},
	}, nil, nil
}

// pageSummary describes which part of the total result set a page covers, so that
// the model knows whether there is more to fetch.
func pageSummary(kind string, offset, shown, total int, hasMore bool) string {
	if shown == 0 {
		if total > 0 {
			return fmt.Sprintf("No %s at offset %d (%d total)\n", kind, offset, total)
		}

		return fmt.Sprintf("No %s found\n", kind)
	}

	summary := fmt.Sprintf("Showing %s %d-%d of %d", kind, offset+1, offset+shown, total)
	if hasMore {
		summary += fmt.Sprintf(" (more available, use offset=%d for the next page)", offset+shown)
	}

	return summary + ":\n\n"
}

// NewMCP creates a new MCP server using the official MCP Go SDK
func NewMCP(linkdingURL, apiToken string) *MCPServer {
	s := &MCPServer{
		linkdingClient: linkding.NewClient(linkdingURL, apiToken),
	}

	// Create MCP server with implementation info
	versionInfo := version.Get()
	mcpServer := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "linkding-mcp",
		Version: versionInfo.Version,
		Title:   "Linkding MCP Server",
	}, nil)

	// Add search_bookmarks tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "search_bookmarks",
		Annotations: readOnly,
		Description: "Search bookmarks in Linkding. Results are paginated, use offset to get further pages.",
	}, s.handleSearchBookmarks)

	// Add create_bookmark tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "create_bookmark",
		Description: "Create a new bookmark in Linkding. If the URL is already bookmarked, the existing bookmark is updated instead, use check_url to find out beforehand.",
	}, s.handleCreateBookmark)

	// Add get_tags tool
	mcpsdk.AddTool(mcpServer, &mcpsdk.Tool{
		Name:        "get_tags",
		Annotations: readOnly,
		Description: "Get tags from Linkding. Results are paginated, use offset to get further pages.",
	}, s.handleGetTags)

	s.addManagementTools(mcpServer)

	s.mcpServer = mcpServer

	return s
}
