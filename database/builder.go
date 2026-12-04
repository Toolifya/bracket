package database

// Builder produces a parameterized SQL statement. Builders always emit ?
// placeholders; DB and Tx rebind them for the configured dialect.
type Builder interface {
	Build() (query string, args []any, err error)
}

// Query returns the SQL and arguments of b.
func Query(b Builder) (string, []any, error) {
	if b == nil {
		return "", nil, ErrNilBuilder
	}
	return b.Build()
}
