package database

import (
	"errors"
	"strings"
)

// UpdateBuilder builds an UPDATE statement. It refuses to run without a
// condition unless All marks the change as intentional. Callers only pass
// values, never SQL fragments.
type UpdateBuilder struct {
	table       string
	assignments []string
	args        []any
	wheres      conditions
	all         bool
}

// Update starts an UPDATE for table.
func Update(table string) *UpdateBuilder {
	return &UpdateBuilder{table: table}
}

// Set adds "column = ?" with value as the argument.
func (b *UpdateBuilder) Set(column string, value any) *UpdateBuilder {
	b.assignments = append(b.assignments, column+" = ?")
	b.args = append(b.args, value)
	return b
}

// Where adds an ANDed condition.
func (b *UpdateBuilder) Where(query string, args ...any) *UpdateBuilder {
	b.wheres.add(query, args...)
	return b
}

// WhereEq adds column = value.
func (b *UpdateBuilder) WhereEq(column string, value any) *UpdateBuilder {
	b.wheres.addIdentified(column, column+" = ?", value)
	return b
}

// WhereIn adds column IN (...). An empty list matches no rows.
func (b *UpdateBuilder) WhereIn(column string, values ...any) *UpdateBuilder {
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

// All disables the no-condition guard. Without it an unconditional UPDATE
// returns ErrNoCondition.
func (b *UpdateBuilder) All() *UpdateBuilder {
	b.all = true
	return b
}

// Build implements Builder.
func (b *UpdateBuilder) Build() (string, []any, error) {
	if strings.TrimSpace(b.table) == "" {
		return "", nil, errors.New("database: update requires a table")
	}
	if err := checkIdentifiers("update table", b.table); err != nil {
		return "", nil, err
	}
	if len(b.assignments) == 0 {
		return "", nil, errors.New("database: update requires at least one assignment")
	}
	if err := checkIdentifiers("update column", columnsOf(b.assignments, " = ")...); err != nil {
		return "", nil, err
	}
	if err := b.wheres.validate(); err != nil {
		return "", nil, err
	}
	if len(b.wheres) == 0 && !b.all {
		return "", nil, ErrNoCondition
	}

	var query strings.Builder
	query.WriteString("UPDATE ")
	query.WriteString(b.table)
	query.WriteString(" SET ")
	query.WriteString(strings.Join(b.assignments, ", "))

	args := make([]any, len(b.args), len(b.args)+len(b.wheres))
	copy(args, b.args)

	where, whereArgs := b.wheres.render()
	if where != "" {
		query.WriteString(" WHERE ")
		query.WriteString(where)
		args = append(args, whereArgs...)
	}
	return query.String(), args, nil
}

// columnsOf extracts the column name in front of the separator of each
// assignment so it can be validated as an identifier.
func columnsOf(assignments []string, separator string) []string {
	columns := make([]string, 0, len(assignments))
	for _, assignment := range assignments {
		column, _, _ := strings.Cut(assignment, separator)
		columns = append(columns, strings.TrimSpace(column))
	}
	return columns
}
