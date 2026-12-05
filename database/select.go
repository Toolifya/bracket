package database

import (
	"errors"
	"strings"
)

// SelectBuilder builds a SELECT statement. It is created with Table or Select.
type SelectBuilder struct {
	table      string
	columns    []string
	rawColumns bool
	distinct   bool
	ctes       []cteTerm
	wheres     conditions
	joins      []joinTerm
	groupBy    []string
	havings    conditions
	setOps     []setOpTerm
	orderBy    []orderTerm
	limit      int
	offset     int
	hasLimit   bool
	hasOffset  bool
	lock       string
}

type orderTerm struct {
	column     string
	descending bool
}

type joinTerm struct {
	keyword string
	table   string
	left    string
	right   string
}

type cteTerm struct {
	name  string
	query string
	args  []any
}

type setOpTerm struct {
	keyword string
	query   string
	args    []any
}

// Table starts a SELECT for table with the default column list.
func Table(table string) *SelectBuilder {
	return &SelectBuilder{table: table}
}

// Select starts a SELECT with explicit columns. Call From to set the table.
func Select(columns ...string) *SelectBuilder {
	return &SelectBuilder{columns: columns}
}

// SelectRaw starts a SELECT with raw expressions such as "COUNT(posts.id)".
// Expressions are not validated, so only trusted constant SQL should be used.
func SelectRaw(expressions ...string) *SelectBuilder {
	return &SelectBuilder{columns: expressions, rawColumns: true}
}

// From sets the table.
func (b *SelectBuilder) From(table string) *SelectBuilder {
	b.table = table
	return b
}

// Distinct adds DISTINCT to the select list.
func (b *SelectBuilder) Distinct() *SelectBuilder {
	b.distinct = true
	return b
}

// With prepends a common table expression: WITH name AS (query). The query is
// raw SQL with ? placeholders and its arguments are bound before the main
// statement's arguments. Call With multiple times to add several CTEs.
func (b *SelectBuilder) With(name, query string, args ...any) *SelectBuilder {
	b.ctes = append(b.ctes, cteTerm{name: name, query: query, args: args})
	return b
}

// Union appends a raw SELECT with UNION. ORDER BY and LIMIT on the builder
// apply to the combined result, and the raw query should be a complete SELECT.
func (b *SelectBuilder) Union(query string, args ...any) *SelectBuilder {
	b.setOps = append(b.setOps, setOpTerm{keyword: "UNION", query: query, args: args})
	return b
}

// UnionAll appends a raw SELECT with UNION ALL.
func (b *SelectBuilder) UnionAll(query string, args ...any) *SelectBuilder {
	b.setOps = append(b.setOps, setOpTerm{keyword: "UNION ALL", query: query, args: args})
	return b
}

// Columns replaces the selected columns.
func (b *SelectBuilder) Columns(columns ...string) *SelectBuilder {
	b.columns = columns
	b.rawColumns = false
	return b
}

// RawColumns replaces the selected columns with raw expressions. Expressions
// are not validated; only trusted constant SQL should be used.
func (b *SelectBuilder) RawColumns(expressions ...string) *SelectBuilder {
	b.columns = expressions
	b.rawColumns = true
	return b
}

// Where adds an ANDed condition. Values are always passed as arguments.
func (b *SelectBuilder) Where(query string, args ...any) *SelectBuilder {
	b.wheres.add(query, args...)
	return b
}

// WhereEq adds column = value.
func (b *SelectBuilder) WhereEq(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" = ?", value)
	return b
}

// WhereIn adds column IN (...). An empty list matches no rows.
func (b *SelectBuilder) WhereIn(column string, values ...any) *SelectBuilder {
	if len(values) == 0 {
		return b.Where("1 = 0")
	}
	b.wheres.addIdentified(column, column+" IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNotIn adds column NOT IN (...). An empty list matches every row.
func (b *SelectBuilder) WhereNotIn(column string, values ...any) *SelectBuilder {
	if len(values) == 0 {
		return b.Where("1 = 1")
	}
	b.wheres.addIdentified(column, column+" NOT IN ("+placeholders(len(values))+")", values...)
	return b
}

// WhereNull adds column IS NULL.
func (b *SelectBuilder) WhereNull(column string) *SelectBuilder {
	b.wheres.addIdentified(column, column+" IS NULL")
	return b
}

// WhereNotNull adds column IS NOT NULL.
func (b *SelectBuilder) WhereNotNull(column string) *SelectBuilder {
	b.wheres.addIdentified(column, column+" IS NOT NULL")
	return b
}

// WhereNe adds column <> value.
func (b *SelectBuilder) WhereNe(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" <> ?", value)
	return b
}

// WhereGt adds column > value.
func (b *SelectBuilder) WhereGt(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" > ?", value)
	return b
}

// WhereGte adds column >= value.
func (b *SelectBuilder) WhereGte(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" >= ?", value)
	return b
}

// WhereLt adds column < value.
func (b *SelectBuilder) WhereLt(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" < ?", value)
	return b
}

// WhereLte adds column <= value.
func (b *SelectBuilder) WhereLte(column string, value any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" <= ?", value)
	return b
}

// WhereBetween adds column BETWEEN low AND high.
func (b *SelectBuilder) WhereBetween(column string, low, high any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" BETWEEN ? AND ?", low, high)
	return b
}

// WhereNotBetween adds column NOT BETWEEN low AND high.
func (b *SelectBuilder) WhereNotBetween(column string, low, high any) *SelectBuilder {
	b.wheres.addIdentified(column, column+" NOT BETWEEN ? AND ?", low, high)
	return b
}

// WhereLike adds column LIKE pattern. The pattern is bound as-is, so callers
// that accept user input should escape % and _ themselves.
func (b *SelectBuilder) WhereLike(column, pattern string) *SelectBuilder {
	b.wheres.addIdentified(column, column+" LIKE ?", pattern)
	return b
}

// WhereNotLike adds column NOT LIKE pattern.
func (b *SelectBuilder) WhereNotLike(column, pattern string) *SelectBuilder {
	b.wheres.addIdentified(column, column+" NOT LIKE ?", pattern)
	return b
}

// WhereContains adds column LIKE %text% and escapes LIKE wildcards in text, so
// user input cannot widen the match with % or _.
func (b *SelectBuilder) WhereContains(column, text string) *SelectBuilder {
	b.wheres.addIdentified(column, column+` LIKE ? ESCAPE '!'`, "%"+escapeLike(text)+"%")
	return b
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, "!", "!!")
	value = strings.ReplaceAll(value, "%", "!%")
	return strings.ReplaceAll(value, "_", "!_")
}

func placeholders(count int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", count), ", ")
}

// OrderBy appends ascending order terms.
func (b *SelectBuilder) OrderBy(columns ...string) *SelectBuilder {
	for _, column := range columns {
		b.orderBy = append(b.orderBy, orderTerm{column: column})
	}
	return b
}

// OrderByDesc appends descending order terms.
func (b *SelectBuilder) OrderByDesc(columns ...string) *SelectBuilder {
	for _, column := range columns {
		b.orderBy = append(b.orderBy, orderTerm{column: column, descending: true})
	}
	return b
}

// Limit sets the maximum number of rows.
func (b *SelectBuilder) Limit(limit int) *SelectBuilder {
	b.limit = limit
	b.hasLimit = true
	return b
}

// Offset skips rows. Limit must also be set for portable SQL.
func (b *SelectBuilder) Offset(offset int) *SelectBuilder {
	b.offset = offset
	b.hasOffset = true
	return b
}

// Paginate applies a normalized page's LIMIT and OFFSET.
func (b *SelectBuilder) Paginate(page Page) *SelectBuilder {
	normalized := page.normalized()
	return b.Limit(normalized.Size).Offset((normalized.Number - 1) * normalized.Size)
}

// Join adds an inner join: JOIN table ON left = right. All three names are
// validated as identifiers.
func (b *SelectBuilder) Join(table, left, right string) *SelectBuilder {
	b.joins = append(b.joins, joinTerm{keyword: "JOIN", table: table, left: left, right: right})
	return b
}

// LeftJoin adds LEFT JOIN table ON left = right.
func (b *SelectBuilder) LeftJoin(table, left, right string) *SelectBuilder {
	b.joins = append(b.joins, joinTerm{keyword: "LEFT JOIN", table: table, left: left, right: right})
	return b
}

// RightJoin adds RIGHT JOIN table ON left = right.
func (b *SelectBuilder) RightJoin(table, left, right string) *SelectBuilder {
	b.joins = append(b.joins, joinTerm{keyword: "RIGHT JOIN", table: table, left: left, right: right})
	return b
}

// FullJoin adds FULL JOIN table ON left = right.
func (b *SelectBuilder) FullJoin(table, left, right string) *SelectBuilder {
	b.joins = append(b.joins, joinTerm{keyword: "FULL JOIN", table: table, left: left, right: right})
	return b
}

// GroupBy appends GROUP BY columns.
func (b *SelectBuilder) GroupBy(columns ...string) *SelectBuilder {
	b.groupBy = append(b.groupBy, columns...)
	return b
}

// Having adds an ANDed HAVING condition. Values are always passed as arguments.
func (b *SelectBuilder) Having(query string, args ...any) *SelectBuilder {
	b.havings.add(query, args...)
	return b
}

// ForUpdate appends FOR UPDATE row locking.
func (b *SelectBuilder) ForUpdate() *SelectBuilder {
	b.lock = "FOR UPDATE"
	return b
}

// ForShare appends FOR SHARE row locking.
func (b *SelectBuilder) ForShare() *SelectBuilder {
	b.lock = "FOR SHARE"
	return b
}

// Build implements Builder.
func (b *SelectBuilder) Build() (string, []any, error) {
	if strings.TrimSpace(b.table) == "" {
		return "", nil, errors.New("database: select requires a table")
	}
	if err := checkIdentifiers("select table", b.table); err != nil {
		return "", nil, err
	}
	if b.hasLimit && b.limit < 0 {
		return "", nil, errors.New("database: select limit cannot be negative")
	}
	if b.hasOffset && b.offset < 0 {
		return "", nil, errors.New("database: select offset cannot be negative")
	}
	if b.hasOffset && !b.hasLimit {
		return "", nil, errors.New("database: select offset requires a limit")
	}
	if err := b.wheres.validate(); err != nil {
		return "", nil, err
	}
	if err := b.havings.validate(); err != nil {
		return "", nil, err
	}

	columns := b.columns
	if len(columns) == 0 {
		columns = []string{"*"}
	}
	if !b.rawColumns {
		if err := checkColumnNames("select column", columns); err != nil {
			return "", nil, err
		}
	}
	for _, join := range b.joins {
		if strings.TrimSpace(join.table) == "" {
			return "", nil, errors.New("database: join table is empty")
		}
		if err := checkIdentifiers("join table", join.table); err != nil {
			return "", nil, err
		}
		if err := checkIdentifiers("join column", join.left); err != nil {
			return "", nil, err
		}
		if err := checkIdentifiers("join column", join.right); err != nil {
			return "", nil, err
		}
	}
	for _, column := range b.groupBy {
		if err := checkIdentifiers("group column", column); err != nil {
			return "", nil, err
		}
	}
	for _, term := range b.orderBy {
		if err := checkIdentifiers("order column", term.column); err != nil {
			return "", nil, err
		}
	}
	for _, cte := range b.ctes {
		if err := checkIdentifiers("cte name", cte.name); err != nil {
			return "", nil, err
		}
		if strings.TrimSpace(cte.query) == "" {
			return "", nil, errors.New("database: cte query is empty")
		}
		if got := placeholderCount(cte.query); got != len(cte.args) {
			return "", nil, errors.New("database: cte query has a placeholder and argument mismatch")
		}
	}
	for _, op := range b.setOps {
		if strings.TrimSpace(op.query) == "" {
			return "", nil, errors.New("database: union query is empty")
		}
		if got := placeholderCount(op.query); got != len(op.args) {
			return "", nil, errors.New("database: union query has a placeholder and argument mismatch")
		}
	}

	core, coreArgs := b.buildCore(columns)

	var query strings.Builder
	var args []any
	if len(b.ctes) > 0 {
		query.WriteString("WITH ")
		for index, cte := range b.ctes {
			if index > 0 {
				query.WriteString(", ")
			}
			query.WriteString(cte.name)
			query.WriteString(" AS (")
			query.WriteString(cte.query)
			query.WriteString(")")
			args = append(args, cte.args...)
		}
		query.WriteString(" ")
	}
	query.WriteString(core)
	args = append(args, coreArgs...)
	for _, op := range b.setOps {
		query.WriteString(" ")
		query.WriteString(op.keyword)
		query.WriteString(" ")
		query.WriteString(op.query)
		args = append(args, op.args...)
	}
	if len(b.orderBy) > 0 {
		query.WriteString(" ORDER BY ")
		for index, term := range b.orderBy {
			if index > 0 {
				query.WriteString(", ")
			}
			query.WriteString(term.column)
			if term.descending {
				query.WriteString(" DESC")
			} else {
				query.WriteString(" ASC")
			}
		}
	}
	if b.hasLimit {
		query.WriteString(" LIMIT ?")
		args = append(args, b.limit)
	}
	if b.hasOffset {
		query.WriteString(" OFFSET ?")
		args = append(args, b.offset)
	}
	if b.lock != "" {
		query.WriteString(" ")
		query.WriteString(b.lock)
	}
	return query.String(), args, nil
}

// buildCore renders the SELECT without ORDER BY, LIMIT, OFFSET or locking so
// set operations can wrap it before the final clauses are appended.
func (b *SelectBuilder) buildCore(columns []string) (string, []any) {
	var query strings.Builder
	query.WriteString("SELECT ")
	if b.distinct {
		query.WriteString("DISTINCT ")
	}
	query.WriteString(strings.Join(columns, ", "))
	query.WriteString(" FROM ")
	query.WriteString(b.table)
	for _, join := range b.joins {
		query.WriteString(" ")
		query.WriteString(join.keyword)
		query.WriteString(" ")
		query.WriteString(join.table)
		query.WriteString(" ON ")
		query.WriteString(join.left)
		query.WriteString(" = ")
		query.WriteString(join.right)
	}

	where, whereArgs := b.wheres.render()
	if where != "" {
		query.WriteString(" WHERE ")
		query.WriteString(where)
	}
	having, havingArgs := b.havings.render()
	if len(b.groupBy) > 0 {
		query.WriteString(" GROUP BY ")
		query.WriteString(strings.Join(b.groupBy, ", "))
	}
	if having != "" {
		query.WriteString(" HAVING ")
		query.WriteString(having)
	}
	args := make([]any, 0, len(whereArgs)+len(havingArgs))
	args = append(args, whereArgs...)
	args = append(args, havingArgs...)
	return query.String(), args
}
