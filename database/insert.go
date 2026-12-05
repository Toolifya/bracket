package database

import (
	"errors"
	"strings"
)

type insertAssignment struct {
	column string
	value  any
}

// InsertBuilder builds a multi-row INSERT statement with optional upsert and
// RETURNING clauses.
type InsertBuilder struct {
	table     string
	columns   []string
	rows      [][]any
	conflict  []string
	doNothing bool
	updates   []insertAssignment
	duplicate []insertAssignment
	returning []string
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

// OnConflict sets the conflict target for ON CONFLICT (PostgreSQL and SQLite).
// Combine it with DoUpdate or DoNothing.
func (b *InsertBuilder) OnConflict(columns ...string) *InsertBuilder {
	b.conflict = columns
	return b
}

// DoUpdate adds an ON CONFLICT ... DO UPDATE SET assignment. value may be a
// bound value or database.Expr for a raw expression such as excluded.name.
func (b *InsertBuilder) DoUpdate(column string, value any) *InsertBuilder {
	b.updates = append(b.updates, insertAssignment{column: column, value: value})
	return b
}

// DoNothing turns the insert into ON CONFLICT ... DO NOTHING.
func (b *InsertBuilder) DoNothing() *InsertBuilder {
	b.doNothing = true
	return b
}

// OnDuplicateKey adds a MySQL ON DUPLICATE KEY UPDATE assignment. value may be
// a bound value or database.Expr, for example database.Expr("VALUES(name)").
func (b *InsertBuilder) OnDuplicateKey(column string, value any) *InsertBuilder {
	b.duplicate = append(b.duplicate, insertAssignment{column: column, value: value})
	return b
}

// Returning appends a RETURNING clause. It is supported by PostgreSQL and
// SQLite; MySQL does not implement RETURNING.
func (b *InsertBuilder) Returning(columns ...string) *InsertBuilder {
	b.returning = columns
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
	if err := checkIdentifiers("conflict column", b.conflict...); err != nil {
		return "", nil, err
	}
	if err := checkIdentifiers("update column", assignmentColumns(b.updates)...); err != nil {
		return "", nil, err
	}
	if err := checkIdentifiers("update column", assignmentColumns(b.duplicate)...); err != nil {
		return "", nil, err
	}
	if err := checkColumnNames("returning column", b.returning); err != nil {
		return "", nil, err
	}
	if b.doNothing && (len(b.updates) > 0 || len(b.duplicate) > 0) {
		return "", nil, errors.New("database: insert cannot combine DoNothing with an update clause")
	}
	if len(b.updates) > 0 && len(b.duplicate) > 0 {
		return "", nil, errors.New("database: insert cannot combine OnConflict and OnDuplicateKey updates")
	}
	if len(b.updates) > 0 && len(b.conflict) == 0 {
		return "", nil, errors.New("database: insert DoUpdate requires OnConflict columns")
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

	switch {
	case b.doNothing:
		query.WriteString(" ON CONFLICT")
		if len(b.conflict) > 0 {
			query.WriteString(" (")
			query.WriteString(strings.Join(b.conflict, ", "))
			query.WriteString(")")
		}
		query.WriteString(" DO NOTHING")
	case len(b.updates) > 0:
		query.WriteString(" ON CONFLICT (")
		query.WriteString(strings.Join(b.conflict, ", "))
		query.WriteString(") DO UPDATE SET ")
		assignments, updateArgs := renderAssignments(b.updates)
		query.WriteString(assignments)
		args = append(args, updateArgs...)
	case len(b.duplicate) > 0:
		query.WriteString(" ON DUPLICATE KEY UPDATE ")
		assignments, updateArgs := renderAssignments(b.duplicate)
		query.WriteString(assignments)
		args = append(args, updateArgs...)
	}
	if len(b.returning) > 0 {
		query.WriteString(" RETURNING ")
		query.WriteString(strings.Join(b.returning, ", "))
	}
	return query.String(), args, nil
}

func assignmentColumns(assignments []insertAssignment) []string {
	columns := make([]string, len(assignments))
	for index, assignment := range assignments {
		columns[index] = assignment.column
	}
	return columns
}

func renderAssignments(assignments []insertAssignment) (string, []any) {
	parts := make([]string, len(assignments))
	var args []any
	for index, assignment := range assignments {
		placeholder, valueArgs := renderValue(assignment.value)
		parts[index] = assignment.column + " = " + placeholder
		args = append(args, valueArgs...)
	}
	return strings.Join(parts, ", "), args
}
