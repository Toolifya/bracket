package database

import (
	"errors"
	"strings"
)

// UpdateBuilder builds an UPDATE statement. It refuses to run without a
// condition unless All marks the change as intentional. Callers only pass
// values, never SQL fragments, except through database.Expr.
type UpdateBuilder struct {
	table       string
	assignments []updateAssignment
	args        []any
	wheres      conditions
	all         bool
	returning   []string
}

// updateAssignment keeps the column separate from the placeholder so the
// column can be validated as an identifier without re-parsing the assignment.
type updateAssignment struct {
	column      string
	placeholder string
}

// Update starts an UPDATE for table.
func Update(table string) *UpdateBuilder {
	return &UpdateBuilder{table: table}
}

// Set adds "column = ?" with value as the argument. An Expr value is
// interpolated as a raw SQL expression instead.
func (b *UpdateBuilder) Set(column string, value any) *UpdateBuilder {
	placeholder, args := renderValue(value)
	b.assignments = append(b.assignments, updateAssignment{column: column, placeholder: placeholder})
	b.args = append(b.args, args...)
	return b
}

// Increment adds "column = column + delta".
func (b *UpdateBuilder) Increment(column string, delta int) *UpdateBuilder {
	b.assignments = append(b.assignments, updateAssignment{column: column, placeholder: column + " + ?"})
	b.args = append(b.args, delta)
	return b
}

// Decrement adds "column = column - delta".
func (b *UpdateBuilder) Decrement(column string, delta int) *UpdateBuilder {
	b.assignments = append(b.assignments, updateAssignment{column: column, placeholder: column + " - ?"})
	b.args = append(b.args, delta)
	return b
}

// Returning appends a RETURNING clause (PostgreSQL and SQLite).
func (b *UpdateBuilder) Returning(columns ...string) *UpdateBuilder {
	b.returning = columns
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
	b.wheres.addIdentified(column, column+" IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNotIn adds column NOT IN (...). An empty list matches every row.
func (b *UpdateBuilder) WhereNotIn(column string, values ...any) *UpdateBuilder {
	if len(values) == 0 {
		return b.Where("1 = 1")
	}
	b.wheres.addIdentified(column, column+" NOT IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNull adds column IS NULL.
func (b *UpdateBuilder) WhereNull(column string) *UpdateBuilder {
	b.wheres.addIdentified(column, column+" IS NULL")
	return b
}

// WhereNotNull adds column IS NOT NULL.
func (b *UpdateBuilder) WhereNotNull(column string) *UpdateBuilder {
	b.wheres.addIdentified(column, column+" IS NOT NULL")
	return b
}

// WhereBetween adds column BETWEEN low AND high.
func (b *UpdateBuilder) WhereBetween(column string, low, high any) *UpdateBuilder {
	b.wheres.addIdentified(column, column+" BETWEEN ? AND ?", low, high)
	return b
}

// WhereLike adds column LIKE pattern.
func (b *UpdateBuilder) WhereLike(column, pattern string) *UpdateBuilder {
	b.wheres.addIdentified(column, column+" LIKE ?", pattern)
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
	assignments := make([]string, len(b.assignments))
	for index, assignment := range b.assignments {
		if err := checkIdentifiers("update column", assignment.column); err != nil {
			return "", nil, err
		}
		assignments[index] = assignment.column + " = " + assignment.placeholder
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
	query.WriteString("UPDATE ")
	query.WriteString(b.table)
	query.WriteString(" SET ")
	query.WriteString(strings.Join(assignments, ", "))

	args := make([]any, len(b.args), len(b.args)+len(b.wheres))
	copy(args, b.args)

	where, whereArgs := b.wheres.render()
	if where != "" {
		query.WriteString(" WHERE ")
		query.WriteString(where)
		args = append(args, whereArgs...)
	}
	if len(b.returning) > 0 {
		query.WriteString(" RETURNING ")
		query.WriteString(strings.Join(b.returning, ", "))
	}
	return query.String(), args, nil
}
