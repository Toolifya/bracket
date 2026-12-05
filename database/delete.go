package database

import (
	"errors"
	"strings"
)

// DeleteBuilder builds a DELETE statement. It refuses to run without a
// condition unless All marks the change as intentional.
type DeleteBuilder struct {
	table     string
	wheres    conditions
	all       bool
	returning []string
}

// DeleteFrom starts a DELETE for table.
func DeleteFrom(table string) *DeleteBuilder {
	return &DeleteBuilder{table: table}
}

// Delete starts a DELETE for table. It is an alias for DeleteFrom.
func Delete(table string) *DeleteBuilder {
	return DeleteFrom(table)
}

// Returning appends a RETURNING clause (PostgreSQL and SQLite).
func (b *DeleteBuilder) Returning(columns ...string) *DeleteBuilder {
	b.returning = columns
	return b
}

// Where adds an ANDed condition.
func (b *DeleteBuilder) Where(query string, args ...any) *DeleteBuilder {
	b.wheres.add(query, args...)
	return b
}

// WhereEq adds column = value.
func (b *DeleteBuilder) WhereEq(column string, value any) *DeleteBuilder {
	b.wheres.addIdentified(column, column+" = ?", value)
	return b
}

// WhereIn adds column IN (...). An empty list matches no rows.
func (b *DeleteBuilder) WhereIn(column string, values ...any) *DeleteBuilder {
	if len(values) == 0 {
		return b.Where("1 = 0")
	}
	b.wheres.addIdentified(column, column+" IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNotIn adds column NOT IN (...). An empty list matches every row.
func (b *DeleteBuilder) WhereNotIn(column string, values ...any) *DeleteBuilder {
	if len(values) == 0 {
		return b.Where("1 = 1")
	}
	b.wheres.addIdentified(column, column+" NOT IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNull adds column IS NULL.
func (b *DeleteBuilder) WhereNull(column string) *DeleteBuilder {
	b.wheres.addIdentified(column, column+" IS NULL")
	return b
}

// WhereNotNull adds column IS NOT NULL.
func (b *DeleteBuilder) WhereNotNull(column string) *DeleteBuilder {
	b.wheres.addIdentified(column, column+" IS NOT NULL")
	return b
}

// WhereBetween adds column BETWEEN low AND high.
func (b *DeleteBuilder) WhereBetween(column string, low, high any) *DeleteBuilder {
	b.wheres.addIdentified(column, column+" BETWEEN ? AND ?", low, high)
	return b
}

// WhereLike adds column LIKE pattern.
func (b *DeleteBuilder) WhereLike(column, pattern string) *DeleteBuilder {
	b.wheres.addIdentified(column, column+" LIKE ?", pattern)
	return b
}

// All disables the no-condition guard. Without it an unconditional DELETE
// returns ErrNoCondition.
func (b *DeleteBuilder) All() *DeleteBuilder {
	b.all = true
	return b
}

// Build implements Builder.
func (b *DeleteBuilder) Build() (string, []any, error) {
	if strings.TrimSpace(b.table) == "" {
		return "", nil, errors.New("database: delete requires a table")
	}
	if err := checkIdentifiers("delete table", b.table); err != nil {
		return "", nil, err
	}
	if err := checkColumnNames("returning column", b.returning); err != nil {
		return "", nil, err
	}
	if err := b.wheres.validate(); err != nil {
		return "", nil, err
	}
	if len(b.wheres) == 0 && !b.all {
		return "", nil, ErrNoCondition
	}

	var query strings.Builder
	query.WriteString("DELETE FROM ")
	query.WriteString(b.table)

	where, args := b.wheres.render()
	if where != "" {
		query.WriteString(" WHERE ")
		query.WriteString(where)
	}
	if len(b.returning) > 0 {
		query.WriteString(" RETURNING ")
		query.WriteString(strings.Join(b.returning, ", "))
	}
	return query.String(), args, nil
}
