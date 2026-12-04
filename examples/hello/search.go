package main

import "github.com/Toolifya/bracket/http"

// SearchQuery is bound from the URL query string by Context.BindQuery. The
// generated BindForm method is reused, so the same form tags drive both body
// and query binding.
type SearchQuery struct {
	Q    string `json:"q" form:"q" validate:"required,min=2"`
	Page int    `json:"page" form:"page" validate:"min=1"`
}

// Search demonstrates typed query-string binding for a catalog search.
func Search(c *http.Context) error {
	var input SearchQuery
	if err := c.BindQuery(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, input)
}
