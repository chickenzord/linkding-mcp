package linkding

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// maxErrorBody limits how much of an error response is included in the error message.
const maxErrorBody = 500

// ListBookmarksOptions filters and paginates the bookmark list. Zero values are ignored.
type ListBookmarksOptions struct {
	Query         string // Search query, same syntax as in the UI
	Limit         int    // Maximum number of bookmarks to return
	Offset        int    // Number of bookmarks to skip
	Archived      bool   // List archived instead of active bookmarks
	BundleID      int    // Only bookmarks matched by this bundle
	AddedSince    string // Only bookmarks added after this ISO 8601 date
	ModifiedSince string // Only bookmarks modified after this ISO 8601 date
}

// PatchBookmarkRequest represents a partial update. Fields that are nil are left unchanged.
type PatchBookmarkRequest struct {
	URL         *string   `json:"url,omitempty"`
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty"`
	Notes       *string   `json:"notes,omitempty"`
	TagNames    *[]string `json:"tag_names,omitempty"` // Replaces all tags, an empty list removes them
	Unread      *bool     `json:"unread,omitempty"`
	Shared      *bool     `json:"shared,omitempty"`
}

// CheckResponse represents the response from the bookmark check API endpoint.
type CheckResponse struct {
	Bookmark *Bookmark `json:"bookmark"` // Existing bookmark, nil if the URL is not bookmarked
	Metadata struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"metadata"` // Metadata scraped from the website
	AutoTags []string `json:"auto_tags"` // Tags that would be added automatically
}

// Bundle represents a bundle (saved search) from the Linkding API.
type Bundle struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Search       string `json:"search"`
	AnyTags      string `json:"any_tags"`
	AllTags      string `json:"all_tags"`
	ExcludedTags string `json:"excluded_tags"`
}

// BundleResponse represents the response from the bundles list API endpoint.
type BundleResponse struct {
	Count   int      `json:"count"`
	Next    *string  `json:"next"`
	Results []Bundle `json:"results"`
}

// call sends a request, checks the status, and decodes the response into out unless it is nil.
func (c *Client) call(ctx context.Context, method, endpoint string, body any, wantStatus int, out any) error {
	resp, err := c.makeRequest(ctx, method, endpoint, body)
	if err != nil {
		return err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != wantStatus {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))

		return fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}

	if out == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

func pageParams(limit, offset int) url.Values {
	params := url.Values{}

	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}

	return params
}

// ListBookmarks retrieves active or archived bookmarks matching the given options.
func (c *Client) ListBookmarks(ctx context.Context, opts ListBookmarksOptions) (*BookmarkResponse, error) {
	endpoint := "/api/bookmarks/"
	if opts.Archived {
		endpoint = "/api/bookmarks/archived/"
	}

	params := pageParams(opts.Limit, opts.Offset)

	if opts.Query != "" {
		params.Set("q", opts.Query)
	}

	if opts.BundleID > 0 {
		params.Set("bundle", strconv.Itoa(opts.BundleID))
	}

	if opts.AddedSince != "" {
		params.Set("added_since", opts.AddedSince)
	}

	if opts.ModifiedSince != "" {
		params.Set("modified_since", opts.ModifiedSince)
	}

	var bookmarks BookmarkResponse
	if err := c.call(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil, http.StatusOK, &bookmarks); err != nil {
		return nil, err
	}

	return &bookmarks, nil
}

// GetBookmark retrieves a single bookmark.
func (c *Client) GetBookmark(ctx context.Context, id int) (*Bookmark, error) {
	var bookmark Bookmark
	if err := c.call(ctx, http.MethodGet, fmt.Sprintf("/api/bookmarks/%d/", id), nil, http.StatusOK, &bookmark); err != nil {
		return nil, err
	}

	return &bookmark, nil
}

// CheckURL looks up whether a URL is already bookmarked and scrapes its metadata.
func (c *Client) CheckURL(ctx context.Context, bookmarkURL string) (*CheckResponse, error) {
	params := url.Values{"url": {bookmarkURL}}

	var check CheckResponse
	if err := c.call(ctx, http.MethodGet, "/api/bookmarks/check/?"+params.Encode(), nil, http.StatusOK, &check); err != nil {
		return nil, err
	}

	return &check, nil
}

// PatchBookmark updates only the provided fields of a bookmark.
func (c *Client) PatchBookmark(ctx context.Context, id int, req PatchBookmarkRequest) (*Bookmark, error) {
	var bookmark Bookmark
	if err := c.call(ctx, http.MethodPatch, fmt.Sprintf("/api/bookmarks/%d/", id), req, http.StatusOK, &bookmark); err != nil {
		return nil, err
	}

	return &bookmark, nil
}

// CreateTag creates a tag, or returns the existing one with the same name.
func (c *Client) CreateTag(ctx context.Context, name string) (*Tag, error) {
	var tag Tag
	if err := c.call(ctx, http.MethodPost, "/api/tags/", CreateTagRequest{Name: name}, http.StatusCreated, &tag); err != nil {
		return nil, err
	}

	return &tag, nil
}

// DeleteTag permanently deletes a tag and removes it from all bookmarks.
func (c *Client) DeleteTag(ctx context.Context, id int) error {
	return c.call(ctx, http.MethodDelete, fmt.Sprintf("/api/tags/%d/", id), nil, http.StatusNoContent, nil)
}

// GetBundles retrieves bundles.
func (c *Client) GetBundles(ctx context.Context, limit, offset int) (*BundleResponse, error) {
	var bundles BundleResponse
	if err := c.call(ctx, http.MethodGet, "/api/bundles/?"+pageParams(limit, offset).Encode(), nil, http.StatusOK, &bundles); err != nil {
		return nil, err
	}

	return &bundles, nil
}
