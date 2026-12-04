package database

import (
	"errors"
	"fmt"
	"strings"
)

type condition struct {
	query string
	args  []any
	err   error
}

type conditions []condition

func (c *conditions) add(query string, args ...any) {
	*c = append(*c, condition{query: query, args: args})
}

// addIdentified adds a condition whose column is interpolated, so the column is
// validated as an identifier before the SQL text is built.
func (c *conditions) addIdentified(column, query string, args ...any) {
	*c = append(*c, condition{query: query, args: args, err: checkIdentifiers("where column", column)})
}

func (c conditions) validate() error {
	for _, item := range c {
		if item.err != nil {
			return item.err
		}
		if strings.TrimSpace(item.query) == "" {
			return errors.New("database: where condition is empty")
		}
		if got := placeholderCount(item.query); got != len(item.args) {
			return fmt.Errorf("database: where condition has %d placeholders but %d arguments", got, len(item.args))
		}
	}
	return nil
}

func (c conditions) render() (string, []any) {
	if len(c) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(c))
	var args []any
	for _, item := range c {
		parts = append(parts, "("+item.query+")")
		args = append(args, item.args...)
	}
	return strings.Join(parts, " AND "), args
}
