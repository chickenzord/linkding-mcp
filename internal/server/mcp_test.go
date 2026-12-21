package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	testAPIToken = "test-api-token"
	testTotal    = 57
	initRequest  = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
)

// newFakeLinkding serves testTotal bookmarks and tags, paginated like Linkding.
func newFakeLinkding(t *testing.T) *httptest.Server {
	t.Helper()

	list := func(item func(i int) map[string]any) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Token "+testAPIToken {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

			total := testTotal
			if r.URL.Query().Get("q") == "nothing" {
				total = 0
			}

			results := []map[string]any{}
			for i := offset; i < min(offset+limit, total); i++ {
				results = append(results, item(i))
			}

			page := map[string]any{"count": total, "next": nil, "previous": nil, "results": results}
			if offset+limit < total {
				page["next"] = "http://linkding/next"
			}

			_ = json.NewEncoder(w).Encode(page)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/bookmarks/", list(func(i int) map[string]any {
		return map[string]any{"id": i, "url": fmt.Sprintf("https://example.com/%d", i), "title": fmt.Sprintf("Bookmark %d", i)}
	}))
	mux.HandleFunc("GET /api/tags/", list(func(i int) map[string]any {
		return map[string]any{"id": i, "name": fmt.Sprintf("tag%d", i)}
	}))
	mux.HandleFunc("POST /api/bookmarks/", func(w http.ResponseWriter, r *http.Request) {
		var bookmark map[string]any

		_ = json.NewDecoder(r.Body).Decode(&bookmark)
		bookmark["id"] = 99

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(bookmark)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return srv
}

func connect(t *testing.T, apiToken string) *mcpsdk.ClientSession {
	t.Helper()

	return connectTo(t, newFakeLinkding(t).URL, apiToken)
}

func connectTo(t *testing.T, linkdingURL, apiToken string) *mcpsdk.ClientSession {
	t.Helper()

	ctx := context.Background()
	clientTransport, serverTransport := mcpsdk.NewInMemoryTransports()

	serverSession, err := NewMCP(linkdingURL, apiToken).mcpServer.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	clientSession, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Wait()
	})

	return clientSession
}

func callTool(t *testing.T, session *mcpsdk.ClientSession, name string, args map[string]any) (string, *mcpsdk.CallToolResult) {
	t.Helper()

	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}

	text, ok := result.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("unexpected content type %T", result.Content[0])
	}

	return text.Text, result
}

func TestPagination(t *testing.T) {
	session := connect(t, testAPIToken)

	tests := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{"bookmarks default page", "search_bookmarks", nil, "Showing bookmarks 1-20 of 57 (more available, use offset=20 for the next page):"},
		{"bookmarks middle page", "search_bookmarks", map[string]any{"limit": 10, "offset": 20}, "Showing bookmarks 21-30 of 57 (more available, use offset=30 for the next page):"},
		{"bookmarks last page", "search_bookmarks", map[string]any{"offset": 40}, "Showing bookmarks 41-57 of 57:"},
		{"bookmarks past the end", "search_bookmarks", map[string]any{"offset": 100}, "No bookmarks at offset 100 (57 total)"},
		{"bookmarks no match", "search_bookmarks", map[string]any{"query": "nothing"}, "No bookmarks found"},
		{"bookmarks negative values", "search_bookmarks", map[string]any{"limit": -1, "offset": -5}, "Showing bookmarks 1-20 of 57 (more"},
		{"tags default page", "get_tags", nil, "Showing tags 1-50 of 57 (more available, use offset=50 for the next page):"},
		{"tags last page", "get_tags", map[string]any{"offset": 50}, "Showing tags 51-57 of 57:"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, result := callTool(t, session, tt.tool, tt.args)
			if result.IsError || !strings.HasPrefix(text, tt.want) {
				t.Errorf("got %q (error: %v), want prefix %q", text, result.IsError, tt.want)
			}
		})
	}
}

func TestCreateBookmark(t *testing.T) {
	text, result := callTool(t, connect(t, testAPIToken), "create_bookmark", map[string]any{
		"url": "https://go.dev", "title": "Go", "tags": []string{"dev"},
	})

	if result.IsError || !strings.Contains(text, "https://go.dev") || !strings.Contains(text, "[dev]") {
		t.Errorf("unexpected result %q (error: %v)", text, result.IsError)
	}
}

func TestLinkdingErrorIsReportedAsToolError(t *testing.T) {
	text, result := callTool(t, connect(t, "wrong"), "search_bookmarks", nil)
	if !result.IsError || !strings.Contains(text, "status 401") {
		t.Errorf("got %q (error: %v), want tool error with status 401", text, result.IsError)
	}
}

func TestSchemaDescriptions(t *testing.T) {
	tools, err := connect(t, testAPIToken).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(tools.Tools) != 12 {
		t.Errorf("got %d tools, want 12", len(tools.Tools))
	}

	schema, err := json.Marshal(tools.Tools)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(schema), `"description":"description:`) {
		t.Errorf("schema contains raw tag syntax: %s", schema)
	}

	if !strings.Contains(string(schema), `"description":"Search query"`) {
		t.Errorf("schema lacks the query description: %s", schema)
	}
}

func TestHTTPHandler(t *testing.T) {
	tests := []struct {
		name          string
		authToken     string
		authorization string
		contentType   string
		origin        string
		want          int
	}{
		{"no token configured", "", "", "application/json", "", http.StatusOK},
		{"valid token", "secret", "Bearer secret", "application/json", "", http.StatusOK},
		{"scheme is case-insensitive", "secret", "bearer secret", "application/json", "", http.StatusOK},
		{"missing token", "secret", "", "application/json", "", http.StatusUnauthorized},
		{"wrong token", "secret", "Bearer nope", "application/json", "", http.StatusUnauthorized},
		{"wrong scheme", "secret", "Basic secret", "application/json", "", http.StatusUnauthorized},
		{"empty bearer", "secret", "Bearer ", "application/json", "", http.StatusUnauthorized},
		{"cross-site origin", "", "", "application/json", "https://evil.example", http.StatusForbidden},
		{"form content type", "", "", "text/plain", "", http.StatusUnsupportedMediaType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(NewMCP("http://linkding.invalid", testAPIToken).httpHandler(tt.authToken))
			defer srv.Close()

			req, err := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader(initRequest))
			if err != nil {
				t.Fatal(err)
			}

			req.Header.Set("Content-Type", tt.contentType)
			req.Header.Set("Accept", "application/json, text/event-stream")

			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}

			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}

			defer func() {
				_ = resp.Body.Close()
			}()

			if resp.StatusCode != tt.want {
				t.Errorf("got status %d, want %d", resp.StatusCode, tt.want)
			}

			if tt.want == http.StatusUnauthorized && resp.Header.Get("WWW-Authenticate") != "Bearer" {
				t.Error("missing WWW-Authenticate header")
			}
		})
	}
}
