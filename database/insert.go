package database

import (
	"errors"
	"strings"
)

// InsertBuilder builds a multi-row INSERT statement.
type InsertBuilder struct {
	table   string
	columns []string
	rows    [][]any
}

// InsertInto starts an INSERT for table.
func InsertInto(table string) *InsertBuilder {
	return &InsertBuilder{table: table}
}

// Insert starts an INSERT for table. It is an alias for InsertInto.
func Insert(table string) *InsertBuilder {
	return InsertInto(table)
}

// Columns sets the column order. The order must be stable across every row.
func (b *InsertBuilder) Columns(columns ...string) *InsertBuilder {
	b.columns = columns
	return b
}

// Values appends one row. Every row must match the column count.
func (b *InsertBuilder) Values(values ...any) *InsertBuilder {
	row := make([]any, len(values))
	copy(row, values)
	b.rows = append(b.rows, row)
	return b
}

// Build implements Builder.
func (b *InsertBuilder) Build() (string, []any, error) {
	if strings.TrimSpace(b.table) == "" {
		return "", nil, errors.New("database: insert requires a table")
	}
	if err := checkIdentifiers("insert table", b.table); err != nil {
		return "", nil, err
	}
	if len(b.columns) == 0 {
		return "", nil, errors.New("database: insert requires at least one column")
	}
	if err := checkIdentifiers("insert column", b.columns...); err != nil {
		return "", nil, err
	}
	if len(b.rows) == 0 {
		return "", nil, errors.New("database: insert requires at least one row")
	}

	rowPlaceholders := "(" + strings.TrimSuffix(strings.Repeat("?, ", len(b.columns)), ", ") + ")"
	placeholders := make([]string, len(b.rows))
	args := make([]any, 0, len(b.rows)*len(b.columns))
	for index, row := range b.rows {
		if len(row) != len(b.columns) {
			return "", nil, errors.New("database: insert row does not match the column count")
		}
		placeholders[index] = rowPlaceholders
		args = append(args, row...)
	}

	var query strings.Builder
	query.WriteString("INSERT INTO ")
	query.WriteString(b.table)
	query.WriteString(" (")
	query.WriteString(strings.Join(b.columns, ", "))
	query.WriteString(") VALUES ")
	query.WriteString(strings.Join(placeholders, ", "))
	return query.String(), args, nil
}
