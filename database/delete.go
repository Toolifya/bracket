package database

import (
	"errors"
	"strings"
)

// DeleteBuilder builds a DELETE statement. It refuses to run without a
// condition unless All marks the change as intentional.
type DeleteBuilder struct {
	table  string
	wheres conditions
	all    bool
}

// DeleteFrom starts a DELETE for table.
func DeleteFrom(table string) *DeleteBuilder {
	return &DeleteBuilder{table: table}
}

// Delete starts a DELETE for table. It is an alias for DeleteFrom.
func Delete(table string) *DeleteBuilder {
	return DeleteFrom(table)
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
	placeholders := make([]string, len(values))
	for index := range values {
		placeholders[index] = "?"
	}
	b.wheres.addIdentified(column, column+" IN ("+strings.Join(placeholders, ", ")+")", values...)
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
	return query.String(), args, nil
}
