package database

// Expr marks a trusted raw SQL expression used as a value. Expressions are
// interpolated verbatim instead of being bound, so only constant SQL or
// validated identifiers should be used. A common example is an upsert update:
//
//	database.InsertInto("users").Columns("id", "name").Values(1, "Ada").
//		OnConflict("id").DoUpdate("name", database.Expr("excluded.name"))
type Expr string

// renderValue returns the SQL placeholder and arguments for a bound value. Expr
// values are interpolated and carry no arguments.
func renderValue(value any) (string, []any) {
	if expression, ok := value.(Expr); ok {
		return string(expression), nil
	}
	return "?", []any{value}
}
