package database

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"sync"
	"time"
)

// ErrUnsupportedDest is returned when Get or All receives a destination that
// cannot be scanned. Destinations must be non-nil pointers.
var ErrUnsupportedDest = errors.New("database: destination must be a non-nil pointer to a struct, scalar or slice")

var (
	scannerType = reflect.TypeOf((*sql.Scanner)(nil)).Elem()
	timeType    = reflect.TypeOf(time.Time{})
	fieldCache  sync.Map // map[reflect.Type]map[string][]int
)

// Get runs query and scans the first row into dest. dest may be a pointer to a
// struct or a scalar. Columns map to struct fields through the db tag, then the
// json tag, then the field name; matching is case-insensitive and unknown
// columns are ignored. It returns sql.ErrNoRows when the query returns nothing.
func Get(ctx context.Context, exec Executor, dest any, query string, args ...any) error {
	if exec == nil {
		return ErrNilConnection
	}
	if err := validateDest(dest); err != nil {
		return err
	}
	rows, err := exec.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	if err := scanRow(rows, dest); err != nil {
		return err
	}
	return rows.Err()
}

// All runs query and appends every row to dest. dest must be a pointer to a
// slice of structs or scalars. Struct elements use the same column mapping as
// Get.
func All(ctx context.Context, exec Executor, dest any, query string, args ...any) error {
	if exec == nil {
		return ErrNilConnection
	}
	value := reflect.ValueOf(dest)
	if !value.IsValid() || value.Kind() != reflect.Ptr || value.IsNil() {
		return ErrUnsupportedDest
	}
	slice := value.Elem()
	if slice.Kind() != reflect.Slice {
		return ErrUnsupportedDest
	}
	elementType := slice.Type().Elem()

	rows, err := exec.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	result := slice
	for rows.Next() {
		item, err := scanValue(rows, elementType)
		if err != nil {
			return err
		}
		result = reflect.Append(result, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	slice.Set(result)
	return nil
}

func validateDest(dest any) error {
	value := reflect.ValueOf(dest)
	if !value.IsValid() || value.Kind() != reflect.Ptr || value.IsNil() {
		return ErrUnsupportedDest
	}
	return nil
}

func scanValue(rows *sql.Rows, elementType reflect.Type) (reflect.Value, error) {
	if elementType.Kind() == reflect.Ptr {
		if elementType.Elem().Kind() == reflect.Ptr {
			return reflect.Value{}, ErrUnsupportedDest
		}
		value := reflect.New(elementType.Elem())
		if err := scanRow(rows, value.Interface()); err != nil {
			return reflect.Value{}, err
		}
		return value, nil
	}
	value := reflect.New(elementType)
	if err := scanRow(rows, value.Interface()); err != nil {
		return reflect.Value{}, err
	}
	return value.Elem(), nil
}

func scanRow(rows *sql.Rows, dest any) error {
	value := reflect.ValueOf(dest)
	if !value.IsValid() || value.Kind() != reflect.Ptr || value.IsNil() {
		return ErrUnsupportedDest
	}
	target := value.Elem()

	// A custom scanner or a single scalar scans one column directly.
	if value.Type().Implements(scannerType) || isScalar(target.Type()) {
		return rows.Scan(dest)
	}
	if target.Kind() != reflect.Struct {
		return ErrUnsupportedDest
	}

	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	fields := fieldsFor(target.Type())
	targets := make([]any, len(columns))
	for index, column := range columns {
		path, ok := fields[strings.ToLower(column)]
		if !ok {
			var discard any
			targets[index] = &discard
			continue
		}
		field := target.FieldByIndex(path)
		if !field.CanSet() {
			var discard any
			targets[index] = &discard
			continue
		}
		// database/sql understands **T: it allocates for a non-NULL value and
		// leaves the pointer nil for NULL.
		targets[index] = field.Addr().Interface()
	}
	return rows.Scan(targets...)
}

// fieldsFor returns each column name mapped to the struct field index path.
func fieldsFor(typ reflect.Type) map[string][]int {
	if cached, ok := fieldCache.Load(typ); ok {
		return cached.(map[string][]int)
	}
	fields := make(map[string][]int)
	collectFields(typ, nil, fields)
	fieldCache.Store(typ, fields)
	return fields
}

func collectFields(typ reflect.Type, prefix []int, fields map[string][]int) {
	for index := 0; index < typ.NumField(); index++ {
		field := typ.Field(index)
		path := append(append([]int(nil), prefix...), index)

		if field.Anonymous && field.Type.Kind() == reflect.Struct && scannable(field.Type) == false {
			collectFields(field.Type, path, fields)
			continue
		}
		if field.PkgPath != "" {
			continue
		}
		if !scannable(field.Type) {
			continue
		}
		name := tagName(field, "db")
		if name == "-" {
			continue
		}
		if name == "" {
			name = tagName(field, "json")
			if name == "-" {
				continue
			}
		}
		if name == "" {
			name = field.Name
		}
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, exists := fields[key]; !exists {
			fields[key] = path
		}
	}
}

func tagName(field reflect.StructField, key string) string {
	tag := field.Tag.Get(key)
	if tag == "" {
		return ""
	}
	name, _, _ := strings.Cut(tag, ",")
	return name
}

// scannable reports whether a field can be passed to rows.Scan, directly or
// through a single pointer.
func scannable(typ reflect.Type) bool {
	if typ == timeType {
		return true
	}
	if typ.Kind() == reflect.Ptr {
		if typ.Elem().Kind() == reflect.Ptr {
			return false
		}
		return scannable(typ.Elem())
	}
	if typ.Implements(scannerType) || reflect.PointerTo(typ).Implements(scannerType) {
		return true
	}
	switch typ.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.String:
		return true
	case reflect.Slice:
		return typ.Elem().Kind() == reflect.Uint8
	}
	return false
}

func isScalar(typ reflect.Type) bool {
	if typ.Kind() == reflect.Ptr {
		if typ.Elem().Kind() == reflect.Ptr {
			return false
		}
		return isScalar(typ.Elem())
	}
	return scannable(typ)
}
