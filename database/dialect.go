package database

import "strconv"

// Dialect controls placeholder syntax and identifier quoting.
type Dialect interface {
	// Placeholder returns the placeholder for the given 1-based position.
	Placeholder(position int) string
	// Quote wraps an identifier. Quoted identifiers are left untouched by
	// Rebind, so quoting also protects keywords used as column names.
	Quote(identifier string) string
}

// Question uses ? placeholders and double-quoted identifiers. It serves
// SQLite and MySQL (with backslash quotes disabled).
type Question struct{}

// Placeholder implements Dialect.
func (Question) Placeholder(int) string {
	return "?"
}

// Quote implements Dialect.
func (Question) Quote(identifier string) string {
	return `"` + identifier + `"`
}

// Dollar uses PostgreSQL-style $1, $2 placeholders and double quotes.
type Dollar struct{}

// Placeholder implements Dialect.
func (Dollar) Placeholder(position int) string {
	return "$" + strconv.Itoa(position)
}

// Quote implements Dialect.
func (Dollar) Quote(identifier string) string {
	return `"` + identifier + `"`
}

func normalizeDialect(dialect Dialect) Dialect {
	if dialect == nil {
		return Question{}
	}
	return dialect
}
