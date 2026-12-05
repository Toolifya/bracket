package http

// Page is a JSON-friendly pagination envelope.
type Page[T any] struct {
	Data  []T `json:"data"`
	Page  int `json:"page"`
	Size  int `json:"size"`
	Total int `json:"total"`
	Pages int `json:"pages"`
}

// NewPage builds a pagination envelope. Page and size are normalized to at
// least 1, and a negative total becomes 0.
func NewPage[T any](data []T, page, size, total int) Page[T] {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 1
	}
	if total < 0 {
		total = 0
	}
	pages := 0
	if total > 0 {
		pages = (total + size - 1) / size
	}
	if data == nil {
		data = []T{}
	}
	return Page[T]{Data: data, Page: page, Size: size, Total: total, Pages: pages}
}
