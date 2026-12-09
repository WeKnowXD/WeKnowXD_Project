package models

// SearchResult represents a single search hit.
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

// SearchResponse wraps a list of search results for API responses.
type SearchResponse struct {
	Data []SearchResult `json:"data"`
}
