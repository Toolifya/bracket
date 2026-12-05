package database

import "strings"

// Rebind converts ? placeholders to the dialect's syntax. Question marks
// inside single quotes, double quotes, backticks, line comments and block
// comments are left untouched.
func Rebind(query string, dialect Dialect) string {
	dialect = normalizeDialect(dialect)

	// Question and Backtick already use ? placeholders, so the common SQLite
	// and MySQL paths can return the query without scanning it.
	switch dialect.(type) {
	case Question, *Question, Backtick, *Backtick:
		return query
	}

	var builder strings.Builder
	builder.Grow(len(query) + 8)

	position := 0
	for index := 0; index < len(query); {
		switch query[index] {
		case '\'', '"', '`':
			index = copyQuoted(&builder, query, index, query[index])
		case '-':
			if index+1 < len(query) && query[index+1] == '-' {
				index = copyLineComment(&builder, query, index)
				continue
			}
			builder.WriteByte(query[index])
			index++
		case '/':
			if index+1 < len(query) && query[index+1] == '*' {
				index = copyBlockComment(&builder, query, index)
				continue
			}
			builder.WriteByte(query[index])
			index++
		case '?':
			position++
			builder.WriteString(dialect.Placeholder(position))
			index++
		default:
			builder.WriteByte(query[index])
			index++
		}
	}
	return builder.String()
}

func copyQuoted(builder *strings.Builder, query string, index int, quote byte) int {
	builder.WriteByte(query[index])
	index++
	for index < len(query) {
		builder.WriteByte(query[index])
		if query[index] == quote {
			if index+1 < len(query) && query[index+1] == quote {
				builder.WriteByte(query[index+1])
				index += 2
				continue
			}
			return index + 1
		}
		index++
	}
	return index
}

func copyLineComment(builder *strings.Builder, query string, index int) int {
	for index < len(query) {
		builder.WriteByte(query[index])
		if query[index] == '\n' {
			return index + 1
		}
		index++
	}
	return index
}

func copyBlockComment(builder *strings.Builder, query string, index int) int {
	builder.WriteString("/*")
	index += 2
	for index < len(query) {
		if query[index] == '*' && index+1 < len(query) && query[index+1] == '/' {
			builder.WriteString("*/")
			return index + 2
		}
		builder.WriteByte(query[index])
		index++
	}
	return index
}

// placeholderCount counts ? placeholders outside quotes and comments. It backs
// the builder argument checks, which run only on trusted developer-written
// fragments.
func placeholderCount(query string) int {
	count := 0
	for index := 0; index < len(query); {
		switch query[index] {
		case '\'', '"', '`':
			index = skipQuoted(query, index, query[index])
		case '-':
			if index+1 < len(query) && query[index+1] == '-' {
				index = skipLineComment(query, index)
				continue
			}
			index++
		case '/':
			if index+1 < len(query) && query[index+1] == '*' {
				index = skipBlockComment(query, index)
				continue
			}
			index++
		case '?':
			count++
			index++
		default:
			index++
		}
	}
	return count
}

func skipQuoted(query string, index int, quote byte) int {
	index++
	for index < len(query) {
		if query[index] == quote {
			if index+1 < len(query) && query[index+1] == quote {
				index += 2
				continue
			}
			return index + 1
		}
		index++
	}
	return index
}

func skipLineComment(query string, index int) int {
	for index < len(query) {
		if query[index] == '\n' {
			return index + 1
		}
		index++
	}
	return index
}

func skipBlockComment(query string, index int) int {
	index += 2
	for index < len(query) {
		if query[index] == '*' && index+1 < len(query) && query[index+1] == '/' {
			return index + 2
		}
		index++
	}
	return index
}
