package di

import (
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
	"time"
)

func scanConfig(fset *token.FileSet, named *types.Named, localPath string, pos token.Position) (*Config, error) {
	structType, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("%s: bracket: config %s must be a struct", pos, named.Obj().Name())
	}

	config := &Config{TypeName: named.Obj().Name(), Pos: pos}
	seen := make(map[string]string)

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		if field.Name() == "_" {
			return nil, fmt.Errorf("%s: bracket: config %s contains a blank field", pos, config.TypeName)
		}

		tag := reflect.StructTag(structType.Tag(i))
		env := tag.Get("env")
		if env == "-" {
			continue
		}
		if env == "" {
			fieldPos := fset.Position(field.Pos())
			return nil, fmt.Errorf("%s: bracket: config field %s needs an env tag (or env:\"-\")", fieldPos, field.Name())
		}
		if previous, duplicate := seen[env]; duplicate {
			fieldPos := fset.Position(field.Pos())
			return nil, fmt.Errorf("%s: bracket: config env %s is already used by %s", fieldPos, env, previous)
		}
		seen[env] = field.Name()

		kind, ok := configKind(field.Type())
		if !ok {
			fieldPos := fset.Position(field.Pos())
			return nil, fmt.Errorf("%s: bracket: config field %s has unsupported type %s",
				fieldPos, field.Name(), displayType(field.Type(), localPath))
		}

		required := tag.Get("required") == "true"
		defaultText, hasDefault := tag.Lookup("default")
		if required && hasDefault {
			fieldPos := fset.Position(field.Pos())
			return nil, fmt.Errorf("%s: bracket: config field %s cannot be both required and defaulted", fieldPos, field.Name())
		}

		entry := ConfigField{
			Name:       field.Name(),
			Env:        env,
			Kind:       kind,
			Required:   required,
			HasDefault: hasDefault,
			Pos:        fset.Position(field.Pos()),
		}
		if hasDefault {
			literal, err := parseConfigDefault(kind, defaultText)
			if err != nil {
				return nil, fmt.Errorf("%s: bracket: config field %s default: %w", entry.Pos, field.Name(), err)
			}
			entry.Default = literal
		}
		config.Fields = append(config.Fields, entry)
	}
	return config, nil
}

func configKind(t types.Type) (ConfigKind, bool) {
	typ := types.Unalias(t)
	if named, ok := typ.(*types.Named); ok {
		object := named.Obj()
		if object.Pkg() != nil && object.Pkg().Path() == "time" && object.Name() == "Duration" {
			return ConfigDuration, true
		}
		return 0, false
	}
	basic, ok := typ.(*types.Basic)
	if !ok {
		return 0, false
	}
	switch basic.Kind() {
	case types.String:
		return ConfigString, true
	case types.Bool:
		return ConfigBool, true
	case types.Int:
		return ConfigInt, true
	case types.Int64:
		return ConfigInt64, true
	case types.Uint64:
		return ConfigUint64, true
	case types.Float64:
		return ConfigFloat64, true
	default:
		return 0, false
	}
}

func parseConfigDefault(kind ConfigKind, value string) (string, error) {
	switch kind {
	case ConfigString:
		return strconv.Quote(value), nil
	case ConfigBool:
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return "", err
		}
		return strconv.FormatBool(parsed), nil
	case ConfigInt:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(parsed), nil
	case ConfigInt64:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return "", err
		}
		return strconv.FormatInt(parsed, 10), nil
	case ConfigUint64:
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return "", err
		}
		return strconv.FormatUint(parsed, 10), nil
	case ConfigFloat64:
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return "", err
		}
		return strconv.FormatFloat(parsed, 'g', -1, 64), nil
	case ConfigDuration:
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return "", err
		}
		return "time.Duration(" + strconv.FormatInt(int64(parsed), 10) + ")", nil
	default:
		return "", fmt.Errorf("unsupported config kind")
	}
}
