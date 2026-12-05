package database

import (
	"strconv"
	"strings"
)

// Dialect controls placeholder syntax and identifier quoting.
type Dialect interface {
	// Placeholder returns the placeholder for the given 1-based position.
	Placeholder(position int) string
	// Quote wraps an identifier. Builders validate identifiers instead of
	// quoting them, so Quote is available to callers that need reserved words
	// or mixed-case names in raw SQL.
	Quote(identifier string) string
}

// Question uses ? placeholders and double-quoted identifiers. It serves SQLite
// and databases that follow SQL-standard quoting.
type Question struct{}

// Placeholder implements Dialect.
func (Question) Placeholder(int) string {
	return "?"
}

// Quote implements Dialect.
func (Question) Quote(identifier string) string {
	return quoteDouble(identifier)
}

// Dollar uses PostgreSQL-style $1, $2 placeholders and double quotes.
type Dollar struct{}

// Placeholder implements Dialect.
func (Dollar) Placeholder(position int) string {
	return "$" + strconv.Itoa(position)
}

// Quote implements Dialect.
func (Dollar) Quote(identifier string) string {
	return quoteDouble(identifier)
}

// Backtick uses ? placeholders and MySQL backtick identifiers.
type Backtick struct{}

// Placeholder implements Dialect.
func (Backtick) Placeholder(int) string {
	return "?"
}

// Quote implements Dialect.
func (Backtick) Quote(identifier string) string {
	return quoteBacktick(identifier)
}

// Bracket uses SQL Server-style @p1, @p2 placeholders and [bracket]
// identifiers.
type Bracket struct{}

// Placeholder implements Dialect.
func (Bracket) Placeholder(position int) string {
	return "@p" + strconv.Itoa(position)
}

// Quote implements Dialect.
func (Bracket) Quote(identifier string) string {
	return quoteBracket(identifier)
}

func quoteDouble(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func quoteBacktick(identifier string) string {
	return "`" + strings.ReplaceAll(identifier, "`", "``") + "`"
}

func quoteBracket(identifier string) string {
	return "[" + strings.ReplaceAll(identifier, "]", "]]") + "]"
}

func normalizeDialect(dialect Dialect) Dialect {
	if dialect == nil {
		return Question{}
	}
	return dialect
}
