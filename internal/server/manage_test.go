package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testBookmark = `{"id":7,"url":"https://go.dev","title":"Go","description":"","notes":"my note","is_archived":true,"unread":true,"shared":false,"tag_names":["dev"]}`

// TestManagementTools checks the request each tool sends to Linkding and the text it returns.
func TestManagementTools(t *testing.T) {
	const (
		list    = `{"count":1,"next":null,"results":[` + testBookmark + `]}`
		bundles = `{"count":1,"next":null,"results":[{"id":3,"name":"Work","search":"","any_tags":"job","all_tags":"","excluded_tags":""}]}`
	)

	id := map[string]any{"id": 7}

	tests := []struct {
		name        string
		tool        string
		args        map[string]any
		status      int
		response    string
		wantRequest string
		wantText    string
		wantError   bool
	}{
		{"search filters", "search_bookmarks",
			map[string]any{"archived": true, "bundle_id": 3, "added_since": "2025-01-01T00:00:00Z", "modified_since": "2025-02-01T00:00:00Z"}, 200, list,
			"GET /api/bookmarks/archived/?added_since=2025-01-01T00%3A00%3A00Z&bundle=3&limit=20&modified_since=2025-02-01T00%3A00%3A00Z ", "ID: 7", false},
		{"get", "get_bookmark", id, 200, testBookmark,
			"GET /api/bookmarks/7/ ", "• **Go**\n  ID: 7\n  URL: https://go.dev\n  Notes: my note\n  Tags: [dev]\n  State: archived, unread\n", false},
		{"get unknown", "get_bookmark", id, 404, `{"detail":"Not found."}`,
			"GET /api/bookmarks/7/ ", "status 404: {\"detail\":\"Not found.\"}", true},
		{"get invalid id", "get_bookmark", map[string]any{"id": 0}, 200, "", "", "id must be a positive number", true},
		{"check existing", "check_url", map[string]any{"url": "https://go.dev/?a=1&b=2"}, 200, `{"bookmark":` + testBookmark + `,"metadata":{"title":null,"description":null},"auto_tags":[]}`,
			"GET /api/bookmarks/check/?url=https%3A%2F%2Fgo.dev%2F%3Fa%3D1%26b%3D2 ", "Already bookmarked:", false},
		{"check new", "check_url", map[string]any{"url": "https://go.dev"}, 200, `{"bookmark":null,"metadata":{"title":"Go","description":null},"auto_tags":["dev"]}`,
			"GET /api/bookmarks/check/?url=https%3A%2F%2Fgo.dev ", "Not bookmarked yet\n  Website title: Go\n  Automatic tags: [dev]\n", false},
		{"create with state", "create_bookmark", map[string]any{"url": "https://go.dev", "notes": "n", "unread": true, "shared": true, "archived": true}, 201, testBookmark,
			`POST /api/bookmarks/ {"url":"https://go.dev","notes":"n","unread":true,"shared":true,"is_archived":true}`, "created successfully", false},
		{"update sends only given fields", "update_bookmark", map[string]any{"id": 7, "title": "New"}, 200, testBookmark,
			`PATCH /api/bookmarks/7/ {"title":"New"}`, "Bookmark updated:", false},
		{"update can clear values", "update_bookmark", map[string]any{"id": 7, "notes": "", "tags": []string{}, "unread": false}, 200, testBookmark,
			`PATCH /api/bookmarks/7/ {"notes":"","tag_names":[],"unread":false}`, "Bookmark updated:", false},
		{"update without fields", "update_bookmark", id, 200, "", "", "no fields to update", true},
		{"update duplicate url", "update_bookmark", map[string]any{"id": 7, "url": "https://x.dev"}, 400, `{"url":["A bookmark with this URL already exists."]}`,
			`PATCH /api/bookmarks/7/ {"url":"https://x.dev"}`, "already exists", true},
		{"archive", "archive_bookmark", id, 204, "", "POST /api/bookmarks/7/archive/ ", "Bookmark 7 archived", false},
		{"unarchive", "unarchive_bookmark", id, 204, "", "POST /api/bookmarks/7/unarchive/ ", "Bookmark 7 unarchived", false},
		{"delete", "delete_bookmark", id, 204, "", "DELETE /api/bookmarks/7/ ", "Bookmark 7 deleted", false},
		{"delete unknown", "delete_bookmark", id, 404, "", "DELETE /api/bookmarks/7/ ", "failed to delete bookmark", true},
		{"create tag", "create_tag", map[string]any{"name": "dev"}, 201, `{"id":5,"name":"dev"}`, `POST /api/tags/ {"name":"dev"}`, "dev (ID: 5)", false},
		{"delete tag", "delete_tag", id, 204, "", "DELETE /api/tags/7/ ", "Tag 7 deleted", false},
		{"bundles", "get_bundles", nil, 200, bundles, "GET /api/bundles/?limit=50 ", "• Work (ID: 3)\n  Any tags: job\n", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var request string

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				request = r.Method + " " + r.URL.RequestURI() + " " + string(body)

				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.response)
			}))
			defer srv.Close()

			text, result := callTool(t, connectTo(t, srv.URL, testAPIToken), tt.tool, tt.args)

			if request != tt.wantRequest {
				t.Errorf("got request %q, want %q", request, tt.wantRequest)
			}

			if result.IsError != tt.wantError || !strings.Contains(text, tt.wantText) {
				t.Errorf("got %q (error: %v), want %q (error: %v)", text, result.IsError, tt.wantText, tt.wantError)
			}
		})
	}
}

func TestToolAnnotations(t *testing.T) {
	tools, err := connect(t, testAPIToken).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, tool := range tools.Tools {
		wantReadOnly := strings.HasPrefix(tool.Name, "get_") || strings.HasPrefix(tool.Name, "search_") || strings.HasPrefix(tool.Name, "check_")
		if gotReadOnly := tool.Annotations != nil && tool.Annotations.ReadOnlyHint; gotReadOnly != wantReadOnly {
			t.Errorf("%s: got read-only %v, want %v", tool.Name, gotReadOnly, wantReadOnly)
		}
	}
}
