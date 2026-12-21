package server

// GetTagsArgs defines the input structure for get_tags tool
type GetTagsArgs struct {
	Limit  int `json:"limit,omitempty" jsonschema:"Maximum number of tags to return (default: 50)"`
	Offset int `json:"offset,omitempty" jsonschema:"Number of tags to skip, for pagination (default: 0)"`
}

// CreateBookmarkArgs defines the input structure for create_bookmark tool
type CreateBookmarkArgs struct {
	URL         string   `json:"url" jsonschema:"URL to bookmark"`
	Title       string   `json:"title,omitempty" jsonschema:"Bookmark title"`
	Description string   `json:"description,omitempty" jsonschema:"Bookmark description"`
	Tags        []string `json:"tags,omitempty" jsonschema:"List of tags"`
	Notes       string   `json:"notes,omitempty" jsonschema:"Personal notes, supports Markdown"`
	Unread      bool     `json:"unread,omitempty" jsonschema:"Mark the bookmark as unread"`
	Shared      bool     `json:"shared,omitempty" jsonschema:"Share the bookmark with other users"`
	Archived    bool     `json:"archived,omitempty" jsonschema:"Save the bookmark directly to the archive"`
}

// SearchBookmarksArgs defines the input structure for search_bookmarks tool
type SearchBookmarksArgs struct {
	Query  string `json:"query,omitempty" jsonschema:"Search query"`
	Limit  int    `json:"limit,omitempty" jsonschema:"Maximum number of results (default: 20)"`
	Offset int    `json:"offset,omitempty" jsonschema:"Number of results to skip, for pagination (default: 0)"`

	Archived      bool   `json:"archived,omitempty" jsonschema:"Search archived bookmarks instead of active ones"`
	BundleID      int    `json:"bundle_id,omitempty" jsonschema:"Only return bookmarks matched by this bundle, see get_bundles"`
	AddedSince    string `json:"added_since,omitempty" jsonschema:"Only return bookmarks added after this ISO 8601 date, e.g. 2025-01-01T00:00:00Z"`
	ModifiedSince string `json:"modified_since,omitempty" jsonschema:"Only return bookmarks modified after this ISO 8601 date, e.g. 2025-01-01T00:00:00Z"`
}

// IDArgs defines the input structure for tools that act on a single bookmark or tag
type IDArgs struct {
	ID int `json:"id" jsonschema:"ID of the bookmark or tag"`
}

// CheckURLArgs defines the input structure for check_url tool
type CheckURLArgs struct {
	URL string `json:"url" jsonschema:"URL to look up"`
}

// UpdateBookmarkArgs defines the input structure for update_bookmark tool.
// Fields that are nil are left unchanged.
type UpdateBookmarkArgs struct {
	ID          int      `json:"id" jsonschema:"ID of the bookmark"`
	URL         *string  `json:"url,omitempty" jsonschema:"New URL"`
	Title       *string  `json:"title,omitempty" jsonschema:"New title"`
	Description *string  `json:"description,omitempty" jsonschema:"New description"`
	Notes       *string  `json:"notes,omitempty" jsonschema:"New personal notes, supports Markdown"`
	Tags        []string `json:"tags,omitempty" jsonschema:"New list of tags. Replaces all existing tags, an empty list removes them"`
	Unread      *bool    `json:"unread,omitempty" jsonschema:"Whether the bookmark is unread"`
	Shared      *bool    `json:"shared,omitempty" jsonschema:"Whether the bookmark is shared with other users"`
}

// CreateTagArgs defines the input structure for create_tag tool
type CreateTagArgs struct {
	Name string `json:"name" jsonschema:"Name of the tag"`
}

// GetBundlesArgs defines the input structure for get_bundles tool
type GetBundlesArgs struct {
	Limit  int `json:"limit,omitempty" jsonschema:"Maximum number of bundles to return (default: 50)"`
	Offset int `json:"offset,omitempty" jsonschema:"Number of bundles to skip, for pagination (default: 0)"`
}

// BookmarkResult defines the output structure for bookmark operations
type BookmarkResult struct {
	ID          int      `json:"id"`
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Success     bool     `json:"success"`
	Message     string   `json:"message,omitempty"`
}

// TagResult defines the output structure for tag operations
type TagResult struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
