package database

// DefaultPageSize is used when a page size is not positive.
const DefaultPageSize = 20

// MaxPageSize caps a page size to protect the database.
const MaxPageSize = 100

// Page is a normalized, 1-based pagination request.
type Page struct {
	Number int
	Size   int
}

// NewPage normalizes number and size. Number below 1 becomes 1; Size below 1
// becomes DefaultPageSize and above MaxPageSize is capped.
func NewPage(number, size int) Page {
	if number < 1 {
		number = 1
	}
	if size < 1 {
		size = DefaultPageSize
	}
	if size > MaxPageSize {
		size = MaxPageSize
	}
	return Page{Number: number, Size: size}
}

// Limit returns the normalized row count.
func (p Page) Limit() int {
	return p.normalized().Size
}

// Offset returns the normalized number of rows to skip.
func (p Page) Offset() int {
	page := p.normalized()
	return (page.Number - 1) * page.Size
}

func (p Page) normalized() Page {
	return NewPage(p.Number, p.Size)
}
